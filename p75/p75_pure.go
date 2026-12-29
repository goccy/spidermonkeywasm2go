//go:build !arm64 && !amd64

package p75

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p74"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn52(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bR, e, aJ, aK, aL, s, z, bS, N, bT, bU, af, ag, bV, bW int32
	var aM, A, bX, bY, aN, B, bZ, p, t, aO, aP, ah, b0, b1, u, b2 int32
	var b3, b4, aQ, b5, b6, b7, aR, C, b8, j, b9, ca, cb, cc, cd, ce int32
	var D, aS, aT, E, cf, cg, g, ch, ai, ci, aU, cj, c, k, O, aV int32
	var ck, n, cl, aW, cm, P, cn, co, cp, aX, cq, cr, cs, aY, aZ, ct int32
	var F, a0, cu, Q, R, cv, cw, cx, cy, S, cz, cA, o, a1, cB, f int32
	var aj, G, cC, cD, cE, a2, a3, a4, cF, T, ak, a5, al, cG, cH, cI int32
	var a6, a7, cJ, cK, am, cL, an, cM, q, cN, d, ao, H, a8, cO, U int32
	var cP, cQ, cR, a9, cS, cT, cU, ba, cV, V, ap, cW, aq, ar, v, bb int32
	var w, h, bc, cX, W, bd, as, be, bf, at, bg, bh, au, x, av, cY int32
	var cZ, aw, X, bi, c0, Y, bj, Z, bk, aa, ax, bl, c1, c2, ay, c3 int32
	var c4, bm, bn, bo, bp, az, bq, c5, c6, br, bs, bt, ab, aA, c7, c8 int32
	var c9, bu, da, bv, db, dc, aB, dd, de, I, df, dg, bw, ac, dh, di int32
	var bx, aC, by, aD, dj, dk, aE, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, aF, aG, aH, dv, bz, dw, dx, dy, bA, l, i, dz, dA, dB, dC int32
	var dD, bB, bC, dE, bD, bE, dF, ad, dG, bF, dH, bG, dI, dJ, aI, bH int32
	var bI, bJ, dK, dL, dM, dN int32
	var ae, r, y, bK, dO, dP, dQ, dR, dS, dT, dU, dV, J, K, bL, dW int64
	var dX, bM, dY, bN, dZ, d0, d1, bO, d2, d3, d4, bP, bQ int64
	_, _, _, _, _, _, _, _ = bX, bZ, b0, b8, dj, dk, dG, dU
	L = 0
	ae = 0
	bR = m.G0
	e = bR - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ae
	aJ = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	aK = l0
	aL = aJ
	s = L
	r = ae
	y = ae
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) <= uint32(aK) {
		goto h
	}
	z = e + 48
	bS = m.G0
	N = bS - 16
	m.G0 = N
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(bU) <= uint32(bT) {
		ag = 0
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn33(m, z, N+8)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		ag = af
		goto i
	}
	bK = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dO = int64(uint64(bK) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(dO)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = base.I32_wrap_i64(bK) & 7
	ag = af
i:
	m.G0 = N + 16
	if ag == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch bV - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
	j = e + 48
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch b9 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	case 5:
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = ce
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	aS = D
w:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aT) < uint32(aS) {
		goto x
	}
y:
	E = s
	J = r
	K = y
b:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aK = cg
	aL = cf
	s = E
	r = J
	y = K
	goto n
z:
	g = e + 36
	ch = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ai = e - -64
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+75)))
	if ci < 0 {
		goto A
	}
	aU = ai
B:
	cj = m.G0
	c = cj - 176
	m.G0 = c
	k = base.I32_wrap_i64(y)
	if k != 0 {
		goto C
	}
D:
	aV = 8393788
	m.StepsLeft = b - 1
	ck = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aV, ck)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = c + 176
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bA
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	l = e + 24
	i = e + 12
	dz = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bA <= dz {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, i, dB, dC)
	a = m.M
	b = m.StepsLeft
G:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if bB < 0 {
		goto H
	}
	bC = bB
I:
	if bC != 0 {
		goto J
	}
K:
	dI = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if dI < 0 {
		goto L
	}
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bH == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	bP = base.I64_extend_i32_u(bH) | base.I64_extend_i32_u(aI)<<32
O:
	bQ = bP
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ != 0 {
		goto Q
	}
R:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if dK < 0 {
		goto S
	}
T:
	dM = int32(*(*int8)(unsafe.Add(a, uint32(ai)+11)))
	if dM < 0 {
		goto U
	}
V:
	m.G0 = e + 80
	m.StepsLeft = b
	return bQ
h:
	goto z
r:
	b7 = m.G0
	aR = 16
	C = b7 - aR
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = b - 1
	b8 = Fn33(m, e+48, C+8)
	a = m.M
	b = m.StepsLeft
	dT = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + aR
	E = base.I32_wrap_i64(dT)
	J = r
	K = y
	goto b
q:
	p = e + 36
	t = e + 48
	m.StepsLeft = b - 1
	dR = Fn28(m, t)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = base.I32_wrap_i64(dR)
	if uint32(aO) < uint32(aP+ah) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn609(m, p, aP, ah)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + ah
X:
	u = e - -64
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(u)+11)))
	if b2 < 0 {
		goto Y
	}
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b4
	dS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(u))) = dS
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aQ)
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	if b5 < 0 {
		goto aa
	}
ab:
	E = s
	J = r
	K = y
	goto b
p:
	bY = m.G0
	aN = 16
	B = bY - aN
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	m.StepsLeft = b - 1
	bZ = Fn33(m, e+48, B+8)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + aN
	E = s
	J = dQ
	K = y
	goto b
o:
	bW = m.G0
	aM = 16
	A = bW - aM
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	bX = Fn33(m, e+48, A+8)
	a = m.M
	b = m.StepsLeft
	dP = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + aM
	E = s
	J = r
	K = dP
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	m.StepsLeft = b - 1
	b0 = Fn40(m, p, 8637602)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto Z
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto ab
v:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	D = cd + 4
	goto e
u:
	m.StepsLeft = b - 1
	dV = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	D = cc + base.I32_wrap_i64(dV)
	goto e
t:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	D = cb + 8
	goto e
s:
	m.StepsLeft = b - 1
	dU = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = ca
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	goto y
A:
	aU = ch
	goto B
ac:
	if r == 0 {
		n = L
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))+16))
	if bL&-4294967296 != -498216206336 {
		n = L
		goto j
	}
	n = base.I32_wrap_i64(bL)
j:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = O + 12
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c + 164
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cl
	if n != 0 {
		goto ad
	}
ae:
	a0 = 8393462
	m.StepsLeft = b - 1
	cu = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, a0, cu)
	a = m.M
	b = m.StepsLeft
af:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	goto E
C:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O != 0 {
		goto ac
	}
	goto D
ag:
	Q = c + 156
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	cw = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(cv)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	S = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = S
	cA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+84)) = cA
	o = c + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = m.G0
	f = cB - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 | 1
	aj = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(o))) = 8637672
	G = c + 64
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cE
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj == a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
ai:
	al = *(*int32)(unsafe.Add(a, uint32(f+92)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = al + 56
	cG = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = c + 52
	m.StepsLeft = b - 1
	Fn101(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 8637788
	m.G0 = f + 96
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn99(m, g, cH, aU, s, o)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if a6 < 0 {
		goto aj
	}
	a7 = a6
ak:
	if a7 == 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = 8637672
	dt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	m.StepsLeft = b - 1
	Fn101(m, c+64)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = aH
	if aH != 0 {
		goto an
	}
	bz = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(aF)+84)) = bz
	if aG != 0 {
		goto ap
	}
aq:
	goto af
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)))
	P = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.B2i32(P != 25515568)&base.B2i32(P != 25515592) == 0 {
		goto ar
	}
	if P == 25455664 {
		goto as
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if cp&48 == 0 {
		goto at
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aZ == aY {
		F = aY
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	F = ct
c:
	if F != 0 {
		goto ag
	}
	goto ae
ar:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	F = cn & 1
	goto c
as:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	F = co & 1
	goto c
at:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+136))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, aX, n)
	a = m.M
	b = m.StepsLeft
	F = cs
	goto c
ah:
	a3 = c + 88
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = a4
	ak = a3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a4+cF<<3) <= uint32(T) {
		goto ai
	}
	dW = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = dW
	a5 = 8
	T = T + a5
	ak = ak + a5
	goto au
aj:
	a7 = cI
	goto ak
al:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if cJ < 0 {
		goto av
	}
aw:
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+172)))
	bM = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dX | bM
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am + 52
	cL = *(*int32)(unsafe.Add(a, uint32(am)+52))
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an + 12
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cM
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	dY = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(dY, int64(32))
	cN = m.G0
	d = cN - 144
	m.G0 = d
	ao = c + 40
	bN = *(*int64)(unsafe.Add(a, uint32(ao)))
	if bN&-4294967296 != bM {
		goto a
	}
	H = base.I32_wrap_i64(bN)
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	U = *(*int32)(unsafe.Add(a, uint32(cO)))
	if base.B2i32(U != 25515568)&base.B2i32(U != 25515592) == 0 {
		goto ax
	}
	if U == 25455664 {
		goto ay
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if cR&48 == 0 {
		goto az
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if ba == 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	if cV != 0 {
		goto d
	}
a:
	V = 0
	m.StepsLeft = b - 1
	ap = Fn6416(m, q, V, ao, 25355324)
	a = m.M
	b = m.StepsLeft
	if ap == V {
		ac = V
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	m.StepsLeft = b - 1
	Fn11038(m, q, 14, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	ac = V
f:
	m.G0 = d + 144
	if ac == 0 {
		goto aA
	}
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d3 | -498216206336
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	dl = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn90(m, dm, c+8, g)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	goto am
av:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto aw
aC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cW = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = d + 44
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = q | 1
	ar = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q + 56
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cW
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 500001 <= uint32(v) {
		goto aD
	}
	w = v + 3
	if 6 <= uint32(v) {
		goto aE
	}
	bm = ar
	bn = aq
aF:
	bo = 3
	bp = bm + bn<<(uint(bo)%32)
	az = bp
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = -523986010112
	bq = az + 8
	if uint32(bq) < uint32(bp+w<<(uint(bo)%32)) {
		az = bq
		goto aG
	}
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c6 + w
	br = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = -506806140923
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	bs = br + 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs
	if v != 0 {
		goto aH
	}
	bv = bs
aI:
	bO = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(bv-16))) = bO
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(db+dc<<3))) = bO
	aB = 0
	m.StepsLeft = b - 1
	dd = Fn5158(m, q, d+24, aB)
	a = m.M
	b = m.StepsLeft
	if dd == aB {
		I = aB
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d2 = *(*int64)(unsafe.Add(a, uint32(de-16)))
	*(*uint32)(unsafe.Add(a, uint32(c+28))) = uint32(d2)
	I = 1
g:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 8637672
	df = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	bw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ar == bw {
		ac = I
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	ac = I
	goto f
ax:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(H+17))))
	if cP&1 != 0 {
		goto d
	}
	goto a
ay:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(H+24))))
	if cQ&1 != 0 {
		goto d
	}
	goto a
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(a9)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+136))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, a9, H)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto a
	}
	goto d
aD:
	bb = 0
	m.StepsLeft = b - 1
	Fn11038(m, q, 118, bb, 1)
	a = m.M
	b = m.StepsLeft
	I = bb
	goto g
aE:
	h = d + 56
	bc = d + 80
	if w == 1 {
		goto aJ
	}
aK:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = 1
	if w == bd {
		goto aL
	}
	at = w + W
	if base.B2i32(uint32(at) < uint32(w))|base.B2i32(134217727 < uint32(at)) != 0 {
		au = 0
		goto k
	}
	bg = 1
	bh = 3
	au = int32(uint32(bg<<(uint(0-base.I32_clz(at<<(uint(bh)%32)-bg))%32)) >> (uint(bh) % 32))
k:
	x = au
l:
	if x == 0 {
		goto aM
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cZ != bc {
		goto aN
	}
	aw = x
aO:
	m.StepsLeft = b - 1
	X = Fn163(m, h, aw)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto aP
	}
aQ:
	ay = base.B2i32(X != 0)
m:
	if ay == 0 {
		goto aR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bm = c4
	bn = c3
	goto aF
aN:
	m.StepsLeft = b - 1
	Z = Fn163(m, h, x)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto aS
	}
aT:
	ay = base.B2i32(Z != 0)
	goto m
aJ:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cX == bc {
		aw = 16
		goto aO
	}
	goto aK
aL:
	if W == 0 {
		au = bd
		goto k
	}
	if 134217727 < uint32(W) {
		x = 0
		goto l
	}
	as = 1
	be = W << (uint(as) % 32)
	bf = be << 3
	x = base.B2i32(7 < uint32(as<<(uint(0-base.I32_clz(bf-as))%32)-bf)) | be
	goto l
aM:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av&1 != 0 {
		goto aU
	}
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+74)) = uint8(cY)
aV:
	ay = 0
	goto m
aU:
	m.StepsLeft = b - 1
	Fn6732(m, av&-2)
	a = m.M
	b = m.StepsLeft
	goto aV
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = Y + bi
	if !(uint32(bj) < uint32(bi+c0<<3)) {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
		goto aQ
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(Y+X))) = dZ
	Y = Y + 8
	goto aW
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = 0
	ax = bk
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = aa + bk
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if !(uint32(bl) < uint32(ax+c1<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, ax)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
		goto aT
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(aa+Z))) = d0
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = aa + 8
	ax = c2
	goto aX
aR:
	I = 0
	goto g
aH:
	bt = 0
	ab = bt
	aA = bt
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(c7) <= uint32(aA) {
		goto aC
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int64)(unsafe.Add(a, uint32(c9+ab)))
	*(*int64)(unsafe.Add(a, uint32(c8+ab))) = d1
	bu = aA + 1
	if v != bu {
		ab = ab + 8
		aA = bu
		goto aY
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = da
	goto aI
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	di = m.G0
	bx = 16
	aC = di - bx
	m.G0 = aC
	m.StepsLeft = b - 1
	by = Fn40(m, g, 8627935)
	a = m.M
	b = m.StepsLeft
	aD = aC + 4
	m.StepsLeft = b - 1
	Fn84(m, aD, dh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, aD, by)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn610(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn612(m, by, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + bx
	goto aB
an:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bz = dv
	goto ao
ap:
	dw = *(*int32)(unsafe.Add(a, uint32(aG)+792))
	*(*int32)(unsafe.Add(a, uint32(aG)+792)) = dw - 1
	goto aq
F:
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dA
	d4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i))) = d4
	goto G
H:
	bC = dD
	goto I
J:
	m.StepsLeft = b - 1
	Fn34(m, l, 1, 2)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if bD < 0 {
		goto aZ
	}
	bE = bD
a0:
	m.StepsLeft = b - 1
	Fn35(m, l, base.I64_extend_i32_u(bE))
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	dG = base.B2i32(ad < 0)
	if ad < 0 {
		goto a1
	}
	bF = i
a2:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad < 0 {
		goto a3
	}
	bG = ad
a4:
	m.StepsLeft = b - 1
	Fn46(m, l, bF, bG)
	a = m.M
	b = m.StepsLeft
	goto K
aZ:
	bE = dE
	goto a0
a1:
	bF = dF
	goto a2
a3:
	bG = dH
	goto a4
L:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	if aI == 0 {
		bP = 0
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	bQ = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto R
S:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn249(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b1, c, aM, aa, aN, z, b2, b3, b4, b5, j, k, d, e, l, f int32
	var A, ab, aO, B, b6, b7, b8, b9, ca, cb, aP, C, D, w, cc, aQ int32
	var K, cd, s, aR, ce, aS, aT, ac, cf, cg, ch, ci, cj, ad, aU, aV int32
	var ae, af, ag, aW, aX, aY, aZ, a0, E, g, L, ah, a1, h, N, ai int32
	var ck, cl, aj, x, a2, ak, al, cm, a3, a4, a5, a6, a7, a8, a9, O int32
	var ba, bb, bc, bd, t, be, F, cn, am, co, bf, P, cp, u, bg, cq int32
	var bh, bi, an, cr, cs, ct, cu, ao, bj, ap, n, bk, bl, aq, bm, ar int32
	var bn, bo, cv, Q, cw, R, bp, bq, br, bs, bt, bu, bv, bw, bx, y int32
	var by, S, bz, bA, bB, as, bC, bD, cx, G, T, cy, H, at, bE, bF int32
	var bG, bH, bI, bJ, bK, au, av, aw, bL, bM, bN, bO, bP, I, p, q int32
	var bQ, r, cz, cA, v, ax, bR, U, V, ay, az, bS, aA, aB, i, bT int32
	var o, cB, aC, bU, cC, cD, W, aD, bV, aE, aF, aG, cE, bW, cF, cG int32
	var cH, cI, X, Y, aH, aI, bX, bY, bZ, Z, aJ, cJ, cK, J, cL, cM int32
	var cN int32
	var aK, aL, b0, cO int64
	b1 = m.G0
	c = b1 - 16
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM == 0 {
		goto n
	}
	aa = aM - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = aN + aa*24
	aK = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = b5
	k = b4
	d = base.I32_wrap_i64(int64(uint64(aK) >> 32))
	e = b3
	l = base.I32_wrap_i64(aK)
	f = aa
	A = aN
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto o
	}
	aP = 1
	C = k - aP
	D = j + aP
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch int32(uint32(w)>>5) - 4 {
	case 0:
		bJ = 0
		goto f
	case 1:
		goto p
	case 2, 3:
		goto q
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cc == d {
		goto r
	}
	ad = l
s:
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(w)
	aU = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	j = D
	k = C
	d = aU
	l = ad
	goto a
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cM == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	m.StepsLeft = b - 1
	Fn193(m, 1, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cJ == f {
		goto u
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = cK + f*24
	cO = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(J))) = cO
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	goto b
v:
	m.StepsLeft = b - 1
	Z = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto t
	}
	if d == 0 {
		aJ = Z
		goto d
	}
	base.MemoryCopy(m, Z, l, d)
	aJ = Z
	goto d
o:
	if f == 0 {
		goto c
	}
	ab = f - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = aO + ab*24
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aL = *(*int64)(unsafe.Add(a, uint32(B)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ca != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b9
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	j = b8
	k = b7
	d = base.I32_wrap_i64(int64(uint64(aL) >> 32))
	e = b6
	l = base.I32_wrap_i64(aL)
	f = ab
	A = aO
	goto a
w:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto x
f:
	bK = w & 15
	if w&16 == 0 {
		I = D
		p = C
		q = bK
		goto h
	}
	au = D
	av = C
	aw = bK
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto z
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bM = bL&127 | aw<<7 + 16
	bN = 1
	bO = av - bN
	bP = au + bN
	if bL < 0 {
		au = bP
		av = bO
		aw = bM
		goto y
	}
	I = bP
	p = bO
	q = bM
h:
	if bJ == 0 {
		goto A
	}
	bQ = p - q
	if uint32(q) < uint32(p) {
		goto B
	}
	r = p
C:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cz-d) < uint32(r) {
		goto D
	}
	if r == 0 {
		aH = d
		aI = l
		goto i
	}
	X = d
	Y = l
E:
	if r == 0 {
		aH = X
		aI = Y
		goto i
	}
	base.MemoryCopy(m, X+Y, I, r)
	aH = X
	aI = Y
i:
	if uint32(p) < uint32(q) {
		goto F
	}
	bX = I + q
G:
	if uint32(p) < uint32(bQ) {
		goto H
	}
	bY = bQ
I:
	bZ = r + aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	j = bX
	k = bY
	d = bZ
	l = aI
	goto a
p:
	bJ = 1
	goto f
q:
	aV = w & 31
	if w&32 == 0 {
		E = D
		g = C
		L = aV
		goto j
	}
	ae = D
	af = C
	ag = aV
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto K
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	aX = aW&127 | ag<<7 + 32
	aY = 1
	aZ = af - aY
	a0 = ae + aY
	if aW < 0 {
		ae = a0
		af = aZ
		ag = aX
		goto J
	}
	E = a0
	g = aZ
	L = aX
j:
	ah = e + 1
	a1 = L & 255
	if a1 != 0 {
		goto L
	}
	h = 256
M:
	if uint32(ah) < uint32(h) {
		goto N
	}
	ak = f
	al = A
O:
	if 16 <= uint32(h) {
		goto P
	}
Q:
	if uint32(h) < uint32(g) {
		goto R
	}
	a3 = g
S:
	if uint32(a3) <= uint32(e) {
		goto c
	}
	if uint32(g) < uint32(h) {
		goto T
	}
	a4 = E + h
U:
	a5 = g - h
	if uint32(a5) <= uint32(g) {
		goto V
	}
	a6 = 0
W:
	t = a6
	be = e
	F = a4
X:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(E+be))))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == co {
		goto Y
	}
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ao+am))) = uint8(cn)
	bj = 1
	ap = am + bj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	n = h - bj
	bk = int32(uint32(L) >> 8)
	if bk == 0 {
		goto aa
	}
	bv = 1
	bw = e - bv
	bx = 0
	y = t
	by = bx
	S = F
	bz = bx
	bA = bk + bv
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = y - n
	if uint32(n) < uint32(y) {
		goto ac
	}
	as = y
ad:
	bC = bz << 8
	if e != 0 {
		goto ae
	}
	G = bC
af:
	if uint32(y) < uint32(bB) {
		goto ag
	}
	T = bB
ah:
	if uint32(e) < uint32(as) {
		goto ai
	}
	H = T
aj:
	if uint32(y) < uint32(n) {
		goto ak
	}
	at = S + n
al:
	bE = bA - 1
	if bE != 0 {
		y = T
		by = H
		S = at
		bz = G
		bA = bE
		goto ab
	}
	bF = base.B2i32(uint32(H) < uint32(G)) | base.B2i32(uint32(T) < uint32(H))
	if bF != 0 {
		goto am
	}
	bG = at + G
an:
	bH = 0
	if bF != 0 {
		goto ao
	}
	bI = H - G
ap:
	j = bG
	k = bI
	d = ap
	e = bH
	l = ao
	f = ak
	A = al
	goto a
r:
	aQ = 4
	K = c + aQ
	cd = m.G0
	s = cd - 16
	m.G0 = s
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aS = 8
	aT = aR << 1
	if uint32(aT) <= uint32(aS) {
		goto aq
	}
	ac = aT
ar:
	m.StepsLeft = b - 1
	Fn196(m, s+aQ, aR, ce, ac)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cf == 1 {
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ci
	m.G0 = s + 16
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = cj
	goto s
aq:
	ac = aS
	goto ar
as:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn191(m, cg, ch)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	E = j + k
	g = 0
	L = ag
	goto j
at:
	m.StepsLeft = b - 1
	Fn193(m, 1, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	h = a1
	goto M
N:
	if d == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto at
	}
	if d == 0 {
		ai = N
		goto k
	}
	base.MemoryCopy(m, N, l, d)
	ai = N
k:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ck == f {
		goto av
	}
	aj = A
aw:
	x = aj + f*24
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	a2 = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	ak = a2
	al = aj
	goto O
au:
	ai = 1
	goto k
av:
	m.StepsLeft = b - 1
	Fn11168(m, l1, 24, 4)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = cl
	goto aw
ax:
	a7 = h + ah
	a8 = 1
	a9 = h << (uint(a8) % 32)
	O = a9 | a8
	if uint32(O) < uint32(g) {
		goto ay
	}
	ba = g
az:
	if uint32(ba) <= uint32(a7) {
		goto c
	}
	if uint32(g) <= uint32(a9) {
		goto aA
	}
	bb = E + O
aB:
	bc = g - O
	if uint32(bc) <= uint32(g) {
		goto aC
	}
	bd = 0
aD:
	t = bd
	be = a7
	F = bb
	goto X
P:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cm&1 != 0 {
		goto ax
	}
	goto Q
R:
	a3 = h
	goto S
T:
	a4 = 1
	goto U
V:
	a6 = a5
	goto W
ay:
	ba = O
	goto az
aA:
	bb = 1
	goto aB
aC:
	bd = bc
	goto aD
Y:
	bf = 4
	P = c + bf
	cp = m.G0
	u = cp - 16
	m.G0 = u
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bh = 8
	bi = bg << 1
	if uint32(bi) <= uint32(bh) {
		goto aE
	}
	an = bi
aF:
	m.StepsLeft = b - 1
	Fn196(m, u+bf, bg, cq, an)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cr == 1 {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cu
	m.G0 = u + 16
	goto Z
aE:
	an = bh
	goto aF
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn191(m, cs, ct)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bl = t - n
	if uint32(n) < uint32(t) {
		goto aH
	}
	aq = t
aI:
	bm = 0
	if uint32(t) < uint32(bl) {
		goto aJ
	}
	ar = bl
aK:
	if e != 0 {
		goto aL
	}
	Q = bm
aM:
	if uint32(e) < uint32(aq) {
		goto aN
	}
	R = ar
aO:
	bp = 1
	if uint32(t) < uint32(n) {
		goto aP
	}
	bq = F + n
aQ:
	br = base.B2i32(uint32(R) < uint32(Q)) | base.B2i32(uint32(ar) < uint32(R))
	if br != 0 {
		goto aR
	}
	bs = bq + Q
aS:
	bt = 0
	if br != 0 {
		goto aT
	}
	bu = R - Q
aU:
	j = bs
	k = bu
	d = ap
	e = bt
	l = ao
	f = ak
	A = al
	goto a
aH:
	aq = n
	goto aI
aJ:
	ar = bm
	goto aK
aL:
	bn = e - 1
	if uint32(aq) <= uint32(bn) {
		goto aV
	}
	bo = F + bn
aW:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	Q = cv
	goto aM
aV:
	bo = 8637602
	goto aW
aN:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(F+e))))
	R = cw
	goto aO
aP:
	bq = bp
	goto aQ
aR:
	bs = bp
	goto aS
aT:
	bu = bt
	goto aU
ac:
	as = n
	goto ad
ae:
	if uint32(as) <= uint32(bw) {
		goto aX
	}
	bD = S + bw
aY:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	G = bC | cx
	goto af
aX:
	bD = 8637602
	goto aY
ag:
	T = 0
	goto ah
ai:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S+e))))
	H = cy | by<<8
	goto aj
ak:
	at = 1
	goto al
am:
	bG = 1
	goto an
ao:
	bI = bH
	goto ap
z:
	I = j + k
	p = 0
	q = aw
	goto h
A:
	if d != 0 {
		goto v
	}
	aJ = 1
	goto d
B:
	r = q
	goto C
D:
	cA = m.G0
	v = cA - 16
	m.G0 = v
	ax = r + d
	if uint32(ax) < uint32(r) {
		goto aZ
	}
	bR = 4
	U = v + bR
	V = c + bR
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	az = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bS = ay << 1
	if uint32(bS) < uint32(ax) {
		goto a0
	}
	aA = bS
a1:
	if uint32(aA) <= 8 {
		goto a2
	}
	aB = aA
a3:
	i = 1
	bT = 4
	b0 = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(aB)
	if base.B2i32(int64(uint64(b0)>>32) == 0) == 0 {
		goto a4
	}
	o = base.I32_wrap_i64(b0)
	if 2147483647 < uint32(o) {
		goto a5
	}
	if ay != 0 {
		goto a6
	}
	if o == 0 {
		goto a7
	}
	if uint32(i) <= uint32(o) {
		goto a8
	}
	m.StepsLeft = b - 1
	cD = Fn10868(m, i, o)
	a = m.M
	b = m.StepsLeft
	W = cD
l:
	if W != 0 {
		aD = W
		goto e
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	bV = i
ba:
	aE = o
	aF = 8
	aG = bV
m:
	*(*int32)(unsafe.Add(a, uint32(U+aF))) = aE
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	cE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cE == 1 {
		goto bb
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cG
	m.G0 = v + 16
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = cI
	Y = cH
	goto E
aZ:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aA = ax
	goto a1
a2:
	aB = 8
	goto a3
a4:
	aE = 0
	aF = bT
	aG = i
	goto m
a5:
	aE = 0
	aF = bT
	aG = i
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aD
	bV = 0
	goto ba
a6:
	if uint32(i) <= uint32(o) {
		goto bc
	}
	m.StepsLeft = b - 1
	aC = Fn10868(m, i, o)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a9
	}
	bU = ay * i
	if bU != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	aD = aC
	goto e
bc:
	m.StepsLeft = b - 1
	cB = Fn1064(m, az, o)
	a = m.M
	b = m.StepsLeft
	W = cB
	goto l
bd:
	base.MemoryCopy(m, aC, az, bU)
	goto be
a7:
	aD = i
	goto e
a8:
	m.StepsLeft = b - 1
	cC = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	W = cC
	goto l
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bW != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn193(m, bW, cF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bX = 1
	goto G
H:
	bY = 0
	goto I
u:
	m.StepsLeft = b - 1
	Fn11168(m, l1, 24, 4)
	a = m.M
	b = m.StepsLeft
	goto g
	goto g
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var L uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, c, O, P, Q, i, R, e, s, S, t, u, v, d, w int32
	var T, x, U, y, z, A, B, C, V, W, X, j, D, E, k, Y int32
	var F, G, Z, l, n, h, aa, ab, ac, H, I, J, K, o, p, q int32
	var ad, ae, af, r int32
	var f int64
	_, _ = ab, af
	g = 0
	N = m.G0
	c = N - 208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l2
	m.StepsLeft = b - 1
	O = Fn1053(m, g, l1, c+200, c+80, c+160)
	a = m.M
	b = m.StepsLeft
	if O < g {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if P < 0 {
		goto d
	}
	Q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(Q+52)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i == R&-1073741825 {
		goto e
	}
	e = l0 + 68
	s = 0
	S = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(s), base.Ui32(i)))
	if S == s {
		goto a
	}
	t = 0
	u = i | 1073741824
	v = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(t), base.Ui32(u)))
	if v == t {
		goto a
	}
	d = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d&1073741824 == 0 {
		goto g
	}
	x = d
h:
	m.StepsLeft = b - 1
	Fn1032(m, e, 0, x)
	a = m.M
	b = m.StepsLeft
i:
	U = 0
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(U), base.Ui32(u)))
	if y != 0 {
		d = y
		goto f
	}
a:
	z = 1
j:
	A = z
k:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C & -33
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if V == B {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		G = g
		goto m
	}
	j = g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D - 1 | D
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E&8 != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k + Y
	F = 0
p:
	if F != 0 {
		l = -1
		n = j
		goto q
	}
	G = j
m:
	m.StepsLeft = b - 1
	Z = Fn1053(m, l0, l1, c+200, c+80, c+160)
	a = m.M
	b = m.StepsLeft
	l = Z
	n = G
q:
	if n != 0 {
		goto r
	}
	I = l
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = J | C&K
	if J&K != 0 {
		goto t
	}
	o = I
u:
	if A == B {
		r = o
		goto b
	}
	p = l0 + 68
v:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = 0
	ae = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(ad)))
	if q != ae {
		goto v
	}
	if q&1073741824 != 0 {
		goto w
	}
x:
	r = o
b:
	m.G0 = c + 208
	m.StepsLeft = b
	return r
c:
	r = -1
	goto b
d:
	A = 0
	goto k
e:
	z = 0
	goto j
g:
	w = d | 1073741824
	T = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(d), base.Ui32(w)))
	if d != T {
		goto i
	}
	x = w
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	j = W
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | 32
	F = -1
	goto p
r:
	h = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ac != 0 {
		goto y
	}
	H = -1
z:
	I = H
	goto s
y:
	H = l
	goto z
t:
	o = -1
	goto u
w:
	af = base.AtomicNotify(m, p, int32(0), int32(1))
	goto x
}
func Fn1062(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var z, aK, aL, aM, C, aN, aO, aP, D, E, d, A, c, aQ, i, aR int32
	var k, F, aS, aT, s, S, T, U, V, W, l, t, G, u, X, Y int32
	var Z, aa, g, ab, ac, aU, aV, aW, aX, H, I, b, f, q, aY, aZ int32
	var a0, ad, a1, ae, af, a2, a3, B, v, n, J, a4, a5, w, ag, ah int32
	var ai, aj, ak, o, x, K, y, al, am, h, an, ao, a6, a7, a8, a9 int32
	var L, N, j, O, ap, aq, ar, ba, P, as, at, r, Q, au, av, aw int32
	var bb, R, p, bc, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, bd int32
	var be, aI, aJ, bf, bg int32
	_, _, _, _, _, _, _ = aS, aV, aZ, a2, a4, a7, bd
	if l0 == 0 {
		goto d
	}
	z = l0 - 8
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aK&2 == 0 {
		goto e
	}
	aL = 0
	aM = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(int32(1))))
	if aM == aL {
		goto e
	}
	C = 1
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	if aN == 0 {
		goto k
	}
l:
	if C&63 == 0 {
		goto m
	}
n:
	C = C + 1
	goto j
d:
	m.StepsLeft = e
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	E = D & -8
	d = z + E
	if D&1 != 0 {
		b = z
		f = E
		goto b
	}
	if D&2 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(c) < uint32(aQ) {
		goto a
	}
	i = A + E
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	if aR != c {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = 3
	if Z&aa != aa {
		b = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z & -2
	*(*int32)(unsafe.Add(a, _consts[5])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
a:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bf&2 == 0 {
		goto d
	}
	bg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[2])), uint32(bg))
	goto d
k:
	aO = 0
	aP = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(int32(1))))
	if aP == aO {
		goto e
	}
	goto l
m:
	m.StepsLeft = e - 1
	Fn912(m)
	a = m.M
	e = m.StepsLeft
	goto n
b:
	if uint32(d) <= uint32(b) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto a
	}
	if q&2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
q:
	if uint32(j) <= 255 {
		goto r
	}
	if uint32(j) <= 16777215 {
		goto s
	}
	r = 31
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Q = r << 2
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = int32(1) << (uint(r) % 32)
	if au&av == 0 {
		goto u
	}
	if r != 31 {
		goto v
	}
	aw = 0
w:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	R = j << (uint(aw) % 32)
	p = bb
x:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bc&-8 == j {
		goto y
	}
	ax = p + int32(uint32(R)>>29)&4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if ay != 0 {
		R = R << 1
		p = ay
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = b
	az = p
	aA = 8
	aB = 24
z:
	aD = aB
	aE = b
	aF = az
	aG = aA
	aH = b
A:
	*(*int32)(unsafe.Add(a, uint32(aD+b))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(b+aG))) = aH
	bd = 25952432
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = be - 1
	if aI != 0 {
		goto B
	}
	aJ = -1
C:
	*(*int32)(unsafe.Add(a, _consts[8])) = aJ
	goto a
f:
	if s == 0 {
		b = c
		f = i
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = ab << 2
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	if aU == c {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c == aX {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
F:
	if g == 0 {
		b = c
		f = i
		goto b
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H != 0 {
		goto H
	}
I:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		b = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = g
	b = c
	f = i
	goto b
J:
	g = 0
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	b = c
	f = i
	goto b
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= 255 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U == 0 {
		goto J
	}
	V = U
	W = c + 16
O:
	t = V
	u = W
	l = t
	G = u
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		t = X
		u = l + 20
		l = t
		G = u
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Y != 0 {
		t = Y
		u = l + 16
		l = t
		G = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	g = l
	goto f
L:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != F {
		goto K
	}
	aS = 25952400
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = aT & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	b = c
	f = i
	goto b
M:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	g = k
	goto f
N:
	V = T
	W = c + 20
	goto O
D:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = g
	if g != 0 {
		goto G
	}
	aV = 25952404
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aW & base.I32_rotl(int32(-2), ab)
	b = c
	f = i
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	goto I
c:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != af {
		j = v
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = v
	goto a
g:
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = an << 2
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	if a6 == d {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == a9 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
R:
	if h == 0 {
		goto c
	}
S:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L != 0 {
		goto T
	}
U:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = h
	goto c
V:
	h = 0
	goto g
p:
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	if aY == d {
		goto W
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	if af == d {
		goto X
	}
	v = q&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= 255 {
		goto Y
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto Z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ah != 0 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai == 0 {
		goto V
	}
	aj = ai
	ak = d + 16
ab:
	x = aj
	y = ak
	o = x
	K = y
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if al != 0 {
		x = al
		y = o + 20
		o = x
		K = y
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 0 {
		x = am
		y = o + 16
		o = x
		K = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	h = o
	goto g
W:
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	aZ = 25952412
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = a0 + f
	*(*int32)(unsafe.Add(a, _consts[11])) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad | 1
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != a1 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = ae
	*(*int32)(unsafe.Add(a, _consts[4])) = ae
	goto a
X:
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	a2 = 25952408
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = a3 + f
	*(*int32)(unsafe.Add(a, _consts[5])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
	*(*int32)(unsafe.Add(a, uint32(B+b))) = B
	goto a
Y:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
		*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
		goto c
	}
	a4 = 25952400
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = a5 & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	h = n
	goto g
aa:
	aj = ah
	ak = d + 20
	goto ab
P:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7]))) = h
	if h != 0 {
		goto S
	}
	a7 = 25952404
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = a8 & base.I32_rotl(int32(-2), an)
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto U
r:
	O = j & 248
	ap = O + 25952440
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if aq&ar == 0 {
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	P = ba
ad:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	goto a
ac:
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(ar) | int64(aq))
	P = ap
	goto ad
s:
	as = base.I32_clz(int32(uint32(j) >> 8))
	at = 1
	r = int32(uint32(j)>>(uint(38-as)%32))&at | as<<(uint(at)%32) ^ 62
	goto t
y:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aD = 8
	aE = p
	aF = aC
	aG = 24
	aH = 0
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7]))) = b
	*(*int32)(unsafe.Add(a, _consts[6])) = int32(int64(av) | int64(au))
	az = Q + 25952704
	aA = 8
	aB = 24
	goto z
v:
	aw = 25 - int32(uint32(r)>>1)
	goto w
B:
	aJ = aI
	goto C
}
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var P uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, c, z, ay, bW, bX, bY, bZ, b0, j, az, b1, aA, b2, b3, b4 int32
	var b5, b6, b7, e, Q, b8, aB, b9, aC, aD, ca, cb, aE, aF, cc, cd int32
	var l, h, ce, cf, cg, aG, ch, ci, cj, ck, k, cl, R, cm, aH, S int32
	var aI, cn, aJ, co, cp, cq, cr, n, d, A, o, i, aK, cs, ct, aL int32
	var aM, cu, cv, aN, aO, cw, cx, cy, B, cz, aP, cA, cB, aQ, aR, cC int32
	var cD, aS, p, cE, q, cF, f, aT, aU, cG, cH, T, C, aV, cI, aW int32
	var aX, D, cJ, aY, aZ, a0, a1, U, V, W, X, Y, cK, Z, E, cL int32
	var aa, ab, a2, cM, r, cN, g, a3, a4, cO, cP, ac, F, a5, cQ, a6 int32
	var a7, G, cR, a8, a9, ba, bb, ad, ae, af, ag, ah, cS, ai, H, cT int32
	var aj, ak, bc, s, al, cU, cV, bd, be, bf, cW, cX, bg, cY, cZ, bh int32
	var c0, c1, bi, c2, c3, c4, c5, am, c6, c7, bj, c8, bk, c9, bl, bm int32
	var da, db, bn, dc, dd, bo, de, df, dg, dh, an, di, dj, bp, dk int32
	var w, dl, u, I, J, x, bq, dm, br, bs, ao, bt, bu, dn, do, bv int64
	var bw, ap, bx, by, t, bz, bA, bB, bC, bD, K, bE, bF, bG, bH, y int64
	var bI, bJ, aq, bK, bL, dp, dq, bM, bN, ar, bO, bP, L, v, bQ int64
	var as, bR, bS, dr, N, at, au, bT, av, bU, O, aw, ax float64
	_, _, _, _, _, _ = cL, cT, c6, c8, di, dk
	bV = m.G0
	c = bV - 80
	m.G0 = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&-4294967296 != -498216206336 {
		u = w
		goto d
	}
	z = base.I32_wrap_i64(w)
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 25361976 {
		goto u
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if bY&48 != 0 {
		u = w
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 != 25437567 {
		u = w
		goto d
	}
	j = z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if b1&48 != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if b2 != 25437567 {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+672))
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b4 == b6 {
		goto y
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+9)))
	if b7 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	Q = e & -1048576
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b8 != 0 {
		l = e
		goto b
	}
	aB = Q - -64
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(e)>>6)&16380-256)))))
	aC = int32(uint32(e) >> 3)
	if int32(uint32(b9)>>(uint(aC)%32))&1 != 0 {
		l = e
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+8))))
	if ca != 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cb == 1 {
		l = e
		goto b
	}
	aE = 1
	aF = aC&131071 + aE
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(aF)>>3)&32764-256)))))
	if int32(uint32(cd)>>(uint(aF)%32))&aE == cc {
		l = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
b:
	h = l
c:
	if h != 0 {
		goto A
	}
B:
	if h == 0 {
		goto C
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == 25361976 {
		R = h
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = dl
d:
	if 18446743528248705024 <= uint64(u) {
		goto D
	}
	aG = 0
E:
	switch aG {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto F
	case 6:
		goto G
	case 8:
		goto H
	case 10:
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c9 = m.G1
	bl = 40
	*(*int32)(unsafe.Add(a, uint32(c9+bl))) = bk
	bm = 8530192
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da+bl)))
	m.StepsLeft = b - 1
	bn = Fn927(m, db)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, _consts[13]))
	if dc < 0 {
		goto N
	}
	m.StepsLeft = b - 1
	dd = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bo = dd
O:
	de = *(*int32)(unsafe.Add(a, _consts[14]))
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if dg == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dh = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	an = 25925896
	m.StepsLeft = b - 1
	di = Fn985(m, bm, dh, 1, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, an)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	dj = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = 25925896
	m.StepsLeft = b - 1
	dk = Fn985(m, bn, dj, 1, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[15])) = df
	*(*int32)(unsafe.Add(a, _consts[14])) = de
	if base.B2i32(bo == 0) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bg = 8530256
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+40)))
	m.StepsLeft = b - 1
	bh = Fn927(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c0 < 0 {
		goto S
	}
	m.StepsLeft = b - 1
	c1 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bi = c1
T:
	c2 = *(*int32)(unsafe.Add(a, _consts[14]))
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if c4 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	c5 = Fn1018(m, bg)
	a = m.M
	b = m.StepsLeft
	am = 25925896
	m.StepsLeft = b - 1
	c6 = Fn985(m, bg, c5, 1, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, am)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	c7 = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = 25925896
	m.StepsLeft = b - 1
	c8 = Fn985(m, bh, c7, 1, bj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[15])) = c3
	*(*int32)(unsafe.Add(a, _consts[14])) = c2
	if base.B2i32(bi == 0) == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(cX+40))) = a3
	goto l
Y:
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW+40))) = aT
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(bf))) = be
	m.G0 = c + 80
	m.StepsLeft = b
	return bd
j:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 12
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	aH = 16
	as = *(*float64)(unsafe.Add(a, uint32(R+aH)))
	if l1 != 0 {
		goto Z
	}
	S = 8637704
aa:
	I = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(I) <= 18446743536838639615 {
		goto ab
	}
	aI = 0
	m.StepsLeft = b - 1
	cn = Fn1672(m, l0, S, c+48)
	a = m.M
	b = m.StepsLeft
	if cn == aI {
		al = aI
		goto n
	}
ac:
	if uint32(l1) < 2 {
		goto o
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(J) <= 18446743536838639615 {
		goto ad
	}
	aJ = 0
	m.StepsLeft = b - 1
	co = Fn1672(m, l0, l2+24, c+40)
	a = m.M
	b = m.StepsLeft
	if co == aJ {
		al = aJ
		goto n
	}
o:
	if base.F64_ne(as, as) != 0 {
		goto ae
	}
	x = base.I64_trunc_sat_f64_s(as)
	cp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	n = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto af
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto ag
	}
	aN = A + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aO == 0 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cy = Fn1015(m, cw, cx)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto ai
	}
	aQ = aN
aj:
	aR = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	cC = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = cD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		goto ak
	}
al:
	p = cC
am:
	if p != 0 {
		goto an
	}
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	aT = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto Y
	}
	aU = f + 24
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cG != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 658
	do = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = do
	bv = 1000
	bw = base.I64_div_s(x, bv)
	ap = (x-bw*bv)>>63 + bw
	if ap < -8640000000000 {
		goto aq
	}
	bx = ap
ar:
	if 8640000000000 < ap {
		goto as
	}
	by = bx
at:
	m.StepsLeft = b - 1
	cH = Fn6465(m, aU, f+112, by, c+8)
	a = m.M
	b = m.StepsLeft
	T = 0
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = C & 128
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = C & 15
	if aW == T {
		V = T
		W = T
		goto f
	}
	aX = m.G1
	D = aX + 52
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cJ != aY&1073741823 {
		aa = 63
		goto g
	}
	if C&3 != 1 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aZ == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ - 1
	ab = 0
au:
	if ab != 0 {
		bk = ab
		goto k
	}
	a2 = cH
av:
	t = base.I64_extend_i32_s(a2) + x
	bz = 86400000
	bA = base.I64_div_s(t, bz)
	if 2 <= uint32(l1) {
		goto aw
	}
	bB = base.I64_rem_s(t, int64(1000))
	N = base.F64_convert_i32_s(base.I32_wrap_i64(bB>>63)&1000 + base.I32_wrap_i64(bB))
ax:
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(N)&9223372036854775807) {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto q
	}
	at = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(at)&9223372036854775807) {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto q
	}
	au = float64(0)
	if base.F64_eq(N, au) != 0 {
		goto ay
	}
	bT = base.F64_add(base.F64_trunc(N), au)
az:
	bC = 3600000
	bD = base.I64_div_s(t, bC)
	K = 63
	bE = base.I64_rem_s((t-bD*bC)>>(uint(K)%64)+bD, int64(24))
	bF = 60000
	bG = base.I64_div_s(t, bF)
	bH = base.I64_rem_s((t-bG*bF)>>(uint(K)%64)+bG, int64(60))
	av = float64(0)
	if base.F64_eq(at, av) != 0 {
		goto aA
	}
	bU = base.F64_mul(base.F64_add(base.F64_trunc(at), av), float64(1000))
aB:
	O = base.F64_add(bT, base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bE>>(uint(K)%64))&24+base.I32_wrap_i64(bE)), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bH>>(uint(K)%64))&60+base.I32_wrap_i64(bH)), float64(60000))), bU))
q:
	if uint64(base.I64_reinterpret_f64(O)&9223372036854775807) < 9218868437227405312 {
		goto aC
	}
	aw = math.Float64frombits(uint64(0x7ff8000000000000))
aD:
	if base.F64_lt(base.F64_abs(aw), float64(8.6400000864e+15)) != 0 {
		goto aE
	}
	L = int64(-9223372036854775807 - 1)
aF:
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = v
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = v
	*(*int64)(unsafe.Add(a, uint32(s+56))) = v
	*(*int64)(unsafe.Add(a, uint32(s+48))) = v
	*(*int64)(unsafe.Add(a, uint32(s+40))) = v
	*(*int64)(unsafe.Add(a, uint32(s+32))) = v
	bQ = L >> 63
	if 8640000000000000 < uint64(L^bQ-bQ) {
		goto aG
	}
	ax = base.F64_convert_i64_s(L)
aH:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = ax
	*(*float64)(unsafe.Add(a, uint32(l2))) = ax
aI:
	al = 1
n:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bd = al
	be = cU
	bf = cV
	goto m
r:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	bd = 0
	be = cl
	bf = l0 + 12
	goto m
u:
	R = z
	goto j
w:
	h = j
	goto c
x:
	h = j
	goto c
y:
	h = j
	goto c
z:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
A:
	if j != h {
		j = h
		goto v
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8448945
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto r
H:
	k = 8477382
	goto a
I:
	k = 8534366
	goto a
J:
	ch = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	k = ck
	goto a
K:
	k = 8411591
	goto a
M:
	k = 8479425
	goto a
L:
	k = 8493787
	goto a
F:
	k = 8480040
	goto a
G:
	k = 8529440
	goto a
D:
	aG = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto E
Z:
	S = l2 + aH
	goto aa
ab:
	if uint64(I) < 18446743528248705024 {
		goto aJ
	}
	bR = base.F64_convert_i32_s(base.I32_wrap_i64(I))
aK:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bR
	goto ac
aJ:
	bR = base.F64_reinterpret_i64(I)
	goto aK
ad:
	if uint64(J) < 18446743528248705024 {
		goto aL
	}
	bS = base.F64_convert_i32_s(base.I32_wrap_i64(J))
aM:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bS
	goto o
aL:
	bS = base.F64_reinterpret_i64(J)
	goto aM
ae:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aI
af:
	p = 0
	goto am
ah:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bq
	dm = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dm
	cs = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bq
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ct - aK
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto aO
	}
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aM == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cu = Fn6462(m, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cv != 0 {
		goto e
	}
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aQ
aO:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aP
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	B = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if B == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = cz - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
s:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cA + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = cB
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto al
an:
	cE = m.G0
	q = cE - 32
	m.G0 = q
	br = 1000
	bs = base.I64_div_s(x, br)
	ao = (x-bs*br)>>63 + bs
	if ao < -8640000000000 {
		goto aR
	}
	bt = ao
aS:
	if 8640000000000 < ao {
		goto aT
	}
	bu = bt
aU:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	dn = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dn
	m.StepsLeft = b - 1
	cF = Fn6465(m, p, p+88, bu, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	a2 = cF
	goto av
aR:
	bt = -8639999913600
	goto aS
aT:
	bu = 8640000000000
	goto aU
ao:
	m.StepsLeft = b - 1
	Fn6461(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	bx = -8639999913600
	goto ar
as:
	by = 8640000000000
	goto at
g:
	ab = aa
	goto au
f:
	X = f + 4
aV:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	cK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(Y), base.Ui32(V)))
	if Y != cK {
		goto aV
	}
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(aV == Z) == Z {
		goto aW
	}
aX:
	E = 0
	if base.B2i32(cI == E)&base.B2i32(E <= Y) != 0 {
		aa = E
		goto g
	}
	cL = base.AtomicNotify(m, X, int32(0), int32(1))
	aa = E
	goto g
p:
	if aV != 0 {
		goto aY
	}
aZ:
	a0 = aY << 1 & (C << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a1))) = U
	if U == aX+124 {
		V = a0
		W = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U-4))) = a1
	V = a0
	W = D
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = f + 16
	goto aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = 0
	goto aX
aw:
	dr = *(*float64)(unsafe.Add(a, uint32(c)+40))
	N = dr
	goto ax
ay:
	bT = au
	goto az
aA:
	bU = av
	goto aB
aC:
	aw = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((t-bA*bz)>>63+bA)), float64(8.64e+07)), O)
	goto aD
aE:
	y = base.I64_trunc_sat_f64_s(aw)
	if p != 0 {
		goto a0
	}
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	a3 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto X
	}
	a4 = g + 24
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cO != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 657
	dq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = dq
	bM = 1000
	bN = base.I64_div_s(y, bM)
	ar = (y-bN*bM)>>63 + bN
	if ar < -8640000000000 {
		goto a3
	}
	bO = ar
a4:
	if 8640000000000 < ar {
		goto a5
	}
	bP = bO
a6:
	m.StepsLeft = b - 1
	cP = Fn6465(m, a4, g+72, bP, c)
	a = m.M
	b = m.StepsLeft
	ac = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = F & 128
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = F & 15
	if a6 == ac {
		ae = ac
		af = ac
		goto h
	}
	a7 = m.G1
	G = a7 + 52
	cR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cR != a8&1073741823 {
		aj = 63
		goto i
	}
	if F&3 != 1 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a9 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a9 - 1
	ak = 0
a7:
	if ak != 0 {
		bk = ak
		goto k
	}
	bc = cP
a8:
	L = y - base.I64_extend_i32_s(bc)
	goto aF
a0:
	cM = m.G0
	r = cM - 32
	m.G0 = r
	bI = 1000
	bJ = base.I64_div_s(y, bI)
	aq = (y-bJ*bI)>>63 + bJ
	if aq < -8640000000000 {
		goto a9
	}
	bK = aq
ba:
	if 8640000000000 < aq {
		goto bb
	}
	bL = bK
bc:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	dp = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dp
	m.StepsLeft = b - 1
	cN = Fn6465(m, p, p+48, bL, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bc = cN
	goto a8
a9:
	bK = -8639999913600
	goto ba
bb:
	bL = 8640000000000
	goto bc
a1:
	m.StepsLeft = b - 1
	Fn6461(m, a4)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	bO = -8639999913600
	goto a4
a5:
	bP = 8640000000000
	goto a6
i:
	ak = aj
	goto a7
h:
	ag = g + 4
bd:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	cS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ag))), base.Ui32(ah), base.Ui32(ae)))
	if ah != cS {
		goto bd
	}
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(a5 == ai) == ai {
		goto be
	}
bf:
	H = 0
	if base.B2i32(cQ == H)&base.B2i32(H <= ah) != 0 {
		aj = H
		goto i
	}
	cT = base.AtomicNotify(m, ag, int32(0), int32(1))
	aj = H
	goto i
t:
	if a5 != 0 {
		goto bg
	}
bh:
	ba = a8 << 1 & (F << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad
	if ad == a7+124 {
		ae = ba
		af = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ad-4))) = bb
	ae = ba
	af = G
	goto h
bg:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = g + 16
	goto bh
be:
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = 0
	goto bf
aG:
	ax = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aH
S:
	bi = 0
	goto T
V:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto W
N:
	bo = 0
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bE, b, k, bF, bG, bH, J, bI, bJ, bK, s, bL, bM, bN, bO, bP int32
	var w, K, bQ, bR, bS, bT, bU, i, L, bV, N, bW, bX, bY, bZ, b0 int32
	var b1, f, B, b2, O, b3, P, Q, b4, b5, R, S, b6, b7, l, h int32
	var T, b8, b9, ca, U, V, cb, cc, cd, ce, j, W, X, Y, Z, aa int32
	var ab, C, cf, ac, ad, cg, ae, af, ag, ah, ai, ch, o, aj, ak, al int32
	var D, ci, am, an, ao, cj, ap, aq, ar, as, at, au, av, aw, t, ck int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, cl, aH, aI, aJ, cm, cn int32
	var aK, aL, x, e, co, aM, d, aN, g, aO, cp, aP, aQ, cq, aR, aS int32
	var aT, aU, cr, aV, cs, aW, ct, aX, aY, cu, aZ, cv, a0, a1, a2, a3 int32
	var cw, a4, cx, a5, a6, a7, cy, a8, cz, a9, cA, ba, bb, bc, bd, cB int32
	var be, bf, bg, cC, bh, cD, bi, cE, y, cF, u, bj, bk, E, bl, bm int32
	var bn, bo, bp, cG, bq, br, cH, bs, cI, F, z, A, G, cJ, cK, cL int32
	var v, cM, p, q, n, cN, bt, bu, bv, H, r, bw, bx, by, bz, bA int64
	var bB, bC, bD int64
	var I float64
	_, _, _ = bJ, bM, cJ
	bE = m.G0
	b = bE - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if k != 0 {
		goto i
	}
j:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v&-4294967296 != -498216206336 {
		p = v
		goto f
	}
	w = base.I32_wrap_i64(v)
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 25361976 {
		goto k
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if bS&48 != 0 {
		p = v
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU != 25437567 {
		p = v
		goto f
	}
	i = w
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if bV&48 != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bW != 25437567 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+672))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if bY == b0 {
		goto o
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if b1 != 0 {
		l = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if f == 0 {
		l = f
		goto c
	}
	B = f & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b2 != 0 {
		l = f
		goto c
	}
	O = B - -64
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(f)>>6)&16380-256)))))
	P = int32(uint32(f) >> 3)
	if int32(uint32(b3)>>(uint(P)%32))&1 != 0 {
		l = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+32))
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if b4 != 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if b5 == 1 {
		l = f
		goto c
	}
	R = 1
	S = P&131071 + R
	b6 = 0
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(S)>>3)&32764-256)))))
	if int32(uint32(b7)>>(uint(S)%32))&R == b6 {
		l = f
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	l = f
c:
	h = l
d:
	if h != 0 {
		goto q
	}
r:
	if h == 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 25361976 {
		W = h
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = cM
f:
	U = 0
	if 18446743528248705024 <= uint64(p) {
		goto t
	}
	V = U
u:
	switch V {
	case 0, 2:
		j = 8463970
		goto a
	default:
	case 4:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bF = 8506970
	bG = 8494516
	bH = b + 76
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bI) <= uint32(J) {
		goto D
	}
E:
	bJ = 4
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	s = bK + J*40
	bL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(bF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+4)), uint32(bG))
	bM = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(bH))
	bN = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+32)), uint32(bN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+24)), uint32(bL))
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bP = bO + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(bP))
	goto j
D:
	m.StepsLeft = c - 1
	Fn5250(m, k)
	a = m.M
	c = m.StepsLeft
	goto E
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		goto F
	}
G:
	m.G0 = b + 80
	m.StepsLeft = c
	return A
h:
	I = *(*float64)(unsafe.Add(a, uint32(W+16)))
	if base.F64_ne(I, I) != 0 {
		goto H
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	n = base.I64_trunc_sat_f64_s(I)
	cN = base.I64_div_u_s(n+46387767571200000, int64(86400000))
	Y = 3
	Z = base.I32_wrap_i64(cN)<<2 | Y
	aa = 146097
	ab = base.I32_div_u_s(Z, aa)
	bt = base.I64_extend_i32_u(Z-ab*aa|Y) * 2939745
	C = base.I32_wrap_i64(bt)
	cf = base.I32_div_u_s(C, int32(11758980))
	ac = cf*2141 + 132377
	ad = int32(uint32(ac) >> 16)
	cg = base.B2i32(3598247879 < uint32(C))
	if 3598247879 < uint32(C) {
		goto I
	}
	ae = ad
J:
	bu = 1000
	bv = base.I64_div_s(n, bu)
	H = n - bv*bu
	r = 63
	bw = 60
	bx = base.I64_rem_s(H>>(uint(r)%64)+bv, bw)
	af = 60
	ag = base.I32_wrap_i64(bx>>(uint(r)%64))&af + base.I32_wrap_i64(bx)
	by = 60000
	bz = base.I64_div_s(n, by)
	bA = base.I64_rem_s((n-bz*by)>>(uint(r)%64)+bz, bw)
	ah = base.I32_wrap_i64(bA>>(uint(r)%64))&af + base.I32_wrap_i64(bA)
	bB = 3600000
	bC = base.I64_div_s(n, bB)
	bD = base.I64_rem_s((n-bC*bB)>>(uint(r)%64)+bC, int64(24))
	ai = base.I32_wrap_i64(bD>>(uint(r)%64))&24 + base.I32_wrap_i64(bD)
	ch = base.I32_div_u_s(ac&65535, int32(2141))
	o = base.I32_wrap_i64(int64(uint64(bt)>>32)) + ab*100 + cg - 1468000
	if uint32(o) <= 9999 {
		goto K
	}
	if o < 0 {
		goto L
	}
	as = 43
M:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(as)
	at = o >> 31
	au = o ^ at - at
	av = 100000
	aw = base.I32_div_u_s(au, av)
	t = 48
	ck = aw + t
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ck)
	ax = au - aw*av
	ay = 10000
	az = base.I32_div_u_s(ax, ay)
	aA = ax - az*ay
	aB = 65535
	aC = 1000
	aD = base.I32_div_u_s(aA&aB, aC)
	aE = aA - aD*aC
	aF = 100
	aG = base.I32_div_u_s(aE&aB, aF)
	cl = aG | t
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cl)
	aH = aE - aG*aF
	aI = 10
	aJ = base.I32_div_u_s(aH&255, aI)
	cm = aJ | t
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(cm)
	cn = aH - aJ*aI | t
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(cn)
	aK = az
	aL = aD + t
	x = b + 24 | 7
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aL)
	e = 48
	co = aK | e
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(co)
	aM = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x + aM
	d = 1
	aN = ae + d
	g = 10
	aO = base.I32_div_u_s(aN, g)
	cp = aO + e
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(cp)
	aP = 45
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ + d
	cq = aN - aO*g | e
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cq)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR + d
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aP)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS + d
	aT = ch + d
	aU = base.I32_div_u_s(aT, g)
	cr = aU | e
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cr)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV + d
	cs = aT - aU*g | e
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cs)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW + d
	ct = 84
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ct)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX + d
	aY = base.I32_div_u_s(ai, g)
	cu = aY + e
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cu)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ + d
	cv = ai - aY*g | e
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cv)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0 + d
	a1 = 58
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2 + d
	a3 = base.I32_div_u_s(ah, g)
	cw = a3 + e
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cw)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4 + d
	cx = ah - a3*g | e
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cx)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5 + d
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a1)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6 + d
	a7 = base.I32_div_u_s(ag, g)
	cy = a7 + e
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cy)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8 + d
	cz = ag - a7*g | e
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cz)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9 + d
	cA = 46
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cA)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba + d
	bb = base.I32_wrap_i64(H) + base.I32_wrap_i64(H>>63)&1000
	bc = 100
	bd = base.I32_div_u_s(bb, bc)
	cB = bd + e
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(cB)
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be + d
	bf = bb - bd*bc
	bg = base.I32_div_u_s(bf&255, g)
	cC = bg | e
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cC)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh + d
	cD = bf - bg*g | e
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cD)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi + d
	cE = 90
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(cE)
	y = b + 24
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = cF - y
	if uint32(u) <= uint32(aM) {
		goto O
	}
	if uint32(u) < 1073741823 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cG + bq
	br = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, br)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cH - bq
	z = br
P:
	if z != 0 {
		goto Q
	}
R:
	A = base.B2i32(z != 0)
	goto e
k:
	W = w
	goto h
m:
	h = i
	goto d
n:
	h = i
	goto d
o:
	h = i
	goto d
p:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	h = f
	goto d
q:
	if i != h {
		i = h
		goto l
	}
	goto r
s:
	T = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, T, 1)
	a = m.M
	c = m.StepsLeft
	A = T
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8494516
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503635
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	c = m.StepsLeft
	A = U
	goto e
x:
	j = 8477382
	goto a
y:
	j = 8534366
	goto a
z:
	cb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto a
A:
	j = 8411591
	goto a
C:
	j = 8479425
	goto a
B:
	j = 8493787
	goto a
v:
	j = 8480040
	goto a
w:
	j = 8529440
	goto a
t:
	V = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto u
H:
	X = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 103, X, 1)
	a = m.M
	c = m.StepsLeft
	A = X
	goto e
I:
	ae = ad - 12
	goto J
K:
	aj = 65535
	ak = 1000
	al = base.I32_div_u_s(o&aj, ak)
	D = 48
	ci = al + D
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ci)
	am = o - al*ak
	an = 100
	ao = base.I32_div_u_s(am&aj, an)
	cj = ao | D
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(cj)
	ap = am - ao*an
	aq = 10
	ar = base.I32_div_u_s(ap&255, aq)
	aK = ar
	aL = ap - ar*aq | D
	x = b + 24 | 4
	goto N
L:
	as = 45
	goto M
g:
	z = F
	goto P
b:
	m.StepsLeft = c - 1
	cI = Fn5977(m, l0, y, u, 0)
	a = m.M
	c = m.StepsLeft
	F = cI
	goto g
S:
	bs = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	if bs != 0 {
		F = bs
		goto g
	}
	goto b
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u == 0 {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if u == 1 {
		goto T
	}
	if base.I32_extend8_s(E) < 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))))
	if bl == 255 {
		goto b
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	if bm < 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[23]))))
	if bn == 255 {
		goto b
	}
	bo = bk + bl<<8 + bn<<2
U:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 0 {
		goto b
	}
	F = bp
	goto g
T:
	bo = bk + E<<2 + 16384
	goto U
Q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(z) | -489626271744
	goto R
F:
	cJ = 8
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	cL = cK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+8)), uint32(cL))
	goto G
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, as, b, r, at, au, av, l, aw, ax, i, ay, I, az, aA, aB int32
	var J, s, j, aC, t, K, aD, L, aE, aF, aG, u, N, aH, aI, v int32
	var aJ, aK, w, O, aL, aM, aN, P, Q, aO, d, aP, R, aQ, aR, n int32
	var aS, S, aT, aU, x, aV, aW, T, aX, U, V, aY, aZ, W, a0, a1 int32
	var a2, a3, a4, y, z, a5, a6, X, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, Y, Z, aa, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, o, bv, bw, bx, f, ab, by, ac, bz, bA, bB, bC, bD int32
	var bE, e, A, bF, ad, bG, ae, af, bH, bI, ag, ah, bJ, bK, k, g int32
	var bL, bM, bN, bO, bP, bQ, bR, ai, aj, B, bS, C, ak, bT, D, bU int32
	var E, al, bV, bW, bX, bY, bZ, h, b0, b1, F, b2, G, am, b3, an int32
	var b4, b5, b6, b7, b8, H, b9, ao, ca int32
	var ap, cb, p, cc, aq, cd, ar, ce int64
	_ = bl
	q = 0
	as = m.G0
	b = as - 176
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	l = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+792))
	*(*int32)(unsafe.Add(a, uint32(l)+792)) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ax
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(q)
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 25380976 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(I+40)))
	if ap&-4294967296 == -498216206336 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
c:
	p = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	v = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 124
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25362028
	w = 56
	O = l0 + w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -541165878618
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[24])))
	P = aN + 660
	Q = b + 104
	aO = m.G0
	d = aO - 32
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+w)))
	n = *(*int32)(unsafe.Add(a, uint32(aR)+844))
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = c - 1
	Fn6985(m, d+24, n, l0, aS)
	a = m.M
	c = m.StepsLeft
	S = d + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aT != 0 {
		goto h
	}
	V = 0
	m.StepsLeft = c - 1
	aY = Fn6640(m, l0, R+72, P, S)
	a = m.M
	c = m.StepsLeft
	if aY == V {
		W = V
		goto i
	}
j:
	m.StepsLeft = c - 1
	aZ = Fn5157(m, l0, S, 25355312, Q, b+w, 0)
	a = m.M
	c = m.StepsLeft
	W = aZ
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	m.G0 = d + 32
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if W != 0 {
		goto k
	}
l:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bZ != 0 {
		goto m
	}
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	if r != 0 {
		goto o
	}
	ao = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	if H != 0 {
		goto q
	}
r:
	m.G0 = b + 176
	m.StepsLeft = c
	return
s:
	s = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	j = l0 + 1212
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	if j == aC {
		goto t
	}
	L = b + 92
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cb
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if aF&2 != 0 {
		goto v
	}
w:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aI)
	goto c
f:
	J = base.I32_wrap_i64(ap)
	if J != 0 {
		goto s
	}
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = t + 3816
	K = *(*int32)(unsafe.Add(a, uint32(t)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+3820)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = aD
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == aG {
		goto x
	}
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1232)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+1228)) = 8396710
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = s
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = u + 3816
	N = *(*int32)(unsafe.Add(a, uint32(u)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+3820)) = j
	goto y
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = int32(uint32(aU) >> 8)
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	T = int32(uint32(aW)>>6) & 31
	if uint32(x) < uint32(T) {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = aX + (x-T)<<3
A:
	cc = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cc
	goto j
z:
	U = n + x<<3 + 16
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	y = b + 36
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if aq&-4294967296 != -498216206336 {
		goto e
	}
	z = base.I32_wrap_i64(aq)
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(uint32(X) < 25511696)|base.B2i32(25512032 <= uint32(X)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 25511744 {
		goto B
	}
	ai = y
	aj = i
C:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	B = l0 + 1104
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if B == bS {
		goto D
	}
E:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = ce
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = l0 + 1128
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if D == bU {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bT
H:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	goto l
B:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	ar = cd | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Q | 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	Y = b + 32
	Z = b + 168
	aa = b + 172
	m.StepsLeft = c - 1
	bh = Fn7000(m, l0, Y, Z, b+120, aa)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	if bh != 0 {
		goto I
	}
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	goto H
K:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	if o == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != 25488168 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
d:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = bQ
	aj = bR
	goto C
I:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	bl = Fn1070(m, aa, l0, Y, Z)
	a = m.M
	c = m.StepsLeft
	goto J
L:
	f = o
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if by&48 != 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bz != 25437567 {
		goto P
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+672))
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bB == bD {
		goto Q
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if bE != 0 {
		k = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if e == 0 {
		k = e
		goto a
	}
	A = e & -1048576
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if bF != 0 {
		k = e
		goto a
	}
	ad = A - -64
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(e)>>6)&16380-256)))))
	ae = int32(uint32(e) >> 3)
	if int32(uint32(bG)>>(uint(ae)%32))&1 != 0 {
		k = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if bH != 0 {
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bI == 1 {
		k = e
		goto a
	}
	ag = 1
	ah = ae&131071 + ag
	bJ = 0
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(ah)>>3)&32764-256)))))
	if int32(uint32(bK)>>(uint(ah)%32))&ag == bJ {
		k = e
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	k = e
a:
	g = k
b:
	if g != 0 {
		goto S
	}
T:
	if g == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN != 25488168 {
		goto d
	}
	goto M
O:
	g = f
	goto b
P:
	g = f
	goto b
Q:
	g = f
	goto b
R:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto b
S:
	if f != g {
		f = g
		goto N
	}
	goto T
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = C + 3936
	ak = *(*int32)(unsafe.Add(a, uint32(C)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+3940)) = B
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = E + 3816
	al = *(*int32)(unsafe.Add(a, uint32(E)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+3820)) = D
	goto G
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+1228)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = h + 1212
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+1212))
	if F == b2 {
		goto U
	}
	an = h
V:
	*(*int32)(unsafe.Add(a, uint32(h)+1224)) = b1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	*(*uint8)(unsafe.Add(a, uint32(an)+1232)) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	goto n
U:
	*(*int32)(unsafe.Add(a, uint32(h)+1224)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+1212)) = G + 3816
	am = *(*int32)(unsafe.Add(a, uint32(G)+3820))
	*(*int32)(unsafe.Add(a, uint32(h)+1216)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+3820)) = F
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = b3
	goto V
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao = b9
	goto p
q:
	ca = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = ca - 1
	goto r
}
func Fn2373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a2 uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, a3, b, a4, ae, z, h, af, ag, a5, ah, a6, A, d, B, a7 int32
	var p, ai, C, aj, ak, al, a8, a9, ba, bb, am, an, ao, q, ap, D int32
	var bc, n, bd, aq, be, ar, i, bf, as, bg, at, au, av, k, r, aw int32
	var E, ax, F, ay, az, G, bh, aA, aB, H, I, aC, J, aD, aE, bi int32
	var l, K, L, N, O, aF, aG, P, aH, s, Q, bj, bk, j, R, bl int32
	var aI, bm, bn, bo, e, aJ, aK, bp, S, bq, aL, T, U, br, V, aM int32
	var bs, bt, aN, f, aO, bu, bv, bw, bx, by, bz, bA, t, bB, bC, W int32
	var bD, bE, aP, bF, bG, bH, g, aQ, aR, bI, X, bJ, aS, Y, Z, bK int32
	var aT, aa, bL, bM, bN, bO, bP, bQ, aU, bR, bS, aV, aW, bT, bU, u int32
	var aX, aY, ab, aZ, v, a0, bV, bW, bX, bY, ac, ad, bZ, b0, w, x int64
	var b1, b2, b3, y, a1, b4 int64
	o = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = aX & -4294967296
	if aY == -498216206336 {
		goto e
	}
	if aY == -485331304448 {
		goto o
	}
p:
	ae = 0
	m.StepsLeft = c - 1
	z = Fn6416(m, l0, ae, l2, 25355324)
	a = m.M
	c = m.StepsLeft
	if z == ae {
		u = o
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	m.StepsLeft = c - 1
	Fn11038(m, l0, 28, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	u = o
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return u
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.B2i32(ab&-4294967296 == -523986010112)|base.B2i32(ab&4294967295 == 0) == 0 {
		goto q
	}
	af = h & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ah = a5 & -4
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = 0
	m.StepsLeft = c - 1
	d = Fn3408(m, a6+996, 88, base.B2i32(ag != A), A)
	a = m.M
	c = m.StepsLeft
	if d == A {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a7 = m.G0
	p = a7 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	ai = d + 12
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	m.StepsLeft = c - 1
	Fn1422(m, C, C+128, p+12, 20)
	a = m.M
	c = m.StepsLeft
f:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = aj
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
	al = d + 20
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ak<<(uint(a8)%32)&12 != 0 {
		goto u
	}
v:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ba != 0 {
		goto w
	}
	an = 1740
x:
	ao = an + B
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if q == 0 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(D&-2)+4)) = D&1 | d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
z:
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = 25394624
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 30
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25394572
	aq = 16
	*(*int64)(unsafe.Add(a, uint32(h+aq))) = base.I64_extend_i32_u(d)
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(be+aq)))
	if aZ&-4294967296 != -523986010112 {
		goto A
	}
	ar = n
B:
	i = ar
C:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25394676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = base.I32_wrap_i64(v)
	if v&-4294967296 == -485331304448 {
		goto D
	}
	at = -1640531527
	au = (base.I32_wrap_i64(int64(uint64(v)>>32)) ^ base.I32_rotl(as*at, int32(5))) * at
E:
	av = au * -1640531527
	if uint32(av) <= 1 {
		goto F
	}
	k = av & -2
G:
	r = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if r == 0 {
		goto H
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	aw = base.I32_wrap_i64(a0) & 255
	E = int32(uint32(k) >> (uint(aw) % 32))
	ax = 2
	F = r + E<<(uint(ax)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = 32 - aw
	az = r + int32(1)<<(uint(ay)%32)<<(uint(ax)%32) + E<<4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto I
	}
	if G&-2 != k {
		goto g
	}
	bW = *(*int64)(unsafe.Add(a, uint32(az)))
	if bW != v {
		goto g
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	y = bX
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	s = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Q = base.I32_wrap_i64(int64(uint64(y) >> 32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if s == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bj) < 2 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn2363(m, i, s+8)
	a = m.M
	c = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1 < uint32(bk) {
		aV = s
		goto J
	}
b:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	if a1&-4294967296 == -498216206336 {
		goto K
	}
L:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	Fn2376(m, aU, l2, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bR = Fn2443(m, aU+32, b+20, l2, l3)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = bS
J:
	b4 = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l4))) = b4
	aW = 1
N:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	u = aW
	goto a
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aX))+4))
	if a4 != -2 {
		goto e
	}
	goto p
q:
	i = base.I32_wrap_i64(ab)
	goto C
r:
	ah = af + 32
	goto s
t:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	u = o
	goto a
u:
	a9 = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al))), uint32(a9))
	goto v
w:
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if bb&255 != 0 {
		goto O
	}
	am = 1744
P:
	an = am
	goto x
O:
	am = 1748
	goto P
y:
	ap = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	goto z
A:
	ar = base.I32_wrap_i64(aZ)
	goto B
D:
	bg = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = bg
	goto E
F:
	k = -2
	goto G
M:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	aW = 0
	goto N
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto b
I:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	y = bV
	goto h
g:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bh)
	aA = -1
	bY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aB = E
	H = r
	I = G
	aC = F
	J = 1
	aD = o
	ac = a0
	ad = bY
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = b + 48
	if aD != 0 {
		l = H
		K = aE
		w = ac
		x = ad
		L = 1
		goto i
	}
	if I == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = I | 1
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+48))
	l = bi
	K = b - -64
	w = b0
	x = ad
	L = 0
i:
	N = (aB + J) & int32(int64(aA<<(uint(ay)%32))^int64(aA))
	O = l + N<<2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if l != 0 {
		goto S
	}
	aF = 0
T:
	aG = l + aF<<2 + N<<4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto U
	}
	aH = K
V:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	b3 = *(*int64)(unsafe.Add(a, uint32(aH)))
	y = b3
	goto h
R:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	l = H
	K = aE
	w = ac
	x = bZ
	L = 1
	goto i
S:
	aF = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto T
j:
	aB = N
	H = l
	I = P
	aC = O
	J = J + 1
	aD = L
	ac = w
	ad = x
	goto Q
U:
	if P&-2 != k {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(aG)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	if b1 != b2 {
		goto j
	}
	aH = b - -64
	goto V
K:
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	R = base.I32_wrap_i64(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if bo&16 == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+2332))
	if uint32(aJ) < uint32(aK) {
		goto W
	}
	S = aK << 1
	if 8192 < uint32(S) {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	aL = 8
	if uint32(S) <= uint32(aL) {
		goto X
	}
	T = S
Y:
	m.StepsLeft = c - 1
	U = Fn1064(m, bq, T<<2)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2324)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+2332)) = T
	br = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	V = br
	aM = U
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+2328)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(aM+V<<2))) = R
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		goto m
	}
	f = aN
aa:
	a2++
	if a2&8191 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if bu&48 != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw != 25437567 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+672))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if by == bA {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t == 0 {
		goto m
	}
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if bB&1 != 0 {
		goto ab
	}
	W = t
ac:
	if W != 0 {
		f = W
		goto aa
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
d:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	goto L
l:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+576))
	m.StepsLeft = c - 1
	m.T0[bt].(func(*base.Module, int32, int32))(m, l0, b+72)
	a = m.M
	c = m.StepsLeft
	goto k
W:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	V = aJ
	aM = bp
	goto Z
X:
	T = aL
	goto Y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if bH&16 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(aP&-1048576)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+2332))
	if uint32(aQ) < uint32(aR) {
		goto ad
	}
	X = aR << 1
	if 8192 < uint32(X) {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	aS = 8
	if uint32(X) <= uint32(aS) {
		goto ae
	}
	Y = X
af:
	m.StepsLeft = c - 1
	Z = Fn1064(m, bJ, Y<<2)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+2324)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+2332)) = Y
	bK = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	aT = Z
	aa = bK
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+2328)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(aT+aa<<2))) = f
	goto d
ab:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	W = bC & -8
	goto ac
n:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+576))
	m.StepsLeft = c - 1
	m.T0[bM].(func(*base.Module, int32, int32))(m, l0, b+56)
	a = m.M
	c = m.StepsLeft
	goto d
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	aT = bI
	aa = aQ
	goto ag
ae:
	Y = aS
	goto af
}
func Fn3022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, dc, c, i, aY, dd, de, aZ, G, df, d, n, dg, dh, w, a0 int32
	var a1, H, ah, ai, aj, a2, di, a3, a4, a5, a6, x, dj, dk, B, a7 int32
	var a8, I, a9, ak, al, ba, bb, bc, bd, dl, be, bf, bg, bh, am, an int32
	var ao, bi, dm, bj, bk, bl, J, bm, dn, bn, bo, bp, bq, br, ap, bs int32
	var bt, do, dp, aq, dq, dr, bu, y, bv, K, ds, ar, as, at, bw, dt int32
	var bx, by, bz, bA, z, du, dv, C, bB, bC, L, bD, au, av, bE, bF int32
	var bG, bH, dw, bI, bJ, bK, bL, aw, ax, ay, bM, dx, bN, bO, bP, N int32
	var bQ, dy, bR, bS, bT, bU, bV, az, bW, bX, dz, bY, bZ, dA, O, dB int32
	var dC, dD, p, aA, D, s, A, dE, dF, E, b0, b1, P, b2, aB, aC int32
	var b3, b4, b5, b6, dG, b7, b8, b9, ca, aD, aE, aF, cb, dH, cc, cd int32
	var ce, Q, cf, dI, cg, ch, ci, cj, ck, aG, cl, dJ, cm, dK, cn, dL int32
	var dM, q, dN, dO, j, aH, co, dP, dQ, dR, dS, dT, cp, dU, dV, dW int32
	var aI, aJ, dX, r, R, S, cq, dY, aK, cr, cs, dZ, ct, d0, d1, aL int32
	var d2, aM, cu, d3, cv, T, cw, d4, aN, cx, cy, d5, aO, d6, d7, d8 int32
	var d9, U, ea, eb, V, ec, ed, W, ee, ef, aP, cz, cA, eg, cB, eh int32
	var ei, o, cC, cD, ej, cE, aQ, X, g, cF, ek, cG, el, aR, aS, em int32
	var aT, en, aU, eo, ep, eq, er, es, Y, et, eu, ev, ew, ex, Z, ey int32
	var cH, aa, e, t, ez, f, cI, eA, eB, cJ, F, eC, k, aV, eD, eE int32
	var eF, eG, aW, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, u, cK, eR int32
	var cL, ab, eS, eT, eU, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ac, eV int32
	var eW, eX, l, cV, ad, eY, eZ, e0, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var v, e1, ae, e2 int32
	var af, c4, ag, c5, e3, e4, e5, e6, e7, e8, c6, e9, c7, h, c8, c9 int64
	var da, fa, fb, fc, db int64
	aX = 0
	dc = m.G0
	c = dc - 496
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = l0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+488)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = base.B2i32(aY == 1)
	dd = *(*int32)(unsafe.Add(a, uint32(i)+60))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	if de&6144 != 0 {
		goto t
	}
	aZ = dd
u:
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = aZ
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i)+88)))
	if G&2 != 0 {
		goto v
	}
	if G&1 == 0 {
		goto w
	}
	ef = G | 2
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(ef)
	if G&256 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	e9 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	c7 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = h
	c8 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 116
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = o
	cC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+236)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = cC
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aQ
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = e9
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = X
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = c + 336
	g = *(*int32)(unsafe.Add(a, uint32(o)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+396)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = ej
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = X
	cF = 1
	if cD == cF {
		aR = cF
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = 1048580
	if ek&cG != cG {
		aR = 0
		goto g
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(i)+68)))
	aR = base.B2i32(el&7 == 3)
g:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+472)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = cD
	*(*uint8)(unsafe.Add(a, uint32(c)+441)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+440)) = uint8(aR)
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	da = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = int64(uint64(c9)>>32) | da
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = c9&4294967295 | da
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if aT == aS {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(g)+140))
	Z = *(*int32)(unsafe.Add(a, uint32(ex+aT<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = aT - 1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+392)))
	if ey == 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if cH == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
h:
	base.MemoryFill(m, Z, int32(0), int32(393))
	aa = Z
i:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = aa
	if aa == 0 {
		goto j
	}
	e = c + 8
	t = 0
	ez = m.G0
	f = ez - 304
	m.G0 = f
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)+96))))
	if eA != 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+444)))
	if eC == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(F)+4)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(F)+8)))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+284)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+240)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+236)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+220)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+216)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cJ
	db = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+296)) = fc | db
	*(*int64)(unsafe.Add(a, uint32(f)+288)) = fb | db
	aV = f + 8
	m.StepsLeft = b - 1
	eD = Fn3122(m, aV)
	a = m.M
	b = m.StepsLeft
	if eD == k {
		u = t
		goto d
	}
	m.StepsLeft = b - 1
	eE = Fn3042(m, e, F)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		u = t
		goto d
	}
	m.StepsLeft = b - 1
	eF = Fn3123(m, aV)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		u = t
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aW = 0
	m.StepsLeft = b - 1
	eH = Fn3021(m, e, eG-12, aW, aW)
	a = m.M
	b = m.StepsLeft
	if eH == aW {
		u = t
		goto d
	}
	m.StepsLeft = b - 1
	eI = Fn3124(m, aV)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		u = t
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if eJ == 0 {
		goto D
	}
E:
	eN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	m.StepsLeft = b - 1
	eQ = Fn3041(m, eN, eP)
	a = m.M
	b = m.StepsLeft
	u = eQ
d:
	m.StepsLeft = b - 1
	Fn3043(m, f+8)
	a = m.M
	b = m.StepsLeft
	cK = u
F:
	m.G0 = f + 304
	if cK == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	eR = Fn3121(m, c+476)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if cL != 0 {
		goto G
	}
H:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+316))
	if cM != c+336 {
		goto I
	}
J:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if cN != 4 {
		goto K
	}
L:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+240))
	if cO != 4 {
		goto M
	}
N:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if cP != 4 {
		goto O
	}
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if cQ != 16 {
		goto Q
	}
R:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if cR != 16 {
		goto S
	}
T:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if cS != c+116 {
		goto U
	}
V:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cT != c+36 {
		goto W
	}
X:
	cU = 0
	if eR == cU {
		v = cU
		goto e
	}
Y:
	ac = 1
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if eV != ac {
		v = ac
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+4)))
	if eX&4 != 0 {
		v = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = i
	v = ac
e:
	m.G0 = c + 496
	m.StepsLeft = b
	return v
t:
	aZ = aX
	goto u
Z:
	e1 = m.G0
	ae = e1 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP
	m.StepsLeft = b - 1
	e2 = Fn10873(m, 8584077, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = e2
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = c + 8
	cV = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if cV != 0 {
		goto aa
	}
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(l)+316))
	if cW != c+336 {
		goto ac
	}
ad:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+256))
	if cX != 4 {
		goto ae
	}
af:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+240))
	if cY != 4 {
		goto ag
	}
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+224))
	if cZ != 4 {
		goto ai
	}
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+208))
	if c0 != 16 {
		goto ak
	}
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if c1 != 16 {
		goto am
	}
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if c2 != c+116 {
		goto ao
	}
ap:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if c3 != c+36 {
		goto aq
	}
ar:
	v = 0
	goto e
v:
	df = m.G0
	d = df - 96
	m.G0 = d
	n = c + 476
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+88)))
	if dh&4 == 0 {
		r = 1
		goto a
	}
	w = d + 40
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+420))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+412))
	ai = 0
	if a1 != ah {
		goto as
	}
	a5 = ai
at:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a6
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a6)
	x = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+392)))
	if dj != 0 {
		goto au
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if bl == 0 {
		goto b
	}
	J = x + 8
	bm = bl << 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if dn == H {
		br = J
		ap = ai
		goto k
	}
	bn = 16
	bo = bm - bn
	if bo != 0 {
		J = J + bn
		bm = bo
		goto av
	}
b:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if dp != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	bu = 16777220
	if dr&bu == bu {
		goto aw
	}
ax:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(bZ)
	*(*uint16)(unsafe.Add(a, uint32(d)+49)) = uint16(bZ)
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4294902281
l:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e4
	dB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	m.StepsLeft = b - 1
	dD = Fn3142(m, d+12)
	a = m.M
	b = m.StepsLeft
	if dD == O {
		r = O
		goto a
	}
	p = d - -64
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(aA)+420))
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+392)))
	if dE != 0 {
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if ce == 0 {
		goto f
	}
	Q = A + 8
	cf = ce << 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dI == s {
		ck = Q
		aG = 0
		goto m
	}
	cg = 16
	ch = cf - cg
	if ch != 0 {
		Q = Q + cg
		cf = ch
		goto az
	}
f:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	cn = 0
	if base.B2i32(dK == cn)|base.B2i32(s == 536871015) == cn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
n:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if dM != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn3088(m, d+56, D, aA, s)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	c6 = e8
aC:
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = c6
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aA
	m.StepsLeft = b - 1
	dN = Fn3141(m, d - -64)
	a = m.M
	b = m.StepsLeft
	if dN == q {
		r = q
		goto a
	}
	m.StepsLeft = b - 1
	dO = Fn3143(m, d+12)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		r = q
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	co = aH + 1
	if co < 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aH == dR {
		goto aE
	}
	cp = co
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cp
	dU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dV = 226
	*(*uint8)(unsafe.Add(a, uint32(dU+aH))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(j)+184))
	aI = 1
	aJ = dW - aI
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = aJ
	dX = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(aJ) <= uint32(dX) {
		r = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = aJ
	r = aI
a:
	m.G0 = d + 96
	if r != 0 {
		goto Y
	}
	v = aX
	goto e
as:
	aj = a1
	a2 = ai
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	a3 = a2 + di
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if a4 != ah {
		aj = a4
		a2 = a3
		goto aG
	}
	a5 = a3
	goto at
k:
	if ap != 0 {
		goto aH
	}
	bs = br
aI:
	af = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	if af&255 == 6 {
		goto aJ
	}
	c4 = af
aK:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+11)) = uint8(bt)
	*(*uint16)(unsafe.Add(a, uint32(w)+9)) = uint16(bt)
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(w))) = c4
	goto b
o:
	if uint32(bp) <= 1 {
		goto b
	}
	br = 0
	ap = bq
	goto k
au:
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if dk == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a7 = -2
	a8 = H * -1640531527
	if uint32(a8) <= 1 {
		goto aL
	}
	I = a8 & a7
aM:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(uint32(I) >> (uint(a9) % 32))
	al = *(*int32)(unsafe.Add(a, uint32(B+ak<<2)))
	if al == 0 {
		goto b
	}
	ba = 32 - a9
	if B != 0 {
		goto aN
	}
	bb = 0
aO:
	bc = B + bb<<2
	if I == al&-2 {
		goto aP
	}
aQ:
	be = -1
	bf = int32(int64(be<<(uint(ba)%32)) ^ int64(be))
	bg = bf & (ak + 1)
	bh = *(*int32)(unsafe.Add(a, uint32(B+bg<<2)))
	if bh == 0 {
		goto b
	}
	am = 2
	an = bg
	ao = bh
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ao&-2 {
		goto aS
	}
aT:
	bj = (am + an) & bf
	bk = *(*int32)(unsafe.Add(a, uint32(B+bj<<2)))
	if bk != 0 {
		am = am + 1
		an = bj
		ao = bk
		goto aR
	}
	goto b
aL:
	I = a7
	goto aM
aN:
	bb = int32(1) << (uint(ba) % 32)
	goto aO
aP:
	bd = bc + ak<<4
	dl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if H == dl {
		bp = al
		bq = bd
		goto o
	}
	goto aQ
aS:
	bi = bc + an<<4
	dm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if H == dm {
		bp = ao
		bq = bi
		goto o
	}
	goto aT
aH:
	bs = ap
	goto aI
aJ:
	c4 = af&72057589743025920 | base.I64_extend_i32_u(a5+int32(uint32(base.I32_wrap_i64(af))>>16))&65535<<16 | 6
	goto aK
aw:
	y = d - -64
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+420))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(aq)+412))
	ar = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	as = 0
	if bv != ar {
		goto aU
	}
	bz = as
aV:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bA
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bA)
	z = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(z)+392)))
	if du != 0 {
		goto aW
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if bP == 0 {
		goto c
	}
	N = z + 8
	bQ = bP << 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if dy == K {
		bV = N
		az = as
		goto p
	}
	bR = 16
	bS = bQ - bR
	if bS != 0 {
		N = N + bR
		bQ = bS
		goto aX
	}
c:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bY
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e3
	if bY&255 != 0 {
		goto l
	}
	goto ax
aU:
	at = bv
	bw = as
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(at)+28)))
	bx = bw + dt
	by = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if by != ar {
		at = by
		bw = bx
		goto aY
	}
	bz = bx
	goto aV
p:
	if az != 0 {
		goto aZ
	}
	bW = bV
a0:
	ag = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	if ag&255 == 6 {
		goto a1
	}
	c5 = ag
a2:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+11)) = uint8(bX)
	*(*uint16)(unsafe.Add(a, uint32(y)+9)) = uint16(bX)
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(dz)
	*(*int64)(unsafe.Add(a, uint32(y))) = c5
	goto c
q:
	if uint32(bT) <= 1 {
		goto c
	}
	bV = 0
	az = bU
	goto p
aW:
	dv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dv == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bB = -2
	bC = K * -1640531527
	if uint32(bC) <= 1 {
		goto a3
	}
	L = bC & bB
a4:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	au = int32(uint32(L) >> (uint(bD) % 32))
	av = *(*int32)(unsafe.Add(a, uint32(C+au<<2)))
	if av == 0 {
		goto c
	}
	bE = 32 - bD
	if C != 0 {
		goto a5
	}
	bF = 0
a6:
	bG = C + bF<<2
	if L == av&-2 {
		goto a7
	}
a8:
	bI = -1
	bJ = int32(int64(bI<<(uint(bE)%32)) ^ int64(bI))
	bK = bJ & (au + 1)
	bL = *(*int32)(unsafe.Add(a, uint32(C+bK<<2)))
	if bL == 0 {
		goto c
	}
	aw = 2
	ax = bK
	ay = bL
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == ay&-2 {
		goto ba
	}
bb:
	bN = (aw + ax) & bJ
	bO = *(*int32)(unsafe.Add(a, uint32(C+bN<<2)))
	if bO != 0 {
		aw = aw + 1
		ax = bN
		ay = bO
		goto a9
	}
	goto c
a3:
	L = bB
	goto a4
a5:
	bF = int32(1) << (uint(bE) % 32)
	goto a6
a7:
	bH = bG + au<<4
	dw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if K == dw {
		bT = av
		bU = bH
		goto q
	}
	goto a8
ba:
	bM = bG + ax<<4
	dx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if K == dx {
		bT = ay
		bU = bM
		goto q
	}
	goto bb
aZ:
	bW = az
	goto a0
a1:
	c5 = ag&72057589743025920 | base.I64_extend_i32_u(bz+int32(uint32(base.I32_wrap_i64(ag))>>16))&65535<<16 | 6
	goto a2
m:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+9)) = uint16(cl)
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(cl)
	if aG != 0 {
		goto bc
	}
	cm = ck
bd:
	e5 = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = e5
	goto n
r:
	if uint32(ci) < 2 {
		goto f
	}
	ck = 0
	aG = cj
	goto m
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dF == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = -2
	b1 = s * -1640531527
	if uint32(b1) <= 1 {
		goto be
	}
	P = b1 & b0
bf:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aB = int32(uint32(P) >> (uint(b2) % 32))
	aC = *(*int32)(unsafe.Add(a, uint32(E+aB<<2)))
	if aC == 0 {
		goto f
	}
	b3 = 32 - b2
	if E != 0 {
		goto bg
	}
	b4 = 0
bh:
	b5 = E + b4<<2
	if P == aC&-2 {
		goto bi
	}
bj:
	b7 = -1
	b8 = int32(int64(b7<<(uint(b3)%32)) ^ int64(b7))
	b9 = b8 & (aB + 1)
	ca = *(*int32)(unsafe.Add(a, uint32(E+b9<<2)))
	if ca == 0 {
		goto f
	}
	aD = 2
	aE = b9
	aF = ca
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == aF&-2 {
		goto bl
	}
bm:
	cc = (aD + aE) & b8
	cd = *(*int32)(unsafe.Add(a, uint32(E+cc<<2)))
	if cd != 0 {
		aD = aD + 1
		aE = cc
		aF = cd
		goto bk
	}
	goto f
be:
	P = b0
	goto bf
bg:
	b4 = int32(1) << (uint(b3) % 32)
	goto bh
bi:
	b6 = b5 + aB<<4
	dG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if s == dG {
		ci = aC
		cj = b6
		goto r
	}
	goto bj
bl:
	cb = b5 + aE<<4
	dH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if s == dH {
		ci = aF
		cj = cb
		goto r
	}
	goto bm
bc:
	cm = aG
	goto bd
aA:
	dL = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dL
	e6 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = e6
	goto n
aB:
	e7 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	c6 = e7
	goto aC
aD:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+74)) = uint8(dQ)
	r = q
	goto a
aE:
	m.StepsLeft = b - 1
	dS = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		r = q
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cp = dT + 1
	goto aF
w:
	R = c + 476
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(S)+88)))
	dY = cq | 2
	*(*uint16)(unsafe.Add(a, uint32(S)+88)) = uint16(dY)
	if cq&256 != 0 {
		goto bn
	}
bo:
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)+420))
	aM = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	if uint32(cu) <= uint32(aM) {
		goto bp
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)+316))
	cv = *(*int32)(unsafe.Add(a, uint32(d3+aM<<2)))
	if cv <= -1879048193 {
		goto bq
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cw = cv & 268435455
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = base.I64_extend_i32_u(cw) | 4294967296
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+89)))
	if d4&1 != 0 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	d8 = Fn3121(m, R)
	a = m.M
	b = m.StepsLeft
	v = d8
	goto e
bt:
	ed = m.G0
	W = ed - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(W))) = aN
	m.StepsLeft = b - 1
	ee = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ee
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	eb = m.G0
	V = eb - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	m.StepsLeft = b - 1
	ec = Fn10873(m, 8584077, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ec
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	d9 = m.G0
	U = d9 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	m.StepsLeft = b - 1
	ea = Fn10873(m, 8584077, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ea
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	aK = *(*int32)(unsafe.Add(a, uint32(S)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(S)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	if uint32(cs) <= uint32(aK) {
		goto bu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	ct = dZ + aK*20
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+18)))
	d1 = d0 | 1
	*(*uint16)(unsafe.Add(a, uint32(ct)+18)) = uint16(d1)
	goto bo
br:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(T)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if uint32(cy) <= uint32(aN) {
		goto bt
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	aO = d5 + aN*20
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cw | 1610612736
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+18)))
	d7 = d6 | 8
	*(*uint16)(unsafe.Add(a, uint32(aO)+18)) = uint16(d7)
	goto bs
x:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+68))
	if uint32(cA) <= uint32(aP) {
		goto Z
	}
	eg = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	cB = eg + aP*20
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+18)))
	ei = eh | 1
	*(*uint16)(unsafe.Add(a, uint32(cB)+18)) = uint16(ei)
	goto y
z:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = en + 1
	eo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(eo) < uint32(aU) {
		goto bv
	}
bw:
	eq = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(eq) < uint32(aU) {
		goto bx
	}
by:
	m.StepsLeft = b - 1
	Y = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		base.MemoryFill(m, Y, int32(0), int32(400))
		et = *(*int32)(unsafe.Add(a, uint32(g)))
		eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(et+eu<<2))) = Y
		ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = ev + 1
		aa = Y
		goto i
	}
s:
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(em)+73)) = uint8(ew)
	aa = 0
	goto i
bv:
	m.StepsLeft = b - 1
	ep = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto s
	}
	goto bw
bx:
	er = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	es = Fn2953(m, g+140, aU-er)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto s
	}
	goto by
A:
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+76)) = uint8(eB)
	cK = t
	goto F
B:
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(F)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = fa | 4294967296
	goto C
D:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+400))
	m.StepsLeft = b - 1
	eM = Fn3132(m, eK, eL+240, l1)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		u = t
		goto d
	}
	goto E
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+368))
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	eT = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	*(*int32)(unsafe.Add(a, uint32(eS+eT<<2))) = cL
	eU = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	*(*int32)(unsafe.Add(a, uint32(ab)+144)) = eU + 1
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto X
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+368))
	eY = *(*int32)(unsafe.Add(a, uint32(ad)+140))
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	*(*int32)(unsafe.Add(a, uint32(eY+eZ<<2))) = cV
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	*(*int32)(unsafe.Add(a, uint32(ad)+144)) = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+372)) = 0
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, cW)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, aD, aE, aF, p, bR, aG, aH, bS, bT, Y, bU, aI, bV, aJ, v int32
	var Z, bW, aK, aL, bX, bY, bZ, aM, aa, b0, b1, b2, aN, ab, g, ac int32
	var aO, b3, b4, b5, aP, b6, b7, b8, ad, b9, h, ae, aQ, ca, cb, cc int32
	var aR, cd, ce, cf, aS, cg, i, af, aT, ch, ci, cj, aU, ck, cl, cm int32
	var ag, cn, q, e, co, cp, w, aV, cq, cr, cs, ct, cu, aW, cv, cw int32
	var cx, cy, ah, aX, cz, cA, aY, cB, cC, ai, cD, aj, cE, d, cF, ak int32
	var cG, cH, aZ, x, cI, cJ, cK, cL, cM, cN, a0, a1, cO, cP, r, cQ int32
	var a2, cR, cS, cT, cU, cV, cW, y, f, cX, z, a3, cY, cZ, c0, c1 int32
	var c2, a4, c3, c4, c5, c6, a5, c7, c8, a6, c9, da, al, db, am, A int32
	var an, dc, dd, s, de, n, df, dg, dh, a7, di, a8, dj, a9, ba, B int32
	var dk, C, bb, ao, dl, dm, dn, bc, do, bd, dp, dq, dr, ap, ds, dt int32
	var be, aq, bf, du, dv, dw, bg, dx, dy, dz, ar, dA, dB, as, bh, dC int32
	var dD, dE, bi, dF, dG, dH, at, au, dI, o, dJ, dK, D, E, dL, dM int32
	var c, bj, dN, t, dO, dP, bk, F, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var av, G, dY, H, bl, bm, dZ, I, bn, bo, aw, J, bp, bq, d0, br int32
	var d1, bs, d2, d3, K, d4, d5, d6, d7, L, k, ax, bt, d8, d9, ea int32
	var bu, eb, ec, bv, ed, j, ay, bw, ee, ef, eg, bx, eh, ei, ej, az int32
	var ek, el, em, l, en, eo, by, N, ep, eq, er, es, et, eu, O, bz int32
	var ev, P, bA, bB, ew, Q, bC, bD, aA, R, bE, bF, S, bG, aB, T int32
	var bH, bI, ex, U, bJ, bK, aC, V, bL, bM, W, ey, ez, bN, X, eA int32
	var eB, eC, eD, eE, eF, u, bO, eG, eH, bP, eI int32
	_, _ = cv, c3
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 65536 <= uint32(bQ) {
		goto y
	}
	if l3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 9
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aJ = 1
	if uint32(bV-aJ) <= uint32(aJ) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 12
	m.StepsLeft = b - 1
	eI = Fn3072(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
y:
	if l2 != 0 {
		goto B
	}
	aD = 290
C:
	aE = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l1, aD, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aE
B:
	aD = 292
	goto C
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return 1
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 12
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aF == 0 {
		goto d
	}
	p = aF
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aG = bR - 1034
	if int32(1)<<(uint(aG)%32)&3847 != 0 {
		goto E
	}
	aH = 0
F:
	if aH == 0 {
		goto G
	}
H:
	Y = 0
	m.StepsLeft = b - 1
	bU = Fn3021(m, l0, p, Y, Y)
	a = m.M
	b = m.StepsLeft
	if bU == Y {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aI != 0 {
		p = aI
		goto D
	}
	goto d
E:
	aH = base.B2i32(uint32(aG) <= 11)
	goto F
G:
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	bT = Fn2985(m, l0, bS)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto a
	}
	goto H
A:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aK = bW - 1034
	if int32(1)<<(uint(aK)%32)&3847 != 0 {
		goto I
	}
	aL = 0
J:
	if aL != 0 {
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	bY = Fn2985(m, l0, bX)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aM = bZ
L:
	aa = 0
	m.StepsLeft = b - 1
	b0 = Fn3021(m, l0, aM, aa, aa)
	a = m.M
	b = m.StepsLeft
	if b0 == aa {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b1 == 1 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 10
	A = 1
i:
	s = A
e:
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 11
	de = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if de != 2 {
		goto O
	}
P:
	E = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dL != 1 {
		goto j
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if dM == 0 {
		goto h
	}
	c = l4 + 12
	bj = 0
	dN = m.G0
	t = dN - 16
	m.G0 = t
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dO != 0 {
		goto q
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dP == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bk != 0 {
		goto Q
	}
R:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(dV)
q:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	dX = Fn2990(m, dW, 153, l4+20)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		L = bj
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != -1 {
		goto S
	}
	br = av
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(br)+184)) = d1
	bs = 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d2 != 0 {
		L = bs
		goto k
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if d3 != 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + 424
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d4
	*(*int32)(unsafe.Add(a, uint32(K)+424)) = l4 + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+80))
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(d7)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d6
	L = bs
k:
	m.G0 = t + 16
	if L == 0 {
		u = E
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bt = ax + 1
	if bt < 0 {
		bO = k
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ax == d8 {
		goto V
	}
	bu = bt
W:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bu
	eb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ec = 231
	*(*uint8)(unsafe.Add(a, uint32(eb+ax))) = uint8(ec)
	bv = *(*int32)(unsafe.Add(a, uint32(k)+184))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(ed) < uint32(bv) {
		goto X
	}
Y:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bw = ay + 1
	if bw < 0 {
		bO = j
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ay == ee {
		goto Z
	}
	bx = bw
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bx
	eh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ei = 226
	*(*uint8)(unsafe.Add(a, uint32(eh+ay))) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(j)+184))
	az = ej - 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = az
	ek = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(ek) < uint32(az) {
		goto ab
	}
ac:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if el == 0 {
		goto h
	}
	em = m.G0
	l = em - 16
	m.G0 = l
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if en != 0 {
		goto s
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if eo == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if by != 0 {
		goto ad
	}
ae:
	es = *(*int32)(unsafe.Add(a, uint32(c)+20))
	et = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(eu)
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == -1 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	m.StepsLeft = b - 1
	ev = Fn2991(m, bz, l+8)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bA = P - O
	bB = 0
	if base.B2i32(bA < P)^base.B2i32(bB < O) == bB {
		goto ag
	}
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aL = base.B2i32(uint32(aK) <= 11)
	goto J
K:
	aM = Z
	goto L
l:
	dc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc)+74)) = uint8(dd)
	s = 0
	goto e
ah:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if b2 != 0 {
		goto ah
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+52)) = uint8(aN)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+48)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l4)+32)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = g
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = ac + aN
	if aO < ab {
		an = g
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ac == b3 {
		goto ai
	}
	aP = aO
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aP
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = 228
	*(*uint8)(unsafe.Add(a, uint32(b6+ac))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	ad = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = ad
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(b9) < uint32(ad) {
		goto ak
	}
al:
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aQ = ae + 1
	if aQ < 0 {
		an = h
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ae == ca {
		goto am
	}
	aR = aQ
an:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aR
	cd = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = cd + 1
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cf = 123
	*(*uint8)(unsafe.Add(a, uint32(ce+ae))) = uint8(cf)
	aS = *(*int32)(unsafe.Add(a, uint32(h)+184))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(cg) < uint32(aS) {
		goto ao
	}
ap:
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aT = af + 1
	if aT < 0 {
		an = i
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if af == ch {
		goto aq
	}
	aU = aT
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aU
	ck = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = 228
	*(*uint8)(unsafe.Add(a, uint32(ck+af))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(i)+184))
	ag = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = ag
	cn = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(cn) < uint32(ag) {
		goto as
	}
at:
	q = 0
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	co = 29
	cp = 6
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = w + 3
	if aV < q {
		goto au
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(cs-w) <= 2 {
		goto av
	}
	aW = aV
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aW
	cv = 25497192
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if cw&1 != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = cy + w
	*(*uint8)(unsafe.Add(a, uint32(ah)+2)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(co)
	aX = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= aX {
		aY = aX
		goto az
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz+w)+1)))
	aY = cA + 2
az:
	cB = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ai = cB + (cC - aY)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ai
	cD = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(cD) < uint32(ai) {
		goto aA
	}
aB:
	aj = 1
u:
	if aj == 0 {
		A = q
		goto i
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if cE == 0 {
		goto h
	}
	d = l4 + 12
	cF = m.G0
	ak = cF - 16
	m.G0 = ak
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cG != 0 {
		goto v
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if cH == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aZ != 0 {
		goto aC
	}
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cN)
v:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cO = Fn2990(m, a1, 154, l4+16)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		y = a0
		goto m
	}
	m.StepsLeft = b - 1
	cP = Fn2991(m, a1, ak+12)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		y = a0
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cQ
	a2 = 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cR != 0 {
		y = a2
		goto m
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if cS != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 424
	cT = *(*int32)(unsafe.Add(a, uint32(r)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cT
	*(*int32)(unsafe.Add(a, uint32(r)+424)) = l4 + 32
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+80))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	y = a2
m:
	m.G0 = ak + 16
	if y == 0 {
		A = q
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	cX = 226
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a3 = z + 1
	if a3 < 0 {
		goto aF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if z == c0 {
		goto aG
	}
	a4 = a3
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a4
	c3 = 25498768
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if c4&1 != 0 {
		goto aI
	}
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(c6+z))) = uint8(cX)
	a5 = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= a5 {
		a6 = a5
		goto aK
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7+z)+1)))
	a6 = c8 + 2
aK:
	c9 = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+184))
	al = c9 + (da - a6)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = al
	db = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(db) < uint32(al) {
		goto aL
	}
aM:
	am = 1
w:
	if am == 0 {
		A = q
		goto i
	}
	goto N
ai:
	m.StepsLeft = b - 1
	b4 = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		s = 0
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = b5 + 1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = ad
	goto al
am:
	m.StepsLeft = b - 1
	cb = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		s = 0
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aR = cc + 1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = aS
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		s = 0
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aU = cj + 1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = ag
	goto at
au:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+74)) = uint8(cr)
	aj = 0
	goto u
av:
	m.StepsLeft = b - 1
	ct = Fn2959(m, e+12, 3)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(e)+20))
		aW = cu + 3
		goto aw
	}
	aj = 0
	goto u
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = cx + 1
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = ai
	goto aB
aC:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+140))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ<<2))) = aZ
	cK = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+74)) = uint8(cZ)
	am = 0
	goto w
aG:
	m.StepsLeft = b - 1
	c1 = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
		a4 = c2 + 1
		goto aH
	}
	am = 0
	goto w
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = c5 + 1
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = al
	goto aM
O:
	n = 0
	df = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	dg = Fn2985(m, l0, df)
	a = m.M
	b = m.StepsLeft
	if dg == n {
		D = n
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if dh != 1 {
		B = 0
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if di != 1028 {
		B = 0
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dj != 1030 {
		B = 0
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if uint32(a9-536870917) < 3 {
		goto aN
	}
	ba = 0
aO:
	B = ba
o:
	m.StepsLeft = b - 1
	dk = Fn3056(m, l0, B)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		o = n
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = C + 5
	if bb < 0 {
		goto p
	}
	ao = l0 + 12
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dl-C) <= 4 {
		goto aP
	}
	bc = bb
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bc
	do = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = do + bd
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = 106
	*(*uint8)(unsafe.Add(a, uint32(dp+C))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ap = dr + bd
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ap
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ds) < uint32(ap) {
		goto aR
	}
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dt+C)+1)) = be
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = aq + 1
	if bf < be {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq == du {
		goto aT
	}
	bg = bf
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = 5
	*(*uint8)(unsafe.Add(a, uint32(dx+aq))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ar = dz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ar
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dA) < uint32(ar) {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	dB = Fn3057(m, l0)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		o = n
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = as + 1
	if bh < 0 {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as == dC {
		goto aX
	}
	bi = bh
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = 226
	*(*uint8)(unsafe.Add(a, uint32(dF+as))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	at = 1
	au = dH - at
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = au
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(au) <= uint32(dI) {
		o = at
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = au
	o = at
c:
	D = o
n:
	if D == 0 {
		goto a
	}
	goto P
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ)+74)) = uint8(dK)
	D = 0
	goto n
aN:
	ba = a9 - 536870916
	goto aO
aP:
	m.StepsLeft = b - 1
	dm = Fn11124(m, ao, 5, 128)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		o = n
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = dn + 5
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ap
	goto aS
aT:
	m.StepsLeft = b - 1
	dv = Fn11124(m, ao, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		D = 0
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = dw + 1
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ar
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn11124(m, ao, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		o = n
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = dE + 1
	goto aY
x:
	if bP == 0 {
		goto a
	}
	goto d
r:
	eG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(eG)+74)) = uint8(eH)
	bP = 0
	goto x
b:
	bP = u
	goto x
j:
	*(*int32)(unsafe.Add(a, uint32(l4)+132)) = 12
	u = 1
	goto b
Q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+140))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(dQ+dR<<2))) = bk
	dS = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = dS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto R
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	m.StepsLeft = b - 1
	dY = Fn2991(m, av, t+12)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		L = bj
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = H - G
	bm = 0
	if base.B2i32(bl < H)^base.B2i32(bm < G) == bm {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	br = d0
	goto T
a0:
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+16))
	I = G
	bn = bl
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = I + (dZ + 1)
	aw = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	if aw == 0 {
		goto a2
	}
	J = I + aw
	if base.B2i32(aw < 0) != base.B2i32(J < I) {
		goto aZ
	}
	bp = H - J
	bq = 0
	if base.B2i32(bp < H)^base.B2i32(bq < J) == bq {
		I = J
		bn = bp
		goto a3
	}
	goto a1
V:
	m.StepsLeft = b - 1
	d9 = Fn11124(m, k+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		u = E
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bu = ea + 1
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = bv
	goto Y
Z:
	m.StepsLeft = b - 1
	ef = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		u = E
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bx = eg + 1
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = az
	goto ac
a4:
	if W == 0 {
		u = E
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if ey == 0 {
		goto j
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if ez != 0 {
		goto a5
	}
a6:
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+52)) = uint8(eF)
	goto j
ad:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+140))
	eq = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(ep+eq<<2))) = by
	er = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = er + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto ae
g:
	m.G0 = l + 16
	goto a4
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == -1 {
		goto a7
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	m.StepsLeft = b - 1
	aB = Fn2991(m, bG, l+12)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		W = aB
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = T - S
	bI = 0
	if base.B2i32(bH < T)^base.B2i32(bI < S) == bI {
		goto a8
	}
a9:
	goto f
af:
	W = 0
	goto g
ag:
	ew = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	Q = O
	bC = bA
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = Q + (ew + 1)
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	if aA == 0 {
		goto t
	}
	R = Q + aA
	if base.B2i32(aA < 0) != base.B2i32(R < Q) {
		goto f
	}
	bE = P - R
	bF = 0
	if base.B2i32(bE < P)^base.B2i32(bF < R) == bF {
		Q = R
		bC = bE
		goto ba
	}
	goto f
a7:
	W = 1
	goto g
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	U = S
	bJ = bH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = U + (ex + 1)
	aC = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
	if aC == 0 {
		W = aB
		goto g
	}
	V = U + aC
	if base.B2i32(aC < 0) != base.B2i32(V < U) {
		goto f
	}
	bL = T - V
	bM = 0
	if base.B2i32(bL < T)^base.B2i32(bM < V) == bM {
		U = V
		bJ = bL
		goto bb
	}
	goto a9
a5:
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	if bN != 0 {
		goto bc
	}
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	goto a6
bc:
	X = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+140))
	eB = *(*int32)(unsafe.Add(a, uint32(X)+144))
	*(*int32)(unsafe.Add(a, uint32(eA+eB<<2))) = bN
	eC = *(*int32)(unsafe.Add(a, uint32(X)+144))
	*(*int32)(unsafe.Add(a, uint32(X)+144)) = eC + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = 0
	goto bd
}
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, bs, c, av, aw, f, B, i, ax, C, ay, D, az, aA, E, bt int32
	var bu, aB, F, G, aC, H, aD, aE, aF, bv, h, I, J, K, L, aG int32
	var aH, N, bw, aI, q, O, e, bx, n, by, bz, bA, bB, bC, g, r int32
	var s, P, aJ, Q, t, aK, R, j, bD, aL, bE, bF, aM, S, bG, T int32
	var bH, aN, U, bI, bJ, bK, bL, bM, bN, bO, u, V, bP, aO, W, bQ int32
	var aP, X, bR, Y, bS, bT, bU, bV, bW, bX, bY, bZ, v, Z, aQ, aa int32
	var b0, aR, b1, b2, ab, o, p, b3, b4, aS, w, b5, b6, aT, aU, ac int32
	var ad, aV, ae, aW, aX, aY, aZ, af, a0, a1, ag, a2, ah, ai, a3, b7 int32
	var b8, b9, a4, a5, ca, cb, a6, a7, aj, a8, a9, cc, ba, bb, ak, al int32
	var bc, am, bd, be, bf, bg, an, bh, bi, ao, bj, ap, aq, bk, cd, d int32
	var k, l, ce, cf, cg, ar, bl, bm, ch, bn, ci, cj, ck, cl, bo, cm int32
	var x, bp, bq int32
	var br, cn, co, cp, as, at, cq, cr, y, z, cs, A, ct, cu, cv int64
	au = 0
	bs = m.G0
	c = bs - 96
	m.G0 = c
	av = -2
	aw = l2 * -1640531527
	if uint32(aw) <= 1 {
		goto v
	}
	f = aw & av
w:
	B = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == B {
		goto x
	}
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ax = base.I32_wrap_i64(br) & 255
	C = int32(uint32(f) >> (uint(ax) % 32))
	ay = 2
	D = i + C<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	az = 32 - ax
	aA = i + int32(1)<<(uint(az)%32)<<(uint(ay)%32) + C*84
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto y
	}
	if E&-2 != f {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if l2 != bt {
		goto i
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = i
	A = co
j:
	O = base.I32_wrap_i64(int64(uint64(A) >> 32))
	e = base.I32_wrap_i64(A)
	if e == 0 {
		ab = q
		o = B
		p = O
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bx) < 2 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if by == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bz
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ct
l:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bC == n {
		goto A
	}
	aR = n
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b1+aR<<3))) = base.I64_extend_i32_u(l4) | base.I64_extend_i32_u(l5)<<32
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b2 + 1
m:
	bq = 1
C:
	m.G0 = c + 96
	m.StepsLeft = b
	return bq
v:
	f = av
	goto w
n:
	bq = 0
	goto C
c:
	if l3 == 1 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 25769803777
	b4 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b4
	cu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cu
	aS = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l4) | base.I64_extend_i32_u(l5)<<32
	w = 0
	if f == w {
		x = w
		goto d
	}
	if o == 0 {
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 1 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a6 = 32 - cb
	a7 = int32(1) << (uint(a6) % 32)
	if ab != 0 {
		goto H
	}
	aj = 0
I:
	if uint32(a5+ca) < uint32(int32(uint32(aj*3)>>2)) {
		d = o
		k = p
		l = f
		goto b
	}
	a8 = 2
	if uint32(a5) < uint32(int32(uint32(aj)>>(uint(a8)%32))) {
		goto J
	}
	a9 = a7
K:
	m.StepsLeft = b - 1
	cc = Fn3151(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	if cc == 2 {
		x = w
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bb = 32 - ba
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = int32(uint32(f) >> (uint(ba) % 32))
	bc = 2
	am = ak + al<<(uint(bc)%32)
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bd) < uint32(bc) {
		goto L
	}
	bf = -1
	bg = al
	an = 1
	bh = am
	bi = bd
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi | ao
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(int64(bf<<(uint(bb)%32))^int64(bf)) & (bg + an)
	aq = bj + ap<<2
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ao) < uint32(bk) {
		bg = ap
		an = an + ao
		bh = aq
		bi = bk
		goto M
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	d = bj + int32(1)<<(uint(32-cd)%32)<<2 + ap*84
	k = aq
	l = f
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = c + 24
	if ar == bl {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 25769803776
o:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cj
	cv = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cv
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ck != 0 {
		goto O
	}
P:
	bo = 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cm + bo
	x = bo
d:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != bp {
		goto Q
	}
R:
	if x != 0 {
		goto m
	}
	goto n
x:
	ab = 0
	o = B
	p = au
	goto c
y:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = i
	A = cn
	goto j
i:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bu)
	aB = -1
	cp = *(*int64)(unsafe.Add(a, uint32(c)+88))
	F = 1
	G = i
	aC = C
	H = E
	aD = D
	aE = au
	as = br
	at = cp
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = c + 88
	if aE != 0 {
		h = G
		I = aF
		y = as
		z = at
		J = 1
		goto p
	}
	if H == 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = H | 1
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = bv
	I = c + 8
	y = cr
	z = at
	J = 0
p:
	K = (F + aC) & int32(int64(aB<<(uint(az)%32))^int64(aB))
	L = h + K<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if h != 0 {
		goto U
	}
	aG = 0
V:
	aH = h + aG<<2 + K*84
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto W
	}
	aI = I
X:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = z
	cs = *(*int64)(unsafe.Add(a, uint32(aI)))
	q = h
	A = cs
	goto j
T:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	h = G
	I = aF
	y = as
	z = cq
	J = 1
	goto p
U:
	aG = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto V
q:
	F = F + 1
	G = h
	aC = K
	H = N
	aD = L
	aE = J
	as = y
	at = z
	goto S
W:
	if N&-2 != f {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l2 != bw {
		goto q
	}
	aI = c + 8
	goto X
z:
	ab = q
	o = e
	p = O
	goto c
k:
	if n == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+n<<3-4)))
	if uint32(l5) <= uint32(bB) {
		goto m
	}
	goto l
A:
	g = e + 4
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r != e+20 {
		goto Y
	}
	m.StepsLeft = b - 1
	aM = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto Z
	}
	aO = r
	W = aM
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = bQ << 3
	if aP != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	aa = 1
r:
	if aa == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = b0
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	aa = 1
	goto r
a:
	aa = 0
	goto r
ad:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&1 == 0 {
		goto ae
	}
	Y = X & -2
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+172)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+968))
	if bW != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, bS+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s != 0 {
		goto ai
	}
	Q = 1
aj:
	t = Q << 3
	m.StepsLeft = b - 1
	aK = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto ad
	}
	aQ = aK
	goto s
ak:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&1 != 0 {
		goto al
	}
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(bF)
	goto a
ai:
	if 134217727 < uint32(s) {
		goto ak
	}
	P = 1
	aJ = s << 4
	Q = s<<(uint(P)%32) | base.B2i32(7 < uint32(P<<(uint(0-base.I32_clz(aJ-P))%32)-aJ))
	goto aj
al:
	j = R & -2
	if j != 0 {
		goto am
	}
an:
	goto a
am:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+160))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = bD + aL
	m.StepsLeft = b - 1
	Fn1069(m, j, 129, 0)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = bE - aL
	goto an
Z:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S&1 == 0 {
		goto ao
	}
	T = S & -2
	bH = *(*int32)(unsafe.Add(a, uint32(T)+112))
	aN = 0
	U = 64
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+172)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+968))
	if bL != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, bH+832)
	a = m.M
	b = m.StepsLeft
	switch aN {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+73)) = uint8(bG)
	goto a
as:
	if V == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = bP
	W = V
	goto aa
t:
	goto as
f:
	V = 0
	goto t
g:
	if u != 0 {
		V = u
		goto t
	}
	if T == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, T)
	a = m.M
	b = m.StepsLeft
	goto f
ap:
	m.StepsLeft = b - 1
	bO = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	u = bO
	goto g
ar:
	m.StepsLeft = b - 1
	bN = Fn1064(m, aN, U)
	a = m.M
	b = m.StepsLeft
	u = bN
	goto g
aq:
	m.StepsLeft = b - 1
	bM = Fn1063(m, U, 1)
	a = m.M
	b = m.StepsLeft
	u = bM
	goto g
ab:
	base.MemoryCopy(m, W, aO, aP)
	goto ac
ae:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+73)) = uint8(bR)
	goto a
at:
	if Z != 0 {
		aQ = Z
		goto s
	}
	goto a
u:
	goto at
e:
	Z = 0
	goto u
h:
	if v != 0 {
		Z = v
		goto u
	}
	if Y == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, Y)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	m.StepsLeft = b - 1
	bZ = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	v = bZ
	goto h
ah:
	m.StepsLeft = b - 1
	bY = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	v = bY
	goto h
ag:
	m.StepsLeft = b - 1
	bX = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	v = bX
	goto h
D:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b3)
	goto E
F:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	b6 = Fn3151(m, l0, int32(1)<<(uint(32-b5)%32))
	a = m.M
	b = m.StepsLeft
	if b6 == 2 {
		x = w
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aU = 32 - aT
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = int32(uint32(f) >> (uint(aT) % 32))
	aV = 2
	ae = ac + ad<<(uint(aV)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(aW) < uint32(aV) {
		goto au
	}
	aY = -1
	aZ = ad
	af = 1
	a0 = ae
	a1 = aW
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 | ag
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(int64(aY<<(uint(aU)%32))^int64(aY)) & (aZ + af)
	ai = a2 + ah<<2
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ag) < uint32(a3) {
		aZ = ah
		af = af + ag
		a0 = ai
		a1 = a3
		goto av
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	d = a2 + int32(1)<<(uint(32-b7)%32)<<2 + ah*84
	k = ai
	l = f
	goto b
au:
	if ac != 0 {
		goto aw
	}
	aX = 0
ax:
	d = ac + aX<<2 + ad*84
	k = ae
	l = f
	goto b
aw:
	aX = int32(1) << (uint(aU) % 32)
	goto ax
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b9 - a4
	d = o
	k = p
	l = f | a4
	goto b
H:
	aj = a7
	goto I
J:
	a9 = a8 << (uint(a6) % 32)
	goto K
L:
	if ak != 0 {
		goto ay
	}
	be = 0
az:
	d = ak + be<<2 + al*84
	k = am
	l = f
	goto b
ay:
	be = int32(1) << (uint(bb) % 32)
	goto az
N:
	bm = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = ch << 3
	if bn == 0 {
		goto o
	}
	base.MemoryCopy(m, bm, ar, bn)
	goto o
O:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(cl)
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bv, c, bw, ad, ae, af, ag, ah, ai, aj, ak, al, v, w, x int32
	var y, am, z, o, an, ao, j, ap, aq, p, bx, g, ar, as, q, at int32
	var A, B, au, av, aw, ax, C, by, D, ay, az, aA, k, bz, bA, bB int32
	var aB, aC, aD, aE, E, aF, aG, aH, aI, F, aJ, aK, G, aL, bC, bD int32
	var bE, bF, bG, l, aM, aN, H, aO, aP, bH, aQ, aR, aS, aT, bI, aU int32
	var h, I, aV, J, aW, K, aX, aY, aZ, bJ, bK, bL, bM, bN, a0, a1 int32
	var a2, a3, a4, L, N, a5, a6, O, P, Q, R, S, bO, a7, a8, a9 int32
	var bP, bQ, bR, bS, ba, bb, bT, bU, bV, bW, r, s, bX, bY, t, T int32
	var U, V, bZ, b0, W, b1, i, bc, bd, X, Y, be, b2, Z, bf, bg int32
	var bh, bi, bj, d, e, b3, bk, b4, bl, b5, bm, b6, bn, b7, bo, b8 int32
	var bp, b9, bq, ca, br, bs, cb, f int32
	var bt, bu, cc, aa, cd, ce, ab, cf, u, cg, ch, n int64
	ac = 0
	bv = m.G0
	c = bv - 48
	m.G0 = c
	switch l3 {
	case 0:
		f = 536871024
		goto a
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
b:
	al = 0
	v = al
	w = al
	x = ac
	y = ac
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2+v))))
	if x&1 == 0 {
		goto q
	}
	z = w
	o = (w&65535 | am<<16 ^ base.I32_rotl(y, int32(5))) * -1640531527
r:
	an = 1
	ao = v + an
	if l3 != ao {
		v = ao
		w = z
		x = x ^ an
		y = o
		goto p
	}
	j = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25396988
	ap = 5
	aq = -1640531527
	if l3&1 != 0 {
		goto s
	}
	p = o
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	if bx == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	ar = -2
	as = p * -1640531527
	if uint32(as) <= 1 {
		goto u
	}
	q = as & ar
v:
	bt = *(*int64)(unsafe.Add(a, _consts[33]))
	at = base.I32_wrap_i64(bt) & 255
	A = int32(uint32(q) >> (uint(at) % 32))
	B = *(*int32)(unsafe.Add(a, uint32(g+A<<2)))
	if B == 0 {
		goto c
	}
	au = 32 - at
	av = int32(1) << (uint(au) % 32)
	if B&-2 != q {
		goto d
	}
	if g != 0 {
		goto w
	}
	aw = 0
x:
	ax = g + aw<<2 + A<<3
	C = *(*int32)(unsafe.Add(a, uint32(ax)))
	by = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if p != by {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		goto y
	}
	aC = l2
z:
	if uint32(j) <= uint32(aC) {
		aQ = ax
		aR = B
		goto f
	}
d:
	aD = -1
	aE = int32(int64(aD<<(uint(au)%32)) ^ int64(aD))
	E = aE & (A + 1)
	aF = g + E<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto c
	}
	aH = 2
	aI = g
	F = g + av<<(uint(aH)%32) + E<<3
	aJ = aF
	aK = E
	G = aH
	aL = aG
	bu = bt
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == aL&-2 {
		goto B
	}
	l = aI
	aa = bu
C:
	if l != 0 {
		goto D
	}
	aM = 0
E:
	aN = 2
	H = (aK + G) & aE
	aO = l + H<<(uint(aN)%32)
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 0 {
		aI = l
		F = l + aM<<(uint(aN)%32) + H<<3
		aJ = aO
		aK = H
		G = G + 1
		aL = aP
		bu = aa
		goto A
	}
c:
	aT = -2
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = bI * -1640531527
	if uint32(aU) <= 1 {
		goto F
	}
	h = aU & aT
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto H
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	J = int32(uint32(h) >> (uint(aV) % 32))
	aW = 2
	K = I + J<<(uint(aW)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	aX = 32 - aV
	aY = I + int32(1)<<(uint(aX)%32)<<(uint(aW)%32) + J<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aZ == 0 {
		goto I
	}
	if h == aZ&-2 {
		goto J
	}
	a0 = aX
K:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a1)
	a2 = -1
	ce = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a3 = J
	a4 = a1
	L = 1
	N = K
	ab = ce
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = c + 8
	if a4 != 0 {
		O = a5
		u = ab
		P = 1
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 | 1
	O = c + 40
	u = ab
	P = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = (a3 + L) & int32(int64(a2<<(uint(a0)%32))^int64(a2))
	S = Q + R<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q != 0 {
		goto N
	}
	a7 = 0
O:
	a8 = Q + a7<<2 + R<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a9 != 0 {
		goto P
	}
	ba = O
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	cg = *(*int64)(unsafe.Add(a, uint32(ba)))
	n = cg
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	bb = base.I32_wrap_i64(n)
	if bb == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(n)>>32)))))
	if uint32(bT) < 2 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	f = bU
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 1 < uint32((ah-49)&255) {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 9 < uint32((ai-48)&255) {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if 9 < uint32((aj-48)&255) {
		goto b
	}
	ak = ah*100 + ai*10 + aj - 5328
	if 255 < uint32(ak) {
		goto b
	}
	f = ak | 537067520
	goto a
n:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if ad < 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[23]))))
	if ae == 255 {
		goto b
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	if af < 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[23]))))
	if ag == 255 {
		goto b
	}
	f = ae<<6 + ag | 537001984
	goto a
m:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	f = bw | 536936448
	goto a
q:
	z = am
	o = y
	goto r
s:
	p = base.I32_rotl((z&65535^base.I32_rotl(o, ap))*aq, ap) * aq
	goto t
u:
	q = ar
	goto v
f:
	if uint32(aR) < 2 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aS != 0 {
		f = aS
		goto a
	}
	goto c
w:
	aw = av
	goto x
y:
	ay = 0
	az = j - l2
	if uint32(az) <= uint32(j) {
		goto R
	}
	aA = ay
S:
	k = ay
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aA {
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(bA+k))))
	if bz != bB {
		goto d
	}
	aB = k + 1
	if D != aB {
		k = aB
		goto T
	}
	aC = l2 + D
	goto z
R:
	aA = az
	goto S
U:
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aQ = F
	aR = bH
	goto f
B:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c+24, bC)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto U
	}
	cc = *(*int64)(unsafe.Add(a, _consts[33]))
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
	l = bG
	aa = cc
	goto C
D:
	aM = int32(1) << (uint(32-base.I32_wrap_i64(aa)&255) % 32)
	goto E
F:
	h = aT
	goto G
e:
	if 1073741823 <= uint32(l3) {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = l3 + 12
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(bX) < uint32(r) {
		goto W
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	U = (0-T)&7 + T
	V = U + r
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(bZ) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = V
	if U != 0 {
		i = U
		goto j
	}
i:
	m.StepsLeft = b - 1
	b0 = Fn2611(m, s, r)
	a = m.M
	b = m.StepsLeft
	W = b0
X:
	if W != 0 {
		i = W
		goto j
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(b1)
	f = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
I:
	cd = *(*int64)(unsafe.Add(a, uint32(c)+40))
	n = cd
	goto h
Y:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+40))
	n = ch
	goto h
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c+24, bJ)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto Y
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a0 = 32 - bN
	goto K
M:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	O = a5
	u = cf
	P = 1
	goto g
N:
	a7 = int32(1) << (uint(32-bO) % 32)
	goto O
k:
	a3 = R
	a4 = P
	L = L + 1
	N = S
	ab = u
	goto L
P:
	if a9&-2 != h {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(a8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c+24, bP)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto k
	}
	ba = c + 40
	goto Q
V:
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(bV)
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	bc = i + 12
	bd = l3 & 7
	if bd != 0 {
		goto Z
	}
	bi = l2
	bj = bc
aa:
	if 7 <= uint32(l3-1) {
		goto ab
	}
l:
	m.StepsLeft = b - 1
	cb = Fn3172(m, l0, l1, c+8, i)
	a = m.M
	b = m.StepsLeft
	f = cb
	goto a
W:
	m.StepsLeft = b - 1
	bY = Fn2612(m, s, r)
	a = m.M
	b = m.StepsLeft
	W = bY
	goto X
Z:
	X = l2
	Y = bc
	be = bd
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(b2)
	Z = 1
	bf = Y + Z
	bg = X + Z
	bh = be - Z
	if bh != 0 {
		X = bg
		Y = bf
		be = bh
		goto ac
	}
	bi = bg
	bj = bf
	goto aa
ab:
	d = bi
	e = bj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b3)
	bk = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bk))))
	*(*uint8)(unsafe.Add(a, uint32(e+bk))) = uint8(b4)
	bl = 2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bl))))
	*(*uint8)(unsafe.Add(a, uint32(e+bl))) = uint8(b5)
	bm = 3
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bm))))
	*(*uint8)(unsafe.Add(a, uint32(e+bm))) = uint8(b6)
	bn = 4
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bn))))
	*(*uint8)(unsafe.Add(a, uint32(e+bn))) = uint8(b7)
	bo = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bo))))
	*(*uint8)(unsafe.Add(a, uint32(e+bo))) = uint8(b8)
	bp = 6
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bp))))
	*(*uint8)(unsafe.Add(a, uint32(e+bp))) = uint8(b9)
	bq = 7
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d+bq))))
	*(*uint8)(unsafe.Add(a, uint32(e+bq))) = uint8(ca)
	br = 8
	bs = d + br
	if bs != j {
		d = bs
		e = e + br
		goto ad
	}
	goto l
	goto l
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, ai, t, aj, by, e, bz, bA, F, u, o, ak, al, f, g int32
	var am, h, G, an, ao, ap, aq, ar, as, at, au, H, I, av, aw, ax int32
	var ay, v, p, az, aA, aB, aC, J, aD, K, aE, L, aF, aG, aH, aI int32
	var N, aJ, aK, O, aL, P, Q, aM, bB, aN, R, bC, bD, aO, w, c int32
	var j, q, bE, S, aP, T, U, aQ, aR, aS, aT, aU, V, x, y, aV int32
	var aW, W, z, A, X, Y, B, bF, aX, aY, Z, aZ, a0, aa, k, a1 int32
	var bG, bH, bI, bJ, a2, a3, bK, ab, ac, a4, ad, a5, a6, ae, C, bL int32
	var a7, a8, a9, ba, af, l, bb, bM, bN, bO, bP, bc, bd, be, bf, ag int32
	var D, bQ, bg, bR, bh, E, bi, bj, bk, bl, bS, bm, bn, bo, bT, bp int32
	var ah, n, bq, bU, bV, bW, bX, br, bs, bY, bt, bu, bv, bZ, r int32
	var bw, bx, i int64
	s = 1
	if uint32(l2) < 2 {
		r = s
		goto a
	}
	if uint32(l2) < uint32(int32(uint32(l3)>>3)) {
		goto q
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(j) < uint32(l3) {
		goto r
	}
	bm = 0
	bn = j - l3
	bo = bm - bn<<2
	if bo < bm {
		goto s
	}
	bt = j
t:
	bu = bt - bn
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	bv = 1
v:
	if bv != 0 {
		r = s
		goto a
	}
b:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(bZ)
	r = 0
a:
	m.StepsLeft = b
	return r
q:
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 27
	t = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = d | t
	aj = 1
	by = base.I32_div_u_s(l2<<(uint(t)%32)|t, int32(3))
	if l2 == t {
		goto w
	}
	e = aj << (uint(ai-base.I32_clz(by-aj)) % 32)
x:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz != 0 {
		goto y
	}
z:
	F = 2
	if 1073741824 < uint32(e) {
		w = F
		goto c
	}
	bw = base.I64_extend_i32_u(e) * 12
	if base.I32_wrap_i64(int64(uint64(bw)>>32)) != 0 {
		w = F
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	o = Fn1061(m, base.I32_wrap_i64(bw))
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		w = F
		goto c
	}
	if e == 0 {
		goto h
	}
	ak = e & 7
	al = o + e<<2
	if uint32(e) < 8 {
		goto A
	}
	f = o
	g = al
	am = e & 2147483640
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	G = 8
	*(*int64)(unsafe.Add(a, uint32(g+G))) = i
	*(*int32)(unsafe.Add(a, uint32(f+G))) = h
	an = 16
	*(*int64)(unsafe.Add(a, uint32(g+an))) = i
	*(*int32)(unsafe.Add(a, uint32(f+12))) = h
	ao = 24
	*(*int64)(unsafe.Add(a, uint32(g+ao))) = i
	*(*int32)(unsafe.Add(a, uint32(f+an))) = h
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(g+ap))) = i
	*(*int32)(unsafe.Add(a, uint32(f+20))) = h
	*(*int64)(unsafe.Add(a, uint32(g+40))) = i
	*(*int32)(unsafe.Add(a, uint32(f+ao))) = h
	*(*int64)(unsafe.Add(a, uint32(g+48))) = i
	*(*int32)(unsafe.Add(a, uint32(f+28))) = h
	*(*int64)(unsafe.Add(a, uint32(g+56))) = i
	aq = f + ap
	ar = g - -64
	as = am - G
	if as != 0 {
		f = aq
		g = ar
		am = as
		goto B
	}
	if ak == 0 {
		goto h
	}
	at = aq
	au = ar
C:
	H = at
	I = au
	av = ak
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	aw = av - 1
	if aw != 0 {
		H = H + 4
		I = I + 8
		av = aw
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if uint32(e) < 2 {
		goto E
	}
	ax = base.I32_clz(e - 1)
F:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ax) | bx&-256 + 256
	if u != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	w = 1
c:
	if w == 2 {
		goto b
	}
	r = s
	goto a
w:
	e = 4
	goto x
y:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e) <= uint32(int32(1)<<(uint(32-bA)%32)) {
		r = s
		goto a
	}
	goto z
A:
	at = o
	au = al
	goto C
E:
	ax = 32
	goto F
G:
	ay = int32(1) << (uint(32-base.I32_wrap_i64(bx)&255) % 32)
	v = u
	p = u + ay<<2
	az = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2 <= uint32(aA) {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aO = az + 1
	if aO != ay {
		v = v + 4
		p = p + 8
		az = aO
		goto I
	}
	goto H
J:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aC = 32 - aB
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = aA & -2
	K = int32(uint32(aD) >> (uint(aB) % 32))
	aE = 2
	L = J + K<<(uint(aE)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aF) < uint32(aE) {
		goto L
	}
	aH = -1
	aI = L
	N = 1
	aJ = K
	aK = aF
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK | O
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = (N + aJ) & int32(int64(aH<<(uint(aC)%32))^int64(aH))
	Q = aL + P<<2
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(O) < uint32(aM) {
		aI = Q
		N = N + O
		aJ = P
		aK = aM
		goto M
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = Q
	R = aL + int32(1)<<(uint(32-bB)%32)<<2 + P<<3
N:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aD
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto K
L:
	if J != 0 {
		goto O
	}
	aG = 0
P:
	aN = L
	R = J + aG<<2 + K<<3
	goto N
O:
	aG = int32(1) << (uint(aC) % 32)
	goto P
r:
	q = l3 - j
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bE-j) < uint32(q) {
		goto Q
	}
	bg = j
R:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 2
	E = bR + bg<<(uint(bh)%32)
	bi = E + q<<(uint(bh)%32)
	bj = E + 4
	if uint32(bj) < uint32(bi) {
		goto S
	}
	bk = bj
T:
	bl = (bk+(E^-1))&-4 + 4
	if bl != 0 {
		goto U
	}
V:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = bS + q
	goto u
Q:
	S = 0
	aP = 1
	if q != aP {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 4 {
		ac = aP
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		W = S
		z = V
		A = 1
		goto j
	}
	if 268435455 < uint32(x) {
		D = 0
		goto d
	}
	y = 1
	aV = 3
	aW = x << (uint(aV) % 32)
	W = y
	z = V
	A = x<<(uint(y)%32) | base.B2i32(uint32(aV) < uint32(y<<(uint(0-base.I32_clz(aW-y))%32)-aW))
j:
	m.StepsLeft = b - 1
	X = Fn1061(m, A<<2)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		D = S
		goto d
	}
	if W == 0 {
		ab = z
		goto k
	}
	Y = X
	B = z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	aX = 4
	aY = B + aX
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = Z + aZ<<2
	if uint32(aY) < uint32(a0) {
		Y = Y + aX
		B = aY
		goto X
	}
	if aZ == 0 {
		goto Y
	}
	aa = Z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	if k == 0 {
		goto l
	}
	a1 = 1
	bG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(a1)))
	if bG&2147483647 != a1 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bH == 0 {
		goto e
	}
	bI = 0
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if bJ < bI {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
l:
	a3 = aa + 4
	if uint32(a3) < uint32(a0) {
		aa = a3
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = bK
k:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	be = X
	bf = A
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	ag = 1
m:
	D = ag
d:
	if D == 0 {
		bv = S
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = bQ
	goto R
i:
	a4 = 0
	m.StepsLeft = b - 1
	ad = Fn1061(m, ac<<2)
	a = m.M
	b = m.StepsLeft
	if ad == a4 {
		D = a4
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 == 0 {
		goto n
	}
	a6 = 4
	ae = ad
	C = a6
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	a7 = 4
	a8 = C + a7
	if uint32(a8) < uint32(a5<<2+a6) {
		ae = ae + a7
		C = a8
		goto ab
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a9 == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	af = ba
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if l == 0 {
		goto o
	}
	bb = 1
	bM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(bb)))
	if bM&2147483647 != bb {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bN == 0 {
		goto f
	}
	bO = 0
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bP < bO {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bc == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
o:
	bd = af + 4
	if uint32(bd) < uint32(ba+a9<<2) {
		af = bd
		goto ac
	}
n:
	be = ad
	bf = ac
	goto aa
W:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = T + q
	if base.B2i32(uint32(U) < uint32(T))|base.B2i32(268435455 < uint32(U)) != 0 {
		ag = 0
		goto m
	}
	aQ = 0
	aR = 2
	aS = (aQ - base.I32_clz(U<<(uint(aR)%32)-1)) & 31
	if uint32(aS) < uint32(aR) {
		ag = aQ
		goto m
	}
	aT = int32(uint32(int32(1)<<(uint(aS)%32)) >> 2)
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU != 4 {
		W = T
		z = aU
		A = aT
		goto j
	}
	ac = aT
	goto i
Y:
	ab = Z
	goto k
S:
	bk = bi
	goto T
U:
	base.MemoryFill(m, E, int32(0), bl)
	goto V
s:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = bT + j<<2
	ah = bp + bo
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	if n == 0 {
		goto p
	}
	bq = 1
	bU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(bq)))
	if bU&2147483647 != bq {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bV == 0 {
		goto g
	}
	bW = 0
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bX < bW {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if br == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
p:
	bs = ah + 4
	if uint32(bs) < uint32(bp) {
		ah = bs
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = bY
	goto t
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	e := m.M
	var gA, aI, cB, cC, r, y, bi, J, cD, cE, gB, cF, c, t, z, aq int32
	var bj, cG, cH, cI, ar, aJ, cJ, bk, bl, cK, cL, cM, cN, cO, cP, bm int32
	var cQ, bn, cR, cS, cT, cU, U, K, as, L, aK, ab, cV, D, cW, aL int32
	var cX, cY, k, ac, cZ, c0, c1, c2, bo, c3, c4, c5, c6, bp, c7, aM int32
	var c8, bq, c9, da, db, dc, dd, br, gC, aN, gD, gE, gF, gG, gH, de int32
	var df, dg, gI, bs, aO, bt, bu, dh, di, dj, dk, dl, bv, dm, dn, do int32
	var bw, dp, dq, dr, d, aP, at, bx, u, A, au, by, ds, dt, du, av int32
	var aQ, dv, bz, bA, dw, dx, dy, dz, dA, dB, bB, dC, bC, dD, dE, dF int32
	var dG, V, N, aw, O, aR, ad, dH, E, dI, aS, dJ, dK, l, ae, dL int32
	var dM, dN, dO, bD, dP, dQ, dR, dS, bE, dT, aT, dU, bF, dV, dW, dX int32
	var dY, dZ, bG, gJ, gK, bH, gL, gM, gN, bI, d0, gO, aU, aV, d1, s int32
	var d2, gP, x, gQ, gR, j, n, bJ, bK, F, gS, gT, ax, aW, aX, d3 int32
	var bL, gU, af, d4, d5, bM, gV, d6, gW, bN, d7, gX, d8, bO, gY, d9 int32
	var ea, eb, ec, bP, gZ, ed, g0, ee, ef, eg, W, g1, eh, g2, g3, a int32
	var v, B, ay, bQ, ei, ej, ek, az, aY, el, bR, bS, em, en, eo, ep int32
	var eq, er, bT, es, bU, et, eu, ev, ew, X, P, aA, Q, aZ, ag, ex int32
	var G, ey, a0, ez, eA, o, ah, eB, eC, eD, eE, bV, eF, eG, eH, eI int32
	var bW, eJ, a1, eK, bX, eL, eM, eN, eO, eP, bY, g4, eQ, bZ, eR, ai int32
	var b0, b1, b2, g5, R, eS, b3, eT, b4, eU, eV, b5, b6, eW, eX, b7 int32
	var b8, eY, b9, a2, eZ, a3, aj, a4, ca, e0, e1, e2, g6, ak, b, w int32
	var C, aB, cb, e3, e4, e5, aC, a5, e6, cc, cd, e7, e8, e9, fa, fb int32
	var fc, ce, fd, cf, fe, ff, fg, fh, Y, S, aD, T, a6, al, fi, H int32
	var fj, a7, fk, fl, p, am, fm, fn, fo, fp, cg, fq, fr, fs, ft, ch int32
	var fu, a8, fv, ci, fw, fx, fy, fz, fA, cj, a9, g7, g8, g9, ha, ba int32
	var hb, hc, hd, I, fB, he, fC, fD, fE, hf, aE, bb, bc, fF, ck, hg int32
	var an, fG, fH, cl, hh, fI, hi, cm, fJ, hj, fK, cn, hk, fL, fM, fN int32
	var fO, co, hl, fP, hm, fQ, fR, fS, Z, hn, fT, ho, fU, hp, hq, bd int32
	var hr, aF, be, bf, fV, cp, hs, ao, fW, fX, cq, ht, fY, hu, cr, fZ int32
	var hv, f0, cs, hw, f1, f2, f3, f4, ct, hx, f5, hy, f6, f7, f8, aa int32
	var hz, f9, hA, hB, hC, ga, gb, gc, hD, gd, hE, ge, hF, cu, hG, hH int32
	var hI, hJ, hK, hL, cv, f, hM, hN, hO, hP, hQ, hR, hS, gf, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, gg, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, gh, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, gi int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, gj int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, gk, jA, gl, jB, jC, jD int32
	var i, q, gm, jE, cw, gn, cx, jF, jG, cy, gp, g, cz, gq, aG, jH int32
	var jI, gr, jJ, gs, gt, jK, jL, jM, jN, jO, gu, jP, bg, aH, jQ, jR int32
	var cA, jS, gv, ap, gw, jT, jU, jV, gx, jW, jX, jY, gy, jZ, j0, bh int32
	var gz int64
	_ = gI
	gA = m.G0
	aI = gA - 16
	m.G0 = aI
	cB = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cC = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(cC) <= uint32(cB) {
		s = l3
		goto d
	}
	r = l3
	y = cB
	bi = cC
U:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	J = int32(*(*uint8)(unsafe.Add(e, uint32(y))))
	cD = base.I32_extend8_s(J)
	if 0 <= cD {
		goto V
	}
	if uint32(bi) <= uint32(y) {
		s = r
		goto d
	}
	dg = 0
	gI = base.B2i32(J&224 == 192)
	if J&224 == 192 {
		goto W
	}
	if J&240 == 224 {
		goto X
	}
	if J&248 != 240 {
		s = r
		goto d
	}
	bs = 7
	aO = 3
	bt = dg
	bu = 65536
x:
	dh = y + 1
	if bi-dh < aO {
		s = r
		goto d
	}
	di = int32(*(*int8)(unsafe.Add(e, uint32(dh))))
	if -65 < di {
		s = r
		goto d
	}
	dj = J & bs
	dk = dj << 6
	dl = di & 63
	bv = dk | dl
	if J&224 == 192 {
		goto Y
	}
	dm = int32(*(*int8)(unsafe.Add(e, uint32(y)+2)))
	if -65 < dm {
		s = r
		goto d
	}
	dn = bv << 6
	do = dm & 63
	bw = dn | do
	if bt != 0 {
		goto Z
	}
	dp = int32(*(*int8)(unsafe.Add(e, uint32(y)+3)))
	if -65 < dp {
		s = r
		goto d
	}
	dq = bw << 6
	dr = dp & 63
	d = dq | dr
	aP = bw
	at = dq
	bx = dr
y:
	if base.B2i32(aP&32736 == 864)|base.B2i32(1114111 < uint32(at))|base.B2i32(uint32(d) < uint32(bu)) != 0 {
		s = r
		goto d
	}
	if 65536 <= uint32(at) {
		goto aa
	}
	if 128 <= uint32(at) {
		goto ab
	}
	gN = int32(*(*uint8)(unsafe.Add(e, uint32(d)+uint32(_consts[34]))))
	if gN != 1 {
		s = r
		goto d
	}
	bI = y
z:
	d0 = bI + aO + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = d0
	aU = r
	aV = d0
A:
	d1 = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(aV) < uint32(d1) {
		r = aU
		y = aV
		bi = d1
		goto U
	}
	s = aU
d:
	if s == 1 {
		goto ac
	}
	hL = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cv = hL - l2
	if l4 != 0 {
		goto B
	}
	f = 0
	switch cv - 2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	default:
		g = f
	}
a:
	cz = g
am:
	if cz == 0 {
		goto B
	}
	gq = int32(*(*uint8)(unsafe.Add(e, uint32(cz)+4)))
	aG = l0 - 948
	jH = int32(*(*uint8)(unsafe.Add(e, uint32(aG)+764)))
	jI = jH | 2
	*(*uint8)(unsafe.Add(e, uint32(aG)+764)) = uint8(jI)
	gr = 1
	jJ = *(*int32)(unsafe.Add(e, uint32(aG)+752))
	gs = (jJ + gr) & 3
	*(*int32)(unsafe.Add(e, uint32(aG)+752)) = gs
	gt = aG + gs<<5
	*(*uint8)(unsafe.Add(e, uint32(gt)+624)) = uint8(gq)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gq)
	jK = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jL = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	jM = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int64)(unsafe.Add(e, uint32(gt)+628)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(jK+(jL-jM))<<32
	bh = gr
t:
	m.G0 = aI + 16
	m.StepsLeft = h
	return bh
u:
	gO = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	aU = 1
	aV = gO
	goto A
V:
	cE = y + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cE
	gB = int32(*(*uint8)(unsafe.Add(e, uint32(J)+uint32(_consts[34]))))
	if gB != 0 {
		goto an
	}
	if cD == 92 {
		goto ao
	}
	df = y
ap:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = df
	s = r
	goto d
an:
	aU = r
	aV = cE
	goto A
ao:
	m.StepsLeft = h - 1
	cF = Fn11129(m, l0+4, aI+12, 952, 188)
	e = m.M
	h = m.StepsLeft
	if cF != 0 {
		goto aq
	}
	gH = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	de = gH
ar:
	df = de - 1
	goto ap
aq:
	c = *(*int32)(unsafe.Add(e, uint32(aI)+12))
	if 65536 <= uint32(c) {
		goto as
	}
	if uint32(c) <= 127 {
		goto at
	}
	aN = 6
	gD = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(c)>>(uint(aN)%32)))+uint32(_consts[35]))))
	gE = int32(*(*uint8)(unsafe.Add(e, uint32(c&63|gD<<(uint(aN)%32))+uint32(_consts[36]))))
	gF = int32(*(*uint8)(unsafe.Add(e, uint32(gE*aN)+uint32(_consts[37]))))
	if gF&aN != 0 {
		goto u
	}
C:
	gG = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	de = gG - cF
	goto ar
as:
	if base.B2i32(uint32(c-70475) < 3)|base.B2i32(uint32(c-70471) < 2)|(base.B2i32(uint32(c-70459) < 10)|base.B2i32(uint32(c-70453) < 5)) != 0 {
		goto e
	}
	t = c & -2
	if base.B2i32(t == 70450)|base.B2i32(uint32(c-70442) < 7)|(base.B2i32(uint32(c-70419) < 22)|base.B2i32(uint32(c-70415) < 2))|base.B2i32(uint32(c-70405) < 8) != 0 {
		goto e
	}
	z = c & -4
	aq = 10
	bj = 4
	cG = 18
	cH = 23
	cI = 22
	if base.B2i32(z == 70400)|base.B2i32(uint32(c-70384) < uint32(aq))|(base.B2i32(uint32(c-70320) < 59)|base.B2i32(uint32(c-70303) < uint32(aq)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < uint32(bj))|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < 7)))|(base.B2i32(uint32(c-70206) < uint32(bj))|base.B2i32(uint32(c-70163) < 37)|(base.B2i32(c == 70108)|base.B2i32(uint32(c-70144) < uint32(cG)))|(base.B2i32(uint32(c-70094) < 13)|base.B2i32(uint32(c-70089) < uint32(bj))|(base.B2i32(c == 70006)|base.B2i32(uint32(c-70016) < 69))))|(base.B2i32(z == 69956)|base.B2i32(uint32(c-69968) < 36)|(base.B2i32(uint32(c-69942) < uint32(aq))|base.B2i32(uint32(c-69888) < 53))|(base.B2i32(uint32(c-69872) < uint32(aq))|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69826)|base.B2i32(uint32(c-69759) < 60)))|(base.B2i32(uint32(c-69734) < 16)|base.B2i32(uint32(c-69632) < 71)|(base.B2i32(uint32(c-69600) < uint32(cH))|base.B2i32(uint32(c-69552) < 21))|(base.B2i32(uint32(c-69488) < uint32(cI))|base.B2i32(uint32(c-69424) < 33)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69370) < 35)))))|(base.B2i32(t == 69296)|base.B2i32(uint32(c-69314) < 6)|(base.B2i32(uint32(c-69291) < 2)|base.B2i32(uint32(c-69248) < 42))|(base.B2i32(uint32(c-68975) < uint32(cH))|base.B2i32(uint32(c-68969) < 5)|(base.B2i32(uint32(c-68928) < 38)|base.B2i32(uint32(c-68912) < uint32(aq))))|(base.B2i32(uint32(c-68864) < 40)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < uint32(cG)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < uint32(cI))|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < 30))))) != 0 {
		goto e
	}
	ar = c & -8
	aJ = 29
	cJ = 3
	bk = 2
	bl = 26
	cK = 22
	cL = 19
	cM = 23
	cN = 6
	cO = 52
	cP = 7
	bm = 15
	cQ = 11
	bn = 36
	cR = 30
	if base.B2i32(ar == 68288)|base.B2i32(uint32(c-68224) < uint32(aJ))|(base.B2i32(c == 68159)|base.B2i32(uint32(c-68192) < uint32(aJ)))|(base.B2i32(uint32(c-68152) < uint32(cJ))|base.B2i32(uint32(c-68121) < uint32(aJ))|(base.B2i32(uint32(c-68117) < uint32(cJ))|base.B2i32(uint32(c-68108) < 8)))|(base.B2i32(z == 68096)|base.B2i32(uint32(c-68101) < uint32(bk))|(base.B2i32(t == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(bl))|base.B2i32(uint32(c-67872) < uint32(bl))|(base.B2i32(t == 67828)|base.B2i32(uint32(c-67840) < uint32(cK)))))|(base.B2i32(uint32(c-67808) < uint32(cL))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(cM))|base.B2i32(uint32(c-67647) < uint32(cM)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(bk))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44)))|(base.B2i32(uint32(c-67584) < uint32(cN))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(cN)))|(base.B2i32(ar == 67424)|base.B2i32(uint32(c-67392) < uint32(cK))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(cO))))))|(base.B2i32(uint32(c-67003) < uint32(bk))|base.B2i32(uint32(c-66995) < uint32(cP))|(base.B2i32(uint32(c-66979) < uint32(bm))|base.B2i32(uint32(c-66967) < uint32(cQ)))|(base.B2i32(t == 66964)|base.B2i32(uint32(c-66956) < uint32(cP))|(base.B2i32(uint32(c-66940) < uint32(bm))|base.B2i32(uint32(c-66928) < uint32(cQ))))|(base.B2i32(uint32(c-66864) < uint32(cO))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(bn))|base.B2i32(uint32(c-66736) < uint32(bn)))|(base.B2i32(uint32(c-66720) < 10)|base.B2i32(uint32(c-66560) < 158)|(base.B2i32(ar == 66504)|base.B2i32(uint32(c-66513) < 5))))|(base.B2i32(uint32(c-66464) < uint32(bn))|base.B2i32(uint32(c-66432) < uint32(cR))|(base.B2i32(uint32(c-66384) < 43)|base.B2i32(uint32(c-66349) < uint32(cR)))|(base.B2i32(c&-32 == 66304)|base.B2i32(c == 66272)|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < uint32(aJ))))|(base.B2i32(c == 66045)|base.B2i32(uint32(c-65856) < 53)|(base.B2i32(uint32(c-65664) < 123)|base.B2i32(uint32(c-65616) < 14))|(base.B2i32(t == 65596)|base.B2i32(uint32(c-65599) < uint32(bm))|(base.B2i32(uint32(c-65576) < uint32(cL))|base.B2i32(uint32(c-65536) < 12))))))|base.B2i32(uint32(c-65549) < uint32(bl)) != 0 {
		goto e
	}
	switch c - 70480 {
	case 0, 7:
		goto j
	default:
	}
	if uint32(c-70528) < 10 {
		goto e
	}
	cS = c - 70493
	if base.B2i32(uint32(cS) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(cS))%64)))&1) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70544) < 38)|base.B2i32(uint32(c-70583) < 10) != 0 {
		goto e
	}
	switch c - 70594 {
	case 0, 3:
		goto j
	default:
	}
	cT = 50
	cU = 55
	U = 8
	K = 25
	as = 31
	L = 7
	aK = 5
	ab = 4
	cV = 65
	D = 2
	cW = 3
	aL = 6
	cX = 23
	cY = 46
	k = 10
	ac = 9
	cZ = 17
	c0 = 57
	c1 = 75
	c2 = 45
	bo = 30
	c3 = 22
	c4 = 44
	c5 = 74
	if base.B2i32(uint32(c-121403) < uint32(cT))|base.B2i32(uint32(c-121344) < uint32(cU))|(base.B2i32(uint32(c-120782) < uint32(cT))|base.B2i32(uint32(c-120772) < uint32(U)))|(base.B2i32(uint32(c-120746) < uint32(K))|base.B2i32(uint32(c-120714) < uint32(as))|(base.B2i32(uint32(c-120688) < uint32(K))|base.B2i32(uint32(c-120656) < uint32(as))))|(base.B2i32(uint32(c-120630) < uint32(K))|base.B2i32(uint32(c-120598) < uint32(as))|(base.B2i32(uint32(c-120572) < uint32(K))|base.B2i32(uint32(c-120540) < uint32(as)))|(base.B2i32(uint32(c-120514) < uint32(K))|base.B2i32(uint32(c-120488) < uint32(K))|(base.B2i32(uint32(c-120146) < 340)|base.B2i32(uint32(c-120138) < uint32(L)))))|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120128) < uint32(aK))|(base.B2i32(uint32(c-120123) < uint32(ab))|base.B2i32(uint32(c-120094) < 28))|(base.B2i32(uint32(c-120086) < uint32(L))|base.B2i32(uint32(c-120077) < uint32(U))|(base.B2i32(uint32(c-120071) < uint32(ab))|base.B2i32(uint32(c-120005) < uint32(cV))))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119997) < uint32(L))|(base.B2i32(uint32(c-119982) < 12)|base.B2i32(uint32(c-119977) < uint32(ab)))|(base.B2i32(c == 119970)|base.B2i32(uint32(c-119973) < uint32(D))|(base.B2i32(t == 119966)|base.B2i32(uint32(c-119894) < 71)))))|(base.B2i32(uint32(c-119808) < 85)|base.B2i32(uint32(c-119362) < uint32(cW))|(base.B2i32(uint32(c-119210) < uint32(ab))|base.B2i32(uint32(c-119173) < uint32(L)))|(base.B2i32(uint32(c-119163) < uint32(U))|base.B2i32(uint32(c-119149) < uint32(aL))|(base.B2i32(uint32(c-119141) < uint32(aK))|base.B2i32(uint32(c-118576) < uint32(cX))))|(base.B2i32(uint32(c-118528) < uint32(cY))|base.B2i32(uint32(c-118000) < uint32(k))|(base.B2i32(uint32(c-113821) < uint32(D))|base.B2i32(uint32(c-113808) < uint32(k)))|(base.B2i32(uint32(c-113792) < uint32(ac))|base.B2i32(uint32(c-113776) < 13)|(base.B2i32(uint32(c-113664) < 107)|base.B2i32(uint32(c-110960) < 396))))|(base.B2i32(z == 110948)|base.B2i32(c == 110933)|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110928) < uint32(cW)))|(base.B2i32(uint32(c-110592) < 291)|base.B2i32(uint32(c-110589) < uint32(D))|(base.B2i32(z == 110576)|base.B2i32(uint32(c-110581) < uint32(L))))|(base.B2i32(uint32(c-101760) < 115)|base.B2i32(uint32(c-101631) < 32)|(base.B2i32(uint32(c-94208) < 7382)|base.B2i32(uint32(c-94192) < uint32(L)))|(base.B2i32(t == 94176)|base.B2i32(uint32(c-94179) < uint32(D))|(base.B2i32(uint32(c-94095) < uint32(cZ))|base.B2i32(uint32(c-94031) < uint32(c0)))))))|(base.B2i32(uint32(c-93952) < uint32(c1))|base.B2i32(uint32(c-93883) < uint32(K))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93856) < uint32(K)))|(base.B2i32(uint32(c-93552) < uint32(k))|base.B2i32(uint32(c-93504) < uint32(c2))|(base.B2i32(uint32(c-93053) < 19)|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(z == 92992)|base.B2i32(uint32(c-93008) < uint32(k))|(base.B2i32(uint32(c-92928) < uint32(cU))|base.B2i32(uint32(c-92912) < uint32(aK)))|(base.B2i32(uint32(c-92880) < uint32(bo))|base.B2i32(uint32(c-92864) < uint32(k))|(base.B2i32(uint32(c-92784) < 79)|base.B2i32(uint32(c-92768) < uint32(k)))))|(base.B2i32(uint32(c-92736) < uint32(as))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < 58)|base.B2i32(uint32(c-82944) < 583))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78912) < uint32(c3))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97)))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922))|(base.B2i32(uint32(c-73552) < 11)|base.B2i32(uint32(c-73534) < uint32(aK))|(base.B2i32(uint32(c-73490) < 41)|base.B2i32(uint32(c-73472) < uint32(cZ))))))|(base.B2i32(uint32(c-73440) < uint32(cX))|base.B2i32(uint32(c-73184) < uint32(k))|(base.B2i32(uint32(c-73136) < uint32(c4))|base.B2i32(uint32(c-73120) < uint32(k)))|(base.B2i32(t == 73104)|base.B2i32(uint32(c-73107) < uint32(aL))|(base.B2i32(uint32(c-73066) < 37)|base.B2i32(uint32(c-73063) < uint32(D))))|(base.B2i32(uint32(c-73056) < uint32(aL))|base.B2i32(uint32(c-73040) < uint32(k))|(base.B2i32(t == 73020)|base.B2i32(uint32(c-73023) < uint32(ac)))|(base.B2i32(c == 73018)|base.B2i32(uint32(c-72971) < uint32(c4))|(base.B2i32(t == 72968)|base.B2i32(uint32(c-72960) < uint32(L)))))|(base.B2i32(uint32(c-72873) < 14)|base.B2i32(uint32(c-72850) < uint32(c3))|(base.B2i32(uint32(c-72818) < uint32(bo))|base.B2i32(uint32(c-72784) < uint32(k)))|(base.B2i32(uint32(c-72760) < uint32(ac))|base.B2i32(uint32(c-72714) < uint32(c2))|(base.B2i32(uint32(c-72704) < uint32(ac))|base.B2i32(uint32(c-72688) < uint32(k))))|(base.B2i32(ar == 72544)|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|(base.B2i32(c == 72263)|base.B2i32(uint32(c-72272) < uint32(c5))|(base.B2i32(uint32(c-72192) < 63)|base.B2i32(uint32(c-72163) < uint32(D))))))))|(base.B2i32(uint32(c-72154) < uint32(U))|base.B2i32(uint32(c-72106) < uint32(cY))|(base.B2i32(ar == 72096)|base.B2i32(uint32(c-72016) < uint32(k)))|(base.B2i32(uint32(c-71995) < uint32(ac))|base.B2i32(uint32(c-71991) < uint32(D))|(base.B2i32(uint32(c-71960) < uint32(bo))|base.B2i32(uint32(c-71957) < uint32(D))))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71948) < uint32(U))|(base.B2i32(uint32(c-71935) < uint32(U))|base.B2i32(uint32(c-71840) < uint32(c5)))|(base.B2i32(uint32(c-71680) < 59)|base.B2i32(uint32(c-71488) < uint32(L))|(base.B2i32(uint32(c-71472) < uint32(k))|base.B2i32(uint32(c-71453) < 15))))|(base.B2i32(uint32(c-71424) < 27)|base.B2i32(uint32(c-71376) < 20)|(base.B2i32(uint32(c-71360) < uint32(k))|base.B2i32(uint32(c-71296) < uint32(c0)))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71248) < uint32(k))|(base.B2i32(uint32(c-71168) < uint32(cV))|base.B2i32(uint32(c-71128) < uint32(aL))))|(base.B2i32(uint32(c-71096) < uint32(ac))|base.B2i32(uint32(c-71040) < 54)|(base.B2i32(c == 70855)|base.B2i32(uint32(c-70864) < uint32(k)))|(base.B2i32(uint32(c-70784) < 70)|base.B2i32(uint32(c-70750) < uint32(ab))|(base.B2i32(uint32(c-70736) < uint32(k))|base.B2i32(uint32(c-70656) < uint32(c1))))))|(base.B2i32(uint32(c-70625) < uint32(D))|base.B2i32(uint32(c-70599) < uint32(ab))|base.B2i32(uint32(c-70604) < uint32(U)))) != 0 {
		goto e
	}
	c6 = c - 121461
	if base.B2i32(c6 == 0)|base.B2i32(c6 == 15) != 0 {
		goto j
	}
	bp = 2
	c7 = 10
	aM = 7
	c8 = 15
	bq = 31
	c9 = 5
	if base.B2i32(uint32(c-126497) < uint32(bp))|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(z == 126464)|base.B2i32(uint32(c-125264) < uint32(c7)))|(base.B2i32(uint32(c-125184) < 76)|base.B2i32(uint32(c-125136) < uint32(aM))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < uint32(c8))))|(base.B2i32(z == 124904)|base.B2i32(uint32(c-124909) < uint32(bp))|(base.B2i32(t == 124670)|base.B2i32(uint32(c-124896) < uint32(aM)))|(base.B2i32(uint32(c-124640) < 22)|base.B2i32(uint32(c-124608) < uint32(bq))|(base.B2i32(uint32(c-124368) < 43)|base.B2i32(uint32(c-124112) < 42))))|(base.B2i32(uint32(c-123584) < 58)|base.B2i32(uint32(c-123536) < uint32(bq))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123200) < uint32(c7)))|(base.B2i32(uint32(c-123184) < 14)|base.B2i32(uint32(c-123136) < 45)|(base.B2i32(c == 123023)|base.B2i32(uint32(c-122928) < 62)))|(base.B2i32(uint32(c-122918) < uint32(c9))|base.B2i32(uint32(c-122915) < uint32(bp))|(base.B2i32(uint32(c-122907) < uint32(aM))|base.B2i32(uint32(c-122888) < 17))|(base.B2i32(uint32(c-122880) < uint32(aM))|base.B2i32(uint32(c-122661) < 6)|(base.B2i32(uint32(c-122624) < uint32(bq))|base.B2i32(uint32(c-121499) < uint32(c9))))))|base.B2i32(uint32(c-121505) < uint32(c8)) != 0 {
		goto e
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(z == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto e
	}
	da = c - 126521
	if base.B2i32(uint32(da) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(da))%64)))&1) != 0 {
		goto j
	}
	db = 10
	dc = 17
	dd = 4
	if base.B2i32(uint32(c-201552) < 8490)|base.B2i32(uint32(c-196608) < 4939)|(base.B2i32(uint32(c-194560) < 542)|base.B2i32(uint32(c-191472) < 622))|(base.B2i32(uint32(c-183984) < 7473)|base.B2i32(uint32(c-178208) < 5774)|(base.B2i32(uint32(c-173824) < 4382)|base.B2i32(uint32(c-131072) < 42720)))|(base.B2i32(uint32(c-130032) < uint32(db))|base.B2i32(uint32(c-126635) < uint32(dc))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3))|(base.B2i32(uint32(c-126603) < uint32(dc))|base.B2i32(uint32(c-126592) < uint32(db))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(dd)))))|(base.B2i32(z == 126580)|base.B2i32(uint32(c-126572) < 7)|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(dd)))) != 0 {
		goto e
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	br = base.B2i32(uint32(c-917760) < 240)
D:
	if br != 0 {
		goto u
	}
	goto C
e:
	br = 1
	goto D
j:
	br = 1
	goto D
at:
	gC = int32(*(*uint8)(unsafe.Add(e, uint32(c)+uint32(_consts[34]))))
	if gC == 0 {
		goto C
	}
	goto u
W:
	bs = 31
	aO = 1
	bt = dg
	bu = 128
	goto x
X:
	bs = 15
	aO = 2
	bt = 1
	bu = 2048
	goto x
Y:
	d = bv
	aP = dj
	at = dk
	bx = dl
	goto y
Z:
	d = bw
	aP = bv
	at = dn
	bx = do
	goto y
aa:
	if base.B2i32(uint32(d-70475) < 3)|base.B2i32(uint32(d-70471) < 2)|(base.B2i32(uint32(d-70459) < 10)|base.B2i32(uint32(d-70453) < 5)) != 0 {
		goto f
	}
	u = d & -2
	if base.B2i32(u == 70450)|base.B2i32(uint32(d-70442) < 7)|(base.B2i32(uint32(d-70419) < 22)|base.B2i32(uint32(d-70415) < 2))|base.B2i32(uint32(d-70405) < 8) != 0 {
		goto f
	}
	A = d & -4
	au = 10
	by = 4
	ds = 18
	dt = 23
	du = 22
	if base.B2i32(A == 70400)|base.B2i32(uint32(d-70384) < uint32(au))|(base.B2i32(uint32(d-70320) < 59)|base.B2i32(uint32(d-70303) < uint32(au)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < uint32(by))|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < 7)))|(base.B2i32(uint32(d-70206) < uint32(by))|base.B2i32(uint32(d-70163) < 37)|(base.B2i32(d == 70108)|base.B2i32(uint32(d-70144) < uint32(ds)))|(base.B2i32(uint32(d-70094) < 13)|base.B2i32(uint32(d-70089) < uint32(by))|(base.B2i32(d == 70006)|base.B2i32(uint32(d-70016) < 69))))|(base.B2i32(A == 69956)|base.B2i32(uint32(d-69968) < 36)|(base.B2i32(uint32(d-69942) < uint32(au))|base.B2i32(uint32(d-69888) < 53))|(base.B2i32(uint32(d-69872) < uint32(au))|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69826)|base.B2i32(uint32(d-69759) < 60)))|(base.B2i32(uint32(d-69734) < 16)|base.B2i32(uint32(d-69632) < 71)|(base.B2i32(uint32(d-69600) < uint32(dt))|base.B2i32(uint32(d-69552) < 21))|(base.B2i32(uint32(d-69488) < uint32(du))|base.B2i32(uint32(d-69424) < 33)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69370) < 35)))))|(base.B2i32(u == 69296)|base.B2i32(uint32(d-69314) < 6)|(base.B2i32(uint32(d-69291) < 2)|base.B2i32(uint32(d-69248) < 42))|(base.B2i32(uint32(d-68975) < uint32(dt))|base.B2i32(uint32(d-68969) < 5)|(base.B2i32(uint32(d-68928) < 38)|base.B2i32(uint32(d-68912) < uint32(au))))|(base.B2i32(uint32(d-68864) < 40)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < uint32(ds)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < uint32(du))|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < 30))))) != 0 {
		goto f
	}
	av = d & -8
	aQ = 29
	dv = 3
	bz = 2
	bA = 26
	dw = 22
	dx = 19
	dy = 23
	dz = 6
	dA = 52
	dB = 7
	bB = 15
	dC = 11
	bC = 36
	dD = 30
	if base.B2i32(av == 68288)|base.B2i32(uint32(d-68224) < uint32(aQ))|(base.B2i32(d == 68159)|base.B2i32(uint32(d-68192) < uint32(aQ)))|(base.B2i32(uint32(d-68152) < uint32(dv))|base.B2i32(uint32(d-68121) < uint32(aQ))|(base.B2i32(uint32(d-68117) < uint32(dv))|base.B2i32(uint32(d-68108) < 8)))|(base.B2i32(A == 68096)|base.B2i32(uint32(d-68101) < uint32(bz))|(base.B2i32(u == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bA))|base.B2i32(uint32(d-67872) < uint32(bA))|(base.B2i32(u == 67828)|base.B2i32(uint32(d-67840) < uint32(dw)))))|(base.B2i32(uint32(d-67808) < uint32(dx))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(dy))|base.B2i32(uint32(d-67647) < uint32(dy)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(bz))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44)))|(base.B2i32(uint32(d-67584) < uint32(dz))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(dz)))|(base.B2i32(av == 67424)|base.B2i32(uint32(d-67392) < uint32(dw))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(dA))))))|(base.B2i32(uint32(d-67003) < uint32(bz))|base.B2i32(uint32(d-66995) < uint32(dB))|(base.B2i32(uint32(d-66979) < uint32(bB))|base.B2i32(uint32(d-66967) < uint32(dC)))|(base.B2i32(u == 66964)|base.B2i32(uint32(d-66956) < uint32(dB))|(base.B2i32(uint32(d-66940) < uint32(bB))|base.B2i32(uint32(d-66928) < uint32(dC))))|(base.B2i32(uint32(d-66864) < uint32(dA))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bC))|base.B2i32(uint32(d-66736) < uint32(bC)))|(base.B2i32(uint32(d-66720) < 10)|base.B2i32(uint32(d-66560) < 158)|(base.B2i32(av == 66504)|base.B2i32(uint32(d-66513) < 5))))|(base.B2i32(uint32(d-66464) < uint32(bC))|base.B2i32(uint32(d-66432) < uint32(dD))|(base.B2i32(uint32(d-66384) < 43)|base.B2i32(uint32(d-66349) < uint32(dD)))|(base.B2i32(d&-32 == 66304)|base.B2i32(d == 66272)|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < uint32(aQ))))|(base.B2i32(d == 66045)|base.B2i32(uint32(d-65856) < 53)|(base.B2i32(uint32(d-65664) < 123)|base.B2i32(uint32(d-65616) < 14))|(base.B2i32(u == 65596)|base.B2i32(uint32(d-65599) < uint32(bB))|(base.B2i32(uint32(d-65576) < uint32(dx))|base.B2i32(uint32(d-65536) < 12))))))|base.B2i32(uint32(d-65549) < uint32(bA)) != 0 {
		goto f
	}
	switch d - 70480 {
	case 0, 7:
		goto k
	default:
	}
	if uint32(d-70528) < 10 {
		goto f
	}
	dE = d - 70493
	if base.B2i32(uint32(dE) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(dE))%64)))&1) != 0 {
		goto k
	}
	if base.B2i32(uint32(d-70544) < 38)|base.B2i32(uint32(d-70583) < 10) != 0 {
		goto f
	}
	switch d - 70594 {
	case 0, 3:
		goto k
	default:
	}
	dF = 50
	dG = 55
	V = 8
	N = 25
	aw = 31
	O = 7
	aR = 5
	ad = 4
	dH = 65
	E = 2
	dI = 3
	aS = 6
	dJ = 23
	dK = 46
	l = 10
	ae = 9
	dL = 17
	dM = 57
	dN = 75
	dO = 45
	bD = 30
	dP = 22
	dQ = 44
	dR = 74
	if base.B2i32(uint32(d-121403) < uint32(dF))|base.B2i32(uint32(d-121344) < uint32(dG))|(base.B2i32(uint32(d-120782) < uint32(dF))|base.B2i32(uint32(d-120772) < uint32(V)))|(base.B2i32(uint32(d-120746) < uint32(N))|base.B2i32(uint32(d-120714) < uint32(aw))|(base.B2i32(uint32(d-120688) < uint32(N))|base.B2i32(uint32(d-120656) < uint32(aw))))|(base.B2i32(uint32(d-120630) < uint32(N))|base.B2i32(uint32(d-120598) < uint32(aw))|(base.B2i32(uint32(d-120572) < uint32(N))|base.B2i32(uint32(d-120540) < uint32(aw)))|(base.B2i32(uint32(d-120514) < uint32(N))|base.B2i32(uint32(d-120488) < uint32(N))|(base.B2i32(uint32(d-120146) < 340)|base.B2i32(uint32(d-120138) < uint32(O)))))|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120128) < uint32(aR))|(base.B2i32(uint32(d-120123) < uint32(ad))|base.B2i32(uint32(d-120094) < 28))|(base.B2i32(uint32(d-120086) < uint32(O))|base.B2i32(uint32(d-120077) < uint32(V))|(base.B2i32(uint32(d-120071) < uint32(ad))|base.B2i32(uint32(d-120005) < uint32(dH))))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119997) < uint32(O))|(base.B2i32(uint32(d-119982) < 12)|base.B2i32(uint32(d-119977) < uint32(ad)))|(base.B2i32(d == 119970)|base.B2i32(uint32(d-119973) < uint32(E))|(base.B2i32(u == 119966)|base.B2i32(uint32(d-119894) < 71)))))|(base.B2i32(uint32(d-119808) < 85)|base.B2i32(uint32(d-119362) < uint32(dI))|(base.B2i32(uint32(d-119210) < uint32(ad))|base.B2i32(uint32(d-119173) < uint32(O)))|(base.B2i32(uint32(d-119163) < uint32(V))|base.B2i32(uint32(d-119149) < uint32(aS))|(base.B2i32(uint32(d-119141) < uint32(aR))|base.B2i32(uint32(d-118576) < uint32(dJ))))|(base.B2i32(uint32(d-118528) < uint32(dK))|base.B2i32(uint32(d-118000) < uint32(l))|(base.B2i32(uint32(d-113821) < uint32(E))|base.B2i32(uint32(d-113808) < uint32(l)))|(base.B2i32(uint32(d-113792) < uint32(ae))|base.B2i32(uint32(d-113776) < 13)|(base.B2i32(uint32(d-113664) < 107)|base.B2i32(uint32(d-110960) < 396))))|(base.B2i32(A == 110948)|base.B2i32(d == 110933)|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110928) < uint32(dI)))|(base.B2i32(uint32(d-110592) < 291)|base.B2i32(uint32(d-110589) < uint32(E))|(base.B2i32(A == 110576)|base.B2i32(uint32(d-110581) < uint32(O))))|(base.B2i32(uint32(d-101760) < 115)|base.B2i32(uint32(d-101631) < 32)|(base.B2i32(uint32(d-94208) < 7382)|base.B2i32(uint32(d-94192) < uint32(O)))|(base.B2i32(u == 94176)|base.B2i32(uint32(d-94179) < uint32(E))|(base.B2i32(uint32(d-94095) < uint32(dL))|base.B2i32(uint32(d-94031) < uint32(dM)))))))|(base.B2i32(uint32(d-93952) < uint32(dN))|base.B2i32(uint32(d-93883) < uint32(N))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93856) < uint32(N)))|(base.B2i32(uint32(d-93552) < uint32(l))|base.B2i32(uint32(d-93504) < uint32(dO))|(base.B2i32(uint32(d-93053) < 19)|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(A == 92992)|base.B2i32(uint32(d-93008) < uint32(l))|(base.B2i32(uint32(d-92928) < uint32(dG))|base.B2i32(uint32(d-92912) < uint32(aR)))|(base.B2i32(uint32(d-92880) < uint32(bD))|base.B2i32(uint32(d-92864) < uint32(l))|(base.B2i32(uint32(d-92784) < 79)|base.B2i32(uint32(d-92768) < uint32(l)))))|(base.B2i32(uint32(d-92736) < uint32(aw))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < 58)|base.B2i32(uint32(d-82944) < 583))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78912) < uint32(dP))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97)))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922))|(base.B2i32(uint32(d-73552) < 11)|base.B2i32(uint32(d-73534) < uint32(aR))|(base.B2i32(uint32(d-73490) < 41)|base.B2i32(uint32(d-73472) < uint32(dL))))))|(base.B2i32(uint32(d-73440) < uint32(dJ))|base.B2i32(uint32(d-73184) < uint32(l))|(base.B2i32(uint32(d-73136) < uint32(dQ))|base.B2i32(uint32(d-73120) < uint32(l)))|(base.B2i32(u == 73104)|base.B2i32(uint32(d-73107) < uint32(aS))|(base.B2i32(uint32(d-73066) < 37)|base.B2i32(uint32(d-73063) < uint32(E))))|(base.B2i32(uint32(d-73056) < uint32(aS))|base.B2i32(uint32(d-73040) < uint32(l))|(base.B2i32(u == 73020)|base.B2i32(uint32(d-73023) < uint32(ae)))|(base.B2i32(d == 73018)|base.B2i32(uint32(d-72971) < uint32(dQ))|(base.B2i32(u == 72968)|base.B2i32(uint32(d-72960) < uint32(O)))))|(base.B2i32(uint32(d-72873) < 14)|base.B2i32(uint32(d-72850) < uint32(dP))|(base.B2i32(uint32(d-72818) < uint32(bD))|base.B2i32(uint32(d-72784) < uint32(l)))|(base.B2i32(uint32(d-72760) < uint32(ae))|base.B2i32(uint32(d-72714) < uint32(dO))|(base.B2i32(uint32(d-72704) < uint32(ae))|base.B2i32(uint32(d-72688) < uint32(l))))|(base.B2i32(av == 72544)|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|(base.B2i32(d == 72263)|base.B2i32(uint32(d-72272) < uint32(dR))|(base.B2i32(uint32(d-72192) < 63)|base.B2i32(uint32(d-72163) < uint32(E))))))))|(base.B2i32(uint32(d-72154) < uint32(V))|base.B2i32(uint32(d-72106) < uint32(dK))|(base.B2i32(av == 72096)|base.B2i32(uint32(d-72016) < uint32(l)))|(base.B2i32(uint32(d-71995) < uint32(ae))|base.B2i32(uint32(d-71991) < uint32(E))|(base.B2i32(uint32(d-71960) < uint32(bD))|base.B2i32(uint32(d-71957) < uint32(E))))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71948) < uint32(V))|(base.B2i32(uint32(d-71935) < uint32(V))|base.B2i32(uint32(d-71840) < uint32(dR)))|(base.B2i32(uint32(d-71680) < 59)|base.B2i32(uint32(d-71488) < uint32(O))|(base.B2i32(uint32(d-71472) < uint32(l))|base.B2i32(uint32(d-71453) < 15))))|(base.B2i32(uint32(d-71424) < 27)|base.B2i32(uint32(d-71376) < 20)|(base.B2i32(uint32(d-71360) < uint32(l))|base.B2i32(uint32(d-71296) < uint32(dM)))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71248) < uint32(l))|(base.B2i32(uint32(d-71168) < uint32(dH))|base.B2i32(uint32(d-71128) < uint32(aS))))|(base.B2i32(uint32(d-71096) < uint32(ae))|base.B2i32(uint32(d-71040) < 54)|(base.B2i32(d == 70855)|base.B2i32(uint32(d-70864) < uint32(l)))|(base.B2i32(uint32(d-70784) < 70)|base.B2i32(uint32(d-70750) < uint32(ad))|(base.B2i32(uint32(d-70736) < uint32(l))|base.B2i32(uint32(d-70656) < uint32(dN))))))|(base.B2i32(uint32(d-70625) < uint32(E))|base.B2i32(uint32(d-70599) < uint32(ad))|base.B2i32(uint32(d-70604) < uint32(V)))) != 0 {
		goto f
	}
	dS = d - 121461
	if base.B2i32(dS == 0)|base.B2i32(dS == 15) != 0 {
		goto k
	}
	bE = 2
	dT = 10
	aT = 7
	dU = 15
	bF = 31
	dV = 5
	if base.B2i32(uint32(d-126497) < uint32(bE))|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(A == 126464)|base.B2i32(uint32(d-125264) < uint32(dT)))|(base.B2i32(uint32(d-125184) < 76)|base.B2i32(uint32(d-125136) < uint32(aT))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < uint32(dU))))|(base.B2i32(A == 124904)|base.B2i32(uint32(d-124909) < uint32(bE))|(base.B2i32(u == 124670)|base.B2i32(uint32(d-124896) < uint32(aT)))|(base.B2i32(uint32(d-124640) < 22)|base.B2i32(uint32(d-124608) < uint32(bF))|(base.B2i32(uint32(d-124368) < 43)|base.B2i32(uint32(d-124112) < 42))))|(base.B2i32(uint32(d-123584) < 58)|base.B2i32(uint32(d-123536) < uint32(bF))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123200) < uint32(dT)))|(base.B2i32(uint32(d-123184) < 14)|base.B2i32(uint32(d-123136) < 45)|(base.B2i32(d == 123023)|base.B2i32(uint32(d-122928) < 62)))|(base.B2i32(uint32(d-122918) < uint32(dV))|base.B2i32(uint32(d-122915) < uint32(bE))|(base.B2i32(uint32(d-122907) < uint32(aT))|base.B2i32(uint32(d-122888) < 17))|(base.B2i32(uint32(d-122880) < uint32(aT))|base.B2i32(uint32(d-122661) < 6)|(base.B2i32(uint32(d-122624) < uint32(bF))|base.B2i32(uint32(d-121499) < uint32(dV))))))|base.B2i32(uint32(d-121505) < uint32(dU)) != 0 {
		goto f
	}
	switch d - 126500 {
	case 0, 3:
		goto k
	default:
	}
	if base.B2i32(A == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto f
	}
	dW = d - 126521
	if base.B2i32(uint32(dW) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(dW))%64)))&1) != 0 {
		goto k
	}
	dX = 10
	dY = 17
	dZ = 4
	if base.B2i32(uint32(d-201552) < 8490)|base.B2i32(uint32(d-196608) < 4939)|(base.B2i32(uint32(d-194560) < 542)|base.B2i32(uint32(d-191472) < 622))|(base.B2i32(uint32(d-183984) < 7473)|base.B2i32(uint32(d-178208) < 5774)|(base.B2i32(uint32(d-173824) < 4382)|base.B2i32(uint32(d-131072) < 42720)))|(base.B2i32(uint32(d-130032) < uint32(dX))|base.B2i32(uint32(d-126635) < uint32(dY))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3))|(base.B2i32(uint32(d-126603) < uint32(dY))|base.B2i32(uint32(d-126592) < uint32(dX))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(dZ)))))|(base.B2i32(A == 126580)|base.B2i32(uint32(d-126572) < 7)|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(dZ)))) != 0 {
		goto f
	}
	if uint32(d-126561) < 2 {
		goto k
	}
	bG = base.B2i32(uint32(d-917760) < 240)
E:
	if bG == 0 {
		s = r
		goto d
	}
	gJ = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	bI = gJ
	goto z
f:
	bG = 1
	goto E
k:
	bG = 1
	goto E
ab:
	gK = int32(*(*uint8)(unsafe.Add(e, uint32(aP)+uint32(_consts[35]))))
	bH = 6
	gL = int32(*(*uint8)(unsafe.Add(e, uint32(gK<<(uint(bH)%32)|bx)+uint32(_consts[36]))))
	gM = int32(*(*uint8)(unsafe.Add(e, uint32(gL*bH)+uint32(_consts[37]))))
	if gM&bH != 0 {
		bI = y
		goto z
	}
	s = r
	goto d
F:
	gy = l0 - 184
	jZ = int32(*(*uint8)(unsafe.Add(e, uint32(gy))))
	j0 = jZ | 4
	*(*uint8)(unsafe.Add(e, uint32(gy))) = uint8(j0)
	bh = 0
	goto t
G:
	if bg == 0 {
		goto F
	}
	aH = l0 - 948
	jQ = int32(*(*uint8)(unsafe.Add(e, uint32(aH)+764)))
	jR = jQ | 2
	*(*uint8)(unsafe.Add(e, uint32(aH)+764)) = uint8(jR)
	cA = 1
	jS = *(*int32)(unsafe.Add(e, uint32(aH)+752))
	gv = (jS + cA) & 3
	*(*int32)(unsafe.Add(e, uint32(aH)+752)) = gv
	ap = aH + gv<<5 + 624
	gz = base.I64_extend_i32_u(l1)
	if l4 != 0 {
		goto au
	}
	gx = 17
	*(*uint8)(unsafe.Add(e, uint32(ap))) = uint8(gx)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gx)
	jW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jX = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	jY = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	*(*int32)(unsafe.Add(e, uint32(ap)+16)) = bg
	*(*int64)(unsafe.Add(e, uint32(ap)+4)) = base.I64_extend_i32_u(jW+(jY-jX))<<32 | gz
	bh = cA
	goto t
ac:
	d2 = 0
	gP = m.G0
	x = gP - 16
	m.G0 = x
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = d2
	gQ = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = l2
	gR = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(l2) < uint32(gR) {
		goto av
	}
aw:
	gd = l0 - 184
	hE = int32(*(*uint8)(unsafe.Add(e, uint32(gd))))
	ge = 1
	hF = hE | ge
	*(*uint8)(unsafe.Add(e, uint32(gd))) = uint8(hF)
	cu = ge
H:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = gQ
	m.G0 = x + 16
	if cu == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	hH = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	hI = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	hJ = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	m.StepsLeft = h - 1
	hK = Fn3179(m, hG, hH, hI, hJ)
	e = m.M
	h = m.StepsLeft
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = 0
	bg = hK
	goto G
av:
	j = l0 + 8
	n = l0 + 4
	bJ = l2
	bK = d2
ax:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = bJ + 1
	F = int32(*(*int8)(unsafe.Add(e, uint32(bJ))))
	if 0 <= F {
		goto ay
	}
	eQ = 0
	bZ = F & 255
	eR = F & 224
	if eR == 192 {
		goto az
	}
	if bZ&240 == 224 {
		goto aA
	}
	if bZ&248 != 240 {
		goto aB
	}
	ai = 3
	b0 = 65536
	b1 = 1
	b2 = 7
I:
	g5 = *(*int32)(unsafe.Add(e, uint32(n)+96))
	R = *(*int32)(unsafe.Add(e, uint32(n)+100))
	eS = g5 - R
	if uint32(ai) <= uint32(eS) {
		goto aC
	}
	b4 = 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = R - b4
	m.StepsLeft = h - 1
	Fn3299(m, n, F, (eS+b4)&255, ai+b4)
	e = m.M
	h = m.StepsLeft
	ak = 0
q:
	if ak == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(e, uint32(x)+4))
	if 65536 <= uint32(b) {
		goto aD
	}
	if 128 <= uint32(b) {
		goto aE
	}
	ha = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[34]))))
	if ha != 1 {
		goto i
	}
	I = b
r:
	fB = I - 1114112
	if uint32(fB) <= 4293918719 {
		goto aF
	}
	he = int32(uint32(I)>>10) - 10304
	*(*uint16)(unsafe.Add(e, uint32(x)+14)) = uint16(he)
	fC = I&1023 | -9216
	fD = x + 12
aG:
	*(*uint16)(unsafe.Add(e, uint32(fD))) = uint16(fC)
	fE = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	hf = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if fE == hf {
		goto aH
	}
	fT = fE
aI:
	ho = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	fU = 1
	hp = int32(*(*uint16)(unsafe.Add(e, uint32(x)+14)))
	*(*uint16)(unsafe.Add(e, uint32(ho+fT<<(uint(fU)%32)))) = uint16(hp)
	hq = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	bd = hq + fU
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = bd
	if uint32(fB) < 4293918720 {
		gb = bd
		goto aJ
	}
	hr = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if hr == bd {
		goto aK
	}
	f9 = bd
aL:
	hA = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	hB = int32(*(*uint16)(unsafe.Add(e, uint32(x)+12)))
	*(*uint16)(unsafe.Add(e, uint32(hA+f9<<1))) = uint16(hB)
aM:
	hC = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	ga = hC + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = ga
	gb = ga
aJ:
	gc = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	hD = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(gc) < uint32(hD) {
		bJ = gc
		bK = gb
		goto ax
	}
	goto aw
s:
	cu = 0
	goto H
i:
	cu = 1
	goto H
aN:
	ba = 6
	hb = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(a)>>(uint(ba)%32)))+uint32(_consts[35]))))
	hc = int32(*(*uint8)(unsafe.Add(e, uint32(a&63|hb<<(uint(ba)%32))+uint32(_consts[36]))))
	hd = int32(*(*uint8)(unsafe.Add(e, uint32(hc*ba)+uint32(_consts[37]))))
	if hd&ba != 0 {
		I = a
		goto r
	}
	goto i
ay:
	if F != 35 {
		goto aO
	}
aP:
	gT = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if gT == bK {
		goto aQ
	}
	eh = bK
aR:
	g2 = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	*(*uint16)(unsafe.Add(e, uint32(g2+eh<<1))) = uint16(F)
	goto aM
aS:
	if F != 92 {
		goto i
	}
	m.StepsLeft = h - 1
	g3 = Fn11129(m, n, x+8, 952, 188)
	e = m.M
	h = m.StepsLeft
	if g3 == 0 {
		goto i
	}
	a = *(*int32)(unsafe.Add(e, uint32(x)+8))
	if 65536 <= uint32(a) {
		goto aT
	}
	if 127 < uint32(a) {
		goto aN
	}
	g4 = int32(*(*uint8)(unsafe.Add(e, uint32(a)+uint32(_consts[34]))))
	if g4 != 0 {
		I = a
		goto r
	}
	goto i
aO:
	gS = int32(*(*uint8)(unsafe.Add(e, uint32(F)+uint32(_consts[34]))))
	if gS&1 == 0 {
		goto aS
	}
	goto aP
aQ:
	ax = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if ax == l0+24 {
		goto aU
	}
	aW = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if aW == 0 {
		goto aV
	}
	if 536870911 < uint32(aW) {
		goto aW
	}
	aX = 1
	d3 = aW << 2
	af = aW<<(uint(aX)%32) | base.B2i32(uint32(aX) < uint32(aX<<(uint(0-base.I32_clz(d3-aX))%32)-d3))
J:
	if l0+24 == ax {
		goto aX
	}
	ea = 1
	eb = af << (uint(ea) % 32)
	m.StepsLeft = h - 1
	ec = Fn1064(m, ax, eb)
	e = m.M
	h = m.StepsLeft
	if ec != 0 {
		ef = ec
		goto K
	}
	bP = *(*int32)(unsafe.Add(e, uint32(j)))
	if bP&1 == 0 {
		goto aY
	}
	ed = bP & -2
	g0 = *(*int32)(unsafe.Add(e, uint32(ed)+112))
	m.StepsLeft = h - 1
	ee = Fn5610(m, g0, 2, eb, ax, ed)
	e = m.M
	h = m.StepsLeft
	if ee != 0 {
		ef = ee
		goto K
	}
	W = 0
n:
	if W == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	eh = g1
	goto aR
aW:
	bL = *(*int32)(unsafe.Add(e, uint32(j)))
	if bL&1 != 0 {
		goto aZ
	}
	gU = 1
	*(*uint8)(unsafe.Add(e, uint32(bL)+74)) = uint8(gU)
	W = 0
	goto n
aU:
	af = 64
	goto J
aV:
	af = 1
	goto J
aZ:
	m.StepsLeft = h - 1
	Fn6732(m, bL&-2)
	e = m.M
	h = m.StepsLeft
	W = 0
	goto n
L:
	W = eg
	goto n
aX:
	d4 = af << 1
	m.StepsLeft = h - 1
	d5 = Fn1061(m, d4)
	e = m.M
	h = m.StepsLeft
	if d5 == 0 {
		goto a0
	}
	d8 = ax
	bO = d5
a1:
	gY = *(*int32)(unsafe.Add(e, uint32(j)+8))
	d9 = gY << 1
	if d9 != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = bO
	W = 1
	goto n
a0:
	bM = *(*int32)(unsafe.Add(e, uint32(j)))
	if bM&1 == 0 {
		goto a4
	}
	d6 = bM & -2
	gW = *(*int32)(unsafe.Add(e, uint32(d6)+112))
	bN = 0
	m.StepsLeft = h - 1
	d7 = Fn5610(m, gW, bN, d4, bN, d6)
	e = m.M
	h = m.StepsLeft
	if d7 == bN {
		eg = 0
		goto L
	}
	gX = *(*int32)(unsafe.Add(e, uint32(j)+4))
	d8 = gX
	bO = d7
	goto a1
a4:
	gV = 1
	*(*uint8)(unsafe.Add(e, uint32(bM)+73)) = uint8(gV)
	W = 0
	goto n
a2:
	base.MemoryCopy(m, bO, d8, d9)
	goto a3
K:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = ef
	eg = ea
	goto L
aY:
	gZ = 1
	*(*uint8)(unsafe.Add(e, uint32(bP)+73)) = uint8(gZ)
	W = 0
	goto n
aT:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto g
	}
	v = a & -2
	if base.B2i32(v == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto g
	}
	B = a & -4
	ay = 10
	bQ = 4
	ei = 18
	ej = 23
	ek = 22
	if base.B2i32(B == 70400)|base.B2i32(uint32(a-70384) < uint32(ay))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(ay)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(bQ))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(bQ))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(ei)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(bQ))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(B == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(ay))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(ay))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(ej))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(ek))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(v == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(ej))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(ay))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(ei)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(ek))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto g
	}
	az = a & -8
	aY = 29
	el = 3
	bR = 2
	bS = 26
	em = 22
	en = 19
	eo = 23
	ep = 6
	eq = 52
	er = 7
	bT = 15
	es = 11
	bU = 36
	et = 30
	if base.B2i32(az == 68288)|base.B2i32(uint32(a-68224) < uint32(aY))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(aY)))|(base.B2i32(uint32(a-68152) < uint32(el))|base.B2i32(uint32(a-68121) < uint32(aY))|(base.B2i32(uint32(a-68117) < uint32(el))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(B == 68096)|base.B2i32(uint32(a-68101) < uint32(bR))|(base.B2i32(v == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(bS))|base.B2i32(uint32(a-67872) < uint32(bS))|(base.B2i32(v == 67828)|base.B2i32(uint32(a-67840) < uint32(em)))))|(base.B2i32(uint32(a-67808) < uint32(en))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(eo))|base.B2i32(uint32(a-67647) < uint32(eo)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(bR))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(ep))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(ep)))|(base.B2i32(az == 67424)|base.B2i32(uint32(a-67392) < uint32(em))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(eq))))))|(base.B2i32(uint32(a-67003) < uint32(bR))|base.B2i32(uint32(a-66995) < uint32(er))|(base.B2i32(uint32(a-66979) < uint32(bT))|base.B2i32(uint32(a-66967) < uint32(es)))|(base.B2i32(v == 66964)|base.B2i32(uint32(a-66956) < uint32(er))|(base.B2i32(uint32(a-66940) < uint32(bT))|base.B2i32(uint32(a-66928) < uint32(es))))|(base.B2i32(uint32(a-66864) < uint32(eq))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(bU))|base.B2i32(uint32(a-66736) < uint32(bU)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(az == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(bU))|base.B2i32(uint32(a-66432) < uint32(et))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(et)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(aY))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(v == 65596)|base.B2i32(uint32(a-65599) < uint32(bT))|(base.B2i32(uint32(a-65576) < uint32(en))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(bS)) != 0 {
		goto g
	}
	switch a - 70480 {
	case 0, 7:
		goto l
	default:
	}
	if uint32(a-70528) < 10 {
		goto g
	}
	eu = a - 70493
	if base.B2i32(uint32(eu) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(eu))%64)))&1) != 0 {
		goto l
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto g
	}
	switch a - 70594 {
	case 0, 3:
		goto l
	default:
	}
	ev = 50
	ew = 55
	X = 8
	P = 25
	aA = 31
	Q = 7
	aZ = 5
	ag = 4
	ex = 65
	G = 2
	ey = 3
	a0 = 6
	ez = 23
	eA = 46
	o = 10
	ah = 9
	eB = 17
	eC = 57
	eD = 75
	eE = 45
	bV = 30
	eF = 22
	eG = 44
	eH = 74
	if base.B2i32(uint32(a-121403) < uint32(ev))|base.B2i32(uint32(a-121344) < uint32(ew))|(base.B2i32(uint32(a-120782) < uint32(ev))|base.B2i32(uint32(a-120772) < uint32(X)))|(base.B2i32(uint32(a-120746) < uint32(P))|base.B2i32(uint32(a-120714) < uint32(aA))|(base.B2i32(uint32(a-120688) < uint32(P))|base.B2i32(uint32(a-120656) < uint32(aA))))|(base.B2i32(uint32(a-120630) < uint32(P))|base.B2i32(uint32(a-120598) < uint32(aA))|(base.B2i32(uint32(a-120572) < uint32(P))|base.B2i32(uint32(a-120540) < uint32(aA)))|(base.B2i32(uint32(a-120514) < uint32(P))|base.B2i32(uint32(a-120488) < uint32(P))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(Q)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(aZ))|(base.B2i32(uint32(a-120123) < uint32(ag))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(Q))|base.B2i32(uint32(a-120077) < uint32(X))|(base.B2i32(uint32(a-120071) < uint32(ag))|base.B2i32(uint32(a-120005) < uint32(ex))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(Q))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(ag)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(G))|(base.B2i32(v == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(ey))|(base.B2i32(uint32(a-119210) < uint32(ag))|base.B2i32(uint32(a-119173) < uint32(Q)))|(base.B2i32(uint32(a-119163) < uint32(X))|base.B2i32(uint32(a-119149) < uint32(a0))|(base.B2i32(uint32(a-119141) < uint32(aZ))|base.B2i32(uint32(a-118576) < uint32(ez))))|(base.B2i32(uint32(a-118528) < uint32(eA))|base.B2i32(uint32(a-118000) < uint32(o))|(base.B2i32(uint32(a-113821) < uint32(G))|base.B2i32(uint32(a-113808) < uint32(o)))|(base.B2i32(uint32(a-113792) < uint32(ah))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(B == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(ey)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(G))|(base.B2i32(B == 110576)|base.B2i32(uint32(a-110581) < uint32(Q))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(Q)))|(base.B2i32(v == 94176)|base.B2i32(uint32(a-94179) < uint32(G))|(base.B2i32(uint32(a-94095) < uint32(eB))|base.B2i32(uint32(a-94031) < uint32(eC)))))))|(base.B2i32(uint32(a-93952) < uint32(eD))|base.B2i32(uint32(a-93883) < uint32(P))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(P)))|(base.B2i32(uint32(a-93552) < uint32(o))|base.B2i32(uint32(a-93504) < uint32(eE))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(B == 92992)|base.B2i32(uint32(a-93008) < uint32(o))|(base.B2i32(uint32(a-92928) < uint32(ew))|base.B2i32(uint32(a-92912) < uint32(aZ)))|(base.B2i32(uint32(a-92880) < uint32(bV))|base.B2i32(uint32(a-92864) < uint32(o))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(o)))))|(base.B2i32(uint32(a-92736) < uint32(aA))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(eF))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(aZ))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(eB))))))|(base.B2i32(uint32(a-73440) < uint32(ez))|base.B2i32(uint32(a-73184) < uint32(o))|(base.B2i32(uint32(a-73136) < uint32(eG))|base.B2i32(uint32(a-73120) < uint32(o)))|(base.B2i32(v == 73104)|base.B2i32(uint32(a-73107) < uint32(a0))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(G))))|(base.B2i32(uint32(a-73056) < uint32(a0))|base.B2i32(uint32(a-73040) < uint32(o))|(base.B2i32(v == 73020)|base.B2i32(uint32(a-73023) < uint32(ah)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(eG))|(base.B2i32(v == 72968)|base.B2i32(uint32(a-72960) < uint32(Q)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(eF))|(base.B2i32(uint32(a-72818) < uint32(bV))|base.B2i32(uint32(a-72784) < uint32(o)))|(base.B2i32(uint32(a-72760) < uint32(ah))|base.B2i32(uint32(a-72714) < uint32(eE))|(base.B2i32(uint32(a-72704) < uint32(ah))|base.B2i32(uint32(a-72688) < uint32(o))))|(base.B2i32(az == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(eH))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(G))))))))|(base.B2i32(uint32(a-72154) < uint32(X))|base.B2i32(uint32(a-72106) < uint32(eA))|(base.B2i32(az == 72096)|base.B2i32(uint32(a-72016) < uint32(o)))|(base.B2i32(uint32(a-71995) < uint32(ah))|base.B2i32(uint32(a-71991) < uint32(G))|(base.B2i32(uint32(a-71960) < uint32(bV))|base.B2i32(uint32(a-71957) < uint32(G))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(X))|(base.B2i32(uint32(a-71935) < uint32(X))|base.B2i32(uint32(a-71840) < uint32(eH)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(Q))|(base.B2i32(uint32(a-71472) < uint32(o))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(o))|base.B2i32(uint32(a-71296) < uint32(eC)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(o))|(base.B2i32(uint32(a-71168) < uint32(ex))|base.B2i32(uint32(a-71128) < uint32(a0))))|(base.B2i32(uint32(a-71096) < uint32(ah))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(o)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(ag))|(base.B2i32(uint32(a-70736) < uint32(o))|base.B2i32(uint32(a-70656) < uint32(eD))))))|(base.B2i32(uint32(a-70625) < uint32(G))|base.B2i32(uint32(a-70599) < uint32(ag))|base.B2i32(uint32(a-70604) < uint32(X)))) != 0 {
		goto g
	}
	eI = a - 121461
	if base.B2i32(eI == 0)|base.B2i32(eI == 15) != 0 {
		goto l
	}
	bW = 2
	eJ = 10
	a1 = 7
	eK = 15
	bX = 31
	eL = 5
	if base.B2i32(uint32(a-126497) < uint32(bW))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(B == 126464)|base.B2i32(uint32(a-125264) < uint32(eJ)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(a1))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(eK))))|(base.B2i32(B == 124904)|base.B2i32(uint32(a-124909) < uint32(bW))|(base.B2i32(v == 124670)|base.B2i32(uint32(a-124896) < uint32(a1)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(bX))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(bX))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(eJ)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(eL))|base.B2i32(uint32(a-122915) < uint32(bW))|(base.B2i32(uint32(a-122907) < uint32(a1))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(a1))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(bX))|base.B2i32(uint32(a-121499) < uint32(eL))))))|base.B2i32(uint32(a-121505) < uint32(eK)) != 0 {
		goto g
	}
	switch a - 126500 {
	case 0, 3:
		goto l
	default:
	}
	if base.B2i32(B == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto g
	}
	eM = a - 126521
	if base.B2i32(uint32(eM) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eM))%64)))&1) != 0 {
		goto l
	}
	eN = 10
	eO = 17
	eP = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(eN))|base.B2i32(uint32(a-126635) < uint32(eO))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(eO))|base.B2i32(uint32(a-126592) < uint32(eN))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(eP)))))|(base.B2i32(B == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(eP)))) != 0 {
		goto g
	}
	if uint32(a-126561) < 2 {
		goto l
	}
	bY = base.B2i32(uint32(a-917760) < 240)
M:
	if bY != 0 {
		I = a
		goto r
	}
	goto i
g:
	bY = 1
	goto M
l:
	bY = 1
	goto M
aB:
	g6 = *(*int32)(unsafe.Add(e, uint32(n)+100))
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = g6 - 1
	m.StepsLeft = h - 1
	Fn3298(m, n, F)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
az:
	ai = 1
	b0 = 128
	b1 = eQ
	b2 = 31
	goto I
aA:
	ai = 2
	b0 = 2048
	b1 = eQ
	b2 = 15
	goto I
v:
	if base.B2i32(a3&32736 != 864)&base.B2i32(uint32(ca) <= 1114111) == 0 {
		goto a5
	}
	if uint32(aj) < uint32(b0) {
		goto a6
	}
	*(*int32)(unsafe.Add(e, uint32(x+4))) = aj
	ak = 1
	goto q
a7:
	eZ = b7 << 6
	a3 = b7
	aj = eZ | eY&63
	a4 = b8
	ca = eZ
	goto v
w:
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b9 - a2
	m.StepsLeft = h - 1
	Fn3300(m, n, a2)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
a8:
	eU = bZ & b2
	eV = eU << 6
	b5 = eV | eT&63
	if eR == 192 {
		goto a9
	}
	b6 = R + 2
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b6
	eW = int32(*(*int8)(unsafe.Add(e, uint32(R)+1)))
	if -65 < eW {
		b9 = b6
		a2 = 3
		goto w
	}
	eX = b5 << 6
	b7 = eX | eW&63
	if b1 == 0 {
		goto ba
	}
	b8 = R + 3
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b8
	eY = int32(*(*int8)(unsafe.Add(e, uint32(R)+2)))
	if eY <= -65 {
		goto a7
	}
	b9 = b8
	a2 = 4
	goto w
aC:
	b3 = R + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b3
	eT = int32(*(*int8)(unsafe.Add(e, uint32(R))))
	if eT < -64 {
		goto a8
	}
	b9 = b3
	a2 = 2
	goto w
a9:
	a3 = eU
	aj = b5
	a4 = b3
	ca = eV
	goto v
ba:
	a3 = b5
	aj = b7
	a4 = b6
	ca = eX
	goto v
a5:
	e0 = ai + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = a4 - e0
	if a3&131040 == 864 {
		goto bb
	}
	e1 = 8561246
bc:
	m.StepsLeft = h - 1
	Fn3301(m, n, aj, e0, e1)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
bb:
	e1 = 8502864
	goto bc
a6:
	e2 = ai + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = a4 - e2
	m.StepsLeft = h - 1
	Fn3301(m, n, aj, e2, 8477703)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
aD:
	if base.B2i32(uint32(b-70475) < 3)|base.B2i32(uint32(b-70471) < 2)|(base.B2i32(uint32(b-70459) < 10)|base.B2i32(uint32(b-70453) < 5)) != 0 {
		goto h
	}
	w = b & -2
	if base.B2i32(w == 70450)|base.B2i32(uint32(b-70442) < 7)|(base.B2i32(uint32(b-70419) < 22)|base.B2i32(uint32(b-70415) < 2))|base.B2i32(uint32(b-70405) < 8) != 0 {
		goto h
	}
	C = b & -4
	aB = 10
	cb = 4
	e3 = 18
	e4 = 23
	e5 = 22
	if base.B2i32(C == 70400)|base.B2i32(uint32(b-70384) < uint32(aB))|(base.B2i32(uint32(b-70320) < 59)|base.B2i32(uint32(b-70303) < uint32(aB)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < uint32(cb))|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < 7)))|(base.B2i32(uint32(b-70206) < uint32(cb))|base.B2i32(uint32(b-70163) < 37)|(base.B2i32(b == 70108)|base.B2i32(uint32(b-70144) < uint32(e3)))|(base.B2i32(uint32(b-70094) < 13)|base.B2i32(uint32(b-70089) < uint32(cb))|(base.B2i32(b == 70006)|base.B2i32(uint32(b-70016) < 69))))|(base.B2i32(C == 69956)|base.B2i32(uint32(b-69968) < 36)|(base.B2i32(uint32(b-69942) < uint32(aB))|base.B2i32(uint32(b-69888) < 53))|(base.B2i32(uint32(b-69872) < uint32(aB))|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69826)|base.B2i32(uint32(b-69759) < 60)))|(base.B2i32(uint32(b-69734) < 16)|base.B2i32(uint32(b-69632) < 71)|(base.B2i32(uint32(b-69600) < uint32(e4))|base.B2i32(uint32(b-69552) < 21))|(base.B2i32(uint32(b-69488) < uint32(e5))|base.B2i32(uint32(b-69424) < 33)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69370) < 35)))))|(base.B2i32(w == 69296)|base.B2i32(uint32(b-69314) < 6)|(base.B2i32(uint32(b-69291) < 2)|base.B2i32(uint32(b-69248) < 42))|(base.B2i32(uint32(b-68975) < uint32(e4))|base.B2i32(uint32(b-68969) < 5)|(base.B2i32(uint32(b-68928) < 38)|base.B2i32(uint32(b-68912) < uint32(aB))))|(base.B2i32(uint32(b-68864) < 40)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < uint32(e3)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < uint32(e5))|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < 30))))) != 0 {
		goto h
	}
	aC = b & -8
	a5 = 29
	e6 = 3
	cc = 2
	cd = 26
	e7 = 22
	e8 = 19
	e9 = 23
	fa = 6
	fb = 52
	fc = 7
	ce = 15
	fd = 11
	cf = 36
	fe = 30
	if base.B2i32(aC == 68288)|base.B2i32(uint32(b-68224) < uint32(a5))|(base.B2i32(b == 68159)|base.B2i32(uint32(b-68192) < uint32(a5)))|(base.B2i32(uint32(b-68152) < uint32(e6))|base.B2i32(uint32(b-68121) < uint32(a5))|(base.B2i32(uint32(b-68117) < uint32(e6))|base.B2i32(uint32(b-68108) < 8)))|(base.B2i32(C == 68096)|base.B2i32(uint32(b-68101) < uint32(cc))|(base.B2i32(w == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(cd))|base.B2i32(uint32(b-67872) < uint32(cd))|(base.B2i32(w == 67828)|base.B2i32(uint32(b-67840) < uint32(e7)))))|(base.B2i32(uint32(b-67808) < uint32(e8))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(e9))|base.B2i32(uint32(b-67647) < uint32(e9)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(cc))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44)))|(base.B2i32(uint32(b-67584) < uint32(fa))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(fa)))|(base.B2i32(aC == 67424)|base.B2i32(uint32(b-67392) < uint32(e7))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(fb))))))|(base.B2i32(uint32(b-67003) < uint32(cc))|base.B2i32(uint32(b-66995) < uint32(fc))|(base.B2i32(uint32(b-66979) < uint32(ce))|base.B2i32(uint32(b-66967) < uint32(fd)))|(base.B2i32(w == 66964)|base.B2i32(uint32(b-66956) < uint32(fc))|(base.B2i32(uint32(b-66940) < uint32(ce))|base.B2i32(uint32(b-66928) < uint32(fd))))|(base.B2i32(uint32(b-66864) < uint32(fb))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(cf))|base.B2i32(uint32(b-66736) < uint32(cf)))|(base.B2i32(uint32(b-66720) < 10)|base.B2i32(uint32(b-66560) < 158)|(base.B2i32(aC == 66504)|base.B2i32(uint32(b-66513) < 5))))|(base.B2i32(uint32(b-66464) < uint32(cf))|base.B2i32(uint32(b-66432) < uint32(fe))|(base.B2i32(uint32(b-66384) < 43)|base.B2i32(uint32(b-66349) < uint32(fe)))|(base.B2i32(b&-32 == 66304)|base.B2i32(b == 66272)|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < uint32(a5))))|(base.B2i32(b == 66045)|base.B2i32(uint32(b-65856) < 53)|(base.B2i32(uint32(b-65664) < 123)|base.B2i32(uint32(b-65616) < 14))|(base.B2i32(w == 65596)|base.B2i32(uint32(b-65599) < uint32(ce))|(base.B2i32(uint32(b-65576) < uint32(e8))|base.B2i32(uint32(b-65536) < 12))))))|base.B2i32(uint32(b-65549) < uint32(cd)) != 0 {
		goto h
	}
	switch b - 70480 {
	case 0, 7:
		goto m
	default:
	}
	if uint32(b-70528) < 10 {
		goto h
	}
	ff = b - 70493
	if base.B2i32(uint32(ff) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(ff))%64)))&1) != 0 {
		goto m
	}
	if base.B2i32(uint32(b-70544) < 38)|base.B2i32(uint32(b-70583) < 10) != 0 {
		goto h
	}
	switch b - 70594 {
	case 0, 3:
		goto m
	default:
	}
	fg = 50
	fh = 55
	Y = 8
	S = 25
	aD = 31
	T = 7
	a6 = 5
	al = 4
	fi = 65
	H = 2
	fj = 3
	a7 = 6
	fk = 23
	fl = 46
	p = 10
	am = 9
	fm = 17
	fn = 57
	fo = 75
	fp = 45
	cg = 30
	fq = 22
	fr = 44
	fs = 74
	if base.B2i32(uint32(b-121403) < uint32(fg))|base.B2i32(uint32(b-121344) < uint32(fh))|(base.B2i32(uint32(b-120782) < uint32(fg))|base.B2i32(uint32(b-120772) < uint32(Y)))|(base.B2i32(uint32(b-120746) < uint32(S))|base.B2i32(uint32(b-120714) < uint32(aD))|(base.B2i32(uint32(b-120688) < uint32(S))|base.B2i32(uint32(b-120656) < uint32(aD))))|(base.B2i32(uint32(b-120630) < uint32(S))|base.B2i32(uint32(b-120598) < uint32(aD))|(base.B2i32(uint32(b-120572) < uint32(S))|base.B2i32(uint32(b-120540) < uint32(aD)))|(base.B2i32(uint32(b-120514) < uint32(S))|base.B2i32(uint32(b-120488) < uint32(S))|(base.B2i32(uint32(b-120146) < 340)|base.B2i32(uint32(b-120138) < uint32(T)))))|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120128) < uint32(a6))|(base.B2i32(uint32(b-120123) < uint32(al))|base.B2i32(uint32(b-120094) < 28))|(base.B2i32(uint32(b-120086) < uint32(T))|base.B2i32(uint32(b-120077) < uint32(Y))|(base.B2i32(uint32(b-120071) < uint32(al))|base.B2i32(uint32(b-120005) < uint32(fi))))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119997) < uint32(T))|(base.B2i32(uint32(b-119982) < 12)|base.B2i32(uint32(b-119977) < uint32(al)))|(base.B2i32(b == 119970)|base.B2i32(uint32(b-119973) < uint32(H))|(base.B2i32(w == 119966)|base.B2i32(uint32(b-119894) < 71)))))|(base.B2i32(uint32(b-119808) < 85)|base.B2i32(uint32(b-119362) < uint32(fj))|(base.B2i32(uint32(b-119210) < uint32(al))|base.B2i32(uint32(b-119173) < uint32(T)))|(base.B2i32(uint32(b-119163) < uint32(Y))|base.B2i32(uint32(b-119149) < uint32(a7))|(base.B2i32(uint32(b-119141) < uint32(a6))|base.B2i32(uint32(b-118576) < uint32(fk))))|(base.B2i32(uint32(b-118528) < uint32(fl))|base.B2i32(uint32(b-118000) < uint32(p))|(base.B2i32(uint32(b-113821) < uint32(H))|base.B2i32(uint32(b-113808) < uint32(p)))|(base.B2i32(uint32(b-113792) < uint32(am))|base.B2i32(uint32(b-113776) < 13)|(base.B2i32(uint32(b-113664) < 107)|base.B2i32(uint32(b-110960) < 396))))|(base.B2i32(C == 110948)|base.B2i32(b == 110933)|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110928) < uint32(fj)))|(base.B2i32(uint32(b-110592) < 291)|base.B2i32(uint32(b-110589) < uint32(H))|(base.B2i32(C == 110576)|base.B2i32(uint32(b-110581) < uint32(T))))|(base.B2i32(uint32(b-101760) < 115)|base.B2i32(uint32(b-101631) < 32)|(base.B2i32(uint32(b-94208) < 7382)|base.B2i32(uint32(b-94192) < uint32(T)))|(base.B2i32(w == 94176)|base.B2i32(uint32(b-94179) < uint32(H))|(base.B2i32(uint32(b-94095) < uint32(fm))|base.B2i32(uint32(b-94031) < uint32(fn)))))))|(base.B2i32(uint32(b-93952) < uint32(fo))|base.B2i32(uint32(b-93883) < uint32(S))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93856) < uint32(S)))|(base.B2i32(uint32(b-93552) < uint32(p))|base.B2i32(uint32(b-93504) < uint32(fp))|(base.B2i32(uint32(b-93053) < 19)|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(C == 92992)|base.B2i32(uint32(b-93008) < uint32(p))|(base.B2i32(uint32(b-92928) < uint32(fh))|base.B2i32(uint32(b-92912) < uint32(a6)))|(base.B2i32(uint32(b-92880) < uint32(cg))|base.B2i32(uint32(b-92864) < uint32(p))|(base.B2i32(uint32(b-92784) < 79)|base.B2i32(uint32(b-92768) < uint32(p)))))|(base.B2i32(uint32(b-92736) < uint32(aD))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < 58)|base.B2i32(uint32(b-82944) < 583))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78912) < uint32(fq))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97)))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922))|(base.B2i32(uint32(b-73552) < 11)|base.B2i32(uint32(b-73534) < uint32(a6))|(base.B2i32(uint32(b-73490) < 41)|base.B2i32(uint32(b-73472) < uint32(fm))))))|(base.B2i32(uint32(b-73440) < uint32(fk))|base.B2i32(uint32(b-73184) < uint32(p))|(base.B2i32(uint32(b-73136) < uint32(fr))|base.B2i32(uint32(b-73120) < uint32(p)))|(base.B2i32(w == 73104)|base.B2i32(uint32(b-73107) < uint32(a7))|(base.B2i32(uint32(b-73066) < 37)|base.B2i32(uint32(b-73063) < uint32(H))))|(base.B2i32(uint32(b-73056) < uint32(a7))|base.B2i32(uint32(b-73040) < uint32(p))|(base.B2i32(w == 73020)|base.B2i32(uint32(b-73023) < uint32(am)))|(base.B2i32(b == 73018)|base.B2i32(uint32(b-72971) < uint32(fr))|(base.B2i32(w == 72968)|base.B2i32(uint32(b-72960) < uint32(T)))))|(base.B2i32(uint32(b-72873) < 14)|base.B2i32(uint32(b-72850) < uint32(fq))|(base.B2i32(uint32(b-72818) < uint32(cg))|base.B2i32(uint32(b-72784) < uint32(p)))|(base.B2i32(uint32(b-72760) < uint32(am))|base.B2i32(uint32(b-72714) < uint32(fp))|(base.B2i32(uint32(b-72704) < uint32(am))|base.B2i32(uint32(b-72688) < uint32(p))))|(base.B2i32(aC == 72544)|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|(base.B2i32(b == 72263)|base.B2i32(uint32(b-72272) < uint32(fs))|(base.B2i32(uint32(b-72192) < 63)|base.B2i32(uint32(b-72163) < uint32(H))))))))|(base.B2i32(uint32(b-72154) < uint32(Y))|base.B2i32(uint32(b-72106) < uint32(fl))|(base.B2i32(aC == 72096)|base.B2i32(uint32(b-72016) < uint32(p)))|(base.B2i32(uint32(b-71995) < uint32(am))|base.B2i32(uint32(b-71991) < uint32(H))|(base.B2i32(uint32(b-71960) < uint32(cg))|base.B2i32(uint32(b-71957) < uint32(H))))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71948) < uint32(Y))|(base.B2i32(uint32(b-71935) < uint32(Y))|base.B2i32(uint32(b-71840) < uint32(fs)))|(base.B2i32(uint32(b-71680) < 59)|base.B2i32(uint32(b-71488) < uint32(T))|(base.B2i32(uint32(b-71472) < uint32(p))|base.B2i32(uint32(b-71453) < 15))))|(base.B2i32(uint32(b-71424) < 27)|base.B2i32(uint32(b-71376) < 20)|(base.B2i32(uint32(b-71360) < uint32(p))|base.B2i32(uint32(b-71296) < uint32(fn)))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71248) < uint32(p))|(base.B2i32(uint32(b-71168) < uint32(fi))|base.B2i32(uint32(b-71128) < uint32(a7))))|(base.B2i32(uint32(b-71096) < uint32(am))|base.B2i32(uint32(b-71040) < 54)|(base.B2i32(b == 70855)|base.B2i32(uint32(b-70864) < uint32(p)))|(base.B2i32(uint32(b-70784) < 70)|base.B2i32(uint32(b-70750) < uint32(al))|(base.B2i32(uint32(b-70736) < uint32(p))|base.B2i32(uint32(b-70656) < uint32(fo))))))|(base.B2i32(uint32(b-70625) < uint32(H))|base.B2i32(uint32(b-70599) < uint32(al))|base.B2i32(uint32(b-70604) < uint32(Y)))) != 0 {
		goto h
	}
	ft = b - 121461
	if base.B2i32(ft == 0)|base.B2i32(ft == 15) != 0 {
		goto m
	}
	ch = 2
	fu = 10
	a8 = 7
	fv = 15
	ci = 31
	fw = 5
	if base.B2i32(uint32(b-126497) < uint32(ch))|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(C == 126464)|base.B2i32(uint32(b-125264) < uint32(fu)))|(base.B2i32(uint32(b-125184) < 76)|base.B2i32(uint32(b-125136) < uint32(a8))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < uint32(fv))))|(base.B2i32(C == 124904)|base.B2i32(uint32(b-124909) < uint32(ch))|(base.B2i32(w == 124670)|base.B2i32(uint32(b-124896) < uint32(a8)))|(base.B2i32(uint32(b-124640) < 22)|base.B2i32(uint32(b-124608) < uint32(ci))|(base.B2i32(uint32(b-124368) < 43)|base.B2i32(uint32(b-124112) < 42))))|(base.B2i32(uint32(b-123584) < 58)|base.B2i32(uint32(b-123536) < uint32(ci))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123200) < uint32(fu)))|(base.B2i32(uint32(b-123184) < 14)|base.B2i32(uint32(b-123136) < 45)|(base.B2i32(b == 123023)|base.B2i32(uint32(b-122928) < 62)))|(base.B2i32(uint32(b-122918) < uint32(fw))|base.B2i32(uint32(b-122915) < uint32(ch))|(base.B2i32(uint32(b-122907) < uint32(a8))|base.B2i32(uint32(b-122888) < 17))|(base.B2i32(uint32(b-122880) < uint32(a8))|base.B2i32(uint32(b-122661) < 6)|(base.B2i32(uint32(b-122624) < uint32(ci))|base.B2i32(uint32(b-121499) < uint32(fw))))))|base.B2i32(uint32(b-121505) < uint32(fv)) != 0 {
		goto h
	}
	switch b - 126500 {
	case 0, 3:
		goto m
	default:
	}
	if base.B2i32(C == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto h
	}
	fx = b - 126521
	if base.B2i32(uint32(fx) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fx))%64)))&1) != 0 {
		goto m
	}
	fy = 10
	fz = 17
	fA = 4
	if base.B2i32(uint32(b-201552) < 8490)|base.B2i32(uint32(b-196608) < 4939)|(base.B2i32(uint32(b-194560) < 542)|base.B2i32(uint32(b-191472) < 622))|(base.B2i32(uint32(b-183984) < 7473)|base.B2i32(uint32(b-178208) < 5774)|(base.B2i32(uint32(b-173824) < 4382)|base.B2i32(uint32(b-131072) < 42720)))|(base.B2i32(uint32(b-130032) < uint32(fy))|base.B2i32(uint32(b-126635) < uint32(fz))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3))|(base.B2i32(uint32(b-126603) < uint32(fz))|base.B2i32(uint32(b-126592) < uint32(fy))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(fA)))))|(base.B2i32(C == 126580)|base.B2i32(uint32(b-126572) < 7)|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(fA)))) != 0 {
		goto h
	}
	if uint32(b-126561) < 2 {
		goto m
	}
	cj = base.B2i32(uint32(b-917760) < 240)
N:
	if cj != 0 {
		I = b
		goto r
	}
	goto i
h:
	cj = 1
	goto N
m:
	cj = 1
	goto N
aE:
	a9 = 6
	g7 = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(b)>>(uint(a9)%32)))+uint32(_consts[35]))))
	g8 = int32(*(*uint8)(unsafe.Add(e, uint32(b&63|g7<<(uint(a9)%32))+uint32(_consts[36]))))
	g9 = int32(*(*uint8)(unsafe.Add(e, uint32(g8*a9)+uint32(_consts[37]))))
	if g9&a9 != 0 {
		I = b
		goto r
	}
	goto i
aF:
	fC = I
	fD = x + 14
	goto aG
aH:
	aE = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aE == l0+24 {
		goto bd
	}
	bb = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if bb == 0 {
		goto be
	}
	if 536870911 < uint32(bb) {
		goto bf
	}
	bc = 1
	fF = bb << 2
	an = bb<<(uint(bc)%32) | base.B2i32(uint32(bc) < uint32(bc<<(uint(0-base.I32_clz(fF-bc))%32)-fF))
O:
	if l0+24 == aE {
		goto bg
	}
	fM = 1
	fN = an << (uint(fM) % 32)
	m.StepsLeft = h - 1
	fO = Fn1064(m, aE, fN)
	e = m.M
	h = m.StepsLeft
	if fO != 0 {
		fR = fO
		goto P
	}
	co = *(*int32)(unsafe.Add(e, uint32(j)))
	if co&1 == 0 {
		goto bh
	}
	fP = co & -2
	hm = *(*int32)(unsafe.Add(e, uint32(fP)+112))
	m.StepsLeft = h - 1
	fQ = Fn5610(m, hm, 2, fN, aE, fP)
	e = m.M
	h = m.StepsLeft
	if fQ != 0 {
		fR = fQ
		goto P
	}
	Z = 0
o:
	if Z == 0 {
		goto s
	}
	hn = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fT = hn
	goto aI
bf:
	ck = *(*int32)(unsafe.Add(e, uint32(j)))
	if ck&1 != 0 {
		goto bi
	}
	hg = 1
	*(*uint8)(unsafe.Add(e, uint32(ck)+74)) = uint8(hg)
	Z = 0
	goto o
bd:
	an = 64
	goto O
be:
	an = 1
	goto O
bi:
	m.StepsLeft = h - 1
	Fn6732(m, ck&-2)
	e = m.M
	h = m.StepsLeft
	Z = 0
	goto o
Q:
	Z = fS
	goto o
bg:
	fG = an << 1
	m.StepsLeft = h - 1
	fH = Fn1061(m, fG)
	e = m.M
	h = m.StepsLeft
	if fH == 0 {
		goto bj
	}
	fK = aE
	cn = fH
bk:
	hk = *(*int32)(unsafe.Add(e, uint32(j)+8))
	fL = hk << 1
	if fL != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = cn
	Z = 1
	goto o
bj:
	cl = *(*int32)(unsafe.Add(e, uint32(j)))
	if cl&1 == 0 {
		goto bn
	}
	fI = cl & -2
	hi = *(*int32)(unsafe.Add(e, uint32(fI)+112))
	cm = 0
	m.StepsLeft = h - 1
	fJ = Fn5610(m, hi, cm, fG, cm, fI)
	e = m.M
	h = m.StepsLeft
	if fJ == cm {
		fS = 0
		goto Q
	}
	hj = *(*int32)(unsafe.Add(e, uint32(j)+4))
	fK = hj
	cn = fJ
	goto bk
bn:
	hh = 1
	*(*uint8)(unsafe.Add(e, uint32(cl)+73)) = uint8(hh)
	Z = 0
	goto o
bl:
	base.MemoryCopy(m, cn, fK, fL)
	goto bm
P:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = fR
	fS = fM
	goto Q
bh:
	hl = 1
	*(*uint8)(unsafe.Add(e, uint32(co)+73)) = uint8(hl)
	Z = 0
	goto o
aK:
	aF = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aF == l0+24 {
		goto bo
	}
	be = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if be == 0 {
		goto bp
	}
	if 536870911 < uint32(be) {
		goto bq
	}
	bf = 1
	fV = be << 2
	ao = be<<(uint(bf)%32) | base.B2i32(uint32(bf) < uint32(bf<<(uint(0-base.I32_clz(fV-bf))%32)-fV))
R:
	if l0+24 == aF {
		goto br
	}
	f2 = 1
	f3 = ao << (uint(f2) % 32)
	m.StepsLeft = h - 1
	f4 = Fn1064(m, aF, f3)
	e = m.M
	h = m.StepsLeft
	if f4 != 0 {
		f7 = f4
		goto S
	}
	ct = *(*int32)(unsafe.Add(e, uint32(j)))
	if ct&1 == 0 {
		goto bs
	}
	f5 = ct & -2
	hy = *(*int32)(unsafe.Add(e, uint32(f5)+112))
	m.StepsLeft = h - 1
	f6 = Fn5610(m, hy, 2, f3, aF, f5)
	e = m.M
	h = m.StepsLeft
	if f6 != 0 {
		f7 = f6
		goto S
	}
	aa = 0
p:
	if aa == 0 {
		goto s
	}
	hz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	f9 = hz
	goto aL
bq:
	cp = *(*int32)(unsafe.Add(e, uint32(j)))
	if cp&1 != 0 {
		goto bt
	}
	hs = 1
	*(*uint8)(unsafe.Add(e, uint32(cp)+74)) = uint8(hs)
	aa = 0
	goto p
bo:
	ao = 64
	goto R
bp:
	ao = 1
	goto R
bt:
	m.StepsLeft = h - 1
	Fn6732(m, cp&-2)
	e = m.M
	h = m.StepsLeft
	aa = 0
	goto p
T:
	aa = f8
	goto p
br:
	fW = ao << 1
	m.StepsLeft = h - 1
	fX = Fn1061(m, fW)
	e = m.M
	h = m.StepsLeft
	if fX == 0 {
		goto bu
	}
	f0 = aF
	cs = fX
bv:
	hw = *(*int32)(unsafe.Add(e, uint32(j)+8))
	f1 = hw << 1
	if f1 != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ao
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = cs
	aa = 1
	goto p
bu:
	cq = *(*int32)(unsafe.Add(e, uint32(j)))
	if cq&1 == 0 {
		goto by
	}
	fY = cq & -2
	hu = *(*int32)(unsafe.Add(e, uint32(fY)+112))
	cr = 0
	m.StepsLeft = h - 1
	fZ = Fn5610(m, hu, cr, fW, cr, fY)
	e = m.M
	h = m.StepsLeft
	if fZ == cr {
		f8 = 0
		goto T
	}
	hv = *(*int32)(unsafe.Add(e, uint32(j)+4))
	f0 = hv
	cs = fZ
	goto bv
by:
	ht = 1
	*(*uint8)(unsafe.Add(e, uint32(cq)+73)) = uint8(ht)
	aa = 0
	goto p
bw:
	base.MemoryCopy(m, cs, f0, f1)
	goto bx
S:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ao
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = f7
	f8 = f2
	goto T
bs:
	hx = 1
	*(*uint8)(unsafe.Add(e, uint32(ct)+73)) = uint8(hx)
	aa = 0
	goto p
B:
	jN = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	jO = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	if l2 != 0 {
		goto bz
	}
	gu = 1
bA:
	m.StepsLeft = h - 1
	jP = Fn3177(m, jN, jO, gu, cv)
	e = m.M
	h = m.StepsLeft
	bg = jP
	goto G
c:
	gm = q << 3
	jE = *(*int32)(unsafe.Add(e, uint32(gm)+uint32(_consts[38])))
	cw = l2
	gn = cv
	cx = jE
bB:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	jF = int32(*(*uint8)(unsafe.Add(e, uint32(cw))))
	jG = int32(*(*uint8)(unsafe.Add(e, uint32(cx))))
	if jF != jG {
		g = f
		goto a
	}
	cy = 1
	gp = gn - cy
	if gp != 0 {
		cw = cw + cy
		gn = gp
		cx = cx + cy
		goto bB
	}
	g = gm + 25397712
	goto a
bC:
	q = 32
	goto c
b:
	cz = i<<3 + 25397712
	goto am
bD:
	i = 51
	goto b
al:
	jD = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch jD - 109 {
	case 0:
		q = 37
		goto c
	case 1:
		goto bE
	default:
		g = f
		goto a
	}
ak:
	jC = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jC - 105 {
	case 0:
		q = 38
		goto c
	default:
		g = f
		goto a
	case 7:
		goto bF
	}
aj:
	jA = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	gl = jA - 98
	if gl == 0 {
		q = 8
		goto c
	}
	if gl != 12 {
		g = f
		goto a
	}
	jB = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jB - 99 {
	case 0:
		q = 7
		goto c
	default:
		g = f
		goto a
	case 3:
		goto bG
	}
ai:
	jy = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jy - 100 {
	case 0:
		q = 9
		goto c
	case 1:
		goto bH
	case 2:
		goto bI
	default:
		g = f
		goto a
	case 12:
		goto bJ
	}
ah:
	jc = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jc - 100 {
	case 0:
		q = 10
		goto c
	case 1:
		goto bC
	default:
		g = f
		goto a
	case 5:
		goto bK
	case 12:
		goto bL
	case 14:
		goto bM
	case 15:
		goto bN
	case 16:
		goto bO
	}
ag:
	it = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	switch it - 97 {
	case 0:
		goto bP
	default:
		g = f
		goto a
	case 2:
		goto bQ
	case 4:
		goto bR
	case 8:
		goto bS
	case 11:
		goto bT
	case 13:
		goto bU
	case 14:
		goto bV
	case 18:
		goto bW
	}
af:
	h1 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	switch h1 - 105 {
	case 0:
		goto bX
	default:
		g = f
		goto a
	case 3:
		goto bY
	case 6:
		goto bZ
	case 10:
		goto b0
	case 11:
		goto b1
	case 12:
		goto b2
	}
ae:
	hR = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	switch hR - 114 {
	case 0:
		goto b3
	default:
		g = f
		goto a
	case 2:
		goto b4
	case 5:
		goto b5
	case 7:
		goto b6
	}
ad:
	hM = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch hM - 102 {
	case 0:
		goto b7
	default:
		g = f
		goto a
	case 8:
		goto b8
	case 9:
		goto b9
	case 13:
	}
	hQ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hQ != 97 {
		g = f
		goto a
	}
	i = 43
	goto b
b9:
	hP = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hP != 100 {
		g = f
		goto a
	}
	i = 11
	goto b
b8:
	hO = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hO != 105 {
		g = f
		goto a
	}
	i = 17
	goto b
b7:
	hN = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch hN - 105 {
	case 0:
		i = 16
		goto b
	default:
		g = f
		goto a
	case 6:
		goto bD
	}
b6:
	hZ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hZ != 116 {
		g = f
		goto a
	}
	h0 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h0 != 114 {
		g = f
		goto a
	}
	i = 24
	goto b
b5:
	hX = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hX != 110 {
		g = f
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hY != 101 {
		g = f
		goto a
	}
	i = 19
	goto b
b4:
	hV = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hV != 101 {
		g = f
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch hW - 103 {
	case 0:
		i = 48
		goto b
	default:
		g = f
		goto a
	case 5:
		goto ca
	case 12:
		goto cb
	}
b3:
	hS = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	gf = hS - 102
	if gf != 0 {
		goto cc
	}
	hT = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hT != 111 {
		g = f
		goto a
	}
	i = 14
	goto b
cd:
	hU = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hU != 97 {
		g = f
		goto a
	}
	i = 27
	goto b
cc:
	if gf == 16 {
		goto cd
	}
	g = f
	goto a
cb:
	i = 52
	goto b
ca:
	i = 49
	goto b
b2:
	io = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	gg = io - 101
	if gg != 0 {
		goto ce
	}
	ip = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ip != 109 {
		g = f
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iq != 110 {
		g = f
		goto a
	}
	i = 36
	goto b
b1:
	ij = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch ij - 109 {
	case 0:
		goto cf
	default:
		g = f
		goto a
	case 10:
		goto cg
	}
b0:
	id = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch id - 97 {
	case 0:
		goto ch
	default:
		g = f
		goto a
	case 11:
		goto ci
	}
bZ:
	ia = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ia != 102 {
		g = f
		goto a
	}
	ib = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if ib != 114 {
		g = f
		goto a
	}
	ic = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ic != 109 {
		g = f
		goto a
	}
	i = 47
	goto b
bY:
	h7 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if h7 != 110 {
		g = f
		goto a
	}
	h8 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h8 != 117 {
		g = f
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h9 != 108 {
		g = f
		goto a
	}
	i = 2
	goto b
bX:
	h2 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch h2 - 116 {
	case 0:
		goto cj
	default:
		g = f
		goto a
	case 2:
	}
	h5 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h5 != 100 {
		g = f
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h6 != 111 {
		g = f
		goto a
	}
	i = 28
	goto b
cj:
	h3 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h3 != 115 {
		g = f
		goto a
	}
	h4 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h4 != 104 {
		g = f
		goto a
	}
	i = 22
	goto b
ci:
	ih = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ih != 101 {
		g = f
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ii != 101 {
		g = f
		goto a
	}
	i = 12
	goto b
ch:
	ie = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ie != 99 {
		g = f
		goto a
	}
	ig = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ig != 101 {
		g = f
		goto a
	}
	i = 4
	goto b
cg:
	im = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if im != 104 {
		g = f
		goto a
	}
	in = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if in != 105 {
		g = f
		goto a
	}
	i = 30
	goto b
cf:
	ik = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ik != 97 {
		g = f
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if il != 101 {
		g = f
		goto a
	}
	i = 50
	goto b
ck:
	ir = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ir != 101 {
		g = f
		goto a
	}
	is = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if is != 114 {
		g = f
		goto a
	}
	i = 1
	goto b
ce:
	if gg == 15 {
		goto ck
	}
	g = f
	goto a
bW:
	i3 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch i3 - 99 {
	case 0:
		goto cl
	default:
		g = f
		goto a
	case 3:
		goto cm
	}
bV:
	iZ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iZ != 116 {
		g = f
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i0 != 104 {
		g = f
		goto a
	}
	i1 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i1 != 114 {
		g = f
		goto a
	}
	i2 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if i2 != 119 {
		g = f
		goto a
	}
	i = 23
	goto b
bU:
	iU = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iU != 115 {
		g = f
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if gi != 117 {
		goto cn
	}
	iX = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iX != 105 {
		g = f
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iY != 103 {
		g = f
		goto a
	}
	i = 26
	goto b
bT:
	iN = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch iN - 119 {
	case 0:
		goto co
	default:
		g = f
		goto a
	case 2:
		goto cp
	}
bS:
	iJ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iJ != 97 {
		g = f
		goto a
	}
	iK = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iK != 119 {
		g = f
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iL != 97 {
		g = f
		goto a
	}
	iM = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iM != 116 {
		g = f
		goto a
	}
	i = 45
	goto b
bR:
	iC = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	gh = iC - 101
	if gh != 0 {
		goto cq
	}
	iD = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iD != 100 {
		g = f
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iE != 114 {
		g = f
		goto a
	}
	iF = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iF != 102 {
		g = f
		goto a
	}
	i = 46
	goto b
bQ:
	iy = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iy != 99 {
		g = f
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iz != 97 {
		g = f
		goto a
	}
	iA = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iA != 116 {
		g = f
		goto a
	}
	iB = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iB != 104 {
		g = f
		goto a
	}
	i = 5
	goto b
bP:
	iu = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iu != 98 {
		g = f
		goto a
	}
	iv = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iv != 114 {
		g = f
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iw != 101 {
		g = f
		goto a
	}
	ix = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if ix != 107 {
		g = f
		goto a
	}
	i = 3
	goto b
cr:
	iG = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iG != 115 {
		g = f
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iH != 114 {
		g = f
		goto a
	}
	iI = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iI != 112 {
		g = f
		goto a
	}
	i = 35
	goto b
cq:
	if gh == 16 {
		goto cr
	}
	g = f
	goto a
cp:
	iR = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iR != 100 {
		g = f
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iS != 105 {
		g = f
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iT != 101 {
		g = f
		goto a
	}
	i = 56
	goto b
co:
	iO = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iO != 101 {
		g = f
		goto a
	}
	iP = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iP != 104 {
		g = f
		goto a
	}
	iQ = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iQ != 105 {
		g = f
		goto a
	}
	i = 29
	goto b
cn:
	if gi != 97 {
		g = f
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iV != 121 {
		g = f
		goto a
	}
	iW = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iW != 99 {
		g = f
		goto a
	}
	i = 44
	goto b
cm:
	i9 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if i9 != 101 {
		g = f
		goto a
	}
	ja = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if ja != 97 {
		g = f
		goto a
	}
	jb = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jb == 108 {
		i = f
		goto b
	}
	g = f
	goto a
cl:
	i4 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	switch i4 - 115 {
	case 0:
		goto cs
	case 1:
	default:
		g = f
		goto a
	}
	i7 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i7 != 110 {
		g = f
		goto a
	}
	i8 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i8 != 111 {
		g = f
		goto a
	}
	i = 6
	goto b
cs:
	i5 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i5 != 97 {
		g = f
		goto a
	}
	i6 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i6 != 108 {
		g = f
		goto a
	}
	i = 33
	goto b
bO:
	jp = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	gj = jp - 102
	if gj != 0 {
		goto ct
	}
	jq = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jq != 111 {
		g = f
		goto a
	}
	jr = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jr != 121 {
		g = f
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if js != 112 {
		g = f
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if jt != 101 {
		g = f
		goto a
	}
	i = 25
	goto b
bN:
	jd = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	switch jd - 114 {
	case 0:
		goto cu
	default:
		g = f
		goto a
	case 2:
		goto cv
	}
bM:
	q = 20
	goto c
bL:
	q = 42
	goto c
bK:
	q = 31
	goto c
cv:
	ji = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	switch ji - 99 {
	case 0:
		goto cw
	default:
		g = f
		goto a
	case 5:
		goto cx
	}
cu:
	je = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	if je != 101 {
		g = f
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jf != 111 {
		g = f
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jg != 117 {
		g = f
		goto a
	}
	jh = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jh != 99 {
		g = f
		goto a
	}
	i = 54
	goto b
cx:
	jm = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jm != 99 {
		g = f
		goto a
	}
	jn = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jn != 119 {
		g = f
		goto a
	}
	jo = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jo != 105 {
		g = f
		goto a
	}
	i = 21
	goto b
cw:
	jj = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jj != 105 {
		g = f
		goto a
	}
	jk = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jk != 116 {
		g = f
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jl != 97 {
		g = f
		goto a
	}
	i = 53
	goto b
cy:
	ju = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if ju != 101 {
		g = f
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jv != 97 {
		g = f
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jw != 114 {
		g = f
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if jx != 103 {
		g = f
		goto a
	}
	i = 55
	goto b
ct:
	if gj == 14 {
		goto cy
	}
	g = f
	goto a
bJ:
	jz = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	gk = jz - 97
	if gk == 0 {
		q = 39
		goto c
	}
	if gk != 17 {
		g = f
		goto a
	}
	q = 40
	goto c
bI:
	q = 13
	goto c
bH:
	q = 34
	goto c
bG:
	q = 15
	goto c
bF:
	q = 41
	goto c
bE:
	q = 18
	goto c
bz:
	gu = l2
	goto bA
au:
	gw = 18
	*(*uint8)(unsafe.Add(e, uint32(ap))) = uint8(gw)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gw)
	jT = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jU = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	jV = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	*(*int32)(unsafe.Add(e, uint32(ap)+16)) = bg
	*(*int64)(unsafe.Add(e, uint32(ap)+4)) = base.I64_extend_i32_u(jT+(jV-jU))<<32 | gz
	bh = cA
	goto t
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	e := m.M
	var gA, aI, cB, cC, r, y, bi, J, cD, cE, gB, cF, c, t, z, aq int32
	var bj, cG, cH, cI, ar, aJ, cJ, bk, bl, cK, cL, cM, cN, cO, cP, bm int32
	var cQ, bn, cR, cS, cT, cU, U, K, as, L, aK, ab, cV, D, cW, aL int32
	var cX, cY, k, ac, cZ, c0, c1, c2, bo, c3, c4, c5, c6, bp, c7, aM int32
	var c8, bq, c9, da, db, dc, dd, br, gC, aN, gD, gE, gF, gG, gH, de int32
	var df, dg, gI, bs, aO, bt, bu, dh, di, dj, dk, dl, bv, dm, dn, do int32
	var bw, dp, dq, dr, d, aP, at, bx, u, A, au, by, ds, dt, du, av int32
	var aQ, dv, bz, bA, dw, dx, dy, dz, dA, dB, bB, dC, bC, dD, dE, dF int32
	var dG, V, N, aw, O, aR, ad, dH, E, dI, aS, dJ, dK, l, ae, dL int32
	var dM, dN, dO, bD, dP, dQ, dR, dS, bE, dT, aT, dU, bF, dV, dW, dX int32
	var dY, dZ, bG, gJ, gK, bH, gL, gM, gN, bI, d0, gO, aU, aV, d1, s int32
	var d2, gP, x, gQ, gR, j, n, bJ, bK, F, gS, gT, ax, aW, aX, d3 int32
	var bL, gU, af, d4, d5, bM, gV, d6, gW, bN, d7, gX, d8, bO, gY, d9 int32
	var ea, eb, ec, bP, gZ, ed, g0, ee, ef, eg, W, g1, eh, g2, g3, a int32
	var v, B, ay, bQ, ei, ej, ek, az, aY, el, bR, bS, em, en, eo, ep int32
	var eq, er, bT, es, bU, et, eu, ev, ew, X, P, aA, Q, aZ, ag, ex int32
	var G, ey, a0, ez, eA, o, ah, eB, eC, eD, eE, bV, eF, eG, eH, eI int32
	var bW, eJ, a1, eK, bX, eL, eM, eN, eO, eP, bY, g4, eQ, bZ, eR, ai int32
	var b0, b1, b2, g5, R, eS, b3, eT, b4, eU, eV, b5, b6, eW, eX, b7 int32
	var b8, eY, b9, a2, eZ, a3, aj, a4, ca, e0, e1, e2, g6, ak, b, w int32
	var C, aB, cb, e3, e4, e5, aC, a5, e6, cc, cd, e7, e8, e9, fa, fb int32
	var fc, ce, fd, cf, fe, ff, fg, fh, Y, S, aD, T, a6, al, fi, H int32
	var fj, a7, fk, fl, p, am, fm, fn, fo, fp, cg, fq, fr, fs, ft, ch int32
	var fu, a8, fv, ci, fw, fx, fy, fz, fA, cj, a9, g7, g8, g9, ha, ba int32
	var hb, hc, hd, I, fB, he, fC, fD, fE, hf, aE, bb, bc, fF, ck, hg int32
	var an, fG, fH, cl, hh, fI, hi, cm, fJ, hj, fK, cn, hk, fL, fM, fN int32
	var fO, co, hl, fP, hm, fQ, fR, fS, Z, hn, fT, ho, fU, hp, hq, bd int32
	var hr, aF, be, bf, fV, cp, hs, ao, fW, fX, cq, ht, fY, hu, cr, fZ int32
	var hv, f0, cs, hw, f1, f2, f3, f4, ct, hx, f5, hy, f6, f7, f8, aa int32
	var hz, f9, hA, hB, hC, ga, gb, gc, hD, gd, hE, ge, hF, cu, hG, hH int32
	var hI, hJ, hK, hL, cv, f, hM, hN, hO, hP, hQ, hR, hS, gf, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, gg, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, gh, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, gi int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, gj int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, gk, jA, gl, jB, jC, jD int32
	var i, q, gm, jE, cw, gn, cx, jF, jG, cy, gp, g, cz, gq, aG, jH int32
	var jI, gr, jJ, gs, gt, jK, jL, jM, jN, jO, gu, jP, bg, aH, jQ, jR int32
	var cA, jS, gv, ap, gw, jT, jU, jV, gx, jW, jX, jY, gy, jZ, j0, bh int32
	var gz int64
	_ = gI
	gA = m.G0
	aI = gA - 16
	m.G0 = aI
	cB = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cC = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(cC) <= uint32(cB) {
		s = l3
		goto d
	}
	r = l3
	y = cB
	bi = cC
U:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	J = int32(*(*uint8)(unsafe.Add(e, uint32(y))))
	cD = base.I32_extend8_s(J)
	if 0 <= cD {
		goto V
	}
	if uint32(bi) <= uint32(y) {
		s = r
		goto d
	}
	dg = 0
	gI = base.B2i32(J&224 == 192)
	if J&224 == 192 {
		goto W
	}
	if J&240 == 224 {
		goto X
	}
	if J&248 != 240 {
		s = r
		goto d
	}
	bs = 7
	aO = 3
	bt = dg
	bu = 65536
x:
	dh = y + 1
	if bi-dh < aO {
		s = r
		goto d
	}
	di = int32(*(*int8)(unsafe.Add(e, uint32(dh))))
	if -65 < di {
		s = r
		goto d
	}
	dj = J & bs
	dk = dj << 6
	dl = di & 63
	bv = dk | dl
	if J&224 == 192 {
		goto Y
	}
	dm = int32(*(*int8)(unsafe.Add(e, uint32(y)+2)))
	if -65 < dm {
		s = r
		goto d
	}
	dn = bv << 6
	do = dm & 63
	bw = dn | do
	if bt != 0 {
		goto Z
	}
	dp = int32(*(*int8)(unsafe.Add(e, uint32(y)+3)))
	if -65 < dp {
		s = r
		goto d
	}
	dq = bw << 6
	dr = dp & 63
	d = dq | dr
	aP = bw
	at = dq
	bx = dr
y:
	if base.B2i32(aP&32736 == 864)|base.B2i32(1114111 < uint32(at))|base.B2i32(uint32(d) < uint32(bu)) != 0 {
		s = r
		goto d
	}
	if 65536 <= uint32(at) {
		goto aa
	}
	if 128 <= uint32(at) {
		goto ab
	}
	gN = int32(*(*uint8)(unsafe.Add(e, uint32(d)+uint32(_consts[34]))))
	if gN != 1 {
		s = r
		goto d
	}
	bI = y
z:
	d0 = bI + aO + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = d0
	aU = r
	aV = d0
A:
	d1 = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(aV) < uint32(d1) {
		r = aU
		y = aV
		bi = d1
		goto U
	}
	s = aU
d:
	if s == 1 {
		goto ac
	}
	hL = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	cv = hL - l2
	if l4 != 0 {
		goto B
	}
	f = 0
	switch cv - 2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	default:
		g = f
	}
a:
	cz = g
am:
	if cz == 0 {
		goto B
	}
	gq = int32(*(*uint8)(unsafe.Add(e, uint32(cz)+4)))
	aG = l0 - 936
	jH = int32(*(*uint8)(unsafe.Add(e, uint32(aG)+764)))
	jI = jH | 2
	*(*uint8)(unsafe.Add(e, uint32(aG)+764)) = uint8(jI)
	gr = 1
	jJ = *(*int32)(unsafe.Add(e, uint32(aG)+752))
	gs = (jJ + gr) & 3
	*(*int32)(unsafe.Add(e, uint32(aG)+752)) = gs
	gt = aG + gs<<5
	*(*uint8)(unsafe.Add(e, uint32(gt)+624)) = uint8(gq)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gq)
	jK = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jL = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	jM = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	*(*int64)(unsafe.Add(e, uint32(gt)+628)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(jK+(jL-jM))<<32
	bh = gr
t:
	m.G0 = aI + 16
	m.StepsLeft = h
	return bh
u:
	gO = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	aU = 1
	aV = gO
	goto A
V:
	cE = y + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = cE
	gB = int32(*(*uint8)(unsafe.Add(e, uint32(J)+uint32(_consts[34]))))
	if gB != 0 {
		goto an
	}
	if cD == 92 {
		goto ao
	}
	df = y
ap:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = df
	s = r
	goto d
an:
	aU = r
	aV = cE
	goto A
ao:
	m.StepsLeft = h - 1
	cF = Fn11129(m, l0+4, aI+12, 940, 176)
	e = m.M
	h = m.StepsLeft
	if cF != 0 {
		goto aq
	}
	gH = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	de = gH
ar:
	df = de - 1
	goto ap
aq:
	c = *(*int32)(unsafe.Add(e, uint32(aI)+12))
	if 65536 <= uint32(c) {
		goto as
	}
	if uint32(c) <= 127 {
		goto at
	}
	aN = 6
	gD = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(c)>>(uint(aN)%32)))+uint32(_consts[35]))))
	gE = int32(*(*uint8)(unsafe.Add(e, uint32(c&63|gD<<(uint(aN)%32))+uint32(_consts[36]))))
	gF = int32(*(*uint8)(unsafe.Add(e, uint32(gE*aN)+uint32(_consts[37]))))
	if gF&aN != 0 {
		goto u
	}
C:
	gG = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	de = gG - cF
	goto ar
as:
	if base.B2i32(uint32(c-70475) < 3)|base.B2i32(uint32(c-70471) < 2)|(base.B2i32(uint32(c-70459) < 10)|base.B2i32(uint32(c-70453) < 5)) != 0 {
		goto e
	}
	t = c & -2
	if base.B2i32(t == 70450)|base.B2i32(uint32(c-70442) < 7)|(base.B2i32(uint32(c-70419) < 22)|base.B2i32(uint32(c-70415) < 2))|base.B2i32(uint32(c-70405) < 8) != 0 {
		goto e
	}
	z = c & -4
	aq = 10
	bj = 4
	cG = 18
	cH = 23
	cI = 22
	if base.B2i32(z == 70400)|base.B2i32(uint32(c-70384) < uint32(aq))|(base.B2i32(uint32(c-70320) < 59)|base.B2i32(uint32(c-70303) < uint32(aq)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < uint32(bj))|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < 7)))|(base.B2i32(uint32(c-70206) < uint32(bj))|base.B2i32(uint32(c-70163) < 37)|(base.B2i32(c == 70108)|base.B2i32(uint32(c-70144) < uint32(cG)))|(base.B2i32(uint32(c-70094) < 13)|base.B2i32(uint32(c-70089) < uint32(bj))|(base.B2i32(c == 70006)|base.B2i32(uint32(c-70016) < 69))))|(base.B2i32(z == 69956)|base.B2i32(uint32(c-69968) < 36)|(base.B2i32(uint32(c-69942) < uint32(aq))|base.B2i32(uint32(c-69888) < 53))|(base.B2i32(uint32(c-69872) < uint32(aq))|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69826)|base.B2i32(uint32(c-69759) < 60)))|(base.B2i32(uint32(c-69734) < 16)|base.B2i32(uint32(c-69632) < 71)|(base.B2i32(uint32(c-69600) < uint32(cH))|base.B2i32(uint32(c-69552) < 21))|(base.B2i32(uint32(c-69488) < uint32(cI))|base.B2i32(uint32(c-69424) < 33)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69370) < 35)))))|(base.B2i32(t == 69296)|base.B2i32(uint32(c-69314) < 6)|(base.B2i32(uint32(c-69291) < 2)|base.B2i32(uint32(c-69248) < 42))|(base.B2i32(uint32(c-68975) < uint32(cH))|base.B2i32(uint32(c-68969) < 5)|(base.B2i32(uint32(c-68928) < 38)|base.B2i32(uint32(c-68912) < uint32(aq))))|(base.B2i32(uint32(c-68864) < 40)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < uint32(cG)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < uint32(cI))|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < 30))))) != 0 {
		goto e
	}
	ar = c & -8
	aJ = 29
	cJ = 3
	bk = 2
	bl = 26
	cK = 22
	cL = 19
	cM = 23
	cN = 6
	cO = 52
	cP = 7
	bm = 15
	cQ = 11
	bn = 36
	cR = 30
	if base.B2i32(ar == 68288)|base.B2i32(uint32(c-68224) < uint32(aJ))|(base.B2i32(c == 68159)|base.B2i32(uint32(c-68192) < uint32(aJ)))|(base.B2i32(uint32(c-68152) < uint32(cJ))|base.B2i32(uint32(c-68121) < uint32(aJ))|(base.B2i32(uint32(c-68117) < uint32(cJ))|base.B2i32(uint32(c-68108) < 8)))|(base.B2i32(z == 68096)|base.B2i32(uint32(c-68101) < uint32(bk))|(base.B2i32(t == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(bl))|base.B2i32(uint32(c-67872) < uint32(bl))|(base.B2i32(t == 67828)|base.B2i32(uint32(c-67840) < uint32(cK)))))|(base.B2i32(uint32(c-67808) < uint32(cL))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(cM))|base.B2i32(uint32(c-67647) < uint32(cM)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(bk))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44)))|(base.B2i32(uint32(c-67584) < uint32(cN))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(cN)))|(base.B2i32(ar == 67424)|base.B2i32(uint32(c-67392) < uint32(cK))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(cO))))))|(base.B2i32(uint32(c-67003) < uint32(bk))|base.B2i32(uint32(c-66995) < uint32(cP))|(base.B2i32(uint32(c-66979) < uint32(bm))|base.B2i32(uint32(c-66967) < uint32(cQ)))|(base.B2i32(t == 66964)|base.B2i32(uint32(c-66956) < uint32(cP))|(base.B2i32(uint32(c-66940) < uint32(bm))|base.B2i32(uint32(c-66928) < uint32(cQ))))|(base.B2i32(uint32(c-66864) < uint32(cO))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(bn))|base.B2i32(uint32(c-66736) < uint32(bn)))|(base.B2i32(uint32(c-66720) < 10)|base.B2i32(uint32(c-66560) < 158)|(base.B2i32(ar == 66504)|base.B2i32(uint32(c-66513) < 5))))|(base.B2i32(uint32(c-66464) < uint32(bn))|base.B2i32(uint32(c-66432) < uint32(cR))|(base.B2i32(uint32(c-66384) < 43)|base.B2i32(uint32(c-66349) < uint32(cR)))|(base.B2i32(c&-32 == 66304)|base.B2i32(c == 66272)|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < uint32(aJ))))|(base.B2i32(c == 66045)|base.B2i32(uint32(c-65856) < 53)|(base.B2i32(uint32(c-65664) < 123)|base.B2i32(uint32(c-65616) < 14))|(base.B2i32(t == 65596)|base.B2i32(uint32(c-65599) < uint32(bm))|(base.B2i32(uint32(c-65576) < uint32(cL))|base.B2i32(uint32(c-65536) < 12))))))|base.B2i32(uint32(c-65549) < uint32(bl)) != 0 {
		goto e
	}
	switch c - 70480 {
	case 0, 7:
		goto j
	default:
	}
	if uint32(c-70528) < 10 {
		goto e
	}
	cS = c - 70493
	if base.B2i32(uint32(cS) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(cS))%64)))&1) != 0 {
		goto j
	}
	if base.B2i32(uint32(c-70544) < 38)|base.B2i32(uint32(c-70583) < 10) != 0 {
		goto e
	}
	switch c - 70594 {
	case 0, 3:
		goto j
	default:
	}
	cT = 50
	cU = 55
	U = 8
	K = 25
	as = 31
	L = 7
	aK = 5
	ab = 4
	cV = 65
	D = 2
	cW = 3
	aL = 6
	cX = 23
	cY = 46
	k = 10
	ac = 9
	cZ = 17
	c0 = 57
	c1 = 75
	c2 = 45
	bo = 30
	c3 = 22
	c4 = 44
	c5 = 74
	if base.B2i32(uint32(c-121403) < uint32(cT))|base.B2i32(uint32(c-121344) < uint32(cU))|(base.B2i32(uint32(c-120782) < uint32(cT))|base.B2i32(uint32(c-120772) < uint32(U)))|(base.B2i32(uint32(c-120746) < uint32(K))|base.B2i32(uint32(c-120714) < uint32(as))|(base.B2i32(uint32(c-120688) < uint32(K))|base.B2i32(uint32(c-120656) < uint32(as))))|(base.B2i32(uint32(c-120630) < uint32(K))|base.B2i32(uint32(c-120598) < uint32(as))|(base.B2i32(uint32(c-120572) < uint32(K))|base.B2i32(uint32(c-120540) < uint32(as)))|(base.B2i32(uint32(c-120514) < uint32(K))|base.B2i32(uint32(c-120488) < uint32(K))|(base.B2i32(uint32(c-120146) < 340)|base.B2i32(uint32(c-120138) < uint32(L)))))|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120128) < uint32(aK))|(base.B2i32(uint32(c-120123) < uint32(ab))|base.B2i32(uint32(c-120094) < 28))|(base.B2i32(uint32(c-120086) < uint32(L))|base.B2i32(uint32(c-120077) < uint32(U))|(base.B2i32(uint32(c-120071) < uint32(ab))|base.B2i32(uint32(c-120005) < uint32(cV))))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119997) < uint32(L))|(base.B2i32(uint32(c-119982) < 12)|base.B2i32(uint32(c-119977) < uint32(ab)))|(base.B2i32(c == 119970)|base.B2i32(uint32(c-119973) < uint32(D))|(base.B2i32(t == 119966)|base.B2i32(uint32(c-119894) < 71)))))|(base.B2i32(uint32(c-119808) < 85)|base.B2i32(uint32(c-119362) < uint32(cW))|(base.B2i32(uint32(c-119210) < uint32(ab))|base.B2i32(uint32(c-119173) < uint32(L)))|(base.B2i32(uint32(c-119163) < uint32(U))|base.B2i32(uint32(c-119149) < uint32(aL))|(base.B2i32(uint32(c-119141) < uint32(aK))|base.B2i32(uint32(c-118576) < uint32(cX))))|(base.B2i32(uint32(c-118528) < uint32(cY))|base.B2i32(uint32(c-118000) < uint32(k))|(base.B2i32(uint32(c-113821) < uint32(D))|base.B2i32(uint32(c-113808) < uint32(k)))|(base.B2i32(uint32(c-113792) < uint32(ac))|base.B2i32(uint32(c-113776) < 13)|(base.B2i32(uint32(c-113664) < 107)|base.B2i32(uint32(c-110960) < 396))))|(base.B2i32(z == 110948)|base.B2i32(c == 110933)|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110928) < uint32(cW)))|(base.B2i32(uint32(c-110592) < 291)|base.B2i32(uint32(c-110589) < uint32(D))|(base.B2i32(z == 110576)|base.B2i32(uint32(c-110581) < uint32(L))))|(base.B2i32(uint32(c-101760) < 115)|base.B2i32(uint32(c-101631) < 32)|(base.B2i32(uint32(c-94208) < 7382)|base.B2i32(uint32(c-94192) < uint32(L)))|(base.B2i32(t == 94176)|base.B2i32(uint32(c-94179) < uint32(D))|(base.B2i32(uint32(c-94095) < uint32(cZ))|base.B2i32(uint32(c-94031) < uint32(c0)))))))|(base.B2i32(uint32(c-93952) < uint32(c1))|base.B2i32(uint32(c-93883) < uint32(K))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93856) < uint32(K)))|(base.B2i32(uint32(c-93552) < uint32(k))|base.B2i32(uint32(c-93504) < uint32(c2))|(base.B2i32(uint32(c-93053) < 19)|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(z == 92992)|base.B2i32(uint32(c-93008) < uint32(k))|(base.B2i32(uint32(c-92928) < uint32(cU))|base.B2i32(uint32(c-92912) < uint32(aK)))|(base.B2i32(uint32(c-92880) < uint32(bo))|base.B2i32(uint32(c-92864) < uint32(k))|(base.B2i32(uint32(c-92784) < 79)|base.B2i32(uint32(c-92768) < uint32(k)))))|(base.B2i32(uint32(c-92736) < uint32(as))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < 58)|base.B2i32(uint32(c-82944) < 583))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78912) < uint32(c3))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97)))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922))|(base.B2i32(uint32(c-73552) < 11)|base.B2i32(uint32(c-73534) < uint32(aK))|(base.B2i32(uint32(c-73490) < 41)|base.B2i32(uint32(c-73472) < uint32(cZ))))))|(base.B2i32(uint32(c-73440) < uint32(cX))|base.B2i32(uint32(c-73184) < uint32(k))|(base.B2i32(uint32(c-73136) < uint32(c4))|base.B2i32(uint32(c-73120) < uint32(k)))|(base.B2i32(t == 73104)|base.B2i32(uint32(c-73107) < uint32(aL))|(base.B2i32(uint32(c-73066) < 37)|base.B2i32(uint32(c-73063) < uint32(D))))|(base.B2i32(uint32(c-73056) < uint32(aL))|base.B2i32(uint32(c-73040) < uint32(k))|(base.B2i32(t == 73020)|base.B2i32(uint32(c-73023) < uint32(ac)))|(base.B2i32(c == 73018)|base.B2i32(uint32(c-72971) < uint32(c4))|(base.B2i32(t == 72968)|base.B2i32(uint32(c-72960) < uint32(L)))))|(base.B2i32(uint32(c-72873) < 14)|base.B2i32(uint32(c-72850) < uint32(c3))|(base.B2i32(uint32(c-72818) < uint32(bo))|base.B2i32(uint32(c-72784) < uint32(k)))|(base.B2i32(uint32(c-72760) < uint32(ac))|base.B2i32(uint32(c-72714) < uint32(c2))|(base.B2i32(uint32(c-72704) < uint32(ac))|base.B2i32(uint32(c-72688) < uint32(k))))|(base.B2i32(ar == 72544)|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|(base.B2i32(c == 72263)|base.B2i32(uint32(c-72272) < uint32(c5))|(base.B2i32(uint32(c-72192) < 63)|base.B2i32(uint32(c-72163) < uint32(D))))))))|(base.B2i32(uint32(c-72154) < uint32(U))|base.B2i32(uint32(c-72106) < uint32(cY))|(base.B2i32(ar == 72096)|base.B2i32(uint32(c-72016) < uint32(k)))|(base.B2i32(uint32(c-71995) < uint32(ac))|base.B2i32(uint32(c-71991) < uint32(D))|(base.B2i32(uint32(c-71960) < uint32(bo))|base.B2i32(uint32(c-71957) < uint32(D))))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71948) < uint32(U))|(base.B2i32(uint32(c-71935) < uint32(U))|base.B2i32(uint32(c-71840) < uint32(c5)))|(base.B2i32(uint32(c-71680) < 59)|base.B2i32(uint32(c-71488) < uint32(L))|(base.B2i32(uint32(c-71472) < uint32(k))|base.B2i32(uint32(c-71453) < 15))))|(base.B2i32(uint32(c-71424) < 27)|base.B2i32(uint32(c-71376) < 20)|(base.B2i32(uint32(c-71360) < uint32(k))|base.B2i32(uint32(c-71296) < uint32(c0)))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71248) < uint32(k))|(base.B2i32(uint32(c-71168) < uint32(cV))|base.B2i32(uint32(c-71128) < uint32(aL))))|(base.B2i32(uint32(c-71096) < uint32(ac))|base.B2i32(uint32(c-71040) < 54)|(base.B2i32(c == 70855)|base.B2i32(uint32(c-70864) < uint32(k)))|(base.B2i32(uint32(c-70784) < 70)|base.B2i32(uint32(c-70750) < uint32(ab))|(base.B2i32(uint32(c-70736) < uint32(k))|base.B2i32(uint32(c-70656) < uint32(c1))))))|(base.B2i32(uint32(c-70625) < uint32(D))|base.B2i32(uint32(c-70599) < uint32(ab))|base.B2i32(uint32(c-70604) < uint32(U)))) != 0 {
		goto e
	}
	c6 = c - 121461
	if base.B2i32(c6 == 0)|base.B2i32(c6 == 15) != 0 {
		goto j
	}
	bp = 2
	c7 = 10
	aM = 7
	c8 = 15
	bq = 31
	c9 = 5
	if base.B2i32(uint32(c-126497) < uint32(bp))|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(z == 126464)|base.B2i32(uint32(c-125264) < uint32(c7)))|(base.B2i32(uint32(c-125184) < 76)|base.B2i32(uint32(c-125136) < uint32(aM))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < uint32(c8))))|(base.B2i32(z == 124904)|base.B2i32(uint32(c-124909) < uint32(bp))|(base.B2i32(t == 124670)|base.B2i32(uint32(c-124896) < uint32(aM)))|(base.B2i32(uint32(c-124640) < 22)|base.B2i32(uint32(c-124608) < uint32(bq))|(base.B2i32(uint32(c-124368) < 43)|base.B2i32(uint32(c-124112) < 42))))|(base.B2i32(uint32(c-123584) < 58)|base.B2i32(uint32(c-123536) < uint32(bq))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123200) < uint32(c7)))|(base.B2i32(uint32(c-123184) < 14)|base.B2i32(uint32(c-123136) < 45)|(base.B2i32(c == 123023)|base.B2i32(uint32(c-122928) < 62)))|(base.B2i32(uint32(c-122918) < uint32(c9))|base.B2i32(uint32(c-122915) < uint32(bp))|(base.B2i32(uint32(c-122907) < uint32(aM))|base.B2i32(uint32(c-122888) < 17))|(base.B2i32(uint32(c-122880) < uint32(aM))|base.B2i32(uint32(c-122661) < 6)|(base.B2i32(uint32(c-122624) < uint32(bq))|base.B2i32(uint32(c-121499) < uint32(c9))))))|base.B2i32(uint32(c-121505) < uint32(c8)) != 0 {
		goto e
	}
	switch c - 126500 {
	case 0, 3:
		goto j
	default:
	}
	if base.B2i32(z == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto e
	}
	da = c - 126521
	if base.B2i32(uint32(da) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(da))%64)))&1) != 0 {
		goto j
	}
	db = 10
	dc = 17
	dd = 4
	if base.B2i32(uint32(c-201552) < 8490)|base.B2i32(uint32(c-196608) < 4939)|(base.B2i32(uint32(c-194560) < 542)|base.B2i32(uint32(c-191472) < 622))|(base.B2i32(uint32(c-183984) < 7473)|base.B2i32(uint32(c-178208) < 5774)|(base.B2i32(uint32(c-173824) < 4382)|base.B2i32(uint32(c-131072) < 42720)))|(base.B2i32(uint32(c-130032) < uint32(db))|base.B2i32(uint32(c-126635) < uint32(dc))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3))|(base.B2i32(uint32(c-126603) < uint32(dc))|base.B2i32(uint32(c-126592) < uint32(db))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(dd)))))|(base.B2i32(z == 126580)|base.B2i32(uint32(c-126572) < 7)|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(dd)))) != 0 {
		goto e
	}
	if uint32(c-126561) < 2 {
		goto j
	}
	br = base.B2i32(uint32(c-917760) < 240)
D:
	if br != 0 {
		goto u
	}
	goto C
e:
	br = 1
	goto D
j:
	br = 1
	goto D
at:
	gC = int32(*(*uint8)(unsafe.Add(e, uint32(c)+uint32(_consts[34]))))
	if gC == 0 {
		goto C
	}
	goto u
W:
	bs = 31
	aO = 1
	bt = dg
	bu = 128
	goto x
X:
	bs = 15
	aO = 2
	bt = 1
	bu = 2048
	goto x
Y:
	d = bv
	aP = dj
	at = dk
	bx = dl
	goto y
Z:
	d = bw
	aP = bv
	at = dn
	bx = do
	goto y
aa:
	if base.B2i32(uint32(d-70475) < 3)|base.B2i32(uint32(d-70471) < 2)|(base.B2i32(uint32(d-70459) < 10)|base.B2i32(uint32(d-70453) < 5)) != 0 {
		goto f
	}
	u = d & -2
	if base.B2i32(u == 70450)|base.B2i32(uint32(d-70442) < 7)|(base.B2i32(uint32(d-70419) < 22)|base.B2i32(uint32(d-70415) < 2))|base.B2i32(uint32(d-70405) < 8) != 0 {
		goto f
	}
	A = d & -4
	au = 10
	by = 4
	ds = 18
	dt = 23
	du = 22
	if base.B2i32(A == 70400)|base.B2i32(uint32(d-70384) < uint32(au))|(base.B2i32(uint32(d-70320) < 59)|base.B2i32(uint32(d-70303) < uint32(au)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < uint32(by))|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < 7)))|(base.B2i32(uint32(d-70206) < uint32(by))|base.B2i32(uint32(d-70163) < 37)|(base.B2i32(d == 70108)|base.B2i32(uint32(d-70144) < uint32(ds)))|(base.B2i32(uint32(d-70094) < 13)|base.B2i32(uint32(d-70089) < uint32(by))|(base.B2i32(d == 70006)|base.B2i32(uint32(d-70016) < 69))))|(base.B2i32(A == 69956)|base.B2i32(uint32(d-69968) < 36)|(base.B2i32(uint32(d-69942) < uint32(au))|base.B2i32(uint32(d-69888) < 53))|(base.B2i32(uint32(d-69872) < uint32(au))|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69826)|base.B2i32(uint32(d-69759) < 60)))|(base.B2i32(uint32(d-69734) < 16)|base.B2i32(uint32(d-69632) < 71)|(base.B2i32(uint32(d-69600) < uint32(dt))|base.B2i32(uint32(d-69552) < 21))|(base.B2i32(uint32(d-69488) < uint32(du))|base.B2i32(uint32(d-69424) < 33)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69370) < 35)))))|(base.B2i32(u == 69296)|base.B2i32(uint32(d-69314) < 6)|(base.B2i32(uint32(d-69291) < 2)|base.B2i32(uint32(d-69248) < 42))|(base.B2i32(uint32(d-68975) < uint32(dt))|base.B2i32(uint32(d-68969) < 5)|(base.B2i32(uint32(d-68928) < 38)|base.B2i32(uint32(d-68912) < uint32(au))))|(base.B2i32(uint32(d-68864) < 40)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < uint32(ds)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < uint32(du))|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < 30))))) != 0 {
		goto f
	}
	av = d & -8
	aQ = 29
	dv = 3
	bz = 2
	bA = 26
	dw = 22
	dx = 19
	dy = 23
	dz = 6
	dA = 52
	dB = 7
	bB = 15
	dC = 11
	bC = 36
	dD = 30
	if base.B2i32(av == 68288)|base.B2i32(uint32(d-68224) < uint32(aQ))|(base.B2i32(d == 68159)|base.B2i32(uint32(d-68192) < uint32(aQ)))|(base.B2i32(uint32(d-68152) < uint32(dv))|base.B2i32(uint32(d-68121) < uint32(aQ))|(base.B2i32(uint32(d-68117) < uint32(dv))|base.B2i32(uint32(d-68108) < 8)))|(base.B2i32(A == 68096)|base.B2i32(uint32(d-68101) < uint32(bz))|(base.B2i32(u == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(bA))|base.B2i32(uint32(d-67872) < uint32(bA))|(base.B2i32(u == 67828)|base.B2i32(uint32(d-67840) < uint32(dw)))))|(base.B2i32(uint32(d-67808) < uint32(dx))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(dy))|base.B2i32(uint32(d-67647) < uint32(dy)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(bz))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44)))|(base.B2i32(uint32(d-67584) < uint32(dz))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(dz)))|(base.B2i32(av == 67424)|base.B2i32(uint32(d-67392) < uint32(dw))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(dA))))))|(base.B2i32(uint32(d-67003) < uint32(bz))|base.B2i32(uint32(d-66995) < uint32(dB))|(base.B2i32(uint32(d-66979) < uint32(bB))|base.B2i32(uint32(d-66967) < uint32(dC)))|(base.B2i32(u == 66964)|base.B2i32(uint32(d-66956) < uint32(dB))|(base.B2i32(uint32(d-66940) < uint32(bB))|base.B2i32(uint32(d-66928) < uint32(dC))))|(base.B2i32(uint32(d-66864) < uint32(dA))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(bC))|base.B2i32(uint32(d-66736) < uint32(bC)))|(base.B2i32(uint32(d-66720) < 10)|base.B2i32(uint32(d-66560) < 158)|(base.B2i32(av == 66504)|base.B2i32(uint32(d-66513) < 5))))|(base.B2i32(uint32(d-66464) < uint32(bC))|base.B2i32(uint32(d-66432) < uint32(dD))|(base.B2i32(uint32(d-66384) < 43)|base.B2i32(uint32(d-66349) < uint32(dD)))|(base.B2i32(d&-32 == 66304)|base.B2i32(d == 66272)|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < uint32(aQ))))|(base.B2i32(d == 66045)|base.B2i32(uint32(d-65856) < 53)|(base.B2i32(uint32(d-65664) < 123)|base.B2i32(uint32(d-65616) < 14))|(base.B2i32(u == 65596)|base.B2i32(uint32(d-65599) < uint32(bB))|(base.B2i32(uint32(d-65576) < uint32(dx))|base.B2i32(uint32(d-65536) < 12))))))|base.B2i32(uint32(d-65549) < uint32(bA)) != 0 {
		goto f
	}
	switch d - 70480 {
	case 0, 7:
		goto k
	default:
	}
	if uint32(d-70528) < 10 {
		goto f
	}
	dE = d - 70493
	if base.B2i32(uint32(dE) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(dE))%64)))&1) != 0 {
		goto k
	}
	if base.B2i32(uint32(d-70544) < 38)|base.B2i32(uint32(d-70583) < 10) != 0 {
		goto f
	}
	switch d - 70594 {
	case 0, 3:
		goto k
	default:
	}
	dF = 50
	dG = 55
	V = 8
	N = 25
	aw = 31
	O = 7
	aR = 5
	ad = 4
	dH = 65
	E = 2
	dI = 3
	aS = 6
	dJ = 23
	dK = 46
	l = 10
	ae = 9
	dL = 17
	dM = 57
	dN = 75
	dO = 45
	bD = 30
	dP = 22
	dQ = 44
	dR = 74
	if base.B2i32(uint32(d-121403) < uint32(dF))|base.B2i32(uint32(d-121344) < uint32(dG))|(base.B2i32(uint32(d-120782) < uint32(dF))|base.B2i32(uint32(d-120772) < uint32(V)))|(base.B2i32(uint32(d-120746) < uint32(N))|base.B2i32(uint32(d-120714) < uint32(aw))|(base.B2i32(uint32(d-120688) < uint32(N))|base.B2i32(uint32(d-120656) < uint32(aw))))|(base.B2i32(uint32(d-120630) < uint32(N))|base.B2i32(uint32(d-120598) < uint32(aw))|(base.B2i32(uint32(d-120572) < uint32(N))|base.B2i32(uint32(d-120540) < uint32(aw)))|(base.B2i32(uint32(d-120514) < uint32(N))|base.B2i32(uint32(d-120488) < uint32(N))|(base.B2i32(uint32(d-120146) < 340)|base.B2i32(uint32(d-120138) < uint32(O)))))|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120128) < uint32(aR))|(base.B2i32(uint32(d-120123) < uint32(ad))|base.B2i32(uint32(d-120094) < 28))|(base.B2i32(uint32(d-120086) < uint32(O))|base.B2i32(uint32(d-120077) < uint32(V))|(base.B2i32(uint32(d-120071) < uint32(ad))|base.B2i32(uint32(d-120005) < uint32(dH))))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119997) < uint32(O))|(base.B2i32(uint32(d-119982) < 12)|base.B2i32(uint32(d-119977) < uint32(ad)))|(base.B2i32(d == 119970)|base.B2i32(uint32(d-119973) < uint32(E))|(base.B2i32(u == 119966)|base.B2i32(uint32(d-119894) < 71)))))|(base.B2i32(uint32(d-119808) < 85)|base.B2i32(uint32(d-119362) < uint32(dI))|(base.B2i32(uint32(d-119210) < uint32(ad))|base.B2i32(uint32(d-119173) < uint32(O)))|(base.B2i32(uint32(d-119163) < uint32(V))|base.B2i32(uint32(d-119149) < uint32(aS))|(base.B2i32(uint32(d-119141) < uint32(aR))|base.B2i32(uint32(d-118576) < uint32(dJ))))|(base.B2i32(uint32(d-118528) < uint32(dK))|base.B2i32(uint32(d-118000) < uint32(l))|(base.B2i32(uint32(d-113821) < uint32(E))|base.B2i32(uint32(d-113808) < uint32(l)))|(base.B2i32(uint32(d-113792) < uint32(ae))|base.B2i32(uint32(d-113776) < 13)|(base.B2i32(uint32(d-113664) < 107)|base.B2i32(uint32(d-110960) < 396))))|(base.B2i32(A == 110948)|base.B2i32(d == 110933)|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110928) < uint32(dI)))|(base.B2i32(uint32(d-110592) < 291)|base.B2i32(uint32(d-110589) < uint32(E))|(base.B2i32(A == 110576)|base.B2i32(uint32(d-110581) < uint32(O))))|(base.B2i32(uint32(d-101760) < 115)|base.B2i32(uint32(d-101631) < 32)|(base.B2i32(uint32(d-94208) < 7382)|base.B2i32(uint32(d-94192) < uint32(O)))|(base.B2i32(u == 94176)|base.B2i32(uint32(d-94179) < uint32(E))|(base.B2i32(uint32(d-94095) < uint32(dL))|base.B2i32(uint32(d-94031) < uint32(dM)))))))|(base.B2i32(uint32(d-93952) < uint32(dN))|base.B2i32(uint32(d-93883) < uint32(N))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93856) < uint32(N)))|(base.B2i32(uint32(d-93552) < uint32(l))|base.B2i32(uint32(d-93504) < uint32(dO))|(base.B2i32(uint32(d-93053) < 19)|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(A == 92992)|base.B2i32(uint32(d-93008) < uint32(l))|(base.B2i32(uint32(d-92928) < uint32(dG))|base.B2i32(uint32(d-92912) < uint32(aR)))|(base.B2i32(uint32(d-92880) < uint32(bD))|base.B2i32(uint32(d-92864) < uint32(l))|(base.B2i32(uint32(d-92784) < 79)|base.B2i32(uint32(d-92768) < uint32(l)))))|(base.B2i32(uint32(d-92736) < uint32(aw))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < 58)|base.B2i32(uint32(d-82944) < 583))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78912) < uint32(dP))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97)))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922))|(base.B2i32(uint32(d-73552) < 11)|base.B2i32(uint32(d-73534) < uint32(aR))|(base.B2i32(uint32(d-73490) < 41)|base.B2i32(uint32(d-73472) < uint32(dL))))))|(base.B2i32(uint32(d-73440) < uint32(dJ))|base.B2i32(uint32(d-73184) < uint32(l))|(base.B2i32(uint32(d-73136) < uint32(dQ))|base.B2i32(uint32(d-73120) < uint32(l)))|(base.B2i32(u == 73104)|base.B2i32(uint32(d-73107) < uint32(aS))|(base.B2i32(uint32(d-73066) < 37)|base.B2i32(uint32(d-73063) < uint32(E))))|(base.B2i32(uint32(d-73056) < uint32(aS))|base.B2i32(uint32(d-73040) < uint32(l))|(base.B2i32(u == 73020)|base.B2i32(uint32(d-73023) < uint32(ae)))|(base.B2i32(d == 73018)|base.B2i32(uint32(d-72971) < uint32(dQ))|(base.B2i32(u == 72968)|base.B2i32(uint32(d-72960) < uint32(O)))))|(base.B2i32(uint32(d-72873) < 14)|base.B2i32(uint32(d-72850) < uint32(dP))|(base.B2i32(uint32(d-72818) < uint32(bD))|base.B2i32(uint32(d-72784) < uint32(l)))|(base.B2i32(uint32(d-72760) < uint32(ae))|base.B2i32(uint32(d-72714) < uint32(dO))|(base.B2i32(uint32(d-72704) < uint32(ae))|base.B2i32(uint32(d-72688) < uint32(l))))|(base.B2i32(av == 72544)|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|(base.B2i32(d == 72263)|base.B2i32(uint32(d-72272) < uint32(dR))|(base.B2i32(uint32(d-72192) < 63)|base.B2i32(uint32(d-72163) < uint32(E))))))))|(base.B2i32(uint32(d-72154) < uint32(V))|base.B2i32(uint32(d-72106) < uint32(dK))|(base.B2i32(av == 72096)|base.B2i32(uint32(d-72016) < uint32(l)))|(base.B2i32(uint32(d-71995) < uint32(ae))|base.B2i32(uint32(d-71991) < uint32(E))|(base.B2i32(uint32(d-71960) < uint32(bD))|base.B2i32(uint32(d-71957) < uint32(E))))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71948) < uint32(V))|(base.B2i32(uint32(d-71935) < uint32(V))|base.B2i32(uint32(d-71840) < uint32(dR)))|(base.B2i32(uint32(d-71680) < 59)|base.B2i32(uint32(d-71488) < uint32(O))|(base.B2i32(uint32(d-71472) < uint32(l))|base.B2i32(uint32(d-71453) < 15))))|(base.B2i32(uint32(d-71424) < 27)|base.B2i32(uint32(d-71376) < 20)|(base.B2i32(uint32(d-71360) < uint32(l))|base.B2i32(uint32(d-71296) < uint32(dM)))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71248) < uint32(l))|(base.B2i32(uint32(d-71168) < uint32(dH))|base.B2i32(uint32(d-71128) < uint32(aS))))|(base.B2i32(uint32(d-71096) < uint32(ae))|base.B2i32(uint32(d-71040) < 54)|(base.B2i32(d == 70855)|base.B2i32(uint32(d-70864) < uint32(l)))|(base.B2i32(uint32(d-70784) < 70)|base.B2i32(uint32(d-70750) < uint32(ad))|(base.B2i32(uint32(d-70736) < uint32(l))|base.B2i32(uint32(d-70656) < uint32(dN))))))|(base.B2i32(uint32(d-70625) < uint32(E))|base.B2i32(uint32(d-70599) < uint32(ad))|base.B2i32(uint32(d-70604) < uint32(V)))) != 0 {
		goto f
	}
	dS = d - 121461
	if base.B2i32(dS == 0)|base.B2i32(dS == 15) != 0 {
		goto k
	}
	bE = 2
	dT = 10
	aT = 7
	dU = 15
	bF = 31
	dV = 5
	if base.B2i32(uint32(d-126497) < uint32(bE))|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(A == 126464)|base.B2i32(uint32(d-125264) < uint32(dT)))|(base.B2i32(uint32(d-125184) < 76)|base.B2i32(uint32(d-125136) < uint32(aT))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < uint32(dU))))|(base.B2i32(A == 124904)|base.B2i32(uint32(d-124909) < uint32(bE))|(base.B2i32(u == 124670)|base.B2i32(uint32(d-124896) < uint32(aT)))|(base.B2i32(uint32(d-124640) < 22)|base.B2i32(uint32(d-124608) < uint32(bF))|(base.B2i32(uint32(d-124368) < 43)|base.B2i32(uint32(d-124112) < 42))))|(base.B2i32(uint32(d-123584) < 58)|base.B2i32(uint32(d-123536) < uint32(bF))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123200) < uint32(dT)))|(base.B2i32(uint32(d-123184) < 14)|base.B2i32(uint32(d-123136) < 45)|(base.B2i32(d == 123023)|base.B2i32(uint32(d-122928) < 62)))|(base.B2i32(uint32(d-122918) < uint32(dV))|base.B2i32(uint32(d-122915) < uint32(bE))|(base.B2i32(uint32(d-122907) < uint32(aT))|base.B2i32(uint32(d-122888) < 17))|(base.B2i32(uint32(d-122880) < uint32(aT))|base.B2i32(uint32(d-122661) < 6)|(base.B2i32(uint32(d-122624) < uint32(bF))|base.B2i32(uint32(d-121499) < uint32(dV))))))|base.B2i32(uint32(d-121505) < uint32(dU)) != 0 {
		goto f
	}
	switch d - 126500 {
	case 0, 3:
		goto k
	default:
	}
	if base.B2i32(A == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto f
	}
	dW = d - 126521
	if base.B2i32(uint32(dW) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(dW))%64)))&1) != 0 {
		goto k
	}
	dX = 10
	dY = 17
	dZ = 4
	if base.B2i32(uint32(d-201552) < 8490)|base.B2i32(uint32(d-196608) < 4939)|(base.B2i32(uint32(d-194560) < 542)|base.B2i32(uint32(d-191472) < 622))|(base.B2i32(uint32(d-183984) < 7473)|base.B2i32(uint32(d-178208) < 5774)|(base.B2i32(uint32(d-173824) < 4382)|base.B2i32(uint32(d-131072) < 42720)))|(base.B2i32(uint32(d-130032) < uint32(dX))|base.B2i32(uint32(d-126635) < uint32(dY))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3))|(base.B2i32(uint32(d-126603) < uint32(dY))|base.B2i32(uint32(d-126592) < uint32(dX))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(dZ)))))|(base.B2i32(A == 126580)|base.B2i32(uint32(d-126572) < 7)|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(dZ)))) != 0 {
		goto f
	}
	if uint32(d-126561) < 2 {
		goto k
	}
	bG = base.B2i32(uint32(d-917760) < 240)
E:
	if bG == 0 {
		s = r
		goto d
	}
	gJ = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	bI = gJ
	goto z
f:
	bG = 1
	goto E
k:
	bG = 1
	goto E
ab:
	gK = int32(*(*uint8)(unsafe.Add(e, uint32(aP)+uint32(_consts[35]))))
	bH = 6
	gL = int32(*(*uint8)(unsafe.Add(e, uint32(gK<<(uint(bH)%32)|bx)+uint32(_consts[36]))))
	gM = int32(*(*uint8)(unsafe.Add(e, uint32(gL*bH)+uint32(_consts[37]))))
	if gM&bH != 0 {
		bI = y
		goto z
	}
	s = r
	goto d
F:
	gy = l0 - 172
	jZ = int32(*(*uint8)(unsafe.Add(e, uint32(gy))))
	j0 = jZ | 4
	*(*uint8)(unsafe.Add(e, uint32(gy))) = uint8(j0)
	bh = 0
	goto t
G:
	if bg == 0 {
		goto F
	}
	aH = l0 - 936
	jQ = int32(*(*uint8)(unsafe.Add(e, uint32(aH)+764)))
	jR = jQ | 2
	*(*uint8)(unsafe.Add(e, uint32(aH)+764)) = uint8(jR)
	cA = 1
	jS = *(*int32)(unsafe.Add(e, uint32(aH)+752))
	gv = (jS + cA) & 3
	*(*int32)(unsafe.Add(e, uint32(aH)+752)) = gv
	ap = aH + gv<<5 + 624
	gz = base.I64_extend_i32_u(l1)
	if l4 != 0 {
		goto au
	}
	gx = 17
	*(*uint8)(unsafe.Add(e, uint32(ap))) = uint8(gx)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gx)
	jW = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jX = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	jY = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	*(*int32)(unsafe.Add(e, uint32(ap)+16)) = bg
	*(*int64)(unsafe.Add(e, uint32(ap)+4)) = base.I64_extend_i32_u(jW+(jY-jX))<<32 | gz
	bh = cA
	goto t
ac:
	d2 = 0
	gP = m.G0
	x = gP - 16
	m.G0 = x
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = d2
	gQ = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = l2
	gR = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(l2) < uint32(gR) {
		goto av
	}
aw:
	gd = l0 - 172
	hE = int32(*(*uint8)(unsafe.Add(e, uint32(gd))))
	ge = 1
	hF = hE | ge
	*(*uint8)(unsafe.Add(e, uint32(gd))) = uint8(hF)
	cu = ge
H:
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = gQ
	m.G0 = x + 16
	if cu == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	hH = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	hI = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	hJ = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	m.StepsLeft = h - 1
	hK = Fn3179(m, hG, hH, hI, hJ)
	e = m.M
	h = m.StepsLeft
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = 0
	bg = hK
	goto G
av:
	j = l0 + 8
	n = l0 + 4
	bJ = l2
	bK = d2
ax:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+104)) = bJ + 1
	F = int32(*(*int8)(unsafe.Add(e, uint32(bJ))))
	if 0 <= F {
		goto ay
	}
	eQ = 0
	bZ = F & 255
	eR = F & 224
	if eR == 192 {
		goto az
	}
	if bZ&240 == 224 {
		goto aA
	}
	if bZ&248 != 240 {
		goto aB
	}
	ai = 3
	b0 = 65536
	b1 = 1
	b2 = 7
I:
	g5 = *(*int32)(unsafe.Add(e, uint32(n)+96))
	R = *(*int32)(unsafe.Add(e, uint32(n)+100))
	eS = g5 - R
	if uint32(ai) <= uint32(eS) {
		goto aC
	}
	b4 = 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = R - b4
	m.StepsLeft = h - 1
	Fn3307(m, n, F, (eS+b4)&255, ai+b4)
	e = m.M
	h = m.StepsLeft
	ak = 0
q:
	if ak == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(e, uint32(x)+4))
	if 65536 <= uint32(b) {
		goto aD
	}
	if 128 <= uint32(b) {
		goto aE
	}
	ha = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[34]))))
	if ha != 1 {
		goto i
	}
	I = b
r:
	fB = I - 1114112
	if uint32(fB) <= 4293918719 {
		goto aF
	}
	he = int32(uint32(I)>>10) - 10304
	*(*uint16)(unsafe.Add(e, uint32(x)+14)) = uint16(he)
	fC = I&1023 | -9216
	fD = x + 12
aG:
	*(*uint16)(unsafe.Add(e, uint32(fD))) = uint16(fC)
	fE = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	hf = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if fE == hf {
		goto aH
	}
	fT = fE
aI:
	ho = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	fU = 1
	hp = int32(*(*uint16)(unsafe.Add(e, uint32(x)+14)))
	*(*uint16)(unsafe.Add(e, uint32(ho+fT<<(uint(fU)%32)))) = uint16(hp)
	hq = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	bd = hq + fU
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = bd
	if uint32(fB) < 4293918720 {
		gb = bd
		goto aJ
	}
	hr = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if hr == bd {
		goto aK
	}
	f9 = bd
aL:
	hA = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	hB = int32(*(*uint16)(unsafe.Add(e, uint32(x)+12)))
	*(*uint16)(unsafe.Add(e, uint32(hA+f9<<1))) = uint16(hB)
aM:
	hC = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	ga = hC + 1
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = ga
	gb = ga
aJ:
	gc = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	hD = *(*int32)(unsafe.Add(e, uint32(l0)+100))
	if uint32(gc) < uint32(hD) {
		bJ = gc
		bK = gb
		goto ax
	}
	goto aw
s:
	cu = 0
	goto H
i:
	cu = 1
	goto H
aN:
	ba = 6
	hb = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(a)>>(uint(ba)%32)))+uint32(_consts[35]))))
	hc = int32(*(*uint8)(unsafe.Add(e, uint32(a&63|hb<<(uint(ba)%32))+uint32(_consts[36]))))
	hd = int32(*(*uint8)(unsafe.Add(e, uint32(hc*ba)+uint32(_consts[37]))))
	if hd&ba != 0 {
		I = a
		goto r
	}
	goto i
ay:
	if F != 35 {
		goto aO
	}
aP:
	gT = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	if gT == bK {
		goto aQ
	}
	eh = bK
aR:
	g2 = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	*(*uint16)(unsafe.Add(e, uint32(g2+eh<<1))) = uint16(F)
	goto aM
aS:
	if F != 92 {
		goto i
	}
	m.StepsLeft = h - 1
	g3 = Fn11129(m, n, x+8, 940, 176)
	e = m.M
	h = m.StepsLeft
	if g3 == 0 {
		goto i
	}
	a = *(*int32)(unsafe.Add(e, uint32(x)+8))
	if 65536 <= uint32(a) {
		goto aT
	}
	if 127 < uint32(a) {
		goto aN
	}
	g4 = int32(*(*uint8)(unsafe.Add(e, uint32(a)+uint32(_consts[34]))))
	if g4 != 0 {
		I = a
		goto r
	}
	goto i
aO:
	gS = int32(*(*uint8)(unsafe.Add(e, uint32(F)+uint32(_consts[34]))))
	if gS&1 == 0 {
		goto aS
	}
	goto aP
aQ:
	ax = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if ax == l0+24 {
		goto aU
	}
	aW = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if aW == 0 {
		goto aV
	}
	if 536870911 < uint32(aW) {
		goto aW
	}
	aX = 1
	d3 = aW << 2
	af = aW<<(uint(aX)%32) | base.B2i32(uint32(aX) < uint32(aX<<(uint(0-base.I32_clz(d3-aX))%32)-d3))
J:
	if l0+24 == ax {
		goto aX
	}
	ea = 1
	eb = af << (uint(ea) % 32)
	m.StepsLeft = h - 1
	ec = Fn1064(m, ax, eb)
	e = m.M
	h = m.StepsLeft
	if ec != 0 {
		ef = ec
		goto K
	}
	bP = *(*int32)(unsafe.Add(e, uint32(j)))
	if bP&1 == 0 {
		goto aY
	}
	ed = bP & -2
	g0 = *(*int32)(unsafe.Add(e, uint32(ed)+112))
	m.StepsLeft = h - 1
	ee = Fn5610(m, g0, 2, eb, ax, ed)
	e = m.M
	h = m.StepsLeft
	if ee != 0 {
		ef = ee
		goto K
	}
	W = 0
n:
	if W == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	eh = g1
	goto aR
aW:
	bL = *(*int32)(unsafe.Add(e, uint32(j)))
	if bL&1 != 0 {
		goto aZ
	}
	gU = 1
	*(*uint8)(unsafe.Add(e, uint32(bL)+74)) = uint8(gU)
	W = 0
	goto n
aU:
	af = 64
	goto J
aV:
	af = 1
	goto J
aZ:
	m.StepsLeft = h - 1
	Fn6732(m, bL&-2)
	e = m.M
	h = m.StepsLeft
	W = 0
	goto n
L:
	W = eg
	goto n
aX:
	d4 = af << 1
	m.StepsLeft = h - 1
	d5 = Fn1061(m, d4)
	e = m.M
	h = m.StepsLeft
	if d5 == 0 {
		goto a0
	}
	d8 = ax
	bO = d5
a1:
	gY = *(*int32)(unsafe.Add(e, uint32(j)+8))
	d9 = gY << 1
	if d9 != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = bO
	W = 1
	goto n
a0:
	bM = *(*int32)(unsafe.Add(e, uint32(j)))
	if bM&1 == 0 {
		goto a4
	}
	d6 = bM & -2
	gW = *(*int32)(unsafe.Add(e, uint32(d6)+112))
	bN = 0
	m.StepsLeft = h - 1
	d7 = Fn5610(m, gW, bN, d4, bN, d6)
	e = m.M
	h = m.StepsLeft
	if d7 == bN {
		eg = 0
		goto L
	}
	gX = *(*int32)(unsafe.Add(e, uint32(j)+4))
	d8 = gX
	bO = d7
	goto a1
a4:
	gV = 1
	*(*uint8)(unsafe.Add(e, uint32(bM)+73)) = uint8(gV)
	W = 0
	goto n
a2:
	base.MemoryCopy(m, bO, d8, d9)
	goto a3
K:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = ef
	eg = ea
	goto L
aY:
	gZ = 1
	*(*uint8)(unsafe.Add(e, uint32(bP)+73)) = uint8(gZ)
	W = 0
	goto n
aT:
	if base.B2i32(uint32(a-70475) < 3)|base.B2i32(uint32(a-70471) < 2)|(base.B2i32(uint32(a-70459) < 10)|base.B2i32(uint32(a-70453) < 5)) != 0 {
		goto g
	}
	v = a & -2
	if base.B2i32(v == 70450)|base.B2i32(uint32(a-70442) < 7)|(base.B2i32(uint32(a-70419) < 22)|base.B2i32(uint32(a-70415) < 2))|base.B2i32(uint32(a-70405) < 8) != 0 {
		goto g
	}
	B = a & -4
	ay = 10
	bQ = 4
	ei = 18
	ej = 23
	ek = 22
	if base.B2i32(B == 70400)|base.B2i32(uint32(a-70384) < uint32(ay))|(base.B2i32(uint32(a-70320) < 59)|base.B2i32(uint32(a-70303) < uint32(ay)))|(base.B2i32(uint32(a-70287) < 15)|base.B2i32(uint32(a-70282) < uint32(bQ))|(base.B2i32(a == 70280)|base.B2i32(uint32(a-70272) < 7)))|(base.B2i32(uint32(a-70206) < uint32(bQ))|base.B2i32(uint32(a-70163) < 37)|(base.B2i32(a == 70108)|base.B2i32(uint32(a-70144) < uint32(ei)))|(base.B2i32(uint32(a-70094) < 13)|base.B2i32(uint32(a-70089) < uint32(bQ))|(base.B2i32(a == 70006)|base.B2i32(uint32(a-70016) < 69))))|(base.B2i32(B == 69956)|base.B2i32(uint32(a-69968) < 36)|(base.B2i32(uint32(a-69942) < uint32(ay))|base.B2i32(uint32(a-69888) < 53))|(base.B2i32(uint32(a-69872) < uint32(ay))|base.B2i32(uint32(a-69840) < 25)|(base.B2i32(a == 69826)|base.B2i32(uint32(a-69759) < 60)))|(base.B2i32(uint32(a-69734) < 16)|base.B2i32(uint32(a-69632) < 71)|(base.B2i32(uint32(a-69600) < uint32(ej))|base.B2i32(uint32(a-69552) < 21))|(base.B2i32(uint32(a-69488) < uint32(ek))|base.B2i32(uint32(a-69424) < 33)|(base.B2i32(a == 69415)|base.B2i32(uint32(a-69370) < 35)))))|(base.B2i32(v == 69296)|base.B2i32(uint32(a-69314) < 6)|(base.B2i32(uint32(a-69291) < 2)|base.B2i32(uint32(a-69248) < 42))|(base.B2i32(uint32(a-68975) < uint32(ej))|base.B2i32(uint32(a-68969) < 5)|(base.B2i32(uint32(a-68928) < 38)|base.B2i32(uint32(a-68912) < uint32(ay))))|(base.B2i32(uint32(a-68864) < 40)|base.B2i32(uint32(a&-65-68736) < 51)|(base.B2i32(uint32(a-68608) < 73)|base.B2i32(uint32(a-68480) < uint32(ei)))|(base.B2i32(uint32(a-68448) < 19)|base.B2i32(uint32(a-68416) < uint32(ek))|(base.B2i32(uint32(a-68352) < 54)|base.B2i32(uint32(a-68297) < 30))))) != 0 {
		goto g
	}
	az = a & -8
	aY = 29
	el = 3
	bR = 2
	bS = 26
	em = 22
	en = 19
	eo = 23
	ep = 6
	eq = 52
	er = 7
	bT = 15
	es = 11
	bU = 36
	et = 30
	if base.B2i32(az == 68288)|base.B2i32(uint32(a-68224) < uint32(aY))|(base.B2i32(a == 68159)|base.B2i32(uint32(a-68192) < uint32(aY)))|(base.B2i32(uint32(a-68152) < uint32(el))|base.B2i32(uint32(a-68121) < uint32(aY))|(base.B2i32(uint32(a-68117) < uint32(el))|base.B2i32(uint32(a-68108) < 8)))|(base.B2i32(B == 68096)|base.B2i32(uint32(a-68101) < uint32(bR))|(base.B2i32(v == 68030)|base.B2i32(uint32(a-67968) < 56))|(base.B2i32(uint32(a-67904) < uint32(bS))|base.B2i32(uint32(a-67872) < uint32(bS))|(base.B2i32(v == 67828)|base.B2i32(uint32(a-67840) < uint32(em)))))|(base.B2i32(uint32(a-67808) < uint32(en))|base.B2i32(uint32(a-67712) < 31)|(base.B2i32(uint32(a-67680) < uint32(eo))|base.B2i32(uint32(a-67647) < uint32(eo)))|(base.B2i32(a == 67644)|base.B2i32(uint32(a-67639) < uint32(bR))|(base.B2i32(a == 67592)|base.B2i32(uint32(a-67594) < 44)))|(base.B2i32(uint32(a-67584) < uint32(ep))|base.B2i32(uint32(a-67506) < 9)|(base.B2i32(uint32(a-67463) < 42)|base.B2i32(uint32(a-67456) < uint32(ep)))|(base.B2i32(az == 67424)|base.B2i32(uint32(a-67392) < uint32(em))|(base.B2i32(uint32(a-67072) < 311)|base.B2i32(uint32(a-67008) < uint32(eq))))))|(base.B2i32(uint32(a-67003) < uint32(bR))|base.B2i32(uint32(a-66995) < uint32(er))|(base.B2i32(uint32(a-66979) < uint32(bT))|base.B2i32(uint32(a-66967) < uint32(es)))|(base.B2i32(v == 66964)|base.B2i32(uint32(a-66956) < uint32(er))|(base.B2i32(uint32(a-66940) < uint32(bT))|base.B2i32(uint32(a-66928) < uint32(es))))|(base.B2i32(uint32(a-66864) < uint32(eq))|base.B2i32(uint32(a-66816) < 40)|(base.B2i32(uint32(a-66776) < uint32(bU))|base.B2i32(uint32(a-66736) < uint32(bU)))|(base.B2i32(uint32(a-66720) < 10)|base.B2i32(uint32(a-66560) < 158)|(base.B2i32(az == 66504)|base.B2i32(uint32(a-66513) < 5))))|(base.B2i32(uint32(a-66464) < uint32(bU))|base.B2i32(uint32(a-66432) < uint32(et))|(base.B2i32(uint32(a-66384) < 43)|base.B2i32(uint32(a-66349) < uint32(et)))|(base.B2i32(a&-32 == 66304)|base.B2i32(a == 66272)|(base.B2i32(uint32(a-66208) < 49)|base.B2i32(uint32(a-66176) < uint32(aY))))|(base.B2i32(a == 66045)|base.B2i32(uint32(a-65856) < 53)|(base.B2i32(uint32(a-65664) < 123)|base.B2i32(uint32(a-65616) < 14))|(base.B2i32(v == 65596)|base.B2i32(uint32(a-65599) < uint32(bT))|(base.B2i32(uint32(a-65576) < uint32(en))|base.B2i32(uint32(a-65536) < 12))))))|base.B2i32(uint32(a-65549) < uint32(bS)) != 0 {
		goto g
	}
	switch a - 70480 {
	case 0, 7:
		goto l
	default:
	}
	if uint32(a-70528) < 10 {
		goto g
	}
	eu = a - 70493
	if base.B2i32(uint32(eu) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(eu))%64)))&1) != 0 {
		goto l
	}
	if base.B2i32(uint32(a-70544) < 38)|base.B2i32(uint32(a-70583) < 10) != 0 {
		goto g
	}
	switch a - 70594 {
	case 0, 3:
		goto l
	default:
	}
	ev = 50
	ew = 55
	X = 8
	P = 25
	aA = 31
	Q = 7
	aZ = 5
	ag = 4
	ex = 65
	G = 2
	ey = 3
	a0 = 6
	ez = 23
	eA = 46
	o = 10
	ah = 9
	eB = 17
	eC = 57
	eD = 75
	eE = 45
	bV = 30
	eF = 22
	eG = 44
	eH = 74
	if base.B2i32(uint32(a-121403) < uint32(ev))|base.B2i32(uint32(a-121344) < uint32(ew))|(base.B2i32(uint32(a-120782) < uint32(ev))|base.B2i32(uint32(a-120772) < uint32(X)))|(base.B2i32(uint32(a-120746) < uint32(P))|base.B2i32(uint32(a-120714) < uint32(aA))|(base.B2i32(uint32(a-120688) < uint32(P))|base.B2i32(uint32(a-120656) < uint32(aA))))|(base.B2i32(uint32(a-120630) < uint32(P))|base.B2i32(uint32(a-120598) < uint32(aA))|(base.B2i32(uint32(a-120572) < uint32(P))|base.B2i32(uint32(a-120540) < uint32(aA)))|(base.B2i32(uint32(a-120514) < uint32(P))|base.B2i32(uint32(a-120488) < uint32(P))|(base.B2i32(uint32(a-120146) < 340)|base.B2i32(uint32(a-120138) < uint32(Q)))))|(base.B2i32(a == 120134)|base.B2i32(uint32(a-120128) < uint32(aZ))|(base.B2i32(uint32(a-120123) < uint32(ag))|base.B2i32(uint32(a-120094) < 28))|(base.B2i32(uint32(a-120086) < uint32(Q))|base.B2i32(uint32(a-120077) < uint32(X))|(base.B2i32(uint32(a-120071) < uint32(ag))|base.B2i32(uint32(a-120005) < uint32(ex))))|(base.B2i32(a == 119995)|base.B2i32(uint32(a-119997) < uint32(Q))|(base.B2i32(uint32(a-119982) < 12)|base.B2i32(uint32(a-119977) < uint32(ag)))|(base.B2i32(a == 119970)|base.B2i32(uint32(a-119973) < uint32(G))|(base.B2i32(v == 119966)|base.B2i32(uint32(a-119894) < 71)))))|(base.B2i32(uint32(a-119808) < 85)|base.B2i32(uint32(a-119362) < uint32(ey))|(base.B2i32(uint32(a-119210) < uint32(ag))|base.B2i32(uint32(a-119173) < uint32(Q)))|(base.B2i32(uint32(a-119163) < uint32(X))|base.B2i32(uint32(a-119149) < uint32(a0))|(base.B2i32(uint32(a-119141) < uint32(aZ))|base.B2i32(uint32(a-118576) < uint32(ez))))|(base.B2i32(uint32(a-118528) < uint32(eA))|base.B2i32(uint32(a-118000) < uint32(o))|(base.B2i32(uint32(a-113821) < uint32(G))|base.B2i32(uint32(a-113808) < uint32(o)))|(base.B2i32(uint32(a-113792) < uint32(ah))|base.B2i32(uint32(a-113776) < 13)|(base.B2i32(uint32(a-113664) < 107)|base.B2i32(uint32(a-110960) < 396))))|(base.B2i32(B == 110948)|base.B2i32(a == 110933)|(base.B2i32(a == 110898)|base.B2i32(uint32(a-110928) < uint32(ey)))|(base.B2i32(uint32(a-110592) < 291)|base.B2i32(uint32(a-110589) < uint32(G))|(base.B2i32(B == 110576)|base.B2i32(uint32(a-110581) < uint32(Q))))|(base.B2i32(uint32(a-101760) < 115)|base.B2i32(uint32(a-101631) < 32)|(base.B2i32(uint32(a-94208) < 7382)|base.B2i32(uint32(a-94192) < uint32(Q)))|(base.B2i32(v == 94176)|base.B2i32(uint32(a-94179) < uint32(G))|(base.B2i32(uint32(a-94095) < uint32(eB))|base.B2i32(uint32(a-94031) < uint32(eC)))))))|(base.B2i32(uint32(a-93952) < uint32(eD))|base.B2i32(uint32(a-93883) < uint32(P))|(base.B2i32(a&-64 == 93760)|base.B2i32(uint32(a-93856) < uint32(P)))|(base.B2i32(uint32(a-93552) < uint32(o))|base.B2i32(uint32(a-93504) < uint32(eE))|(base.B2i32(uint32(a-93053) < 19)|base.B2i32(uint32(a-93027) < 21)))|(base.B2i32(B == 92992)|base.B2i32(uint32(a-93008) < uint32(o))|(base.B2i32(uint32(a-92928) < uint32(ew))|base.B2i32(uint32(a-92912) < uint32(aZ)))|(base.B2i32(uint32(a-92880) < uint32(bV))|base.B2i32(uint32(a-92864) < uint32(o))|(base.B2i32(uint32(a-92784) < 79)|base.B2i32(uint32(a-92768) < uint32(o)))))|(base.B2i32(uint32(a-92736) < uint32(aA))|base.B2i32(uint32(a-92160) < 569)|(base.B2i32(uint32(a-90368) < 58)|base.B2i32(uint32(a-82944) < 583))|(base.B2i32(uint32(a-78944) < 3995)|base.B2i32(uint32(a-78912) < uint32(eF))|(base.B2i32(uint32(a-77824) < 1072)|base.B2i32(uint32(a-77712) < 97)))|(base.B2i32(uint32(a-74880) < 196)|base.B2i32(uint32(a-74752) < 111)|(base.B2i32(a == 73648)|base.B2i32(uint32(a-73728) < 922))|(base.B2i32(uint32(a-73552) < 11)|base.B2i32(uint32(a-73534) < uint32(aZ))|(base.B2i32(uint32(a-73490) < 41)|base.B2i32(uint32(a-73472) < uint32(eB))))))|(base.B2i32(uint32(a-73440) < uint32(ez))|base.B2i32(uint32(a-73184) < uint32(o))|(base.B2i32(uint32(a-73136) < uint32(eG))|base.B2i32(uint32(a-73120) < uint32(o)))|(base.B2i32(v == 73104)|base.B2i32(uint32(a-73107) < uint32(a0))|(base.B2i32(uint32(a-73066) < 37)|base.B2i32(uint32(a-73063) < uint32(G))))|(base.B2i32(uint32(a-73056) < uint32(a0))|base.B2i32(uint32(a-73040) < uint32(o))|(base.B2i32(v == 73020)|base.B2i32(uint32(a-73023) < uint32(ah)))|(base.B2i32(a == 73018)|base.B2i32(uint32(a-72971) < uint32(eG))|(base.B2i32(v == 72968)|base.B2i32(uint32(a-72960) < uint32(Q)))))|(base.B2i32(uint32(a-72873) < 14)|base.B2i32(uint32(a-72850) < uint32(eF))|(base.B2i32(uint32(a-72818) < uint32(bV))|base.B2i32(uint32(a-72784) < uint32(o)))|(base.B2i32(uint32(a-72760) < uint32(ah))|base.B2i32(uint32(a-72714) < uint32(eE))|(base.B2i32(uint32(a-72704) < uint32(ah))|base.B2i32(uint32(a-72688) < uint32(o))))|(base.B2i32(az == 72544)|base.B2i32(uint32(a-72640) < 33)|(base.B2i32(a == 72349)|base.B2i32(uint32(a-72368) < 73))|(base.B2i32(a == 72263)|base.B2i32(uint32(a-72272) < uint32(eH))|(base.B2i32(uint32(a-72192) < 63)|base.B2i32(uint32(a-72163) < uint32(G))))))))|(base.B2i32(uint32(a-72154) < uint32(X))|base.B2i32(uint32(a-72106) < uint32(eA))|(base.B2i32(az == 72096)|base.B2i32(uint32(a-72016) < uint32(o)))|(base.B2i32(uint32(a-71995) < uint32(ah))|base.B2i32(uint32(a-71991) < uint32(G))|(base.B2i32(uint32(a-71960) < uint32(bV))|base.B2i32(uint32(a-71957) < uint32(G))))|(base.B2i32(a == 71945)|base.B2i32(uint32(a-71948) < uint32(X))|(base.B2i32(uint32(a-71935) < uint32(X))|base.B2i32(uint32(a-71840) < uint32(eH)))|(base.B2i32(uint32(a-71680) < 59)|base.B2i32(uint32(a-71488) < uint32(Q))|(base.B2i32(uint32(a-71472) < uint32(o))|base.B2i32(uint32(a-71453) < 15))))|(base.B2i32(uint32(a-71424) < 27)|base.B2i32(uint32(a-71376) < 20)|(base.B2i32(uint32(a-71360) < uint32(o))|base.B2i32(uint32(a-71296) < uint32(eC)))|(base.B2i32(a == 71236)|base.B2i32(uint32(a-71248) < uint32(o))|(base.B2i32(uint32(a-71168) < uint32(ex))|base.B2i32(uint32(a-71128) < uint32(a0))))|(base.B2i32(uint32(a-71096) < uint32(ah))|base.B2i32(uint32(a-71040) < 54)|(base.B2i32(a == 70855)|base.B2i32(uint32(a-70864) < uint32(o)))|(base.B2i32(uint32(a-70784) < 70)|base.B2i32(uint32(a-70750) < uint32(ag))|(base.B2i32(uint32(a-70736) < uint32(o))|base.B2i32(uint32(a-70656) < uint32(eD))))))|(base.B2i32(uint32(a-70625) < uint32(G))|base.B2i32(uint32(a-70599) < uint32(ag))|base.B2i32(uint32(a-70604) < uint32(X)))) != 0 {
		goto g
	}
	eI = a - 121461
	if base.B2i32(eI == 0)|base.B2i32(eI == 15) != 0 {
		goto l
	}
	bW = 2
	eJ = 10
	a1 = 7
	eK = 15
	bX = 31
	eL = 5
	if base.B2i32(uint32(a-126497) < uint32(bW))|base.B2i32(uint32(a-126469) < 27)|(base.B2i32(B == 126464)|base.B2i32(uint32(a-125264) < uint32(eJ)))|(base.B2i32(uint32(a-125184) < 76)|base.B2i32(uint32(a-125136) < uint32(a1))|(base.B2i32(uint32(a-124928) < 197)|base.B2i32(uint32(a-124912) < uint32(eK))))|(base.B2i32(B == 124904)|base.B2i32(uint32(a-124909) < uint32(bW))|(base.B2i32(v == 124670)|base.B2i32(uint32(a-124896) < uint32(a1)))|(base.B2i32(uint32(a-124640) < 22)|base.B2i32(uint32(a-124608) < uint32(bX))|(base.B2i32(uint32(a-124368) < 43)|base.B2i32(uint32(a-124112) < 42))))|(base.B2i32(uint32(a-123584) < 58)|base.B2i32(uint32(a-123536) < uint32(bX))|(base.B2i32(a == 123214)|base.B2i32(uint32(a-123200) < uint32(eJ)))|(base.B2i32(uint32(a-123184) < 14)|base.B2i32(uint32(a-123136) < 45)|(base.B2i32(a == 123023)|base.B2i32(uint32(a-122928) < 62)))|(base.B2i32(uint32(a-122918) < uint32(eL))|base.B2i32(uint32(a-122915) < uint32(bW))|(base.B2i32(uint32(a-122907) < uint32(a1))|base.B2i32(uint32(a-122888) < 17))|(base.B2i32(uint32(a-122880) < uint32(a1))|base.B2i32(uint32(a-122661) < 6)|(base.B2i32(uint32(a-122624) < uint32(bX))|base.B2i32(uint32(a-121499) < uint32(eL))))))|base.B2i32(uint32(a-121505) < uint32(eK)) != 0 {
		goto g
	}
	switch a - 126500 {
	case 0, 3:
		goto l
	default:
	}
	if base.B2i32(B == 126516)|base.B2i32(uint32(a-126505) < 10) != 0 {
		goto g
	}
	eM = a - 126521
	if base.B2i32(uint32(eM) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(eM))%64)))&1) != 0 {
		goto l
	}
	eN = 10
	eO = 17
	eP = 4
	if base.B2i32(uint32(a-201552) < 8490)|base.B2i32(uint32(a-196608) < 4939)|(base.B2i32(uint32(a-194560) < 542)|base.B2i32(uint32(a-191472) < 622))|(base.B2i32(uint32(a-183984) < 7473)|base.B2i32(uint32(a-178208) < 5774)|(base.B2i32(uint32(a-173824) < 4382)|base.B2i32(uint32(a-131072) < 42720)))|(base.B2i32(uint32(a-130032) < uint32(eN))|base.B2i32(uint32(a-126635) < uint32(eO))|(base.B2i32(uint32(a-126629) < 5)|base.B2i32(uint32(a-126625) < 3))|(base.B2i32(uint32(a-126603) < uint32(eO))|base.B2i32(uint32(a-126592) < uint32(eN))|(base.B2i32(a == 126590)|base.B2i32(uint32(a-126585) < uint32(eP)))))|(base.B2i32(B == 126580)|base.B2i32(uint32(a-126572) < 7)|(base.B2i32(a == 126564)|base.B2i32(uint32(a-126567) < uint32(eP)))) != 0 {
		goto g
	}
	if uint32(a-126561) < 2 {
		goto l
	}
	bY = base.B2i32(uint32(a-917760) < 240)
M:
	if bY != 0 {
		I = a
		goto r
	}
	goto i
g:
	bY = 1
	goto M
l:
	bY = 1
	goto M
aB:
	g6 = *(*int32)(unsafe.Add(e, uint32(n)+100))
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = g6 - 1
	m.StepsLeft = h - 1
	Fn3306(m, n, F)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
az:
	ai = 1
	b0 = 128
	b1 = eQ
	b2 = 31
	goto I
aA:
	ai = 2
	b0 = 2048
	b1 = eQ
	b2 = 15
	goto I
v:
	if base.B2i32(a3&32736 != 864)&base.B2i32(uint32(ca) <= 1114111) == 0 {
		goto a5
	}
	if uint32(aj) < uint32(b0) {
		goto a6
	}
	*(*int32)(unsafe.Add(e, uint32(x+4))) = aj
	ak = 1
	goto q
a7:
	eZ = b7 << 6
	a3 = b7
	aj = eZ | eY&63
	a4 = b8
	ca = eZ
	goto v
w:
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b9 - a2
	m.StepsLeft = h - 1
	Fn3308(m, n, a2)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
a8:
	eU = bZ & b2
	eV = eU << 6
	b5 = eV | eT&63
	if eR == 192 {
		goto a9
	}
	b6 = R + 2
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b6
	eW = int32(*(*int8)(unsafe.Add(e, uint32(R)+1)))
	if -65 < eW {
		b9 = b6
		a2 = 3
		goto w
	}
	eX = b5 << 6
	b7 = eX | eW&63
	if b1 == 0 {
		goto ba
	}
	b8 = R + 3
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b8
	eY = int32(*(*int8)(unsafe.Add(e, uint32(R)+2)))
	if eY <= -65 {
		goto a7
	}
	b9 = b8
	a2 = 4
	goto w
aC:
	b3 = R + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = b3
	eT = int32(*(*int8)(unsafe.Add(e, uint32(R))))
	if eT < -64 {
		goto a8
	}
	b9 = b3
	a2 = 2
	goto w
a9:
	a3 = eU
	aj = b5
	a4 = b3
	ca = eV
	goto v
ba:
	a3 = b5
	aj = b7
	a4 = b6
	ca = eX
	goto v
a5:
	e0 = ai + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = a4 - e0
	if a3&131040 == 864 {
		goto bb
	}
	e1 = 8561246
bc:
	m.StepsLeft = h - 1
	Fn3309(m, n, aj, e0, e1)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
bb:
	e1 = 8502864
	goto bc
a6:
	e2 = ai + 1
	*(*int32)(unsafe.Add(e, uint32(n)+100)) = a4 - e2
	m.StepsLeft = h - 1
	Fn3309(m, n, aj, e2, 8477703)
	e = m.M
	h = m.StepsLeft
	ak = 0
	goto q
aD:
	if base.B2i32(uint32(b-70475) < 3)|base.B2i32(uint32(b-70471) < 2)|(base.B2i32(uint32(b-70459) < 10)|base.B2i32(uint32(b-70453) < 5)) != 0 {
		goto h
	}
	w = b & -2
	if base.B2i32(w == 70450)|base.B2i32(uint32(b-70442) < 7)|(base.B2i32(uint32(b-70419) < 22)|base.B2i32(uint32(b-70415) < 2))|base.B2i32(uint32(b-70405) < 8) != 0 {
		goto h
	}
	C = b & -4
	aB = 10
	cb = 4
	e3 = 18
	e4 = 23
	e5 = 22
	if base.B2i32(C == 70400)|base.B2i32(uint32(b-70384) < uint32(aB))|(base.B2i32(uint32(b-70320) < 59)|base.B2i32(uint32(b-70303) < uint32(aB)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < uint32(cb))|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < 7)))|(base.B2i32(uint32(b-70206) < uint32(cb))|base.B2i32(uint32(b-70163) < 37)|(base.B2i32(b == 70108)|base.B2i32(uint32(b-70144) < uint32(e3)))|(base.B2i32(uint32(b-70094) < 13)|base.B2i32(uint32(b-70089) < uint32(cb))|(base.B2i32(b == 70006)|base.B2i32(uint32(b-70016) < 69))))|(base.B2i32(C == 69956)|base.B2i32(uint32(b-69968) < 36)|(base.B2i32(uint32(b-69942) < uint32(aB))|base.B2i32(uint32(b-69888) < 53))|(base.B2i32(uint32(b-69872) < uint32(aB))|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69826)|base.B2i32(uint32(b-69759) < 60)))|(base.B2i32(uint32(b-69734) < 16)|base.B2i32(uint32(b-69632) < 71)|(base.B2i32(uint32(b-69600) < uint32(e4))|base.B2i32(uint32(b-69552) < 21))|(base.B2i32(uint32(b-69488) < uint32(e5))|base.B2i32(uint32(b-69424) < 33)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69370) < 35)))))|(base.B2i32(w == 69296)|base.B2i32(uint32(b-69314) < 6)|(base.B2i32(uint32(b-69291) < 2)|base.B2i32(uint32(b-69248) < 42))|(base.B2i32(uint32(b-68975) < uint32(e4))|base.B2i32(uint32(b-68969) < 5)|(base.B2i32(uint32(b-68928) < 38)|base.B2i32(uint32(b-68912) < uint32(aB))))|(base.B2i32(uint32(b-68864) < 40)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < uint32(e3)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < uint32(e5))|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < 30))))) != 0 {
		goto h
	}
	aC = b & -8
	a5 = 29
	e6 = 3
	cc = 2
	cd = 26
	e7 = 22
	e8 = 19
	e9 = 23
	fa = 6
	fb = 52
	fc = 7
	ce = 15
	fd = 11
	cf = 36
	fe = 30
	if base.B2i32(aC == 68288)|base.B2i32(uint32(b-68224) < uint32(a5))|(base.B2i32(b == 68159)|base.B2i32(uint32(b-68192) < uint32(a5)))|(base.B2i32(uint32(b-68152) < uint32(e6))|base.B2i32(uint32(b-68121) < uint32(a5))|(base.B2i32(uint32(b-68117) < uint32(e6))|base.B2i32(uint32(b-68108) < 8)))|(base.B2i32(C == 68096)|base.B2i32(uint32(b-68101) < uint32(cc))|(base.B2i32(w == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(cd))|base.B2i32(uint32(b-67872) < uint32(cd))|(base.B2i32(w == 67828)|base.B2i32(uint32(b-67840) < uint32(e7)))))|(base.B2i32(uint32(b-67808) < uint32(e8))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(e9))|base.B2i32(uint32(b-67647) < uint32(e9)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(cc))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44)))|(base.B2i32(uint32(b-67584) < uint32(fa))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(fa)))|(base.B2i32(aC == 67424)|base.B2i32(uint32(b-67392) < uint32(e7))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(fb))))))|(base.B2i32(uint32(b-67003) < uint32(cc))|base.B2i32(uint32(b-66995) < uint32(fc))|(base.B2i32(uint32(b-66979) < uint32(ce))|base.B2i32(uint32(b-66967) < uint32(fd)))|(base.B2i32(w == 66964)|base.B2i32(uint32(b-66956) < uint32(fc))|(base.B2i32(uint32(b-66940) < uint32(ce))|base.B2i32(uint32(b-66928) < uint32(fd))))|(base.B2i32(uint32(b-66864) < uint32(fb))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(cf))|base.B2i32(uint32(b-66736) < uint32(cf)))|(base.B2i32(uint32(b-66720) < 10)|base.B2i32(uint32(b-66560) < 158)|(base.B2i32(aC == 66504)|base.B2i32(uint32(b-66513) < 5))))|(base.B2i32(uint32(b-66464) < uint32(cf))|base.B2i32(uint32(b-66432) < uint32(fe))|(base.B2i32(uint32(b-66384) < 43)|base.B2i32(uint32(b-66349) < uint32(fe)))|(base.B2i32(b&-32 == 66304)|base.B2i32(b == 66272)|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < uint32(a5))))|(base.B2i32(b == 66045)|base.B2i32(uint32(b-65856) < 53)|(base.B2i32(uint32(b-65664) < 123)|base.B2i32(uint32(b-65616) < 14))|(base.B2i32(w == 65596)|base.B2i32(uint32(b-65599) < uint32(ce))|(base.B2i32(uint32(b-65576) < uint32(e8))|base.B2i32(uint32(b-65536) < 12))))))|base.B2i32(uint32(b-65549) < uint32(cd)) != 0 {
		goto h
	}
	switch b - 70480 {
	case 0, 7:
		goto m
	default:
	}
	if uint32(b-70528) < 10 {
		goto h
	}
	ff = b - 70493
	if base.B2i32(uint32(ff) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(ff))%64)))&1) != 0 {
		goto m
	}
	if base.B2i32(uint32(b-70544) < 38)|base.B2i32(uint32(b-70583) < 10) != 0 {
		goto h
	}
	switch b - 70594 {
	case 0, 3:
		goto m
	default:
	}
	fg = 50
	fh = 55
	Y = 8
	S = 25
	aD = 31
	T = 7
	a6 = 5
	al = 4
	fi = 65
	H = 2
	fj = 3
	a7 = 6
	fk = 23
	fl = 46
	p = 10
	am = 9
	fm = 17
	fn = 57
	fo = 75
	fp = 45
	cg = 30
	fq = 22
	fr = 44
	fs = 74
	if base.B2i32(uint32(b-121403) < uint32(fg))|base.B2i32(uint32(b-121344) < uint32(fh))|(base.B2i32(uint32(b-120782) < uint32(fg))|base.B2i32(uint32(b-120772) < uint32(Y)))|(base.B2i32(uint32(b-120746) < uint32(S))|base.B2i32(uint32(b-120714) < uint32(aD))|(base.B2i32(uint32(b-120688) < uint32(S))|base.B2i32(uint32(b-120656) < uint32(aD))))|(base.B2i32(uint32(b-120630) < uint32(S))|base.B2i32(uint32(b-120598) < uint32(aD))|(base.B2i32(uint32(b-120572) < uint32(S))|base.B2i32(uint32(b-120540) < uint32(aD)))|(base.B2i32(uint32(b-120514) < uint32(S))|base.B2i32(uint32(b-120488) < uint32(S))|(base.B2i32(uint32(b-120146) < 340)|base.B2i32(uint32(b-120138) < uint32(T)))))|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120128) < uint32(a6))|(base.B2i32(uint32(b-120123) < uint32(al))|base.B2i32(uint32(b-120094) < 28))|(base.B2i32(uint32(b-120086) < uint32(T))|base.B2i32(uint32(b-120077) < uint32(Y))|(base.B2i32(uint32(b-120071) < uint32(al))|base.B2i32(uint32(b-120005) < uint32(fi))))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119997) < uint32(T))|(base.B2i32(uint32(b-119982) < 12)|base.B2i32(uint32(b-119977) < uint32(al)))|(base.B2i32(b == 119970)|base.B2i32(uint32(b-119973) < uint32(H))|(base.B2i32(w == 119966)|base.B2i32(uint32(b-119894) < 71)))))|(base.B2i32(uint32(b-119808) < 85)|base.B2i32(uint32(b-119362) < uint32(fj))|(base.B2i32(uint32(b-119210) < uint32(al))|base.B2i32(uint32(b-119173) < uint32(T)))|(base.B2i32(uint32(b-119163) < uint32(Y))|base.B2i32(uint32(b-119149) < uint32(a7))|(base.B2i32(uint32(b-119141) < uint32(a6))|base.B2i32(uint32(b-118576) < uint32(fk))))|(base.B2i32(uint32(b-118528) < uint32(fl))|base.B2i32(uint32(b-118000) < uint32(p))|(base.B2i32(uint32(b-113821) < uint32(H))|base.B2i32(uint32(b-113808) < uint32(p)))|(base.B2i32(uint32(b-113792) < uint32(am))|base.B2i32(uint32(b-113776) < 13)|(base.B2i32(uint32(b-113664) < 107)|base.B2i32(uint32(b-110960) < 396))))|(base.B2i32(C == 110948)|base.B2i32(b == 110933)|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110928) < uint32(fj)))|(base.B2i32(uint32(b-110592) < 291)|base.B2i32(uint32(b-110589) < uint32(H))|(base.B2i32(C == 110576)|base.B2i32(uint32(b-110581) < uint32(T))))|(base.B2i32(uint32(b-101760) < 115)|base.B2i32(uint32(b-101631) < 32)|(base.B2i32(uint32(b-94208) < 7382)|base.B2i32(uint32(b-94192) < uint32(T)))|(base.B2i32(w == 94176)|base.B2i32(uint32(b-94179) < uint32(H))|(base.B2i32(uint32(b-94095) < uint32(fm))|base.B2i32(uint32(b-94031) < uint32(fn)))))))|(base.B2i32(uint32(b-93952) < uint32(fo))|base.B2i32(uint32(b-93883) < uint32(S))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93856) < uint32(S)))|(base.B2i32(uint32(b-93552) < uint32(p))|base.B2i32(uint32(b-93504) < uint32(fp))|(base.B2i32(uint32(b-93053) < 19)|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(C == 92992)|base.B2i32(uint32(b-93008) < uint32(p))|(base.B2i32(uint32(b-92928) < uint32(fh))|base.B2i32(uint32(b-92912) < uint32(a6)))|(base.B2i32(uint32(b-92880) < uint32(cg))|base.B2i32(uint32(b-92864) < uint32(p))|(base.B2i32(uint32(b-92784) < 79)|base.B2i32(uint32(b-92768) < uint32(p)))))|(base.B2i32(uint32(b-92736) < uint32(aD))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < 58)|base.B2i32(uint32(b-82944) < 583))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78912) < uint32(fq))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97)))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922))|(base.B2i32(uint32(b-73552) < 11)|base.B2i32(uint32(b-73534) < uint32(a6))|(base.B2i32(uint32(b-73490) < 41)|base.B2i32(uint32(b-73472) < uint32(fm))))))|(base.B2i32(uint32(b-73440) < uint32(fk))|base.B2i32(uint32(b-73184) < uint32(p))|(base.B2i32(uint32(b-73136) < uint32(fr))|base.B2i32(uint32(b-73120) < uint32(p)))|(base.B2i32(w == 73104)|base.B2i32(uint32(b-73107) < uint32(a7))|(base.B2i32(uint32(b-73066) < 37)|base.B2i32(uint32(b-73063) < uint32(H))))|(base.B2i32(uint32(b-73056) < uint32(a7))|base.B2i32(uint32(b-73040) < uint32(p))|(base.B2i32(w == 73020)|base.B2i32(uint32(b-73023) < uint32(am)))|(base.B2i32(b == 73018)|base.B2i32(uint32(b-72971) < uint32(fr))|(base.B2i32(w == 72968)|base.B2i32(uint32(b-72960) < uint32(T)))))|(base.B2i32(uint32(b-72873) < 14)|base.B2i32(uint32(b-72850) < uint32(fq))|(base.B2i32(uint32(b-72818) < uint32(cg))|base.B2i32(uint32(b-72784) < uint32(p)))|(base.B2i32(uint32(b-72760) < uint32(am))|base.B2i32(uint32(b-72714) < uint32(fp))|(base.B2i32(uint32(b-72704) < uint32(am))|base.B2i32(uint32(b-72688) < uint32(p))))|(base.B2i32(aC == 72544)|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|(base.B2i32(b == 72263)|base.B2i32(uint32(b-72272) < uint32(fs))|(base.B2i32(uint32(b-72192) < 63)|base.B2i32(uint32(b-72163) < uint32(H))))))))|(base.B2i32(uint32(b-72154) < uint32(Y))|base.B2i32(uint32(b-72106) < uint32(fl))|(base.B2i32(aC == 72096)|base.B2i32(uint32(b-72016) < uint32(p)))|(base.B2i32(uint32(b-71995) < uint32(am))|base.B2i32(uint32(b-71991) < uint32(H))|(base.B2i32(uint32(b-71960) < uint32(cg))|base.B2i32(uint32(b-71957) < uint32(H))))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71948) < uint32(Y))|(base.B2i32(uint32(b-71935) < uint32(Y))|base.B2i32(uint32(b-71840) < uint32(fs)))|(base.B2i32(uint32(b-71680) < 59)|base.B2i32(uint32(b-71488) < uint32(T))|(base.B2i32(uint32(b-71472) < uint32(p))|base.B2i32(uint32(b-71453) < 15))))|(base.B2i32(uint32(b-71424) < 27)|base.B2i32(uint32(b-71376) < 20)|(base.B2i32(uint32(b-71360) < uint32(p))|base.B2i32(uint32(b-71296) < uint32(fn)))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71248) < uint32(p))|(base.B2i32(uint32(b-71168) < uint32(fi))|base.B2i32(uint32(b-71128) < uint32(a7))))|(base.B2i32(uint32(b-71096) < uint32(am))|base.B2i32(uint32(b-71040) < 54)|(base.B2i32(b == 70855)|base.B2i32(uint32(b-70864) < uint32(p)))|(base.B2i32(uint32(b-70784) < 70)|base.B2i32(uint32(b-70750) < uint32(al))|(base.B2i32(uint32(b-70736) < uint32(p))|base.B2i32(uint32(b-70656) < uint32(fo))))))|(base.B2i32(uint32(b-70625) < uint32(H))|base.B2i32(uint32(b-70599) < uint32(al))|base.B2i32(uint32(b-70604) < uint32(Y)))) != 0 {
		goto h
	}
	ft = b - 121461
	if base.B2i32(ft == 0)|base.B2i32(ft == 15) != 0 {
		goto m
	}
	ch = 2
	fu = 10
	a8 = 7
	fv = 15
	ci = 31
	fw = 5
	if base.B2i32(uint32(b-126497) < uint32(ch))|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(C == 126464)|base.B2i32(uint32(b-125264) < uint32(fu)))|(base.B2i32(uint32(b-125184) < 76)|base.B2i32(uint32(b-125136) < uint32(a8))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < uint32(fv))))|(base.B2i32(C == 124904)|base.B2i32(uint32(b-124909) < uint32(ch))|(base.B2i32(w == 124670)|base.B2i32(uint32(b-124896) < uint32(a8)))|(base.B2i32(uint32(b-124640) < 22)|base.B2i32(uint32(b-124608) < uint32(ci))|(base.B2i32(uint32(b-124368) < 43)|base.B2i32(uint32(b-124112) < 42))))|(base.B2i32(uint32(b-123584) < 58)|base.B2i32(uint32(b-123536) < uint32(ci))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123200) < uint32(fu)))|(base.B2i32(uint32(b-123184) < 14)|base.B2i32(uint32(b-123136) < 45)|(base.B2i32(b == 123023)|base.B2i32(uint32(b-122928) < 62)))|(base.B2i32(uint32(b-122918) < uint32(fw))|base.B2i32(uint32(b-122915) < uint32(ch))|(base.B2i32(uint32(b-122907) < uint32(a8))|base.B2i32(uint32(b-122888) < 17))|(base.B2i32(uint32(b-122880) < uint32(a8))|base.B2i32(uint32(b-122661) < 6)|(base.B2i32(uint32(b-122624) < uint32(ci))|base.B2i32(uint32(b-121499) < uint32(fw))))))|base.B2i32(uint32(b-121505) < uint32(fv)) != 0 {
		goto h
	}
	switch b - 126500 {
	case 0, 3:
		goto m
	default:
	}
	if base.B2i32(C == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto h
	}
	fx = b - 126521
	if base.B2i32(uint32(fx) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fx))%64)))&1) != 0 {
		goto m
	}
	fy = 10
	fz = 17
	fA = 4
	if base.B2i32(uint32(b-201552) < 8490)|base.B2i32(uint32(b-196608) < 4939)|(base.B2i32(uint32(b-194560) < 542)|base.B2i32(uint32(b-191472) < 622))|(base.B2i32(uint32(b-183984) < 7473)|base.B2i32(uint32(b-178208) < 5774)|(base.B2i32(uint32(b-173824) < 4382)|base.B2i32(uint32(b-131072) < 42720)))|(base.B2i32(uint32(b-130032) < uint32(fy))|base.B2i32(uint32(b-126635) < uint32(fz))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3))|(base.B2i32(uint32(b-126603) < uint32(fz))|base.B2i32(uint32(b-126592) < uint32(fy))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(fA)))))|(base.B2i32(C == 126580)|base.B2i32(uint32(b-126572) < 7)|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(fA)))) != 0 {
		goto h
	}
	if uint32(b-126561) < 2 {
		goto m
	}
	cj = base.B2i32(uint32(b-917760) < 240)
N:
	if cj != 0 {
		I = b
		goto r
	}
	goto i
h:
	cj = 1
	goto N
m:
	cj = 1
	goto N
aE:
	a9 = 6
	g7 = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(b)>>(uint(a9)%32)))+uint32(_consts[35]))))
	g8 = int32(*(*uint8)(unsafe.Add(e, uint32(b&63|g7<<(uint(a9)%32))+uint32(_consts[36]))))
	g9 = int32(*(*uint8)(unsafe.Add(e, uint32(g8*a9)+uint32(_consts[37]))))
	if g9&a9 != 0 {
		I = b
		goto r
	}
	goto i
aF:
	fC = I
	fD = x + 14
	goto aG
aH:
	aE = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aE == l0+24 {
		goto bd
	}
	bb = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if bb == 0 {
		goto be
	}
	if 536870911 < uint32(bb) {
		goto bf
	}
	bc = 1
	fF = bb << 2
	an = bb<<(uint(bc)%32) | base.B2i32(uint32(bc) < uint32(bc<<(uint(0-base.I32_clz(fF-bc))%32)-fF))
O:
	if l0+24 == aE {
		goto bg
	}
	fM = 1
	fN = an << (uint(fM) % 32)
	m.StepsLeft = h - 1
	fO = Fn1064(m, aE, fN)
	e = m.M
	h = m.StepsLeft
	if fO != 0 {
		fR = fO
		goto P
	}
	co = *(*int32)(unsafe.Add(e, uint32(j)))
	if co&1 == 0 {
		goto bh
	}
	fP = co & -2
	hm = *(*int32)(unsafe.Add(e, uint32(fP)+112))
	m.StepsLeft = h - 1
	fQ = Fn5610(m, hm, 2, fN, aE, fP)
	e = m.M
	h = m.StepsLeft
	if fQ != 0 {
		fR = fQ
		goto P
	}
	Z = 0
o:
	if Z == 0 {
		goto s
	}
	hn = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	fT = hn
	goto aI
bf:
	ck = *(*int32)(unsafe.Add(e, uint32(j)))
	if ck&1 != 0 {
		goto bi
	}
	hg = 1
	*(*uint8)(unsafe.Add(e, uint32(ck)+74)) = uint8(hg)
	Z = 0
	goto o
bd:
	an = 64
	goto O
be:
	an = 1
	goto O
bi:
	m.StepsLeft = h - 1
	Fn6732(m, ck&-2)
	e = m.M
	h = m.StepsLeft
	Z = 0
	goto o
Q:
	Z = fS
	goto o
bg:
	fG = an << 1
	m.StepsLeft = h - 1
	fH = Fn1061(m, fG)
	e = m.M
	h = m.StepsLeft
	if fH == 0 {
		goto bj
	}
	fK = aE
	cn = fH
bk:
	hk = *(*int32)(unsafe.Add(e, uint32(j)+8))
	fL = hk << 1
	if fL != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = cn
	Z = 1
	goto o
bj:
	cl = *(*int32)(unsafe.Add(e, uint32(j)))
	if cl&1 == 0 {
		goto bn
	}
	fI = cl & -2
	hi = *(*int32)(unsafe.Add(e, uint32(fI)+112))
	cm = 0
	m.StepsLeft = h - 1
	fJ = Fn5610(m, hi, cm, fG, cm, fI)
	e = m.M
	h = m.StepsLeft
	if fJ == cm {
		fS = 0
		goto Q
	}
	hj = *(*int32)(unsafe.Add(e, uint32(j)+4))
	fK = hj
	cn = fJ
	goto bk
bn:
	hh = 1
	*(*uint8)(unsafe.Add(e, uint32(cl)+73)) = uint8(hh)
	Z = 0
	goto o
bl:
	base.MemoryCopy(m, cn, fK, fL)
	goto bm
P:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = fR
	fS = fM
	goto Q
bh:
	hl = 1
	*(*uint8)(unsafe.Add(e, uint32(co)+73)) = uint8(hl)
	Z = 0
	goto o
aK:
	aF = *(*int32)(unsafe.Add(e, uint32(j)+4))
	if aF == l0+24 {
		goto bo
	}
	be = *(*int32)(unsafe.Add(e, uint32(j)+8))
	if be == 0 {
		goto bp
	}
	if 536870911 < uint32(be) {
		goto bq
	}
	bf = 1
	fV = be << 2
	ao = be<<(uint(bf)%32) | base.B2i32(uint32(bf) < uint32(bf<<(uint(0-base.I32_clz(fV-bf))%32)-fV))
R:
	if l0+24 == aF {
		goto br
	}
	f2 = 1
	f3 = ao << (uint(f2) % 32)
	m.StepsLeft = h - 1
	f4 = Fn1064(m, aF, f3)
	e = m.M
	h = m.StepsLeft
	if f4 != 0 {
		f7 = f4
		goto S
	}
	ct = *(*int32)(unsafe.Add(e, uint32(j)))
	if ct&1 == 0 {
		goto bs
	}
	f5 = ct & -2
	hy = *(*int32)(unsafe.Add(e, uint32(f5)+112))
	m.StepsLeft = h - 1
	f6 = Fn5610(m, hy, 2, f3, aF, f5)
	e = m.M
	h = m.StepsLeft
	if f6 != 0 {
		f7 = f6
		goto S
	}
	aa = 0
p:
	if aa == 0 {
		goto s
	}
	hz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	f9 = hz
	goto aL
bq:
	cp = *(*int32)(unsafe.Add(e, uint32(j)))
	if cp&1 != 0 {
		goto bt
	}
	hs = 1
	*(*uint8)(unsafe.Add(e, uint32(cp)+74)) = uint8(hs)
	aa = 0
	goto p
bo:
	ao = 64
	goto R
bp:
	ao = 1
	goto R
bt:
	m.StepsLeft = h - 1
	Fn6732(m, cp&-2)
	e = m.M
	h = m.StepsLeft
	aa = 0
	goto p
T:
	aa = f8
	goto p
br:
	fW = ao << 1
	m.StepsLeft = h - 1
	fX = Fn1061(m, fW)
	e = m.M
	h = m.StepsLeft
	if fX == 0 {
		goto bu
	}
	f0 = aF
	cs = fX
bv:
	hw = *(*int32)(unsafe.Add(e, uint32(j)+8))
	f1 = hw << 1
	if f1 != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ao
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = cs
	aa = 1
	goto p
bu:
	cq = *(*int32)(unsafe.Add(e, uint32(j)))
	if cq&1 == 0 {
		goto by
	}
	fY = cq & -2
	hu = *(*int32)(unsafe.Add(e, uint32(fY)+112))
	cr = 0
	m.StepsLeft = h - 1
	fZ = Fn5610(m, hu, cr, fW, cr, fY)
	e = m.M
	h = m.StepsLeft
	if fZ == cr {
		f8 = 0
		goto T
	}
	hv = *(*int32)(unsafe.Add(e, uint32(j)+4))
	f0 = hv
	cs = fZ
	goto bv
by:
	ht = 1
	*(*uint8)(unsafe.Add(e, uint32(cq)+73)) = uint8(ht)
	aa = 0
	goto p
bw:
	base.MemoryCopy(m, cs, f0, f1)
	goto bx
S:
	*(*int32)(unsafe.Add(e, uint32(j)+12)) = ao
	*(*int32)(unsafe.Add(e, uint32(j)+4)) = f7
	f8 = f2
	goto T
bs:
	hx = 1
	*(*uint8)(unsafe.Add(e, uint32(ct)+73)) = uint8(hx)
	aa = 0
	goto p
B:
	jN = *(*int32)(unsafe.Add(e, uint32(l0)+88))
	jO = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	if l2 != 0 {
		goto bz
	}
	gu = 1
bA:
	m.StepsLeft = h - 1
	jP = Fn3177(m, jN, jO, gu, cv)
	e = m.M
	h = m.StepsLeft
	bg = jP
	goto G
c:
	gm = q << 3
	jE = *(*int32)(unsafe.Add(e, uint32(gm)+uint32(_consts[38])))
	cw = l2
	gn = cv
	cx = jE
bB:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	jF = int32(*(*uint8)(unsafe.Add(e, uint32(cw))))
	jG = int32(*(*uint8)(unsafe.Add(e, uint32(cx))))
	if jF != jG {
		g = f
		goto a
	}
	cy = 1
	gp = gn - cy
	if gp != 0 {
		cw = cw + cy
		gn = gp
		cx = cx + cy
		goto bB
	}
	g = gm + 25397712
	goto a
bC:
	q = 32
	goto c
b:
	cz = i<<3 + 25397712
	goto am
bD:
	i = 51
	goto b
al:
	jD = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch jD - 109 {
	case 0:
		q = 37
		goto c
	case 1:
		goto bE
	default:
		g = f
		goto a
	}
ak:
	jC = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jC - 105 {
	case 0:
		q = 38
		goto c
	default:
		g = f
		goto a
	case 7:
		goto bF
	}
aj:
	jA = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	gl = jA - 98
	if gl == 0 {
		q = 8
		goto c
	}
	if gl != 12 {
		g = f
		goto a
	}
	jB = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jB - 99 {
	case 0:
		q = 7
		goto c
	default:
		g = f
		goto a
	case 3:
		goto bG
	}
ai:
	jy = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jy - 100 {
	case 0:
		q = 9
		goto c
	case 1:
		goto bH
	case 2:
		goto bI
	default:
		g = f
		goto a
	case 12:
		goto bJ
	}
ah:
	jc = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch jc - 100 {
	case 0:
		q = 10
		goto c
	case 1:
		goto bC
	default:
		g = f
		goto a
	case 5:
		goto bK
	case 12:
		goto bL
	case 14:
		goto bM
	case 15:
		goto bN
	case 16:
		goto bO
	}
ag:
	it = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	switch it - 97 {
	case 0:
		goto bP
	default:
		g = f
		goto a
	case 2:
		goto bQ
	case 4:
		goto bR
	case 8:
		goto bS
	case 11:
		goto bT
	case 13:
		goto bU
	case 14:
		goto bV
	case 18:
		goto bW
	}
af:
	h1 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	switch h1 - 105 {
	case 0:
		goto bX
	default:
		g = f
		goto a
	case 3:
		goto bY
	case 6:
		goto bZ
	case 10:
		goto b0
	case 11:
		goto b1
	case 12:
		goto b2
	}
ae:
	hR = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	switch hR - 114 {
	case 0:
		goto b3
	default:
		g = f
		goto a
	case 2:
		goto b4
	case 5:
		goto b5
	case 7:
		goto b6
	}
ad:
	hM = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch hM - 102 {
	case 0:
		goto b7
	default:
		g = f
		goto a
	case 8:
		goto b8
	case 9:
		goto b9
	case 13:
	}
	hQ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hQ != 97 {
		g = f
		goto a
	}
	i = 43
	goto b
b9:
	hP = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hP != 100 {
		g = f
		goto a
	}
	i = 11
	goto b
b8:
	hO = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hO != 105 {
		g = f
		goto a
	}
	i = 17
	goto b
b7:
	hN = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch hN - 105 {
	case 0:
		i = 16
		goto b
	default:
		g = f
		goto a
	case 6:
		goto bD
	}
b6:
	hZ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hZ != 116 {
		g = f
		goto a
	}
	h0 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h0 != 114 {
		g = f
		goto a
	}
	i = 24
	goto b
b5:
	hX = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if hX != 110 {
		g = f
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hY != 101 {
		g = f
		goto a
	}
	i = 19
	goto b
b4:
	hV = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hV != 101 {
		g = f
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch hW - 103 {
	case 0:
		i = 48
		goto b
	default:
		g = f
		goto a
	case 5:
		goto ca
	case 12:
		goto cb
	}
b3:
	hS = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	gf = hS - 102
	if gf != 0 {
		goto cc
	}
	hT = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hT != 111 {
		g = f
		goto a
	}
	i = 14
	goto b
cd:
	hU = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if hU != 97 {
		g = f
		goto a
	}
	i = 27
	goto b
cc:
	if gf == 16 {
		goto cd
	}
	g = f
	goto a
cb:
	i = 52
	goto b
ca:
	i = 49
	goto b
b2:
	io = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	gg = io - 101
	if gg != 0 {
		goto ce
	}
	ip = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ip != 109 {
		g = f
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iq != 110 {
		g = f
		goto a
	}
	i = 36
	goto b
b1:
	ij = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch ij - 109 {
	case 0:
		goto cf
	default:
		g = f
		goto a
	case 10:
		goto cg
	}
b0:
	id = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	switch id - 97 {
	case 0:
		goto ch
	default:
		g = f
		goto a
	case 11:
		goto ci
	}
bZ:
	ia = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ia != 102 {
		g = f
		goto a
	}
	ib = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if ib != 114 {
		g = f
		goto a
	}
	ic = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ic != 109 {
		g = f
		goto a
	}
	i = 47
	goto b
bY:
	h7 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if h7 != 110 {
		g = f
		goto a
	}
	h8 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h8 != 117 {
		g = f
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h9 != 108 {
		g = f
		goto a
	}
	i = 2
	goto b
bX:
	h2 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch h2 - 116 {
	case 0:
		goto cj
	default:
		g = f
		goto a
	case 2:
	}
	h5 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h5 != 100 {
		g = f
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h6 != 111 {
		g = f
		goto a
	}
	i = 28
	goto b
cj:
	h3 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if h3 != 115 {
		g = f
		goto a
	}
	h4 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if h4 != 104 {
		g = f
		goto a
	}
	i = 22
	goto b
ci:
	ih = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ih != 101 {
		g = f
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ii != 101 {
		g = f
		goto a
	}
	i = 12
	goto b
ch:
	ie = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if ie != 99 {
		g = f
		goto a
	}
	ig = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ig != 101 {
		g = f
		goto a
	}
	i = 4
	goto b
cg:
	im = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if im != 104 {
		g = f
		goto a
	}
	in = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if in != 105 {
		g = f
		goto a
	}
	i = 30
	goto b
cf:
	ik = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ik != 97 {
		g = f
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if il != 101 {
		g = f
		goto a
	}
	i = 50
	goto b
ck:
	ir = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if ir != 101 {
		g = f
		goto a
	}
	is = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if is != 114 {
		g = f
		goto a
	}
	i = 1
	goto b
ce:
	if gg == 15 {
		goto ck
	}
	g = f
	goto a
bW:
	i3 = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch i3 - 99 {
	case 0:
		goto cl
	default:
		g = f
		goto a
	case 3:
		goto cm
	}
bV:
	iZ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iZ != 116 {
		g = f
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i0 != 104 {
		g = f
		goto a
	}
	i1 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i1 != 114 {
		g = f
		goto a
	}
	i2 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if i2 != 119 {
		g = f
		goto a
	}
	i = 23
	goto b
bU:
	iU = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iU != 115 {
		g = f
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if gi != 117 {
		goto cn
	}
	iX = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iX != 105 {
		g = f
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iY != 103 {
		g = f
		goto a
	}
	i = 26
	goto b
bT:
	iN = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	switch iN - 119 {
	case 0:
		goto co
	default:
		g = f
		goto a
	case 2:
		goto cp
	}
bS:
	iJ = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iJ != 97 {
		g = f
		goto a
	}
	iK = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iK != 119 {
		g = f
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iL != 97 {
		g = f
		goto a
	}
	iM = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iM != 116 {
		g = f
		goto a
	}
	i = 45
	goto b
bR:
	iC = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	gh = iC - 101
	if gh != 0 {
		goto cq
	}
	iD = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iD != 100 {
		g = f
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iE != 114 {
		g = f
		goto a
	}
	iF = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iF != 102 {
		g = f
		goto a
	}
	i = 46
	goto b
bQ:
	iy = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iy != 99 {
		g = f
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iz != 97 {
		g = f
		goto a
	}
	iA = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iA != 116 {
		g = f
		goto a
	}
	iB = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iB != 104 {
		g = f
		goto a
	}
	i = 5
	goto b
bP:
	iu = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iu != 98 {
		g = f
		goto a
	}
	iv = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iv != 114 {
		g = f
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iw != 101 {
		g = f
		goto a
	}
	ix = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if ix != 107 {
		g = f
		goto a
	}
	i = 3
	goto b
cr:
	iG = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	if iG != 115 {
		g = f
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iH != 114 {
		g = f
		goto a
	}
	iI = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iI != 112 {
		g = f
		goto a
	}
	i = 35
	goto b
cq:
	if gh == 16 {
		goto cr
	}
	g = f
	goto a
cp:
	iR = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iR != 100 {
		g = f
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iS != 105 {
		g = f
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iT != 101 {
		g = f
		goto a
	}
	i = 56
	goto b
co:
	iO = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iO != 101 {
		g = f
		goto a
	}
	iP = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if iP != 104 {
		g = f
		goto a
	}
	iQ = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iQ != 105 {
		g = f
		goto a
	}
	i = 29
	goto b
cn:
	if gi != 97 {
		g = f
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if iV != 121 {
		g = f
		goto a
	}
	iW = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if iW != 99 {
		g = f
		goto a
	}
	i = 44
	goto b
cm:
	i9 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if i9 != 101 {
		g = f
		goto a
	}
	ja = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if ja != 97 {
		g = f
		goto a
	}
	jb = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jb == 108 {
		i = f
		goto b
	}
	g = f
	goto a
cl:
	i4 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	switch i4 - 115 {
	case 0:
		goto cs
	case 1:
	default:
		g = f
		goto a
	}
	i7 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i7 != 110 {
		g = f
		goto a
	}
	i8 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i8 != 111 {
		g = f
		goto a
	}
	i = 6
	goto b
cs:
	i5 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if i5 != 97 {
		g = f
		goto a
	}
	i6 = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if i6 != 108 {
		g = f
		goto a
	}
	i = 33
	goto b
bO:
	jp = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	gj = jp - 102
	if gj != 0 {
		goto ct
	}
	jq = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jq != 111 {
		g = f
		goto a
	}
	jr = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jr != 121 {
		g = f
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if js != 112 {
		g = f
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if jt != 101 {
		g = f
		goto a
	}
	i = 25
	goto b
bN:
	jd = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	switch jd - 114 {
	case 0:
		goto cu
	default:
		g = f
		goto a
	case 2:
		goto cv
	}
bM:
	q = 20
	goto c
bL:
	q = 42
	goto c
bK:
	q = 31
	goto c
cv:
	ji = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	switch ji - 99 {
	case 0:
		goto cw
	default:
		g = f
		goto a
	case 5:
		goto cx
	}
cu:
	je = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+5)))
	if je != 101 {
		g = f
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jf != 111 {
		g = f
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jg != 117 {
		g = f
		goto a
	}
	jh = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jh != 99 {
		g = f
		goto a
	}
	i = 54
	goto b
cx:
	jm = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jm != 99 {
		g = f
		goto a
	}
	jn = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jn != 119 {
		g = f
		goto a
	}
	jo = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jo != 105 {
		g = f
		goto a
	}
	i = 21
	goto b
cw:
	jj = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if jj != 105 {
		g = f
		goto a
	}
	jk = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jk != 116 {
		g = f
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jl != 97 {
		g = f
		goto a
	}
	i = 53
	goto b
cy:
	ju = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+4)))
	if ju != 101 {
		g = f
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	if jv != 97 {
		g = f
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+2)))
	if jw != 114 {
		g = f
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+3)))
	if jx != 103 {
		g = f
		goto a
	}
	i = 55
	goto b
ct:
	if gj == 14 {
		goto cy
	}
	g = f
	goto a
bJ:
	jz = int32(*(*uint8)(unsafe.Add(e, uint32(l2)+1)))
	gk = jz - 97
	if gk == 0 {
		q = 39
		goto c
	}
	if gk != 17 {
		g = f
		goto a
	}
	q = 40
	goto c
bI:
	q = 13
	goto c
bH:
	q = 34
	goto c
bG:
	q = 15
	goto c
bF:
	q = 41
	goto c
bE:
	q = 18
	goto c
bz:
	gu = l2
	goto bA
au:
	gw = 18
	*(*uint8)(unsafe.Add(e, uint32(ap))) = uint8(gw)
	*(*uint8)(unsafe.Add(e, uint32(l5))) = uint8(gw)
	jT = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	jU = *(*int32)(unsafe.Add(e, uint32(l0)+92))
	jV = *(*int32)(unsafe.Add(e, uint32(l0)+96))
	*(*int32)(unsafe.Add(e, uint32(ap)+16)) = bg
	*(*int64)(unsafe.Add(e, uint32(ap)+4)) = base.I64_extend_i32_u(jT+(jV-jU))<<32 | gz
	bh = cA
	goto t
}
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var co uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, f, al, cq, x, am, d, c, an, g, cr, e, cs, ao, ap, ct int32
	var cu, aq, ar, as, y, cv, cw, cx, cy, at, au, z, cz, av, cA, cB int32
	var cC, cD, h, aw, cE, cF, ax, ay, az, A, cG, cH, cI, cJ, aA, aB int32
	var B, cK, aC, cL, cM, cN, cO, C, aD, cP, cQ, aE, cR, aF, cS, i int32
	var aG, cT, cU, aH, aI, aJ, D, cV, cW, cX, cY, aK, aL, E, cZ, aM int32
	var c0, c1, c2, c3, F, aN, c4, c5, aO, c6, aP, c7, aQ, aR, aS, G int32
	var c8, c9, da, db, aT, aU, H, dc, aV, dd, de, df, aW, dg, dh, aX int32
	var aY, aZ, I, di, dj, dk, dl, a0, a1, J, dm, a2, dn, do, dp, dq int32
	var K, a3, dr, ds, a4, dt, a5, du, a6, a7, a8, L, dv, dw, dx, dy int32
	var dz, l, a9, ba, bb, N, dA, dB, dC, dD, bc, bd, O, dE, be, dF int32
	var dG, dH, dI, bf, bg, dJ, n, dK, bh, bi, bj, P, dL, dM, dN, dO int32
	var bk, bl, Q, dP, bm, dQ, dR, dS, bn, bo, R, dT, bp, dU, dV, dW int32
	var dX, o, bq, br, bs, S, dY, dZ, d0, d1, bt, bu, T, d2, bv, d3 int32
	var d4, d5, d6, bw, bx, d7, p, d8, by, bz, bA, U, d9, ea, eb, ec int32
	var bB, bC, V, ed, bD, ee, ef, eg, bE, eh, bF, W, ei, ej, ek, el int32
	var bG, bH, q, bI, bJ, em, bK, X, en, eo, ep, eq, Y, er, es, bL int32
	var bM, et, eu, bN, bO, bP, Z, ev, ew, ex, ey, bQ, bR, aa, ez, bS int32
	var eA, eB, eC, eD, ab, bT, eE, eF, bU, eG, bV, eH, eI, bW, ac, eJ int32
	var bX, eK, eL, eM, eN, ad, eO, bY, eP, eQ, bZ, b0, b1, ae, eR, eS int32
	var eT, eU, b2, b3, af, eV, b4, eW, eX, eY, eZ, e0, e1, e2, e3, b5 int32
	var e4, e5, e6, e7, b6, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, b7, fm, fn, fo, fp, b8, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, b9, ca, cb, ag, fz, fA, fB, fC, cc, cd, ah, fD, ce, fE int32
	var fF, fG, cf, cg, fH, j, r, ch, t, ai, ci, fI, cj, k, ck, u int32
	var aj, cl, ak, cm, fJ, fK, s, v, w, cn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cw, cA, cH, cL, cW, c0, c9, dd, dj, dn, dw, dB, dF, dM, dQ, dU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dZ, d3, ea, ee, ej, eo, ew, eA, eS, eW, e3, e7, fa, fd, fg, fl
	_, _, _, _, _, _ = fp, fs, fv, fy, fA, fE
	cp = m.G0
	f = cp - 16
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al != 0 {
		goto o
	}
p:
	if l2 != 2 {
		goto l
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fH != 2 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = r << 2
	t = j + ch
	if r == 0 {
		k = j
		goto m
	}
	ai = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ai + j
	fI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fI&3 == 2 {
		k = ci
		goto m
	}
	cj = ai + 4
	if ch != cj {
		ai = cj
		goto q
	}
	s = r
	v = t
	w = j
i:
	cn = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s - (w+s<<(uint(cn)%32)-v)>>(uint(cn)%32)
l:
	m.G0 = f + 16
	m.StepsLeft = b
	return
o:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = cq
	am = al << 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	c = d & -4
	if c == 0 {
		goto a
	}
	an = d & 3
	if uint32(an) < uint32(l2) {
		goto s
	}
	g = l2
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if g != cr {
		goto a
	}
	e = d & -1048576
	cs = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if g == 2 {
		goto u
	}
	ap = base.B2i32(ao == 3)
v:
	if ap != 1 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct<<2)+uint32(_consts[39])))
	switch cu {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto p
a:
	cf = 4
	cg = am - cf
	if cg != 0 {
		x = x + cf
		am = cg
		goto r
	}
	goto I
s:
	g = an
	goto t
u:
	ap = base.B2i32(int32(1)<<(uint(ao)%32)&140 != 0)
	goto v
D:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	b9 = int32(uint32(d) >> 3)
	ca = int32(1) << (uint(b9) % 32)
	cb = e - -64
	ag = cb + int32(uint32(d)>>6)&16380 - 256
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if ca&fz != 0 {
		goto a
	}
	if g == 2 {
		goto J
	}
	cc = 1
	cd = b9&131071 + cc
	ah = cb + int32(uint32(cd)>>3)&32764 - 256
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	ce = cc << (uint(cd) % 32)
	if fD&ce != 0 {
		goto a
	}
	fE = 0
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	fG = int32(int64(fF) | int64(ce))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ah))), uint32(fG))
	m.StepsLeft = b - 1
	Fn3558(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	m.StepsLeft = b - 1
	Fn3536(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	bZ = int32(uint32(d) >> 3)
	b0 = int32(1) << (uint(bZ) % 32)
	b1 = e - -64
	ae = b1 + int32(uint32(d)>>6)&16380 - 256
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if b0&eR != 0 {
		goto a
	}
	if g == 2 {
		goto K
	}
	b2 = 1
	b3 = bZ&131071 + b2
	af = b1 + int32(uint32(b3)>>3)&32764 - 256
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	b4 = b2 << (uint(b3) % 32)
	if eV&b4 != 0 {
		goto a
	}
	eW = 0
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	eY = int32(int64(eX) | int64(b4))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(af))), uint32(eY))
L:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eZ != 0 {
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	m.StepsLeft = b - 1
	fl = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+8, 8519920)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7 != fm {
		goto N
	}
O:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+24))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	b8 = 8519358
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, b8)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	m.StepsLeft = b - 1
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, b8)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	m.StepsLeft = b - 1
	fy = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto a
x:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI != 0 {
		goto a
	}
	bW = int32(1) << (uint(int32(uint32(d)>>3)) % 32)
	ac = e + int32(uint32(d)>>6)&16380 - 192
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if bW&eJ != 0 {
		goto a
	}
	bX = 0
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	eL = int32(int64(eK) | int64(bW))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ac))), uint32(eL))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eM == bX {
		goto P
	}
	ad = bX
Q:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(eO) {
		goto R
	}
S:
	if ad == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+104)) = 0
	goto a
A:
	Y = c & -1048576
	er = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if er != es {
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bL != 1 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if et != 1 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if int32(1)<<(uint(eu)%32)&140 == 0 {
		goto c
	}
n:
	bN = int32(uint32(c) >> 3)
	bO = int32(1) << (uint(bN) % 32)
	bP = Y - -64
	Z = bP + int32(uint32(c)>>6)&16380 - 256
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if bO&ev != 0 {
		goto c
	}
	if bL == 2 {
		goto T
	}
	bQ = 1
	bR = bN&131071 + bQ
	aa = bP + int32(uint32(bR)>>3)&32764 - 256
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	bS = bQ << (uint(bR) % 32)
	if ez&bS != 0 {
		goto c
	}
	eA = 0
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	eC = int32(int64(eB) | int64(bS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(eC))
U:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(eD) < uint32(ab+1) {
		goto V
	}
	bU = ab
W:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bV = 2
	*(*int32)(unsafe.Add(a, uint32(eG+bU<<(uint(bV)%32)))) = c | bV
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eH + 1
X:
	goto a
y:
	bE = c & -1048576
	eh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if eh != 0 {
		goto b
	}
	bF = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	W = bE + int32(uint32(c)>>6)&16380 - 192
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if bF&ei != 0 {
		goto b
	}
	ej = 0
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	el = int32(int64(ek) | int64(bF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(el))
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&16 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	goto a
B:
	a6 = int32(uint32(d) >> 3)
	a7 = int32(1) << (uint(a6) % 32)
	a8 = e - -64
	L = a8 + int32(uint32(d)>>6)&16380 - 256
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if a7&dv != 0 {
		goto a
	}
	if g == 2 {
		goto Z
	}
	bn = 1
	bo = a6&131071 + bn
	R = a8 + int32(uint32(bo)>>3)&32764 - 256
	dT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	bp = bn << (uint(bo) % 32)
	if dT&bp != 0 {
		goto a
	}
	dU = 0
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	dW = int32(int64(dV) | int64(bp))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(dW))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = int32(uint32(o) >> 3)
	br = int32(1) << (uint(bq) % 32)
	bs = o&-1048576 | 64
	S = bs + int32(uint32(o)>>6)&16380 - 256
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if br&dY != 0 {
		goto j
	}
	if dX == 2 {
		goto aa
	}
	bt = 1
	bu = bq&131071 + bt
	T = bs + int32(uint32(bu)>>3)&32764 - 256
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	bv = bt << (uint(bu) % 32)
	if d2&bv != 0 {
		goto j
	}
	d3 = 0
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	d5 = int32(int64(d4) | int64(bv))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T))), uint32(d5))
ab:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bw != 0 {
		goto ac
	}
ad:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bx) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, bx)
	a = m.M
	b = m.StepsLeft
j:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d7&16 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	by = int32(uint32(p) >> 3)
	bz = int32(1) << (uint(by) % 32)
	bA = p&-1048576 | 64
	U = bA + int32(uint32(p)>>6)&16380 - 256
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if bz&d9 != 0 {
		goto d
	}
	if d8 == 2 {
		goto ae
	}
	bB = 1
	bC = by&131071 + bB
	V = bA + int32(uint32(bC)>>3)&32764 - 256
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	bD = bB << (uint(bC) % 32)
	if ed&bD != 0 {
		goto d
	}
	ee = 0
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	eg = int32(int64(ef) | int64(bD))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V))), uint32(eg))
af:
	m.StepsLeft = b - 1
	Fn3558(m, l0, p)
	a = m.M
	b = m.StepsLeft
d:
	goto a
E:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	aW = c & -1048576
	dg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dg != 0 {
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aX = int32(uint32(c) >> 3)
	aY = int32(1) << (uint(aX) % 32)
	aZ = aW - -64
	I = aZ + int32(uint32(c)>>6)&16380 - 256
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if aY&di != 0 {
		goto e
	}
	if dh == 2 {
		goto ag
	}
	a0 = 1
	a1 = aX&131071 + a0
	J = aZ + int32(uint32(a1)>>3)&32764 - 256
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	a2 = a0 << (uint(a1) % 32)
	if dm&a2 != 0 {
		goto e
	}
	dn = 0
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	dp = int32(int64(do) | int64(a2))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(dp))
ah:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(dq) < uint32(K+1) {
		goto ai
	}
	a4 = K
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(dt+a4<<2))) = c | a5
	du = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = du + a5
ak:
	goto a
F:
	aQ = int32(uint32(d) >> 3)
	aR = int32(1) << (uint(aQ) % 32)
	aS = e - -64
	G = aS + int32(uint32(d)>>6)&16380 - 256
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if aR&c8 != 0 {
		goto a
	}
	if g == 2 {
		goto al
	}
	aT = 1
	aU = aQ&131071 + aT
	H = aS + int32(uint32(aU)>>3)&32764 - 256
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	aV = aT << (uint(aU) % 32)
	if dc&aV != 0 {
		goto a
	}
	dd = 0
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	df = int32(int64(de) | int64(aV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H))), uint32(df))
	m.StepsLeft = b - 1
	Fn3556(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aq = int32(uint32(d) >> 3)
	ar = int32(1) << (uint(aq) % 32)
	as = e - -64
	y = as + int32(uint32(d)>>6)&16380 - 256
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if ar&cv != 0 {
		goto a
	}
	if g == 2 {
		goto am
	}
	at = 1
	au = aq&131071 + at
	z = as + int32(uint32(au)>>3)&32764 - 256
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	av = at << (uint(au) % 32)
	if cz&av != 0 {
		goto a
	}
	cA = 0
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	cC = int32(int64(cB) | int64(av))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(cC))
an:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if h != 0 {
		goto ao
	}
ap:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(i) < 2 {
		goto a
	}
	aG = i & -1048576
	cT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cT != 0 {
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aH = int32(uint32(i) >> 3)
	aI = int32(1) << (uint(aH) % 32)
	aJ = aG - -64
	D = aJ + int32(uint32(i)>>6)&16380 - 256
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if aI&cV != 0 {
		goto f
	}
	if cU == 2 {
		goto aq
	}
	aK = 1
	aL = aH&131071 + aK
	E = aJ + int32(uint32(aL)>>3)&32764 - 256
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	aM = aK << (uint(aL) % 32)
	if cZ&aM != 0 {
		goto f
	}
	c0 = 0
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	c2 = int32(int64(c1) | int64(aM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(c2))
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(c3) < uint32(F+1) {
		goto as
	}
	aO = F
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c6+aO<<2))) = i | aP
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c7 + aP
au:
	goto a
am:
	cw = 0
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	cy = int32(int64(cx) | int64(ar))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(cy))
	goto an
ao:
	aw = h & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cE != 0 {
		goto g
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ax = int32(uint32(h) >> 3)
	ay = int32(1) << (uint(ax) % 32)
	az = aw - -64
	A = az + int32(uint32(h)>>6)&16380 - 256
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if ay&cG != 0 {
		goto g
	}
	if cF == 2 {
		goto av
	}
	aA = 1
	aB = ax&131071 + aA
	B = az + int32(uint32(aB)>>3)&32764 - 256
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	aC = aA << (uint(aB) % 32)
	if cK&aC != 0 {
		goto g
	}
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	cN = int32(int64(cM) | int64(aC))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(cN))
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cO) < uint32(C+1) {
		goto ax
	}
	aE = C
ay:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(cR+aE<<2))) = h | aF
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cS + aF
az:
	goto ap
g:
	goto az
av:
	cH = 0
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	cJ = int32(int64(cI) | int64(ay))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(cJ))
	goto aw
aA:
	m.StepsLeft = b - 1
	Fn3529(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto g
ax:
	aD = 0
	m.StepsLeft = b - 1
	cP = Fn3528(m, l0+36, int32(1)<<(uint(aD-base.I32_clz(C))%32))
	a = m.M
	b = m.StepsLeft
	if cP == aD {
		goto aA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = cQ
	goto ay
f:
	goto au
aq:
	cW = 0
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	cY = int32(int64(cX) | int64(aI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D))), uint32(cY))
	goto ar
aB:
	m.StepsLeft = b - 1
	Fn3529(m, l0, i)
	a = m.M
	b = m.StepsLeft
	goto f
as:
	aN = 0
	m.StepsLeft = b - 1
	c4 = Fn3528(m, l0+36, int32(1)<<(uint(aN-base.I32_clz(F))%32))
	a = m.M
	b = m.StepsLeft
	if c4 == aN {
		goto aB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aO = c5
	goto at
al:
	c9 = 0
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	db = int32(int64(da) | int64(aR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(db))
	m.StepsLeft = b - 1
	Fn3556(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	goto ak
ag:
	dj = 0
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	dl = int32(int64(dk) | int64(aY))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(dl))
	goto ah
aC:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto e
ai:
	a3 = 0
	m.StepsLeft = b - 1
	dr = Fn3528(m, l0+36, int32(1)<<(uint(a3-base.I32_clz(K))%32))
	a = m.M
	b = m.StepsLeft
	if dr == a3 {
		goto aC
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = ds
	goto aj
Z:
	dw = 0
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	dy = int32(int64(dx) | int64(a7))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L))), uint32(dy))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = int32(uint32(l) >> 3)
	ba = int32(1) << (uint(a9) % 32)
	bb = l&-1048576 | 64
	N = bb + int32(uint32(l)>>6)&16380 - 256
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if ba&dA != 0 {
		goto k
	}
	if dz == 2 {
		goto aD
	}
	bc = 1
	bd = a9&131071 + bc
	O = bb + int32(uint32(bd)>>3)&32764 - 256
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	be = bc << (uint(bd) % 32)
	if dE&be != 0 {
		goto k
	}
	dF = 0
	dG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	dH = int32(int64(dG) | int64(be))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(dH))
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bf != 0 {
		goto aF
	}
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(bg) < 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, bg)
	a = m.M
	b = m.StepsLeft
k:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dJ&16 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bh = int32(uint32(n) >> 3)
	bi = int32(1) << (uint(bh) % 32)
	bj = n&-1048576 | 64
	P = bj + int32(uint32(n)>>6)&16380 - 256
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if bi&dL != 0 {
		goto h
	}
	if dK == 2 {
		goto aH
	}
	bk = 1
	bl = bh&131071 + bk
	Q = bj + int32(uint32(bl)>>3)&32764 - 256
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	bm = bk << (uint(bl) % 32)
	if dP&bm != 0 {
		goto h
	}
	dQ = 0
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	dS = int32(int64(dR) | int64(bm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(dS))
aI:
	m.StepsLeft = b - 1
	Fn3558(m, l0, n)
	a = m.M
	b = m.StepsLeft
h:
	goto a
aD:
	dB = 0
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	dD = int32(int64(dC) | int64(ba))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(dD))
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3530(m, l0, bf)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	dM = 0
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	dO = int32(int64(dN) | int64(bi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(dO))
	goto aI
aa:
	dZ = 0
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	d1 = int32(int64(d0) | int64(br))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(d1))
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3530(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	ea = 0
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	ec = int32(int64(eb) | int64(bz))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(ec))
	goto af
Y:
	if bG&32 == 0 {
		goto b
	}
	bH = c
aJ:
	co++
	if co&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if bI&16 == 0 {
		goto b
	}
	bJ = q & -1048576
	em = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if em != 0 {
		goto b
	}
	bK = int32(1) << (uint(int32(uint32(q)>>3)) % 32)
	X = bJ + int32(uint32(q)>>6)&16380 - 192
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if bK&en != 0 {
		goto b
	}
	eo = 0
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	eq = int32(int64(ep) | int64(bK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X))), uint32(eq))
	if bI&32 != 0 {
		bH = q
		goto aJ
	}
	goto b
c:
	goto X
T:
	ew = 0
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	ey = int32(int64(ex) | int64(bO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z))), uint32(ey))
	goto U
aK:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	bT = 0
	m.StepsLeft = b - 1
	eE = Fn3528(m, l0+36, int32(1)<<(uint(bT-base.I32_clz(ab))%32))
	a = m.M
	b = m.StepsLeft
	if eE == bT {
		goto aK
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bU = eF
	goto W
P:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eN
	ad = l0
	goto Q
R:
	bY = 8
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32, int32, int32, int32))(m, f+bY, l0, c+bY, 8538090)
	a = m.M
	b = m.StepsLeft
	goto S
K:
	eS = 0
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	eU = int32(int64(eT) | int64(b0))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae))), uint32(eU))
	goto L
M:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	m.StepsLeft = b - 1
	e3 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+8, 8519920)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5 != e4 {
		goto aL
	}
aM:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+24))
	m.StepsLeft = b - 1
	e7 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	b6 = 8519358
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	m.StepsLeft = b - 1
	fa = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, b6)
	a = m.M
	b = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	m.StepsLeft = b - 1
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, b6)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	m.StepsLeft = b - 1
	fg = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	goto a
aL:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(b5))
	goto aM
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(b7))
	goto O
J:
	fA = 0
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	fC = int32(int64(fB) | int64(ca))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag))), uint32(fC))
	m.StepsLeft = b - 1
	Fn3558(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	if t == k {
		s = r
		v = k
		w = j
		goto i
	}
	ck = k + 4
	if ck == t {
		s = r
		v = k
		w = j
		goto i
	}
	u = k
	aj = ck
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cl&3 != 2 {
		goto aO
	}
	ak = u
aP:
	cm = aj + 4
	if cm != t {
		u = ak
		aj = cm
		goto aN
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = fJ
	v = ak
	w = fK
	goto i
aO:
	*(*int32)(unsafe.Add(a, uint32(u))) = cl
	ak = u + 4
	goto aP
}
func Fn3865(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b0, c, b1, at, A, e, r, b2, B, k, d, b3, s, au, av, C int32
	var aw, P, ax, Q, ay, az, aA, aB, b4, aC, aD, aE, aF, aG, R, S int32
	var T, aH, aI, b5, aJ, aK, aL, aM, aN, aO, h, b6, b7, b8, b9, l int32
	var ca, t, D, aP, U, aQ, V, aR, aS, aT, aU, cb, aV, aW, aX, aY int32
	var aZ, W, X, Y, a0, a1, cc, a2, a3, a4, a5, a6, a7, u, a8, E int32
	var a9, cd, ba, bb, ce, cf, cg, bc, bd, be, bf, ch, ci, F, cj, ck int32
	var cl, bg, Z, g, cm, aa, ab, cn, bh, bi, bj, bk, bl, bm, i, co int32
	var G, v, ac, cp, w, H, cq, I, cr, cs, x, y, bn, ct, ad, bo int32
	var cu, cv, bp, j, cw, cx, cy, bq, n, J, cz, ae, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, o, br, af, bs, cK, K, f, bt, cL, cM int32
	var bu, bv, ag, bw, cN, bx, L, ah, by, ai, aj, bz, bA, bB, ak, bC int32
	var bD, al, bE, am, an, ao, cO, bF, bG, ap, cP, bH, bI, cQ, bJ, cR int32
	var bK, cS, aq, cT, cU, cV, cW, bL, cX, cY, cZ, bM, c0, c1, bN, N int32
	var p, c2, z, c3, bO, q, bP, c4, c5, bQ, bR, c6, ar, bS, bT, c7 int32
	var c8, O, c9, bU, bV, da, as, db, dc, dd, de, bW, df, bX, bY int32
	var bZ, dg int64
	_, _ = ck, dd
	b0 = m.G0
	c = b0 - 32
	m.G0 = c
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if b1 == 1 {
		goto r
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bm)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto s
	}
	G = 0
t:
	v = i + G<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	ac = v + G<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	if i == 0 {
		I = v
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(cp) {
		I = v
		goto h
	}
	w = G<<2 + i + 8
	H = i + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac) <= uint32(w) {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cq) < 2 {
		w = w + 8
		H = H + 4
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	I = w
h:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if ac != I {
		goto w
	}
x:
	z = c + 8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+20)))
	if c3 != 1 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = dg + 256
	q = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	bQ = 32 - c5
	bR = int32(1) << (uint(bQ) % 32)
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if c6 != 0 {
		goto y
	}
	ar = 0
z:
	if uint32(bP+c4) < uint32(int32(uint32(ar*3)>>2)) {
		goto e
	}
	bS = 2
	if uint32(bP) < uint32(int32(uint32(ar)>>(uint(bS)%32))) {
		goto A
	}
	bT = bR
B:
	m.StepsLeft = b - 1
	c7 = Fn3862(m, q, bT)
	a = m.M
	b = m.StepsLeft
	if c7 != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3866(m, q)
	a = m.M
	b = m.StepsLeft
e:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if c8 != 1 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bU = c9 << 2
	if 12 <= uint32(bU) {
		goto C
	}
	as = 4
D:
	db = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if db == 0 {
		goto f
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if int32(uint32(as)>>(uint(32-dc)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	dd = Fn3862(m, O, as)
	a = m.M
	b = m.StepsLeft
f:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bW = de
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bX = 1
	bY = df ^ bX | base.B2i32(bW != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bY)
	m.G0 = c + 32
	m.StepsLeft = b
	return (bY ^ -1) & bX
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	if at == 0 {
		goto F
	}
	e = A
	r = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G0
	B = b2 - 16
	m.G0 = B
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if b3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+48))
	au = -2
	av = k * -480352335
	if uint32(av) <= 1 {
		goto H
	}
	C = av & au
I:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	P = int32(uint32(C) >> (uint(aw) % 32))
	ax = s + P<<2
	Q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if Q == 0 {
		goto d
	}
	ay = 32 - aw
	if s != 0 {
		goto J
	}
	az = 0
K:
	aA = s + az<<2
	if C == Q&-2 {
		goto L
	}
M:
	aC = -1
	aD = int32(int64(aC<<(uint(ay)%32)) ^ int64(aC))
	aE = aD & (P + 1)
	aF = s + aE<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto d
	}
	R = aG
	S = aE
	T = 2
	aH = aF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == R&-2 {
		goto O
	}
P:
	aJ = (S + T) & aD
	aK = s + aJ<<2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		R = aL
		S = aJ
		T = T + 1
		aH = aK
		goto N
	}
d:
	h = 1
	b6 = 0
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if b7&h == b6 {
		g = h
		goto a
	}
	b8 = 0
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	l = b9 & -8
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	ca = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ca == b8 {
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l != 0 {
		goto Q
	}
	D = -2
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	U = int32(uint32(D) >> (uint(aP) % 32))
	aQ = t + U<<2
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == 0 {
		g = h
		goto a
	}
	aR = 32 - aP
	if t != 0 {
		goto S
	}
	aS = 0
T:
	aT = t + aS<<2
	if D == V&-2 {
		goto U
	}
V:
	aV = -1
	aW = int32(int64(aV<<(uint(aR)%32)) ^ int64(aV))
	aX = aW & (U + 1)
	aY = t + aX<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		g = h
		goto a
	}
	W = aZ
	X = aX
	Y = 2
	a0 = aY
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == W&-2 {
		goto X
	}
Y:
	a2 = (X + Y) & aW
	a3 = t + a2<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		W = a4
		X = a2
		Y = Y + 1
		a0 = a3
		goto W
	}
	g = h
a:
	m.G0 = B + 16
	if g == 0 {
		goto Z
	}
	aa = r
aa:
	ab = e + 4
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ab != cn+bh<<2 {
		e = ab
		r = aa
		goto G
	}
	bi = ab
	bj = bh
	bk = aa
ab:
	bl = bj - (bi-bk)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bl
	bW = bl
	goto E
F:
	bi = A + at<<2
	bj = 0
	bk = A
	goto ab
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if a9 != 0 {
		goto ac
	}
	ba = 0
ad:
	bb = u & -1048576
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if ce != 4 {
		goto ae
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if cg&1 != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(E) | base.I64_extend_i32_u(a8)<<32
	be = 32
	bf = d + be
	m.StepsLeft = b - 1
	Fn2560(m, bf, B+8)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ci != 0 {
		goto ag
	}
	F = 0
ah:
	if uint32(F) < 5 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(int32(uint32(F)>>2)) < uint32(cj) {
		goto j
	}
	m.StepsLeft = b - 1
	ck = Fn3862(m, bf, int32(uint32(F)>>1))
	a = m.M
	b = m.StepsLeft
j:
	g = 1
	goto a
H:
	C = au
	goto I
J:
	az = int32(1) << (uint(ay) % 32)
	goto K
k:
	if 1 < uint32(aM) {
		u = k
		a8 = aN
		E = aO
		goto i
	}
	goto d
L:
	aB = aA + P<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b4 == k {
		aM = Q
		aN = ax
		aO = aB
		goto k
	}
	goto M
O:
	aI = aA + S<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b5 == k {
		aM = R
		aN = aH
		aO = aI
		goto k
	}
	goto P
Q:
	D = l * -480352335
	goto R
S:
	aS = int32(1) << (uint(aR) % 32)
	goto T
l:
	if uint32(a5) < 2 {
		g = h
		goto a
	}
	u = l
	a8 = a6
	E = a7
	goto i
U:
	aU = aT + U<<3
	cb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cb == l {
		a5 = V
		a6 = aQ
		a7 = aU
		goto l
	}
	goto V
X:
	a1 = aT + X<<3
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cc == l {
		a5 = W
		a6 = a0
		a7 = a1
		goto l
	}
	goto Y
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(a9&-1048576)))
	ba = base.B2i32(cd != 0)
	goto ad
g:
	g = ba | Z ^ 1
	goto a
ae:
	if u != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(bb)))
		Z = base.B2i32(cf != 0)
		goto g
	}
	Z = 0
	goto g
m:
	m.StepsLeft = b - 1
	Fn3868(m, d+32, E, e, e)
	a = m.M
	b = m.StepsLeft
	Z = bg
	goto g
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(bc&-1048576)))
	bg = base.B2i32(cl != 0)
	goto m
af:
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	bd = bc & -8
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto ai
	}
	bg = 0
	goto m
ag:
	F = int32(1) << (uint(be-ch) % 32)
	goto ah
Z:
	if e != r {
		goto aj
	}
ak:
	aa = r + 4
	goto aa
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	goto ak
s:
	G = bm << (uint(32-co) % 32)
	goto t
w:
	cs = m.G1
	x = I
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bn != 0 {
		goto am
	}
	ad = 0
an:
	bo = y & -1048576
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if cu != 4 {
		goto ao
	}
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if cv&1 != 0 {
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2560(m, cw, c+8)
	a = m.M
	b = m.StepsLeft
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cx)
b:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = c1 + 4
	p = c0 + 8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if uint32(bN) <= uint32(p) {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(c2) < 2 {
		N = N + 4
		p = p + 8
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if bN != p {
		x = p
		goto al
	}
	goto x
am:
	ct = *(*int32)(unsafe.Add(a, uint32(bn&-1048576)))
	ad = base.B2i32(ct != 0)
	goto an
n:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cS != 1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(cT)>>1)) <= uint32(aq) {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cU == aq {
		goto as
	}
	bL = aq
at:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cX+bL<<2))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cZ + 1
	goto b
p:
	if bK|ad != 1 {
		goto b
	}
	goto n
au:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)))
	bK = base.B2i32(cR != 0)
	goto p
ao:
	if y != 0 {
		goto au
	}
	bK = 0
	goto p
q:
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	if n == 0 {
		o = j
		goto c
	}
	J = n & -1048576
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if cz != 0 {
		o = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+32))
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cA == 0 {
		o = j
		goto c
	}
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(cB)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		o = j
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if cC == 1 {
		goto av
	}
aw:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, cG, n, cI)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = cJ
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	br = 8
	af = c + br
	bs = c + 4
	cK = m.G0
	K = cK - 16
	m.G0 = K
	f = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bZ = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bZ
	bt = base.I32_wrap_i64(bZ)
	cL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	Fn2560(m, f, K+br)
	a = m.M
	b = m.StepsLeft
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	bv = 32 - bu
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = -2
	cN = *(*int32)(unsafe.Add(a, uint32(bs)))
	bx = cN * -480352335
	if uint32(bx) <= 1 {
		goto ax
	}
	L = bx & bw
ay:
	ah = int32(uint32(L) >> (uint(bu) % 32))
	by = 2
	ai = ag + ah<<(uint(by)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(aj) < uint32(by) {
		goto az
	}
	bA = -1
	bB = ah
	ak = 1
	bC = ai
	bD = aj
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD | al
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = (bB + ak) & int32(int64(bA<<(uint(bv)%32))^int64(bA))
	an = bE + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(al) < uint32(ao) {
		bB = am
		ak = ak + al
		bC = an
		bD = ao
		goto aA
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	bF = an
	bG = ao
	ap = bE + int32(1)<<(uint(32-cO)%32)<<2 + am<<3
aB:
	if bG == 1 {
		goto aC
	}
	bI = L
aD:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bI
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cQ + bJ
	*(*uint8)(unsafe.Add(a, uint32(af)+20)) = uint8(bJ)
	m.G0 = K + 16
	if bq|ad != 0 {
		goto n
	}
	goto b
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)))
	bq = base.B2i32(cy != 0)
	goto q
ap:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	j = bp & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if j != 0 {
		goto aE
	}
	bq = 0
	goto q
av:
	cD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	cF = *(*int32)(unsafe.Add(a, uint32(cs+172)))
	if cE != cF {
		o = j
		goto c
	}
	goto aw
ax:
	L = bw
	goto ay
az:
	if ag != 0 {
		goto aF
	}
	bz = 0
aG:
	bF = ai
	bG = aj
	ap = ag + bz<<2 + ah<<3
	goto aB
aF:
	bz = int32(1) << (uint(bv) % 32)
	goto aG
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cP - bH
	bI = L | bH
	goto aD
o:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bM
	goto b
as:
	m.StepsLeft = b - 1
	cV = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bL = cW
	goto at
y:
	ar = bR
	goto z
A:
	bT = bS << (uint(bQ) % 32)
	goto B
C:
	bV = 1
	da = base.I32_div_u_s(bU|2, int32(3))
	as = bV << (uint(0-base.I32_clz(da-bV)) % 32)
	goto D
}
func Fn4227(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var q, X, al, w, am, a7, an, x, ao, y, Y, a8, ap, aq, z, P int32
	var Q, a9, ar, Z, as, at, au, ba, av, j, r, A, aw, ax, aa, R int32
	var ab, ay, az, aA, aB, aC, aD, ac, bb, b, B, bc, C, I, D, J int32
	var S, c, bd, aE, ad, aF, aG, aH, be, aI, f, d, g, aJ, E, T int32
	var U, t, V, bf, ae, aK, af, aL, bg, aM, aN, aO, aP, aQ, u, i int32
	var s, K, v, aR, aS, aT, aU, ag, aV, F, G, H, L, N, ah, ai int32
	var W, bh, aW, O, aj, aX, aY, bi, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var n, k, o, l, bj, h, p, bk, bl, bm, bn, bo, ak, bp, bq, br int32
	_ = a7
	q = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(w) {
		goto l
	}
	am = al
m:
	a7 = base.B2i32(w == 2097152)
	if w == 2097152 {
		goto n
	}
	an = am
o:
	x = X + an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != 0 {
		aD = X
		ac = w
		goto g
	}
	if w == 2097152 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = y + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = X
	P = w
	Q = a8
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if z < y {
		goto q
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	av = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
	j = Y
	r = av
	A = Q
e:
	switch P - 92 {
	case 0:
		goto r
	case 1:
		aD = j
		ac = r
		goto g
	default:
		aa = j
		R = r
		ab = A
	}
h:
	if R != 2097152 {
		z = aa
		P = R
		Q = ab
		goto p
	}
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = bj
	p = ao
a:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	bl = base.B2i32(x < h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bl)
	if x < h {
		goto s
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h + 1
t:
	m.StepsLeft = e
	return
l:
	am = -2
	goto m
n:
	an = al
	goto o
g:
	if ac == 2097152 {
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = b + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = aD
	J = ac
	S = bc
	c = ao
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if D < b {
		goto v
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	aI = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	f = aI
	d = B
	g = S
f:
	switch J - 91 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if J == 40 {
		goto y
	}
	n = d
	k = f
	o = g
	l = c
b:
	if k != 2097152 {
		D = n
		J = k
		S = o
		c = l
		goto u
	}
	h = b
	p = l
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto d
z:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ay)
	az = -1
	if 65535 < uint32(r) {
		goto A
	}
	aA = az
B:
	if r == 2097152 {
		goto C
	}
	aB = aA
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + j
	aC = y
	goto i
q:
	if !(uint32(q) < uint32(aq)) {
		at = int32(*(*uint8)(unsafe.Add(a, uint32(z+ap))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = at
		au = z + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
		j = au
		r = at
		A = Q
		goto e
	}
	if Q&1 != 0 {
		goto E
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	ar = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(Z)
	if 65535 < uint32(P) {
		goto F
	}
	as = -1
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as + z
	j = y
	r = ar
	A = Z
	goto e
E:
	j = z
	r = P
	A = 1
	goto e
F:
	as = -2
	goto G
r:
	if y <= j {
		goto H
	}
	if uint32(q) < uint32(aq) {
		goto I
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j+ap))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw
	ax = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ax
	aa = ax
	R = aw
	ab = A
	goto h
H:
	aC = Y
	goto i
I:
	if A&1 == 0 {
		goto z
	}
	aa = j
	R = r
	ab = 1
	goto h
A:
	aA = -2
	goto B
C:
	aB = az
	goto D
v:
	if !(uint32(q) < uint32(I)) {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
		aH = D + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH
		f = aG
		d = aH
		g = S
		goto f
	}
	if S&1 != 0 {
		goto J
	}
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	aE = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ad)
	if 65535 < uint32(J) {
		goto K
	}
	aF = -1
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + D
	f = aE
	d = b
	g = ad
	goto f
J:
	f = J
	d = D
	g = 1
	goto f
K:
	aF = -2
	goto L
x:
	if d < b {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	h = b
	p = c
	goto a
y:
	if f != 63 {
		goto N
	}
	if d < b {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	h = b
	p = c
	goto a
w:
	if f == 2097152 {
		h = b
		p = c
		goto a
	}
	aJ = f
	E = d
	T = f
	U = g
	t = 0
	V = g
P:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if E < b {
		goto Q
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	aM = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	aN = B
	aO = U
	aP = V
	aQ = aM
R:
	u = aQ
	i = aN
	s = 2097152
	K = aO
	v = aP
j:
	switch T - 91 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		F = u
		G = i
		H = s
		L = t
		N = v
	}
c:
	if H != 2097152 {
		aJ = F
		E = G
		T = H
		U = K
		t = L
		V = N
		goto P
	}
	n = G
	k = F
	o = K
	l = c
	goto b
Q:
	if !(uint32(q) < uint32(I)) {
		af = int32(*(*uint8)(unsafe.Add(a, uint32(E+C))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
		aL = E + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aL
		u = af
		i = aL
		s = af
		K = U
		v = V
		goto j
	}
	if V&1 != 0 {
		goto V
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ae)
	if 65535 < uint32(T) {
		goto W
	}
	aK = -1
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK + E
	aN = b
	aO = ae
	aP = 1
	aQ = 2097152
	goto R
V:
	u = aJ
	i = E
	s = T
	K = U
	v = 1
	goto j
W:
	aK = -2
	goto X
U:
	if t == 0 {
		goto Y
	}
	F = u
	G = i
	H = s
	L = t - 1
	N = v
	goto c
S:
	F = u
	G = i
	H = s
	L = t + int32(uint32(bb)>>7)
	N = v
	goto c
T:
	if !(i < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		h = b
		p = c
		goto a
	}
	if !(uint32(q) < uint32(I)) {
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
		aV = i + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aV
		F = ag
		G = aV
		H = ag
		L = t
		N = v
		goto c
	}
	if v&1 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aR)
	aS = -1
	if 65535 < uint32(s) {
		goto aa
	}
	aT = aS
ab:
	if s == 2097152 {
		goto ac
	}
	aU = aT
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + i
	h = b
	p = c
	goto a
Z:
	F = u
	G = i
	H = s
	L = t
	N = 1
	goto c
aa:
	aT = -2
	goto ab
ac:
	aU = aS
	goto ad
Y:
	n = i
	k = u
	o = K
	l = c
	goto b
k:
	n = aZ
	k = a0
	o = g
	l = c + 1
	goto b
N:
	aZ = d
	a0 = f
	goto k
ae:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+C))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	W = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = W
	if ai != 60 {
		goto af
	}
	if b <= W {
		goto ag
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(W+C))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	aj = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aj
	if base.B2i32(O == 33)|base.B2i32(O == 61) != 0 {
		n = aj
		k = O
		o = g
		l = c
		goto b
	}
	aX = aj
	aY = O
ah:
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bi)
	aZ = aX
	a0 = aY
	goto k
O:
	if uint32(I) <= uint32(q) {
		goto ae
	}
	if g&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		ah = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ah)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - ah
		h = b
		p = c
		goto a
	}
	n = d
	k = 63
	o = 1
	l = c
	goto b
af:
	n = W
	k = ai
	o = g
	l = c
	goto b
ag:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	aW = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aW
	aX = B
	aY = aW
	goto ah
M:
	if !(uint32(q) < uint32(I)) {
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+C))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
		a6 = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a6
		n = a6
		k = a5
		o = g
		l = c
		goto b
	}
	if g&1 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a1)
	a2 = -1
	if 65535 < uint32(f) {
		goto aj
	}
	a3 = a2
ak:
	if f == 2097152 {
		goto al
	}
	a4 = a3
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4 + d
	h = b
	p = c
	goto a
ai:
	n = d
	k = f
	o = 1
	l = c
	goto b
aj:
	a3 = -2
	goto ak
al:
	a4 = a2
	goto am
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(q) < uint32(bm)) {
		bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+x))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bq
		m.StepsLeft = e
		return
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bn != 0 {
		goto t
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x - ak
	m.StepsLeft = e
	return
}
func Fn4807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, d, e int64
	var az, aA, t, u, aB, aC, aD, v, aE, aF, aG, w, aH, aI, f, aJ int32
	var aK, aL, x, aM, aN, aO, aP, aQ, aR, aS, y, z, aT, aU, aV, A int32
	var aW, aX, aY, B, aZ, a0, C, D, E, a1, a2, a3, F, a4, a5, a6 int32
	var G, a7, a8, g, a9, ba, bb, H, bc, bd, be, bf, bg, I, J, bh int32
	var bi, bj, K, bk, bl, bm, L, bn, bo, h, bp, bq, br, N, bs, O int32
	var bt, bu, bv, P, i, Q, R, bw, bx, by, S, bz, bA, bB, T, bC int32
	var bD, j, bE, bF, bG, U, bH, bI, bJ, bK, bL, V, W, bM, bN, bO int32
	var X, bP, bQ, bR, Y, bS, bT, k, bU, bV, bW, Z, bX, aa, bY, bZ int32
	var b0, ab, l, b1, b2, ac, ad, b3, b4, b5, ae, b6, b7, b8, af, b9 int32
	var ca, n, cb, cc, cd, ag, ce, cf, cg, ch, ci, cj, ck, cl, ah, ai int32
	var cm, cn, co, aj, cp, cq, cr, ak, cs, ct, o, cu, cv, cw, al, cx int32
	var cy, cz, cA, cB, am, an, cC, cD, cE, ao, cF, cG, cH, ap, cI, cJ int32
	var aq, cK, cL, ar, as, cM, cN, cO, at, cP, au, cQ, av, cR, cS, p int32
	var cT, cU, cV, aw, cW, cX, cY, cZ, c0, c1, ax, q, c2, c3, c4, ay int32
	var c5, c6, c7, c8, c9, r int32
	switch l3 {
	case 0, 1, 2, 3, 4, 5:
		goto d
	case 6, 7, 11:
		goto e
	case 8:
		goto f
	case 9, 10:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return r
b:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c2 == q {
		goto h
	}
	ay = q
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+c5))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c7 + 1
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c9 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
c:
	ar = l0 + 16
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as == cM {
		goto k
	}
	at = as
l:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+cP))) = uint8(au)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = cQ + au
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av
	p = av
m:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cT == p {
		goto n
	}
	aw = p
o:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+cW))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cY + 1
p:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c0 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c1 = Fn11179(m, l0, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c1
q:
	m.StepsLeft = b - 1
	cK = Fn11174(m, l0, l1, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cL = Fn11177(m, l0, cK, 0, 69)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cL
g:
	am = l0 + 16
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == cC {
		goto r
	}
	ao = an
s:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cG = 9
	*(*uint8)(unsafe.Add(a, uint32(ao+cF))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = cH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	aq = ap
t:
	ax = am
	q = aq
	goto b
f:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(e) <= 18446743536838639615 {
		goto u
	}
	if e&-17179869184 == -532575944704 {
		goto c
	}
	if e&-4294967296 == -515396075520 {
		goto v
	}
	m.StepsLeft = b - 1
	ck = Fn11174(m, l0, l1, 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn11177(m, l0, ck, 0, 67)
	a = m.M
	b = m.StepsLeft
	ah = l0 + 16
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == cm {
		goto w
	}
	aj = ai
x:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = 110
	*(*uint8)(unsafe.Add(a, uint32(aj+cp))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = cr + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak
	o = ak
y:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cu == o {
		goto z
	}
	al = o
A:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cx))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cz + 1
B:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cB + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, cl)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(s) <= 18446743536838639615 {
		goto C
	}
	d = s & -4294967296
	if d == -515396075520 {
		goto q
	}
	if d != -523986010112 {
		goto D
	}
	Q = l0 + 16
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R == bw {
		goto E
	}
	S = R
F:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = 3
	*(*uint8)(unsafe.Add(a, uint32(S+bz))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = bB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	j = T
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bE == j {
		goto H
	}
	U = j
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(U+bH))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bJ + 1
J:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	V = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == bM {
		goto K
	}
	X = W
L:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = 66
	*(*uint8)(unsafe.Add(a, uint32(X+bP))) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = bR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	k = Y
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bU == k {
		goto N
	}
	Z = k
O:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+bX))) = uint8(aa)
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bY + aa
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b0 + ab
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_reinterpret_f64(math.Float64frombits(uint64(0x7ff8000000000000))), 16)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l + ab
	m.StepsLeft = b - 1
	Fn4706(m, l0, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l
d:
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(c) <= 18446743536838639615 {
		goto Q
	}
	if c&-17179869184 == -532575944704 {
		goto c
	}
	if c&-4294967296 == -515396075520 {
		goto R
	}
	t = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == aB {
		goto S
	}
	v = u
T:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = 7
	*(*uint8)(unsafe.Add(a, uint32(v+aE))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	f = w
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aJ == f {
		goto V
	}
	x = f
W:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(x+aM))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + 1
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aQ + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aR = Fn11177(m, l0, l1, 0, 67)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn11177(m, l0, aR, 0, 109)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aS
Q:
	m.StepsLeft = b - 1
	az = Fn11177(m, l0, l1, 0, 17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return az
R:
	m.StepsLeft = b - 1
	aA = Fn11177(m, l0, l1, 0, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aA
Y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = aI
	goto U
S:
	m.StepsLeft = b - 1
	aC = Fn11088(m, t, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = aD
	goto T
Z:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	goto X
V:
	m.StepsLeft = b - 1
	aK = Fn11088(m, t, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = aL
	goto W
C:
	y = l0 + 16
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == aT {
		goto aa
	}
	A = z
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = 10
	*(*uint8)(unsafe.Add(a, uint32(A+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = B
ac:
	ax = y
	q = C
	goto b
ad:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = a0
	goto ac
aa:
	m.StepsLeft = b - 1
	aU = Fn11088(m, y, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aV
	goto ab
ae:
	m.StepsLeft = b - 1
	b1 = Fn11174(m, l0, l1, 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b2 = Fn11177(m, l0, b1, 0, 67)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return b2
D:
	if d != -532575944704 {
		goto ae
	}
	D = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == a1 {
		goto af
	}
	F = E
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = 2
	*(*uint8)(unsafe.Add(a, uint32(F+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	g = G
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a9 == g {
		goto ai
	}
	H = g
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(H+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = be + 1
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bg + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = l0 + 16
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == bh {
		goto al
	}
	K = J
am:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = 66
	*(*uint8)(unsafe.Add(a, uint32(K+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	h = L
an:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp == h {
		goto ao
	}
	N = h
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+bs))) = uint8(O)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + O
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bv + P
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_reinterpret_f64(float64(0)), 16)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i + P
	m.StepsLeft = b - 1
	Fn4706(m, l0, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return i
ar:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = a8
	goto ah
af:
	m.StepsLeft = b - 1
	a2 = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = a3
	goto ag
as:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	goto ak
ai:
	m.StepsLeft = b - 1
	ba = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = bb
	goto aj
at:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = bo
	goto an
al:
	m.StepsLeft = b - 1
	bi = Fn1773(m, I, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = bj
	goto am
au:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	goto aq
ao:
	m.StepsLeft = b - 1
	bq = Fn1773(m, I, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = br
	goto ap
av:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = bD
	goto G
E:
	m.StepsLeft = b - 1
	bx = Fn11088(m, Q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto av
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = by
	goto F
aw:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bK)
	goto J
H:
	m.StepsLeft = b - 1
	bF = Fn11088(m, Q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = bG
	goto I
ax:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = bT
	goto M
K:
	m.StepsLeft = b - 1
	bN = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = bO
	goto L
ay:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bZ)
	goto P
N:
	m.StepsLeft = b - 1
	bV = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto ay
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = bW
	goto O
u:
	ac = l0 + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad == b3 {
		goto az
	}
	ae = ad
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = 18
	*(*uint8)(unsafe.Add(a, uint32(ae+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	n = af
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cb == n {
		goto aC
	}
	ag = n
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+ce))) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cg + 1
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ci + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
aF:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = ca
	goto aB
az:
	m.StepsLeft = b - 1
	b4 = Fn11088(m, ac, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto aF
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = b5
	goto aA
aG:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ch)
	goto aE
aC:
	m.StepsLeft = b - 1
	cc = Fn11088(m, ac, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto aG
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = cd
	goto aD
v:
	m.StepsLeft = b - 1
	cj = Fn11177(m, l0, l1, 0, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cj
aH:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = ct
	goto y
w:
	m.StepsLeft = b - 1
	cn = Fn11088(m, ah, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto aH
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = co
	goto x
aI:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cA)
	goto B
z:
	m.StepsLeft = b - 1
	cv = Fn11088(m, ah, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto aI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = cw
	goto A
aJ:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = cJ
	goto t
r:
	m.StepsLeft = b - 1
	cD = Fn11088(m, am, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto aJ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = cE
	goto s
aK:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = cS
	goto m
k:
	m.StepsLeft = b - 1
	cN = Fn11088(m, ar, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto aK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = cO
	goto l
aL:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cZ)
	goto p
n:
	m.StepsLeft = b - 1
	cU = Fn11088(m, ar, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aL
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = cV
	goto o
aM:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(c8)
	goto j
h:
	m.StepsLeft = b - 1
	c3 = Fn11088(m, ax, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto aM
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = c4
	goto i
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e3, e4, c, Q, bL, bM, e5, bN, bO, bP, bQ, bR, e6, e, bS, bT int32
	var bU, aF, bV, aG, bW, aH, bX, aI, bY, e7, bZ, b0, b1, j, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, b2, b3, b4, b5, b6, fh, o, R, aJ int32
	var b7, S, b8, t, b9, T, U, fi, ca, cb, cc, V, W, fj, cd, ce int32
	var X, fk, cf, fl, cg, fm, ch, fn, p, fo, ci, u, cj, ck, fp, fq int32
	var fr, cl, fs, ft, fu, fv, cm, aK, fw, v, cn, co, Y, cp, Z, aL int32
	var cq, cr, aM, fx, cs, ct, cu, cv, aa, aN, aO, fy, cw, cx, cy, cz int32
	var w, aP, x, cA, cB, ab, cC, aQ, aR, cD, aS, aT, cE, aU, f, y int32
	var cF, cG, fz, fA, fB, cH, fC, fD, fE, fF, cI, aV, fG, z, cJ, cK int32
	var ac, cL, ad, aW, cM, cN, aX, fH, cO, cP, cQ, cR, ae, aY, aZ, fI int32
	var cS, cT, cU, cV, A, a0, fJ, fK, cW, fL, af, a1, a2, cX, cY, a3 int32
	var cZ, c0, c1, c2, a4, c3, ag, a5, g, B, c4, c5, fM, fN, fO, c6 int32
	var fP, fQ, fR, fS, c7, a6, fT, C, c8, c9, ah, da, ai, a7, db, dc int32
	var a8, fU, dd, de, df, dg, aj, a9, ba, fV, dh, di, dj, dk, D, bb int32
	var fW, bc, fX, dl, dm, bd, dn, do, E, ak, fY, dp, fZ, f0, al, be int32
	var dq, f1, q, am, bf, dr, an, ds, F, dt, ao, ap, f2, du, dv, dw int32
	var aq, ar, f3, dx, dy, as, f4, dz, f5, bg, dA, f6, f7, dB, dC, f8 int32
	var d, f9, dD, G, dE, dF, ga, gb, gc, dG, gd, ge, gf, gg, dH, bh int32
	var gh, H, dI, dJ, at, dK, au, bi, dL, dM, bj, gi, dN, dO, dP, dQ int32
	var av, bk, bl, gj, dR, dS, dT, dU, I, bm, bn, dV, dW, aw, dX, bo int32
	var bp, dY, dZ, bq, h, J, d0, d1, gk, gl, gm, d2, gn, gp, gq, gr int32
	var d3, br, gs, K, d4, d5, ax, d6, ay, bs, d7, d8, bt, gt, d9, ea int32
	var eb, ec, az, bu, bv, gu, ed, ee, ef, eg, L, bw, gv, eh, ei, gw int32
	var ej, ek, bx, el, em, en, by, eo, ep, aA, bz, i, N, eq, er, gx int32
	var gy, gz, es, gA, gB, gC, gD, et, bA, gE, O, eu, ev, aB, ew, aC int32
	var bB, ex, ey, bC, gF, ez, eA, eB, eC, aD, bD, bE, gG, eD, eE, eF int32
	var eG, P, bF, gH, bG, gI, eH, eI, bH, eJ, eK, r, s, eL, eM, eN int32
	var gJ, eO, gK, eP, eQ, gL, gM, aE, gN, gO, k, bI, gP, gQ, l, bJ int32
	var gR, gS, n, bK, gT int32
	var gU, gV, gW, eR, gX, eS, gY, eT, gZ, eU, g0, g1, eV, g2, eW, g3 int64
	var g4, g5, g6, g7, eX, g8, eY, g9, eZ, ha, e0, hb, hc, e1, hd, e2 int64
	var he, hf int64
	_, _ = e9, gN
	e3 = 0
	e4 = m.G0
	c = e4 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e3)
	m.StepsLeft = b - 1
	Fn6653(m, c+8)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = 3
	bM = Q & bL
	if bM == bL {
		goto U
	}
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q&-4)+124))))
	bN = e5
V:
	bO = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bN) <= uint32(bO) {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bQ = 255
	bR = bP & bQ
	if bR != bQ {
		goto W
	}
	e = bO
X:
	if bM == 3 {
		goto Y
	}
	bU = Q & -4
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bU)+124)), uint32(e))
	aF = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	if aF == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if bV == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bW = bV << 2
	aH = bW - 4
	bX = 28
	if aH&bX != bX {
		goto Z
	}
	b1 = aG
aa:
	if uint32(aH) < 28 {
		goto b
	}
	j = b1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	e9 = 76
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e8)+76)), uint32(e))
	fa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fa)+76)), uint32(e))
	fb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fb)+76)), uint32(e))
	fc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fc)+76)), uint32(e))
	fd = *(*int32)(unsafe.Add(a, uint32(j+16)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fd)+76)), uint32(e))
	fe = *(*int32)(unsafe.Add(a, uint32(j+20)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fe)+76)), uint32(e))
	ff = *(*int32)(unsafe.Add(a, uint32(j+24)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ff)+76)), uint32(e))
	fg = *(*int32)(unsafe.Add(a, uint32(j+28)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fg)+76)), uint32(e))
	b2 = j + 32
	if b2 != aG+bW {
		j = b2
		goto ab
	}
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b3&3 != 0 {
		goto a
	}
	b4 = b3 & -4
	if b4 == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	if b5 != 0 {
		goto ac
	}
ad:
	ch = l1 & -1048576
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+32))
	p = *(*int32)(unsafe.Add(a, uint32(fn)+2308))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if fo == 0 {
		goto a
	}
	ci = c + 8
	u = 0
	cj = l1 & -1048576
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == u {
		goto ae
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	cl = fr & 3
af:
	if cl != 0 {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+4)))
	if ft&16 == 0 {
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(fu-8)))
	if 1 < uint64(eR) {
		eS = eR
		goto r
	}
	aP = 0
s:
	if aP == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cA = -2
	gY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cB = base.I32_wrap_i64(gY) * -1640531527
	if uint32(cB) <= 1 {
		goto ag
	}
	ab = cB & cA
ah:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	aQ = int32(uint32(ab) >> (uint(cC) % 32))
	aR = x + aQ<<2
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cD == 0 {
		goto a
	}
	aS = 32 - cC
	aT = int32(1) << (uint(aS) % 32)
	if cD&-2 != ab {
		af = x
		a1 = aS
		a2 = aT
		goto t
	}
	if x != 0 {
		goto ai
	}
	cE = 0
aj:
	aU = x + cE<<2 + aQ*28
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f == l1 {
		E = aU
		ak = aR
		goto i
	}
	if f == 0 {
		af = x
		a1 = aS
		a2 = aT
		goto t
	}
	y = 0
	cF = f & -1048576
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == y {
		goto ak
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cH = fB & 3
al:
	if cH != 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+4)))
	if fD&16 == 0 {
		goto u
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(fE-8)))
	if 1 < uint64(eT) {
		eU = eT
		goto v
	}
	a0 = 0
w:
	if a0 != 0 {
		goto am
	}
an:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	cW = 32 - fK
	fL = *(*int32)(unsafe.Add(a, uint32(p)+88))
	af = fL
	a1 = cW
	a2 = int32(1) << (uint(cW) % 32)
t:
	cX = -1
	cY = int32(int64(cX<<(uint(a1)%32)) ^ int64(cX))
	a3 = cY & (aQ + 1)
	cZ = af + a3<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 0 {
		goto a
	}
	c1 = 2
	c2 = a3
	a4 = c1
	c3 = c0
	ag = af + a2<<(uint(c1)%32) + a3*28
	a5 = cZ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3&-2 != ab {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	if g == l1 {
		E = ag
		ak = a5
		goto i
	}
	if g == 0 {
		goto l
	}
	B = 0
	c4 = g & -1048576
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == B {
		goto ap
	}
	fO = *(*int32)(unsafe.Add(a, uint32(g-8)))
	c6 = fO & 3
aq:
	if c6 != 0 {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(g)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+4)))
	if fQ&16 == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(fR-8)))
	if 1 < uint64(eV) {
		eW = eV
		goto y
	}
	bb = 0
z:
	if bb == 0 {
		goto l
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	fW = Fn1423(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto j
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if g3 == g4 {
		E = ag
		ak = a5
		goto i
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+88))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	if bc != 0 {
		goto ar
	}
	dl = 0
as:
	dm = 2
	bd = (c2 + a4) & cY
	dn = bc + bd<<(uint(dm)%32)
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do != 0 {
		c2 = bd
		a4 = a4 + 1
		c3 = do
		ag = bc + dl<<(uint(dm)%32) + bd*28
		a5 = dn
		goto ao
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
U:
	bN = int32(uint32(Q) >> 2)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bR + 1 | bP&-256
	e6 = *(*int32)(unsafe.Add(a, _consts[40]))
	e = e6
	goto X
Y:
	bS = 1073741823
	if uint32(bS) <= uint32(e) {
		goto at
	}
	bT = e
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bT<<2 | 3
	goto b
at:
	bT = bS
	goto au
Z:
	aI = aG
	bY = 0 - (int32(uint32(aH)>>2)+1)&7
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e7)+76)), uint32(e))
	bZ = aI + 4
	b0 = bY + 1
	if b0 != 0 {
		aI = bZ
		bY = b0
		goto av
	}
	b1 = bZ
	goto aa
j:
	gS = m.G0
	n = gS - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8524949
	bK = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, bK, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	gT = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn973(m, gT, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bK
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gQ = m.G0
	l = gQ - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8453992
	bJ = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, bJ, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	gR = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn973(m, gR, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bJ
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	gO = m.G0
	k = gO - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8453992
	bI = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, bI, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	gP = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn973(m, gP, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bI
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gU = *(*int64)(unsafe.Add(a, uint32(b5)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b6 == fh {
		goto ay
	}
	cf = b6
az:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = fl + cf*12
	*(*int64)(unsafe.Add(a, uint32(cg)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(cg))) = l1
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fm + 1
	goto ad
ay:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == l0+12 {
		S = 2
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R == 0 {
		S = 1
		goto A
	}
	if 89478485 < uint32(R) {
		goto aA
	}
	aJ = 1
	b7 = R * 24
	S = R<<(uint(aJ)%32) | base.B2i32(11 < uint32(aJ<<(uint(0-base.I32_clz(b7-aJ))%32)-b7))
A:
	b8 = 12
	m.StepsLeft = b - 1
	t = Fn1061(m, S*b8)
	a = m.M
	b = m.StepsLeft
	if l0+b8 == o {
		goto aB
	}
	if t == 0 {
		goto aC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cc != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	X = 1
m:
	if X == 0 {
		goto ax
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = fk
	goto az
aA:
	X = 0
	goto m
aB:
	if t == 0 {
		goto aF
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b9 == 0 {
		goto B
	}
	T = t
	U = o
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = fi
	gV = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(T))) = gV
	ca = 12
	cb = U + ca
	if uint32(cb) < uint32(o+b9*12) {
		T = T + ca
		U = cb
		goto aG
	}
	goto B
aF:
	X = 0
	goto m
aC:
	X = 0
	goto m
aD:
	V = o
	W = t
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = fj
	gW = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(W))) = gW
	cd = 12
	ce = V + cd
	if uint32(ce) < uint32(o+cc*12) {
		V = ce
		W = W + cd
		goto aH
	}
	goto aE
c:
	aP = w
	goto s
r:
	*(*int64)(unsafe.Add(a, uint32(ci))) = eS
	w = 1
	goto c
q:
	if ck != 0 {
		goto aI
	}
	cm = cj + 32
aJ:
	aK = *(*int32)(unsafe.Add(a, uint32(cm)))
	fw = *(*int32)(unsafe.Add(a, uint32(aK)+1724))
	if fw == 0 {
		goto aK
	}
	v = *(*int32)(unsafe.Add(a, uint32(aK)+1720))
	cn = -2
	co = l1 * -480352335
	if uint32(co) <= 1 {
		goto aL
	}
	Y = co & cn
aM:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1712)))
	Z = int32(uint32(Y) >> (uint(cp) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(v+Z<<2)))
	if aL == 0 {
		w = u
		goto c
	}
	cq = 32 - cp
	if v != 0 {
		goto aN
	}
	cr = 0
aO:
	aM = v + cr<<2
	if Y == aL&-2 {
		goto aP
	}
aQ:
	cs = -1
	ct = int32(int64(cs<<(uint(cq)%32)) ^ int64(cs))
	cu = ct & (Z + 1)
	cv = *(*int32)(unsafe.Add(a, uint32(v+cu<<2)))
	if cv == 0 {
		w = u
		goto c
	}
	aa = cu
	aN = cv
	aO = 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aN&-2 {
		goto aS
	}
aT:
	cw = (aa + aO) & ct
	cx = *(*int32)(unsafe.Add(a, uint32(v+cw<<2)))
	if cx != 0 {
		aa = cw
		aN = cx
		aO = aO + 1
		goto aR
	}
	w = u
	goto c
ae:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[42])))
	cl = fq
	goto af
aI:
	fv = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	cm = fv & -4
	goto aJ
aK:
	aP = 0
	goto s
aL:
	Y = cn
	goto aM
aN:
	cr = int32(1) << (uint(cq) % 32)
	goto aO
C:
	if uint32(cz) < 2 {
		w = u
		goto c
	}
	gX = *(*int64)(unsafe.Add(a, uint32(aM+cy<<4)+8))
	eS = gX
	goto r
aP:
	fx = *(*int32)(unsafe.Add(a, uint32(aM+Z<<4)))
	if fx == l1 {
		cy = Z
		cz = aL
		goto C
	}
	goto aQ
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(aM+aa<<4)))
	if fy == l1 {
		cy = aa
		cz = aN
		goto C
	}
	goto aT
ag:
	ab = cA
	goto ah
i:
	fY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(fY) < 2 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dp != 0 {
		goto aU
	}
aV:
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+32))
	d = *(*int32)(unsafe.Add(a, uint32(f8)+2308))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if f9 == 0 {
		goto a
	}
	dD = c + 8
	G = 0
	dE = l1 & -1048576
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == G {
		goto aW
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	dG = gc & 3
aX:
	if dG != 0 {
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+4)))
	if ge&16 == 0 {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(gf-8)))
	if 1 < uint64(eX) {
		eY = eX
		goto E
	}
	bm = 0
F:
	if bm == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+88))
	dV = -2
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dW = base.I32_wrap_i64(g9) * -1640531527
	if uint32(dW) <= 1 {
		goto aY
	}
	aw = dW & dV
aZ:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	bo = int32(uint32(aw) >> (uint(dX) % 32))
	bp = bn + bo<<2
	dY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dY == 0 {
		goto a
	}
	if dY&-2 != aw {
		goto n
	}
	if bn != 0 {
		goto a0
	}
	dZ = 0
a1:
	bq = bn + dZ<<2 + bo*28
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	if h == l1 {
		r = bq
		s = bp
		goto k
	}
	if h == 0 {
		goto n
	}
	J = 0
	d0 = h & -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if d1 == J {
		goto a2
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h-8)))
	d2 = gm & 3
a3:
	if d2 != 0 {
		goto G
	}
	gn = *(*int32)(unsafe.Add(a, uint32(h)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+4)))
	if gp&16 == 0 {
		goto G
	}
	gq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(gq-8)))
	if 1 < uint64(eZ) {
		e0 = eZ
		goto H
	}
	bw = 0
I:
	if bw == 0 {
		goto n
	}
	hb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	gv = Fn1423(m, l1, dD)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto j
	}
	hc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if hb == hc {
		r = bq
		s = bp
		goto k
	}
n:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ei = -1
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	ej = 32 - gw
	ek = int32(int64(ei<<(uint(ej)%32)) ^ int64(ei))
	bx = ek & (bo + 1)
	el = eh + bx<<2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em == 0 {
		goto a
	}
	en = 2
	by = en
	eo = bx
	ep = em
	aA = eh + int32(1)<<(uint(ej)%32)<<(uint(en)%32) + bx*28
	bz = el
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep&-2 != aw {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	if i == l1 {
		r = aA
		s = bz
		goto k
	}
	if i == 0 {
		goto o
	}
	N = 0
	eq = i & -1048576
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er == N {
		goto a5
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i-8)))
	es = gz & 3
a6:
	if es != 0 {
		goto J
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+4)))
	if gB&16 == 0 {
		goto J
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(gC-8)))
	if 1 < uint64(e1) {
		e2 = e1
		goto K
	}
	bF = 0
L:
	if bF == 0 {
		goto o
	}
	he = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	gH = Fn1423(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		goto j
	}
	hf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if he == hf {
		r = aA
		s = bz
		goto k
	}
o:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if bG != 0 {
		goto a7
	}
	eH = 0
a8:
	eI = 2
	bH = (by + eo) & ek
	eJ = bG + bH<<(uint(eI)%32)
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK != 0 {
		by = by + 1
		eo = bH
		ep = eK
		aA = bG + eH<<(uint(eI)%32) + bH*28
		bz = eJ
		goto a4
	}
	goto a
ai:
	cE = aT
	goto aj
d:
	a0 = A
	goto w
v:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = eU
	A = 1
	goto d
u:
	if cG != 0 {
		goto a9
	}
	cI = cF + 32
ba:
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	fG = *(*int32)(unsafe.Add(a, uint32(aV)+1724))
	if fG == 0 {
		goto bb
	}
	z = *(*int32)(unsafe.Add(a, uint32(aV)+1720))
	cJ = -2
	cK = f * -480352335
	if uint32(cK) <= 1 {
		goto bc
	}
	ac = cK & cJ
bd:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1712)))
	ad = int32(uint32(ac) >> (uint(cL) % 32))
	aW = *(*int32)(unsafe.Add(a, uint32(z+ad<<2)))
	if aW == 0 {
		A = y
		goto d
	}
	cM = 32 - cL
	if z != 0 {
		goto be
	}
	cN = 0
bf:
	aX = z + cN<<2
	if ac == aW&-2 {
		goto bg
	}
bh:
	cO = -1
	cP = int32(int64(cO<<(uint(cM)%32)) ^ int64(cO))
	cQ = cP & (ad + 1)
	cR = *(*int32)(unsafe.Add(a, uint32(z+cQ<<2)))
	if cR == 0 {
		A = y
		goto d
	}
	ae = cQ
	aY = cR
	aZ = 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == aY&-2 {
		goto bj
	}
bk:
	cS = (ae + aZ) & cP
	cT = *(*int32)(unsafe.Add(a, uint32(z+cS<<2)))
	if cT != 0 {
		ae = cS
		aY = cT
		aZ = aZ + 1
		goto bi
	}
	A = y
	goto d
ak:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz<<2)+uint32(_consts[42])))
	cH = fA
	goto al
a9:
	fF = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cI = fF & -4
	goto ba
bb:
	a0 = 0
	goto w
bc:
	ac = cJ
	goto bd
be:
	cN = int32(1) << (uint(cM) % 32)
	goto bf
M:
	if uint32(cV) < 2 {
		A = y
		goto d
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(aX+cU<<4)+8))
	eU = gZ
	goto v
bg:
	fH = *(*int32)(unsafe.Add(a, uint32(aX+ad<<4)))
	if fH == f {
		cU = ad
		cV = aW
		goto M
	}
	goto bh
bj:
	fI = *(*int32)(unsafe.Add(a, uint32(aX+ae<<4)))
	if fI == f {
		cU = ae
		cV = aY
		goto M
	}
	goto bk
am:
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	fJ = Fn1423(m, l1, ci)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto j
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if g0 == g1 {
		E = aU
		ak = aR
		goto i
	}
	goto an
e:
	bb = D
	goto z
y:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = eW
	D = 1
	goto e
x:
	if c5 != 0 {
		goto bl
	}
	c7 = c4 + 32
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	fT = *(*int32)(unsafe.Add(a, uint32(a6)+1724))
	if fT == 0 {
		goto bn
	}
	C = *(*int32)(unsafe.Add(a, uint32(a6)+1720))
	c8 = -2
	c9 = g * -480352335
	if uint32(c9) <= 1 {
		goto bo
	}
	ah = c9 & c8
bp:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1712)))
	ai = int32(uint32(ah) >> (uint(da) % 32))
	a7 = *(*int32)(unsafe.Add(a, uint32(C+ai<<2)))
	if a7 == 0 {
		D = B
		goto e
	}
	db = 32 - da
	if C != 0 {
		goto bq
	}
	dc = 0
br:
	a8 = C + dc<<2
	if ah == a7&-2 {
		goto bs
	}
bt:
	dd = -1
	de = int32(int64(dd<<(uint(db)%32)) ^ int64(dd))
	df = de & (ai + 1)
	dg = *(*int32)(unsafe.Add(a, uint32(C+df<<2)))
	if dg == 0 {
		D = B
		goto e
	}
	aj = df
	a9 = dg
	ba = 2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == a9&-2 {
		goto bv
	}
bw:
	dh = (aj + ba) & de
	di = *(*int32)(unsafe.Add(a, uint32(C+dh<<2)))
	if di != 0 {
		aj = dh
		a9 = di
		ba = ba + 1
		goto bu
	}
	D = B
	goto e
ap:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM<<2)+uint32(_consts[42])))
	c6 = fN
	goto aq
bl:
	fS = *(*int32)(unsafe.Add(a, uint32(g-8)))
	c7 = fS & -4
	goto bm
bn:
	bb = 0
	goto z
bo:
	ah = c8
	goto bp
bq:
	dc = int32(1) << (uint(db) % 32)
	goto br
N:
	if uint32(dk) < 2 {
		D = B
		goto e
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(a8+dj<<4)+8))
	eW = g2
	goto y
bs:
	fU = *(*int32)(unsafe.Add(a, uint32(a8+ai<<4)))
	if fU == g {
		dj = ai
		dk = a7
		goto N
	}
	goto bt
bv:
	fV = *(*int32)(unsafe.Add(a, uint32(a8+aj<<4)))
	if fV == g {
		dj = aj
		dk = a9
		goto N
	}
	goto bw
ar:
	dl = int32(1) << (uint(32-fX) % 32)
	goto as
aU:
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = fZ
	be = f0
	dq = dp * 12
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f1 == be {
		goto by
	}
	dz = be
bz:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = 12
	dA = f5 + dz*bg
	f6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = f6
	g7 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = g7
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB
	dC = dq - bg
	if dC != 0 {
		al = al + bg
		be = dB
		dq = dC
		goto bx
	}
	goto aV
by:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == l0+12 {
		an = 2
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am == 0 {
		an = 1
		goto O
	}
	if 89478485 < uint32(am) {
		goto bA
	}
	bf = 1
	dr = am * 24
	an = am<<(uint(bf)%32) | base.B2i32(11 < uint32(bf<<(uint(0-base.I32_clz(dr-bf))%32)-dr))
O:
	ds = 12
	m.StepsLeft = b - 1
	F = Fn1061(m, an*ds)
	a = m.M
	b = m.StepsLeft
	if l0+ds == q {
		goto bB
	}
	if F == 0 {
		goto bC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dw != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	as = 1
p:
	if as == 0 {
		goto aw
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = f4
	goto bz
bA:
	as = 0
	goto p
bB:
	if F == 0 {
		goto bF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dt == 0 {
		goto P
	}
	ao = F
	ap = q
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = f2
	g5 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = g5
	du = 12
	dv = ap + du
	if uint32(dv) < uint32(q+dt*12) {
		ao = ao + du
		ap = dv
		goto bG
	}
	goto P
bF:
	as = 0
	goto p
bC:
	as = 0
	goto p
bD:
	aq = q
	ar = F
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = f3
	g6 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = g6
	dx = 12
	dy = aq + dx
	if uint32(dy) < uint32(q+dw*12) {
		aq = dy
		ar = ar + dx
		goto bH
	}
	goto bE
f:
	bm = I
	goto F
E:
	*(*int64)(unsafe.Add(a, uint32(dD))) = eY
	I = 1
	goto f
D:
	if dF != 0 {
		goto bI
	}
	dH = dE + 32
bJ:
	bh = *(*int32)(unsafe.Add(a, uint32(dH)))
	gh = *(*int32)(unsafe.Add(a, uint32(bh)+1724))
	if gh == 0 {
		goto bK
	}
	H = *(*int32)(unsafe.Add(a, uint32(bh)+1720))
	dI = -2
	dJ = l1 * -480352335
	if uint32(dJ) <= 1 {
		goto bL
	}
	at = dJ & dI
bM:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1712)))
	au = int32(uint32(at) >> (uint(dK) % 32))
	bi = *(*int32)(unsafe.Add(a, uint32(H+au<<2)))
	if bi == 0 {
		I = G
		goto f
	}
	dL = 32 - dK
	if H != 0 {
		goto bN
	}
	dM = 0
bO:
	bj = H + dM<<2
	if at == bi&-2 {
		goto bP
	}
bQ:
	dN = -1
	dO = int32(int64(dN<<(uint(dL)%32)) ^ int64(dN))
	dP = dO & (au + 1)
	dQ = *(*int32)(unsafe.Add(a, uint32(H+dP<<2)))
	if dQ == 0 {
		I = G
		goto f
	}
	av = dP
	bk = dQ
	bl = 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == bk&-2 {
		goto bS
	}
bT:
	dR = (av + bl) & dO
	dS = *(*int32)(unsafe.Add(a, uint32(H+dR<<2)))
	if dS != 0 {
		av = dR
		bk = dS
		bl = bl + 1
		goto bR
	}
	I = G
	goto f
aW:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga<<2)+uint32(_consts[42])))
	dG = gb
	goto aX
bI:
	gg = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	dH = gg & -4
	goto bJ
bK:
	bm = 0
	goto F
bL:
	at = dI
	goto bM
bN:
	dM = int32(1) << (uint(dL) % 32)
	goto bO
Q:
	if uint32(dU) < 2 {
		I = G
		goto f
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(bj+dT<<4)+8))
	eY = g8
	goto E
bP:
	gi = *(*int32)(unsafe.Add(a, uint32(bj+au<<4)))
	if gi == l1 {
		dT = au
		dU = bi
		goto Q
	}
	goto bQ
bS:
	gj = *(*int32)(unsafe.Add(a, uint32(bj+av<<4)))
	if gj == l1 {
		dT = av
		dU = bk
		goto Q
	}
	goto bT
aY:
	aw = dV
	goto aZ
k:
	eL = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(eL) < 2 {
		goto a
	}
	eM = r + 16
	if eL&1 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eM == eO {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
R:
	gK = *(*int32)(unsafe.Add(a, uint32(d)+92))
	eP = 1
	eQ = gK - eP
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eQ
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if gM != 0 {
		goto bV
	}
	aE = 0
bW:
	if base.B2i32(uint32(aE) < 5)|base.B2i32(uint32(int32(uint32(aE)>>2)) < uint32(eQ)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gN = Fn4918(m, d+80, int32(uint32(aE)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
a0:
	dZ = int32(1) << (uint(32-dX) % 32)
	goto a1
g:
	bw = L
	goto I
H:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = e0
	L = 1
	goto g
G:
	if d1 != 0 {
		goto bX
	}
	d3 = d0 + 32
bY:
	br = *(*int32)(unsafe.Add(a, uint32(d3)))
	gs = *(*int32)(unsafe.Add(a, uint32(br)+1724))
	if gs == 0 {
		goto bZ
	}
	K = *(*int32)(unsafe.Add(a, uint32(br)+1720))
	d4 = -2
	d5 = h * -480352335
	if uint32(d5) <= 1 {
		goto b0
	}
	ax = d5 & d4
b1:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1712)))
	ay = int32(uint32(ax) >> (uint(d6) % 32))
	bs = *(*int32)(unsafe.Add(a, uint32(K+ay<<2)))
	if bs == 0 {
		L = J
		goto g
	}
	d7 = 32 - d6
	if K != 0 {
		goto b2
	}
	d8 = 0
b3:
	bt = K + d8<<2
	if ax == bs&-2 {
		goto b4
	}
b5:
	d9 = -1
	ea = int32(int64(d9<<(uint(d7)%32)) ^ int64(d9))
	eb = ea & (ay + 1)
	ec = *(*int32)(unsafe.Add(a, uint32(K+eb<<2)))
	if ec == 0 {
		L = J
		goto g
	}
	az = eb
	bu = ec
	bv = 2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == bu&-2 {
		goto b7
	}
b8:
	ed = (az + bv) & ea
	ee = *(*int32)(unsafe.Add(a, uint32(K+ed<<2)))
	if ee != 0 {
		az = ed
		bu = ee
		bv = bv + 1
		goto b6
	}
	L = J
	goto g
a2:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<2)+uint32(_consts[42])))
	d2 = gl
	goto a3
bX:
	gr = *(*int32)(unsafe.Add(a, uint32(h-8)))
	d3 = gr & -4
	goto bY
bZ:
	bw = 0
	goto I
b0:
	ax = d4
	goto b1
b2:
	d8 = int32(1) << (uint(d7) % 32)
	goto b3
S:
	if uint32(eg) < 2 {
		L = J
		goto g
	}
	ha = *(*int64)(unsafe.Add(a, uint32(bt+ef<<4)+8))
	e0 = ha
	goto H
b4:
	gt = *(*int32)(unsafe.Add(a, uint32(bt+ay<<4)))
	if gt == h {
		ef = ay
		eg = bs
		goto S
	}
	goto b5
b7:
	gu = *(*int32)(unsafe.Add(a, uint32(bt+az<<4)))
	if gu == h {
		ef = az
		eg = bu
		goto S
	}
	goto b8
h:
	bF = P
	goto L
K:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = e2
	P = 1
	goto h
J:
	if er != 0 {
		goto b9
	}
	et = eq + 32
ca:
	bA = *(*int32)(unsafe.Add(a, uint32(et)))
	gE = *(*int32)(unsafe.Add(a, uint32(bA)+1724))
	if gE == 0 {
		goto cb
	}
	O = *(*int32)(unsafe.Add(a, uint32(bA)+1720))
	eu = -2
	ev = i * -480352335
	if uint32(ev) <= 1 {
		goto cc
	}
	aB = ev & eu
cd:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1712)))
	aC = int32(uint32(aB) >> (uint(ew) % 32))
	bB = *(*int32)(unsafe.Add(a, uint32(O+aC<<2)))
	if bB == 0 {
		P = N
		goto h
	}
	ex = 32 - ew
	if O != 0 {
		goto ce
	}
	ey = 0
cf:
	bC = O + ey<<2
	if aB == bB&-2 {
		goto cg
	}
ch:
	ez = -1
	eA = int32(int64(ez<<(uint(ex)%32)) ^ int64(ez))
	eB = eA & (aC + 1)
	eC = *(*int32)(unsafe.Add(a, uint32(O+eB<<2)))
	if eC == 0 {
		P = N
		goto h
	}
	aD = eB
	bD = eC
	bE = 2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == bD&-2 {
		goto cj
	}
ck:
	eD = (aD + bE) & eA
	eE = *(*int32)(unsafe.Add(a, uint32(O+eD<<2)))
	if eE != 0 {
		aD = eD
		bD = eE
		bE = bE + 1
		goto ci
	}
	P = N
	goto h
a5:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx<<2)+uint32(_consts[42])))
	es = gy
	goto a6
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(i-8)))
	et = gD & -4
	goto ca
cb:
	bF = 0
	goto L
cc:
	aB = eu
	goto cd
ce:
	ey = int32(1) << (uint(ex) % 32)
	goto cf
T:
	if uint32(eG) < 2 {
		P = N
		goto h
	}
	hd = *(*int64)(unsafe.Add(a, uint32(bC+eF<<4)+8))
	e2 = hd
	goto K
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(bC+aC<<4)))
	if gF == i {
		eF = aC
		eG = bB
		goto T
	}
	goto ch
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(bC+aD<<4)))
	if gG == i {
		eF = aD
		eG = bD
		goto T
	}
	goto ck
a7:
	eH = int32(1) << (uint(32-gI) % 32)
	goto a8
bU:
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	eN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eM != eN {
		goto cl
	}
cm:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = gJ + 1
	goto R
cl:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	goto cm
bV:
	aE = eP << (uint(32-gL) % 32)
	goto bW
}
func Fn4921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, i, h, ak, al, am, an, x, y, l, z, A, ao, ap, B, aq int32
	var C, ar, D, E, F, n, G, as, at, au, H, av, I, aw, J, K int32
	var o, ax, ay, j, az, aA, aB, aC, L, aD, N, f, aE, aF, aG, aH int32
	var e, d, c, g, p, aI, O, aJ, q, aK, aL, r, P, aM, aN, aO int32
	var aP, Q, aQ, s, aR, aS, t, R, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, S, k, bp, bq, br, bs, T, U int32
	var bt, bu, bv, bw, V, u, bx, W, by, bz, bA, X, Y, bB, bC, bD int32
	var v, Z, aa, bE, bF, bG, ab, ac, ad, bH, ae, af, bI, ag int32
	var bJ, ah, bK, bL, ai, bM, bN, aj, bO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = am, au, aC, aH, aO, aV, aZ, a4, a9, bd, bi, bn, bG
	w = 0
	i = m.G0
	h = i + -64
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+44, 8522104)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 8 <= uint32(an-x) {
		goto f
	}
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4 <= uint32(ar-D) {
		goto h
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 4 <= uint32(aw-J) {
		goto j
	}
k:
	m.G0 = h - -64
	m.StepsLeft = b
	return
f:
	y = x
	l = w
	z = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8414417
	A = l0 + y + l
	bJ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bJ
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i + -17
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i + -8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + -4
	m.StepsLeft = b - 1
	Fn3522(m, i+-40, i+-16, i+-52)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if ap == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if ah == bK {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = ah
b:
	B = z + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(B) < uint32(int32(uint32(aq-C)>>3)) {
		y = C
		l = l + 8
		z = B
		goto l
	}
	goto g
h:
	E = 0
	F = D
	n = E
	G = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+F+n, 8425696)
	a = m.M
	b = m.StepsLeft
	H = G + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H) < uint32(int32(uint32(av-I)>>2)) {
		F = I
		n = n + 4
		G = H
		goto m
	}
	goto i
j:
	K = J
	o = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+K+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = ax + (ay + l0)
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az != 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L != 0 {
		goto q
	}
r:
	af = o + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(af) < uint32(int32(uint32(bI-ag)>>2)) {
		K = ag
		o = af
		goto n
	}
	goto k
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l1, j+8, 8537818)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	N = aD
	f = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l1, i+-40, 8518878)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = m.G0
	c = d + -64
	m.G0 = c
	g = 0
	p = e + 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p+aI))))
	switch O - 3 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	default:
	case 11:
		goto E
	case 12:
		goto F
	case 14:
		goto G
	}
a:
	if uint32(O) < 13 {
		goto H
	}
	ad = 8
I:
	g = ad + g
	p = p + 1
	goto t
G:
	m.G0 = c - -64
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 0 {
		N = bH
		f = ae
		goto s
	}
	goto r
D:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	v = *(*int32)(unsafe.Add(a, uint32(f+bD+g)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(Z) < 8 {
		goto a
	}
	aa = -4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z & aa
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-32, 8409585)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab == ac&aa {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac&3 | ab
	goto a
F:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8500813
	Y = bA + f + g
	bN = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bN
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -60
	m.StepsLeft = b - 1
	Fn3522(m, d+-32, d+-16, d+-44)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bB == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bO = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aj == bO {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = aj
c:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bC)
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + -60
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8500766
	W = bx + f + g
	bL = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bL
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -49
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-32, d+-16, d+-44)
	a = m.M
	b = m.StepsLeft
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bz == 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bM = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if ai == bM {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(W))) = ai
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto a
C:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	S = f + bo + g
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	switch k & 7 {
	case 0:
		goto J
	default:
		goto a
	case 4:
		goto K
	}
B:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+bk+g, 8518652)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, l1, be+f+g, 8409406)
	a = m.M
	b = m.StepsLeft
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bj)
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+ba+g, 8493420)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+a6+g, 8479167)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto a
x:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l1, a0+f+g, 8425767)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a5)
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+aW+g, 8425732)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto a
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	Q = f + aP + g
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aQ == 0 {
		goto a
	}
	s = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aR == s {
		goto L
	}
	t = s
	R = s
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l1, Q, 8508795)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = R
	goto a
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + -32
	q = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aK == q {
		goto N
	}
	r = q
	P = q
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+aJ+g, 8508666)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto a
N:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	r = l1
	P = aL
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r)+104)) = P
	goto Q
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	t = l1
	R = aS
	goto M
e:
	if u == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	goto a
K:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k ^ U
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-32, 8525271)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bv != 0 {
		goto R
	}
	V = 2
S:
	u = V
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-32, 8525271)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if br != 0 {
		goto T
	}
	T = 2
U:
	u = T
	goto e
T:
	T = bs
	goto U
R:
	V = bw | U
	goto S
H:
	ad = 4
	goto I
}
func Fn4946(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, a7, e, a8, a9, ba, s, aa, bb, ab, t, bc, u, ac, v, bd int32
	var be, bf, w, bg, bh, j, bi, bj, ad, bk, x, y, c, d, bl, bm int32
	var bn, z, f, ae, af, ag, bo, ah, A, ai, B, C, aj, D, bp, ak int32
	var al, bq, br, bs, bt, bu, bv, bw, am, bx, an, by, ao, ap, aq, bz int32
	var ar, as, at, au, k, av, E, bA, bB, l, bC, n, o, aw, F, p int32
	var bD, bE, ax, ay, az, aA, bF, aB, G, aC, H, I, aD, J, bG, aE int32
	var aF, aG, aH, aI, bH, g, h, aJ, q, aK, K, aL, L, bI, aM, aN int32
	var aO, N, O, aP, P, bJ, r, Q, aQ, R, bK, S, bL, bM, bN, bO int32
	var bP, bQ, bR, T, i, aR, aS, aT, bS, aU, U, aV, V, W, aW, X int32
	var bT, aX, aY, bU, bV, bW, bX, bY, bZ, b0, aZ, a0, a1, a2, b1, a3 int32
	var a4, Y, a5, b2, b3 int32
	var b4, b5, b6, b7, b8, a6, b9, ca, cb, cc, cd int64
	Z = 0
	a7 = m.G0
	e = a7 - 16
	m.G0 = e
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b8
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = a6
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = b9
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = a8
	if base.I32_wrap_i64(a6) != 0 {
		goto k
	}
l:
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = cb
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(7 < uint32(aa))|base.B2i32(int32(1)<<(uint(aa)%32)&131 == 0) != 0 {
		t = Z
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if ab&2 != 0 {
		t = Z
		goto d
	}
	t = ab & -4
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 256
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = t
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ac = u & 3
	if 2 <= uint32(ac) {
		goto m
	}
	w = u & -4
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bg&1 != 0 {
		goto n
	}
	j = w
o:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if bi&1 != 0 {
		goto p
	}
	ad = j
q:
	bk = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	x = bk
e:
	y = l0 + 160
	c = l0 + 120
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = x
	d = l0 + 176
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto f
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	an = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	if an != 0 {
		goto s
	}
	ao = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 12245933
	ap = ao + int32(uint32(am)>>4)
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ar = -1
	as = aq + (bz ^ ar)
	at = base.B2i32(aq == ar)
	if as|at == 0 {
		goto g
	}
	au = l0 + 228
	k = ap
	av = am
	E = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(bA) < uint32(bB) {
		goto v
	}
	a5 = E
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if b2 != -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = a5
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b3 + 1
	m.G0 = e + 16
	m.StepsLeft = b
	return
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32))(m, l0+80, l0+176)
	a = m.M
	b = m.StepsLeft
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616522
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616483
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613685
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if ac == 3 {
		goto y
	}
	v = u & -4
	bd = 0
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if be&1 == bd {
		x = v
		goto e
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = bf & -8
	goto e
n:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	j = bh & -8
	goto o
p:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ad = bj & -8
	goto q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if f != 0 {
		goto z
	}
	al = z
A:
	if al != f {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(br) <= uint32(bq) {
		goto c
	}
	m.StepsLeft = b - 1
	bs = Fn4375(m, y, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bt + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto f
	}
	goto r
z:
	ae = 0
	af = f - z
	if uint32(af) <= uint32(f) {
		goto B
	}
	ag = ae
C:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = bo
	A = ae
	ai = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == ag {
		goto a
	}
	B = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = B
	C = ah
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	D = C + aj
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bp&aj != 0 {
		C = D
		goto E
	}
	ak = A + 1
	if ak != f {
		ah = D
		A = ak
		ai = B
		goto D
	}
	al = B
	goto A
B:
	ag = af
	goto C
s:
	by = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = by + 33
	goto t
v:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[43]))))
	if bC&16 != 0 {
		goto F
	}
	if uint32(l-76) < 2 {
		o = 0
		goto h
	}
	if base.B2i32(4 <= uint32(l-201))&base.B2i32(2 <= uint32(l-78)) != 0 {
		goto x
	}
	o = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
	aw = o
G:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<3)+uint32(_consts[44])))
	ax = p - aw + bE<<10>>31 - 2
	if ax != 0 {
		goto H
	}
	aF = F
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 256
	if uint32(p) <= uint32(aF) {
		goto a
	}
	aG = e + 4
	m.StepsLeft = b - 1
	Fn4698(m, aG, c)
	a = m.M
	b = m.StepsLeft
	aH = 0
	m.StepsLeft = b - 1
	aI = Fn4941(m, c, aG, aH)
	a = m.M
	b = m.StepsLeft
	if aI == aH {
		goto J
	}
K:
	m.StepsLeft = b - 1
	cd = Fn4943(m, c, e+4, aI^1)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(g) <= uint32(h) {
		goto L
	}
	aJ = 1
	q = h + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if (g-h)&aJ != 0 {
		goto M
	}
	aM = aK
	aN = h
N:
	if q == g {
		S = q
		goto i
	}
	aO = aM
	N = aN
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = N + 1
	O = aO
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	P = O + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bJ&aP != 0 {
		O = P
		goto P
	}
	r = N + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = r
	Q = P
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	R = Q + aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bK&aQ != 0 {
		Q = R
		goto Q
	}
	if uint32(r) < uint32(g) {
		aO = R
		N = r
		goto O
	}
	S = r
i:
	if S != g {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(bM) <= uint32(bL) {
		goto c
	}
	m.StepsLeft = b - 1
	bN = Fn4375(m, y, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto j
	}
R:
	aZ = base.I32_wrap_i64(cd)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if a2 != 0 {
		goto S
	}
	a3 = 0
T:
	a4 = a3 + int32(uint32(a1)>>4)
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = a4
	Y = E + 1
	if at|base.B2i32(uint32(Y) <= uint32(as)) != 0 {
		k = a4
		av = a1
		E = Y
		goto u
	}
	a5 = Y
	goto w
F:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	if base.B2i32(n == 0)|base.B2i32(av&15 != 6) != 0 {
		aw = n
		goto G
	}
	o = n - 1
	goto h
H:
	ay = 0
	az = p - F
	if uint32(az) <= uint32(p) {
		goto U
	}
	aA = ay
V:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bF
	G = ay
	aC = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == aA {
		goto a
	}
	H = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = H
	I = aB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	J = I + aD
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bG&aD != 0 {
		I = J
		goto X
	}
	aE = G + 1
	if aE != ax {
		aB = J
		G = aE
		aC = H
		goto W
	}
	aF = H
	goto I
U:
	aA = az
	goto V
J:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bH
	cc = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(au))) = cc
	goto K
L:
	S = h
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = q
	K = aK
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	L = K + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bI&aL != 0 {
		K = L
		goto Y
	}
	aM = L
	aN = q
	goto N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if i != 0 {
		goto Z
	}
	aY = T
aa:
	if aY != i {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(bV) <= uint32(bU) {
		goto c
	}
	m.StepsLeft = b - 1
	bW = Fn4375(m, y, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bX + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto j
	}
	goto R
Z:
	aR = 0
	aS = i - T
	if uint32(aS) <= uint32(i) {
		goto ab
	}
	aT = aR
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = bS
	U = aR
	aV = T
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == aT {
		goto a
	}
	V = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = V
	W = aU
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 1
	X = W + aW
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bT&aW != 0 {
		W = X
		goto ae
	}
	aX = U + 1
	if aX != i {
		aU = X
		U = aX
		aV = V
		goto ad
	}
	aY = V
	goto aa
ab:
	aT = aS
	goto ac
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = b1 + 33
	goto T
}
func Fn6263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var ab, c, d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, x, y, av, aw, ax, ay, az, aA, aB, e int32
	var f, aC, aD, aE, z, aF, aG, aH, A, aI, aJ, aK, B, aL, aM, aN int32
	var C, aO, aP, aQ, aR, aS, aT, aU, D, E, aV, aW, aX, F, aY, aZ int32
	var a0, a1, g, h, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, G, H, bl, bm, bn, bo, bp, bq, br int32
	var i, j, bs, bt, bu, I, bv, bw, bx, J, by, bz, bA, K, bB, bC int32
	var bD, L, bE, bF, bG, bH, bI, bJ, bK, N, O, bL, bM, bN, P, bO int32
	var bP, bQ, Q, R, S, bR, bS, bT, bU, T, bV, bW, bX, bY, bZ, b0 int32
	var k, l, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, U, ch, V, W, ci, cj, ck, n, cl, cm, cn, co, cp, o int32
	var p, cq, cr, X, Y, cs, ct, q, r, cu, cv, Z, aa, cw, cx, s int32
	var t, cy, cz int32
	var u, cA, cB, v, cC float64
	var w float32
	switch l1 {
	case 0:
		goto e
	case 1, 8:
		goto a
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
	default:
	case 11:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
k:
	Z = l0
	aa = l2
	cw = l3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = 0
	v = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_gt(v, float64(0)) == cx {
		t = cx
		goto b
	}
	if base.F64_ge(v, float64(255)) != 0 {
		t = 255
		goto b
	}
	s = base.I32_trunc_sat_f64_u(v)
	cC = base.F64_sub(v, base.F64_convert_i32_u(s))
	if base.F64_eq(cC, float64(0.5)) != 0 {
		goto n
	}
	t = base.F64_gt(cC, float64(0.5)) + s
b:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(t)
	cz = cw - cy
	if cz != 0 {
		Z = Z + cy
		aa = aa + 8
		cw = cz
		goto m
	}
	goto a
j:
	X = l0
	Y = l2
	cs = l3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 0
	w = *(*float32)(unsafe.Add(a, uint32(Y)))
	if base.F32_gt(w, float32(0)) == ct {
		r = ct
		goto c
	}
	if base.F32_ge(w, float32(255)) != 0 {
		r = 255
		goto c
	}
	q = base.I32_trunc_sat_f32_u(w)
	cB = base.F64_sub(base.F64_promote_f32(w), base.F64_convert_i32_u(q))
	if base.F64_eq(cB, float64(0.5)) != 0 {
		goto p
	}
	r = base.F64_gt(cB, float64(0.5)) + q
c:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(r)
	cv = cs - cu
	if cv != 0 {
		X = X + cu
		Y = Y + 4
		cs = cv
		goto o
	}
	goto a
l:
	V = l0
	W = l2
	ci = l3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	ck = cj << 16 & -2147483648
	n = cj & 32767
	if n != 0 {
		goto r
	}
	cp = ck
s:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(cp) << 32)
	if base.F64_gt(u, float64(0)) == 0 {
		p = 0
		goto d
	}
	if base.F64_ge(u, float64(255)) != 0 {
		p = 255
		goto d
	}
	o = base.I32_trunc_sat_f64_u(u)
	cA = base.F64_sub(u, base.F64_convert_i32_u(o))
	if base.F64_eq(cA, float64(0.5)) != 0 {
		goto t
	}
	p = base.F64_gt(cA, float64(0.5)) + o
d:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(p)
	cr = ci - cq
	if cr != 0 {
		V = V + cq
		W = W + 2
		ci = cr
		goto q
	}
	goto a
e:
	Q = (l3 - l1) & 3
	if Q == 0 {
		goto u
	}
	R = l0
	S = l2
	bR = Q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	bT = 0
	if bT < bS {
		goto w
	}
	bU = bT
x:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bU)
	T = 1
	bV = S + T
	bW = R + T
	bX = bR - T
	if bX != 0 {
		R = bW
		S = bV
		bR = bX
		goto v
	}
	bY = bW
	bZ = bV
	b0 = l1 + Q
y:
	if 4294967292 < uint32(l1-l3) {
		goto a
	}
	k = bY
	l = bZ
	b1 = l3 - b0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	b3 = 0
	if b3 < b2 {
		goto A
	}
	b4 = b3
B:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	b5 = 1
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(l+b5))))
	b7 = 0
	if b7 < b6 {
		goto C
	}
	b8 = b7
D:
	*(*uint8)(unsafe.Add(a, uint32(k+b5))) = uint8(b8)
	b9 = 2
	ca = int32(*(*int8)(unsafe.Add(a, uint32(l+b9))))
	cb = 0
	if cb < ca {
		goto E
	}
	cc = cb
F:
	*(*uint8)(unsafe.Add(a, uint32(k+b9))) = uint8(cc)
	cd = 3
	ce = int32(*(*int8)(unsafe.Add(a, uint32(l+cd))))
	cf = 0
	if cf < ce {
		goto G
	}
	cg = cf
H:
	*(*uint8)(unsafe.Add(a, uint32(k+cd))) = uint8(cg)
	U = 4
	ch = b1 - U
	if ch != 0 {
		k = k + U
		l = l + U
		b1 = ch
		goto z
	}
	goto a
f:
	br = l3 & 3
	if 4 <= uint32(l3) {
		goto I
	}
	bJ = l0
	bK = l2
J:
	N = bJ
	O = bK
	bL = br
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	bN = 0
	if bN < bM {
		goto L
	}
	P = bN
M:
	if 255 <= P {
		goto N
	}
	bO = P
O:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
	bP = 1
	bQ = bL - bP
	if bQ != 0 {
		N = N + bP
		O = O + 2
		bL = bQ
		goto K
	}
	goto a
g:
	a1 = l3 & 3
	if 4 <= uint32(l3) {
		goto P
	}
	bj = l0
	bk = l2
Q:
	G = bj
	H = bk
	bl = a1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 255
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(bm) <= uint32(bn) {
		goto S
	}
	bo = bn
T:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bo)
	bp = 1
	bq = bl - bp
	if bq != 0 {
		G = G + bp
		H = H + 2
		bl = bq
		goto R
	}
	goto a
h:
	aB = l3 & 3
	if 4 <= uint32(l3) {
		goto U
	}
	aT = l0
	aU = l2
V:
	D = aT
	E = aU
	aV = aB
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = 0
	if aX < aW {
		goto X
	}
	F = aX
Y:
	if 255 <= F {
		goto Z
	}
	aY = F
aa:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aY)
	aZ = 1
	a0 = aV - aZ
	if a0 != 0 {
		D = D + aZ
		E = E + 4
		aV = a0
		goto W
	}
	goto a
i:
	ab = l3 & 3
	if 4 <= uint32(l3) {
		goto ab
	}
	at = l0
	au = l2
ac:
	x = at
	y = au
	av = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 255
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aw) <= uint32(ax) {
		goto ae
	}
	ay = ax
af:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ay)
	az = 1
	aA = av - az
	if aA != 0 {
		x = x + az
		y = y + 4
		av = aA
		goto ad
	}
	goto a
ab:
	c = l0
	d = l2
	ac = l3 & -4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 255
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ad) <= uint32(ae) {
		goto ah
	}
	af = ae
ai:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	ag = 255
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(ag) <= uint32(ah) {
		goto aj
	}
	ai = ah
ak:
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ai)
	aj = 255
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(aj) <= uint32(ak) {
		goto al
	}
	al = ak
am:
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(al)
	am = 255
	an = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if uint32(am) <= uint32(an) {
		goto an
	}
	ao = an
ao:
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(ao)
	ap = 4
	aq = c + ap
	ar = d + 16
	as = ac - ap
	if as != 0 {
		c = aq
		d = ar
		ac = as
		goto ag
	}
	if ab == 0 {
		goto a
	}
	at = aq
	au = ar
	goto ac
ah:
	af = ad
	goto ai
aj:
	ai = ag
	goto ak
al:
	al = aj
	goto am
an:
	ao = am
	goto ao
ae:
	ay = aw
	goto af
U:
	e = l0
	f = l2
	aC = l3 & -4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = 0
	if aE < aD {
		goto aq
	}
	z = aE
ar:
	if 255 <= z {
		goto as
	}
	aF = z
at:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = 0
	if aH < aG {
		goto au
	}
	A = aH
av:
	if 255 <= A {
		goto aw
	}
	aI = A
ax:
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aK = 0
	if aK < aJ {
		goto ay
	}
	B = aK
az:
	if 255 <= B {
		goto aA
	}
	aL = B
aB:
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aN = 0
	if aN < aM {
		goto aC
	}
	C = aN
aD:
	if 255 <= C {
		goto aE
	}
	aO = C
aF:
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(aO)
	aP = 4
	aQ = e + aP
	aR = f + 16
	aS = aC - aP
	if aS != 0 {
		e = aQ
		f = aR
		aC = aS
		goto ap
	}
	if aB == 0 {
		goto a
	}
	aT = aQ
	aU = aR
	goto V
aq:
	z = aD
	goto ar
as:
	aF = 255
	goto at
au:
	A = aG
	goto av
aw:
	aI = 255
	goto ax
ay:
	B = aJ
	goto az
aA:
	aL = 255
	goto aB
aC:
	C = aM
	goto aD
aE:
	aO = 255
	goto aF
X:
	F = aW
	goto Y
Z:
	aY = 255
	goto aa
P:
	g = l0
	h = l2
	a2 = l3 & -4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 255
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(a3) <= uint32(a4) {
		goto aH
	}
	a5 = a4
aI:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a5)
	a6 = 255
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(a6) <= uint32(a7) {
		goto aJ
	}
	a8 = a7
aK:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(a8)
	a9 = 255
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if uint32(a9) <= uint32(ba) {
		goto aL
	}
	bb = ba
aM:
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(bb)
	bc = 255
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	if uint32(bc) <= uint32(bd) {
		goto aN
	}
	be = bd
aO:
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(be)
	bf = 4
	bg = g + bf
	bh = h + 8
	bi = a2 - bf
	if bi != 0 {
		g = bg
		h = bh
		a2 = bi
		goto aG
	}
	if a1 == 0 {
		goto a
	}
	bj = bg
	bk = bh
	goto Q
aH:
	a5 = a3
	goto aI
aJ:
	a8 = a6
	goto aK
aL:
	bb = a9
	goto aM
aN:
	be = bc
	goto aO
S:
	bo = bm
	goto T
I:
	i = l0
	j = l2
	bs = l3 & -4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	bu = 0
	if bu < bt {
		goto aQ
	}
	I = bu
aR:
	if 255 <= I {
		goto aS
	}
	bv = I
aT:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bv)
	bw = int32(*(*int16)(unsafe.Add(a, uint32(j+2))))
	bx = 0
	if bx < bw {
		goto aU
	}
	J = bx
aV:
	if 255 <= J {
		goto aW
	}
	by = J
aX:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(by)
	bz = int32(*(*int16)(unsafe.Add(a, uint32(j+4))))
	bA = 0
	if bA < bz {
		goto aY
	}
	K = bA
aZ:
	if 255 <= K {
		goto a0
	}
	bB = K
a1:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(bB)
	bC = int32(*(*int16)(unsafe.Add(a, uint32(j+6))))
	bD = 0
	if bD < bC {
		goto a2
	}
	L = bD
a3:
	if 255 <= L {
		goto a4
	}
	bE = L
a5:
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(bE)
	bF = 4
	bG = i + bF
	bH = j + 8
	bI = bs - bF
	if bI != 0 {
		i = bG
		j = bH
		bs = bI
		goto aP
	}
	if br == 0 {
		goto a
	}
	bJ = bG
	bK = bH
	goto J
aQ:
	I = bt
	goto aR
aS:
	bv = 255
	goto aT
aU:
	J = bw
	goto aV
aW:
	by = 255
	goto aX
aY:
	K = bz
	goto aZ
a0:
	bB = 255
	goto a1
a2:
	L = bC
	goto a3
a4:
	bE = 255
	goto a5
L:
	P = bM
	goto M
N:
	bO = 255
	goto O
u:
	bY = l0
	bZ = l2
	b0 = l1
	goto y
w:
	bU = bS
	goto x
A:
	b4 = b2
	goto B
C:
	b8 = b6
	goto D
E:
	cc = ca
	goto F
G:
	cg = ce
	goto H
r:
	cl = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(n)))%32)) | int64(ck))
	if uint32(n) <= 1023 {
		goto a6
	}
	cn = n
	co = cl
a7:
	cp = co + cn<<10
	goto s
a6:
	cm = base.I32_clz(n) - 21
	cn = n << (uint(cm) % 32)
	co = cl - cm<<20
	goto a7
t:
	p = o&1 + o
	goto d
p:
	r = q&1 + q
	goto c
n:
	t = s&1 + s
	goto b
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aD, b, ac, aE, g, aF, aG, F, aH, ad, G, H, aI, ae, r, af int32
	var aJ, e, I, aK, aL, aM, J, ag, K, aN, aO, aP, L, aQ, aR, s int32
	var aS, aT, ah, aU, N, O, aV, aW, P, ai, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, Q, a7, a8, a9, ba, bb, bc, R, bd, be, bf, S int32
	var bg, bh, t, bi, bj, aj, bk, T, bl, bm, bn, bo, bp, bq, U, ak int32
	var V, br, bs, bt, W, bu, bv, u, bw, bx, al, by, am, an, v, n int32
	var w, i, h, ao, bz, ap, aq, ar, bA, as, at, bB, o, j, bC, X int32
	var bD, Y, bE, bF, bG, bH, x, bI, au, bJ, y, bK, av, aw, bL, bM int32
	var bN, ax, bO, ay, bP, bQ, bR, bS, k, bT, bU, bV, bW, bX, z, az int32
	var bY, bZ, p, aA, b0, aB, Z, b1, b2, b3, aa, b4, b5, A, b6, q int32
	var b7, ab, b8, b9, ca, cb, B, C, D, d, cc, cd, ce int32
	var f, l, E, aC, cf, cg int64
	_ = aJ
	aD = m.G0
	b = aD - 512
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if ac != 0 {
		goto k
	}
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 244
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = f
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aE
	F = b + 304
	aH = m.G0
	ad = aH - 16
	m.G0 = ad
	*(*int64)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = f
	m.G0 = ad + 16
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = l
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = G
	H = b + 400
	aI = m.G0
	ae = aI - 16
	m.G0 = ae
	*(*int64)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = l
	m.G0 = ae + 16
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = E
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+508)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = r
	m.StepsLeft = c - 1
	Fn4940(m, b+240, r)
	a = m.M
	c = m.StepsLeft
	af = b + 120
	m.StepsLeft = c - 1
	Fn6591(m, af)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aJ = Fn6593(m, af)
	a = m.M
	c = m.StepsLeft
	e = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == r {
		d = e
		goto a
	}
	if I == 2 {
		goto m
	}
n:
	if I != 1 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+40)))
	if a7&8 != 0 {
		d = e
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bb == bc {
		v = Q
		n = e
		goto b
	}
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25432296
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+508)))
	if uint32(cc) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = c - 1
	Fn1062(m, ac)
	a = m.M
	c = m.StepsLeft
	goto l
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aK == 2 {
		d = e
		goto a
	}
	goto n
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 108
	i = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = ap
	ar = ap + 33
r:
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(h) < uint32(ar+bA) {
		B = n
		C = w
		D = i
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	at = as - 117
	if base.B2i32(15 < uint32(at))|base.B2i32(int32(1)<<(uint(at)%32)&49171 == 0) != 0 {
		B = n
		C = w
		D = i
		goto d
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	if uint32(bB) <= uint32(l1) {
		B = n
		C = w
		D = i
		goto d
	}
	o = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	j = b + 88
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = aC
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aC
	bC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bC + 1
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if X != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Y != 0 {
		goto u
	}
v:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - -64
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	m.StepsLeft = c - 1
	bI = Fn6414(m, b+56)
	a = m.M
	c = m.StepsLeft
	if bI == x {
		aa = x
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if y != 0 {
		goto w
	}
	av = 0
x:
	aw = 2
	bL = *(*int32)(unsafe.Add(a, uint32(au+(h-av)<<(uint(aw)%32))))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	ax = bM + (l1 - base.B2i32(uint32((as+125)&255) < uint32(aw))) - bN
	if y != 0 {
		goto y
	}
	ay = 0
z:
	bP = *(*int32)(unsafe.Add(a, uint32(au+(h-ay)<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if uint32(bQ) <= uint32(ax) {
		aa = 1
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 4
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	bU = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25397120
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 56
	m.StepsLeft = c - 1
	bV = Fn5446(m, b+20)
	a = m.M
	c = m.StepsLeft
	if bV == k {
		Z = k
		goto h
	}
	m.StepsLeft = c - 1
	bW = Fn6420(m, b, h, ax)
	a = m.M
	c = m.StepsLeft
	if bW == 0 {
		Z = k
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bX == 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	p = bZ
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if aA != 0 {
		goto B
	}
	aB = p
C:
	Z = base.B2i32(aB != 0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25455760
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn1062(m, b1)
	a = m.M
	c = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	aa = Z
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	A = b + 84
	b6 = m.G0
	q = b6 - 16
	m.G0 = q
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	cf = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(A)+4))
	*(*int64)(unsafe.Add(a, uint32(q))) = cg
	m.StepsLeft = c - 1
	Fn2614(m, b7, q)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if b8 != 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	if uint32(b9) < 52428801 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn2610(m, ab)
	a = m.M
	c = m.StepsLeft
i:
	m.G0 = q + 16
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	B = aa
	C = cb
	D = ca
d:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	d = B
	goto a
f:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bo != bp {
		d = O
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+164)))
	U = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ak = U & 3
	if 2 <= uint32(ak) {
		goto D
	}
	W = U & -4
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if bu&1 != 0 {
		goto E
	}
	u = W
F:
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if bw&1 != 0 {
		goto G
	}
	al = u
H:
	by = *(*int32)(unsafe.Add(a, uint32(al+32)))
	am = by
I:
	an = am
J:
	v = an
	n = O
	goto b
K:
	S = P & -4
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if bg&1 != 0 {
		goto L
	}
	t = S
M:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if bi&1 != 0 {
		goto N
	}
	aj = t
O:
	bk = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	T = bk
	goto f
P:
	R = P & -4
	bd = 0
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if be&1 == bd {
		T = R
		goto f
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	T = bf & -8
	goto f
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aL != 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+480))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+40)))
	if aY&8 != 0 {
		d = e
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+480))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a3 != a4 {
		d = e
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	v = a5
	n = e
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	J = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ag = J & 3
	if 2 <= uint32(ag) {
		goto R
	}
	L = J & -4
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if aQ&1 != 0 {
		goto S
	}
	s = L
T:
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if aS&1 != 0 {
		goto U
	}
	ah = s
V:
	aU = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	N = aU
j:
	O = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if aV&8 != 0 {
		d = O
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ai = P & 3
	if uint32(ai) < 2 {
		goto K
	}
	if ai-3 != 0 {
		goto P
	}
	goto c
R:
	if ag == 3 {
		goto c
	}
	K = J & -4
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if aO&1 == aN {
		N = K
		goto j
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	N = aP & -8
	goto j
S:
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	s = aR & -8
	goto T
U:
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	ah = aT & -8
	goto V
L:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	t = bh & -8
	goto M
N:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aj = bj & -8
	goto O
D:
	if ak == 3 {
		goto c
	}
	V = U & -4
	br = 0
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if bs&1 == br {
		am = V
		goto I
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	an = bt & -8
	goto J
E:
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	u = bv & -8
	goto F
G:
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	al = bx & -8
	goto H
q:
	bz = *(*int32)(unsafe.Add(a, 8))
	aq = bz
	ar = 0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	bD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bD
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE
	goto v
w:
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	av = bK + 33
	goto x
y:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = bO + 33
	goto z
A:
	z = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if az == z {
		p = z
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bY&1 == 0 {
		p = z
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, az)
	a = m.M
	c = m.StepsLeft
	p = z
	goto e
B:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = b0
	goto C
p:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	m.G0 = b + 512
	m.StepsLeft = c
	return d
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ce, b, cf, s, aG, k, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var aH, cq, cr, cs, aI, ct, cu, T, cv, cw, cx, w, aJ, cy, cz, cA int32
	var cB, cC, aK, cD, cE, cF, aL, cG, cH, cI, h, cJ, cK, cL, cM, aM int32
	var aN, cN, aO, x, aP, cO, cP, cQ, aQ, cR, cS, cT, aR, y, aS, cU int32
	var cV, cW, aT, cX, cY, g, cZ, aU, z, l, A, c0, c1, c2, c3, B int32
	var aV, c4, U, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, c5, C, c6 int32
	var c7, D, c8, n, t, E, c9, da, db, a6, dc, a7, a8, V, a9, dd int32
	var W, ba, o, bb, de, p, df, bc, X, dg, dh, bd, di, be, Y, bf int32
	var dj, bg, dk, Z, aa, dl, dm, bh, dn, bi, ab, bj, do, dp, dq, bk int32
	var dr, ds, dt, du, dv, dw, ac, dx, f, bl, bm, ad, bn, F, bo, bp int32
	var bq, br, G, bs, bt, bu, bv, dy, bw, dz, ae, dA, dB, dC, d, bx int32
	var by, bz, dD, bA, dE, bB, bC, dF, dG, dH, bD, dI, dJ, H, dK, bE int32
	var q, bF, dL, dM, dN, bG, dO, bH, dP, I, u, e, i, r, bI, af int32
	var dQ, ag, bJ, v, bK, J, ah, K, ai, aj, bL, bM, dR, bN, bO, bP int32
	var bQ, ak, bR, al, am, bS, bT, bU, an, bV, ao, ap, L, N, O, aq int32
	var bW, bX, bY, dS, bZ, ar, b0, b1, b2, as, at, au, av, aw, P, Q int32
	var b3, b4, b5, ax, ay, az, aA, aB, R, S, b6, b7, b8, aC, aD, aE int32
	var b9, dT, dU, dV, ca, cb, dW, dX, j, dY, dZ, aF, d0, d1 int32
	var d2, cc, cd int64
	ce = m.G0
	b = ce - 112
	m.G0 = b
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	aG = 12
	k = l1 + aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj != 25511584 {
		h = s
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+32)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+43)))
	if cm&4 == 0 {
		goto r
	}
	w = s
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(w+24)))
	d2 = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	if d2&7 == 1 {
		h = w
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aJ+32)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+42)))
	if cz&2 != 0 {
		h = w
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+436))
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aK == cD {
		goto t
	}
	aL = aK
u:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(cG+aL<<2))) = cC
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cH + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = cI
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == 25511648 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aR = b + 24
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aR
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 | 1
	aS = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+99)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	m.StepsLeft = c - 1
	cU = Fn6680(m, aR, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	cV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		goto w
	}
x:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	if cU != 0 {
		goto i
	}
	j = 0
b:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	aF = j
j:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	m.G0 = b + 112
	m.StepsLeft = c
	return aF
r:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[24])))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aH == cq {
		goto y
	}
	aI = aH
z:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(ct+aI<<2))) = cp
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cu + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx != 25511584 {
		h = T
		goto d
	}
	w = T
	goto s
y:
	m.StepsLeft = c - 1
	cr = Fn1084(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	if cr != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		aI = cs
		goto z
	}
	aF = 0
	goto j
t:
	m.StepsLeft = c - 1
	cE = Fn1084(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	if cE != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		aL = cF
		goto u
	}
	aF = 0
	goto j
i:
	ba = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	de = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = *(*int32)(unsafe.Add(a, uint32(de)))
	if p == 25511584 {
		goto A
	}
	if p == 25511488 {
		goto B
	}
	if p == 25511608 {
		goto C
	}
	if base.B2i32(p == 25511464)|base.B2i32(p == 25511512) != 0 {
		goto D
	}
	if p != 25511536 {
		goto E
	}
D:
	dx = *(*int32)(unsafe.Add(a, uint32(o+24)))
	f = dx
c:
	if f == 0 {
		j = ba
		goto b
	}
	bl = b + 36
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch ad - 1 {
	case 0:
		goto F
	case 1, 2, 3, 6:
		goto G
	case 4, 5:
		bw = 16777216
		goto H
	case 7:
		goto I
	default:
	}
e:
	bw = 0
H:
	m.StepsLeft = c - 1
	dz = Fn5666(m, bl, ad, bm, bw)
	a = m.M
	c = m.StepsLeft
	d = dz
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 28
	by = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25488152
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bz != dD {
		goto K
	}
	ca = bx
	cb = by
L:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	j = ba
	goto b
M:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto N
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = *(*int64)(unsafe.Add(a, uint32(cZ+40)))
	if base.B2i32(cc != -515396075519)&base.B2i32(cc&-4294967296 != -502511173632) == 0 {
		goto O
	}
	aY = g - 1
	if uint32(g) < uint32(aY) {
		goto P
	}
	aZ = aY
Q:
	a0 = aZ + 1
	a1 = g & 7
	if 8 <= uint32(g) {
		goto R
	}
S:
	a4 = a1
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = a4 - 1
	if a5 != 0 {
		a4 = a5
		goto T
	}
	n = g
	t = a0
k:
	if uint32(t) <= uint32(n) {
		W = t
		goto l
	}
	E = t - n
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c9-n) < uint32(E) {
		goto U
	}
	a6 = n
V:
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a7 = 2
	a8 = dc + a6<<(uint(a7)%32)
	V = a8
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	a9 = V + 4
	if uint32(a9) < uint32(a8+E<<(uint(a7)%32)) {
		V = a9
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	W = dd + E
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = W
	goto i
v:
	aM = 24
	aN = *(*int32)(unsafe.Add(a, uint32(h+aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = b + aM
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 | 1
	aP = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+99)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	m.StepsLeft = c - 1
	cO = Fn6680(m, aO, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if cO != 0 {
		goto M
	}
	j = 0
	goto b
X:
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
	goto Y
w:
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
	goto x
N:
	W = 0
	goto l
Z:
	j = 0
	goto b
aa:
	c7 = m.G0
	D = c7 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	m.StepsLeft = c - 1
	c8 = Fn10873(m, 8584077, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = c8
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c5 = m.G0
	C = c5 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	m.StepsLeft = c - 1
	c6 = Fn10873(m, 8584077, C)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = c6
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aU = 0
	z = aU
	l = aU
	A = 0
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = c - 1
	c2 = Fn6552(m, l1, b+20, c1+z, b+24)
	a = m.M
	c = m.StepsLeft
	if c2 == 0 {
		goto Z
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c3 == 1 {
		goto ad
	}
	U = l
ae:
	aW = A + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(aW) < uint32(aX) {
		z = z + 4
		l = U
		A = aW
		goto ac
	}
	n = aX
	t = U
	goto k
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(l) {
		goto ab
	}
	if uint32(B) <= uint32(A) {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(z+aV)))
	*(*int32)(unsafe.Add(a, uint32(aV+l<<2))) = c4
	U = l + 1
	goto ae
P:
	aZ = g
	goto Q
R:
	a2 = g & -8
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = a2 - 8
	if a3 != 0 {
		a2 = a3
		goto af
	}
	if a1 == 0 {
		n = g
		t = a0
		goto k
	}
	goto S
U:
	m.StepsLeft = c - 1
	da = Fn1084(m, l3, E)
	a = m.M
	c = m.StepsLeft
	if da != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		a6 = db
		goto V
	}
	j = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
A:
	df = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(df+32)))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	if X == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(di) <= uint32(bd) {
		goto n
	}
	be = X + 8
	if be != 0 {
		goto ag
	}
	Y = 4
ah:
	if Y != 0 {
		goto ai
	}
	bf = 4
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(bd<<2+bf)))
	f = dj & -8
	goto c
ag:
	Y = be
	goto ah
ai:
	bf = Y
	goto aj
f:
	f = ac
	goto c
B:
	bg = 0
	dk = *(*int32)(unsafe.Add(a, uint32(o+32)))
	cd = *(*int64)(unsafe.Add(a, uint32(dk+16)))
	if cd&-4294967296 == -523986010112 {
		ac = bg
		goto f
	}
	Z = base.I32_wrap_i64(cd)
	if Z == 0 {
		ac = bg
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if aa == 0 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dn) <= uint32(bh) {
		goto m
	}
	bi = aa + 8
	if bi != 0 {
		goto ak
	}
	ab = 4
al:
	if ab != 0 {
		goto am
	}
	bj = 4
an:
	do = *(*int32)(unsafe.Add(a, uint32(bh<<2+bj)))
	f = do & -8
	goto c
ak:
	ab = bi
	goto al
am:
	bj = ab
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(o+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(bk)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+6)))
	if du&2 == 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bk+56)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+832))
	ac = dw
	goto f
C:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if dp&2 == 0 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o+32)))
	f = dq
	goto c
E:
	f = 0
	goto c
ap:
	f = 0
	goto c
g:
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	m.StepsLeft = c - 1
	dC = Fn5666(m, bl, ad, bm, dB)
	a = m.M
	c = m.StepsLeft
	d = dC
	goto J
F:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if dy != 0 {
		goto e
	}
	ae = bv
	goto g
I:
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if br != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bn != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ae = F
	goto g
as:
	F = bn
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if uint32(bo) <= 14 {
		goto aw
	}
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bq != 0 {
		F = bq
		goto av
	}
	goto at
aw:
	bp = int32(1) << (uint(bo) % 32)
	if bp&19871 != 0 {
		goto au
	}
	if bp&12384 != 0 {
		goto e
	}
	goto ax
ay:
	ae = G
	goto g
aq:
	G = br
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if uint32(bs) <= 14 {
		goto aA
	}
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bu != 0 {
		G = bu
		goto az
	}
	goto ar
aA:
	bt = int32(1) << (uint(bs) % 32)
	if bt&19871 != 0 {
		goto ay
	}
	if bt&12384 != 0 {
		goto e
	}
	goto aB
aC:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	j = 0
	goto b
K:
	bA = bz
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bB = *(*int32)(unsafe.Add(a, uint32(dE+bA<<2)))
	if bB&1 == 0 {
		goto aE
	}
aF:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if H&7 == 0 {
		goto aG
	}
	bE = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(H&1 == bE)|base.B2i32(uint32(bF) <= uint32(q)) == bE {
		goto aH
	}
aI:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(dN+q<<2)))
	if bG&1 != 0 {
		goto aJ
	}
	bH = 0
	if base.B2i32(H&2 == bH)|(base.B2i32(H&8 == bH)|base.B2i32(uint32(bG) < 4))&base.B2i32(uint32(q) < uint32(bF)) != 0 {
		I = q
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP + 1
	I = q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if u&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if e == i {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if u&7 == 0 {
		goto aK
	}
	bJ = u & 1
	v = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 == 0 {
		goto aL
	}
	bV = u & 8
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bJ != 0 {
		goto aM
	}
	if bV != 0 {
		goto aN
	}
	aA = e
	aB = r + e<<2
	R = ao
	S = v
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 3 < uint32(b6) {
		goto a
	}
	if b6&1 != 0 {
		goto aP
	}
	if uint32(aA) < uint32(J) {
		aC = R
		aD = S
		goto o
	}
	b8 = R + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b8
	aC = b8
	aD = S
o:
	aE = aA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	if aE != i {
		aA = aE
		aB = aB + 4
		R = aC
		S = aD
		goto aO
	}
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b9 != dT {
		bA = b9
		goto aD
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = dV
	cb = dU
	goto L
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bC == dF {
		goto aQ
	}
	bD = bC
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(dI+bD<<2))) = bB & -4
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dJ + 1
	goto aF
aQ:
	m.StepsLeft = c - 1
	dG = Fn1084(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	if dG == 0 {
		goto aC
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bD = dH
	goto aR
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = dK
	goto h
aH:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+78)))
	dM = dL + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(dM)
	goto aI
aJ:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO + 1
	I = q
	goto h
aK:
	bI = e
	af = r + e<<2
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 3 < uint32(dQ) {
		goto a
	}
	ag = bI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	if ag != i {
		bI = ag
		af = af + 4
		goto aS
	}
	goto a
aL:
	if bJ != 0 {
		goto aT
	}
	bR = e
	al = r + e<<2
	am = v
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 3 < uint32(bS) {
		goto a
	}
	if bS&1 != 0 {
		goto aV
	}
	bU = am
aW:
	an = bR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	if an != i {
		bR = an
		al = al + 4
		am = bU
		goto aU
	}
	goto a
aT:
	ah = e
	K = r + e<<2
	ai = v
	aj = bK
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 3 < uint32(bL) {
		goto a
	}
	if uint32(ah) < uint32(J) {
		goto aY
	}
	bN = aj
	bO = bL
aZ:
	if bO&1 != 0 {
		goto a0
	}
	bQ = ai
a1:
	ak = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	if ak != i {
		ah = ak
		K = K + 4
		ai = bQ
		aj = bN
		goto aX
	}
	goto a
aY:
	bM = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(bM)
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	bN = bM
	bO = dR
	goto aZ
a0:
	bP = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bP
	bQ = bP
	goto a1
aV:
	bT = am + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bT
	bU = bT
	goto aW
aM:
	ap = e
	L = r + e<<2
	N = ao
	O = v
	aq = bK
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 3 < uint32(bW) {
		goto a
	}
	bX = base.B2i32(uint32(J) <= uint32(ap))
	if bX == 0 {
		goto a3
	}
	bZ = aq
	ar = bW
a4:
	if ar&1 != 0 {
		goto a5
	}
	b1 = 0
	if base.B2i32(bX == b1)&(base.B2i32(bV == b1)|base.B2i32(uint32(ar) < 4)) != 0 {
		as = N
		at = O
		goto p
	}
	b2 = N + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b2
	as = b2
	at = O
p:
	au = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = au
	if au != i {
		ap = au
		L = L + 4
		N = as
		O = at
		aq = bZ
		goto a2
	}
	goto a
a3:
	bY = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(bY)
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	bZ = bY
	ar = dS
	goto a4
a5:
	b0 = O + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b0
	as = N
	at = b0
	goto p
aN:
	av = e
	aw = r + e<<2
	P = ao
	Q = v
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 3 < uint32(b3) {
		goto a
	}
	if b3&1 != 0 {
		goto a7
	}
	if uint32(av) < uint32(J) {
		ax = P
		ay = Q
		goto q
	}
	b5 = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b5
	ax = b5
	ay = Q
q:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = az
	if az != i {
		av = az
		aw = aw + 4
		P = ax
		Q = ay
		goto a6
	}
	goto a
a7:
	b4 = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b4
	ax = P
	ay = b4
	goto q
aP:
	b7 = S + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7
	aC = R
	aD = b7
	goto o
}
func Fn6847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, aZ, b, a0, O, P, a1, a2, a3, Q, a4, a5, a6, R, a7, d int32
	var a8, a9, l, S, ba, h, bb, bc, T, bd, be, bf, bg, f, U, bh int32
	var bi, V, bj, bk, bl, bm, bn, bo, bp, bq, br, i, W, X, Y, A int32
	var bs, Z, bt, n, aa, ab, ac, B, ad, bu, ae, C, bv, bw, bx, af int32
	var ag, D, ah, ai, o, g, p, by, aj, bz, bA, ak, al, am, an, ao int32
	var ap, bB, E, q, bC, bD, r, s, aq, bE, t, j, ar, as, at, k int32
	var u, bF, bG, au, av, aw, ax, ay, az, bH, aA, bI, bJ, aB, aC, aD int32
	var F, bK, v, aE, bL, aF, bM, bN, bO, aG, bP, bQ, aH, bR, aI, aJ int32
	var aK, aL, aM, w, G, aN, bS, bT, bU, bV, bW, bX, aO, aP, bY, bZ int32
	var b0, H, I, aQ, aR, aS, b1, x, b2, aT, J, K, b3, b4, b5, b6 int32
	var aU, aV, b7, b8, aW, e, y int32
	var aX, aY, L, z int64
	N = 0
	aZ = m.G0
	b = aZ - 176
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(a0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P&48 == N {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = a3 & 2
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(base.B2i32(Q == 0))
	if Q != 0 {
		R = P
		goto i
	}
	e = 0
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	y = 1
f:
	m.G0 = b + 176
	m.StepsLeft = c
	return y & 1
i:
	if R&16 != 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aB = b + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358704
	aC = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	F = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 12
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aE = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+163)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = b + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	m.StepsLeft = c - 1
	bM = Fn6680(m, aF, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG != 0 {
		goto o
	}
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	aH = 0
	if bM == aH {
		aU = aH
		aV = N
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 48
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aJ == 0 {
		goto r
	}
	aK = b + 104
	aL = b + 20
	aM = 0
	w = aM
	G = aM
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aN) <= uint32(w) {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+G)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aO = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if aO != 0 {
		goto u
	}
v:
	m.StepsLeft = c - 1
	bY = Fn7007(m, l0, l1, aL, aK)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto j
	}
w:
	aT = 0
x:
	J = 0
	K = aT
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25377396
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	aU = J
	aV = K
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358724
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != aW {
		goto y
	}
z:
	if aV == 0 {
		y = aU
		goto f
	}
g:
	e = 1
	goto a
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	R = a6
	goto i
m:
	m.StepsLeft = c - 1
	a1 = Fn5034(m, l0, l1, b+87)
	a = m.M
	c = m.StepsLeft
	if a1 == 0 {
		goto B
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if a2 == 0 {
		goto A
	}
	e = 0
	goto a
B:
	y = 0
	goto f
t:
	b1 = m.G0
	x = b1 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.StepsLeft = c - 1
	b2 = Fn10873(m, 8584077, x)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b2
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = c - 1
	a7 = Fn6848(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		goto D
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l))|base.B2i32(uint32(l) < 25494368)&base.B2i32(25494080 <= uint32(l)) == 0 {
		goto E
	}
	n = d
F:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = aa - 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto h
	}
	B = aa
	ad = ac
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int64)(unsafe.Add(a, uint32(B)))
	bu = base.B2i32(L&-4294967296 == -506806140928)
	if bu&base.B2i32(base.I32_wrap_i64(L) != 1) != 0 {
		goto C
	}
	if L&-4294967296 == -506806140928 {
		goto H
	}
	C = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bv&32 == C {
		e = C
		goto a
	}
	if l2 != 1 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if bx&32 == 0 {
		e = C
		goto a
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	D = ag & 15
	if D == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ai = 48
	if ag&ai == ai {
		goto I
	}
	t = D
	j = ah
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = ar & 8
	at = t
	k = j + t<<2
	u = j + t<<1 + 34
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if as != 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+40)))
	au = bG
M:
	if au&1 == 0 {
		goto N
	}
O:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if az&7 != 4 {
		e = ay
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az&-8)+4))
	if bH != -3 {
		e = ay
		goto a
	}
c:
	aA = at - 1
	if aA != 0 {
		at = aA
		k = k - 4
		u = u - 2
		goto K
	}
	if ar&16 == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	t = 8
	j = bI
	goto J
D:
	y = 0
	goto f
E:
	S = 0
	ba = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ba != 0 {
		e = S
		goto a
	}
	h = 0
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb-16))))
	if bc&8 != 0 {
		f = h
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aX&-4294967296 == -515396075520 {
		f = h
		goto b
	}
	T = base.I32_wrap_i64(aX)
	if T == 0 {
		f = h
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(T+40)))
	if base.B2i32(aY&8 == 0) == 0 {
		goto P
	}
	if aY&16 == 0 {
		f = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bd != 0 {
		f = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if be != 0 {
		f = h
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bf != 0 {
		f = 1
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	f = base.B2i32(bg != 0)
b:
	U = f
Q:
	if U != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh-16))))
	if bi&8 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 25489056 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bm == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(V+16)))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+8))))
	bp = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto R
	}
	W = 25494368
	if uint32(i) < uint32(W) {
		goto S
	}
	X = W
T:
	if uint32(i) < 25494080 {
		goto U
	}
	Y = X
V:
	A = base.I32_div_s(i-Y, int32(24))
	if base.B2i32(14 < uint32(A))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(A)%32))&1 == 0) != 0 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[46])))
	Z = bs
X:
	if uint32(Z) <= uint32(bo-bp) {
		e = S
		goto a
	}
d:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = bt
	goto F
P:
	U = 1
	goto Q
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Z = 1
	goto X
S:
	X = 25494080
	goto T
U:
	Y = 25493792
	goto V
H:
	ae = ad - 1
	if ae == 0 {
		goto h
	}
	B = B + 8
	ad = ae
	goto G
I:
	o = D
	g = ah
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = o - 1
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = by & 8
	if aj != 0 {
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g+p<<2)+44))
	ak = bA
aa:
	if ak&1 == 0 {
		goto ab
	}
ac:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(g+o<<2)))
	if ap&7 != 4 {
		e = ao
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ap&-8)+4))
	if bB != -3 {
		e = ao
		goto a
	}
e:
	E = o
	q = g
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(E) <= 1 {
		goto ae
	}
	r = q
	s = E - 1
af:
	aq = 2
	bE = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aq)%32)+r)))
	if bE == aq {
		E = s
		q = r
		goto ad
	}
	o = s
	g = r
	goto Y
Z:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(g+p<<1)+36)))
	ak = bz
	goto aa
ab:
	if l2 != 1 {
		goto e
	}
	if aj != 0 {
		goto ag
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+p<<2)+44))
	if am&8 != 0 {
		goto e
	}
	an = am
ah:
	if an&4 == 0 {
		goto e
	}
	goto ac
ag:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+p<<1)+36)))
	if al&8 == 0 {
		an = al
		goto ah
	}
	goto e
ae:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bC&16 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)+36))
	r = bD
	s = 8
	goto af
L:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	au = bF
	goto M
N:
	if l2 != 1 {
		goto c
	}
	if as == 0 {
		goto ai
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aw&8 != 0 {
		goto c
	}
	ax = aw
aj:
	if ax&4 == 0 {
		goto c
	}
	goto O
ai:
	av = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if av&8 == 0 {
		ax = av
		goto aj
	}
	goto c
o:
	m.StepsLeft = c - 1
	Fn1062(m, aG)
	a = m.M
	c = m.StepsLeft
	goto p
r:
	J = aI
	K = 1
	goto k
ak:
	aT = aR
	goto x
j:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if b0 == 0 {
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	I = 0
	if base.B2i32(H&2 == I)&(base.B2i32(H&80 == I)|(base.B2i32(H&32 == I)|base.B2i32(l2 != 1))) != 0 {
		goto l
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aQ)
	J = 1
	K = aQ
	goto k
al:
	m.StepsLeft = c - 1
	bZ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, aL, aK)
	a = m.M
	c = m.StepsLeft
	if bZ == 0 {
		goto w
	}
	goto j
u:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if aP != 0 {
		goto al
	}
	goto v
l:
	aR = 1
	aS = w + aR
	if aJ != aS {
		w = aS
		G = G + 4
		goto s
	}
	goto ak
y:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	goto z
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cP, e, cQ, cR, n, x, U, cS, V, at, y, W, cT, au, av, bg int32
	var cU, o, bh, bi, cV, X, cW, cX, bj, cY, cZ, z, r, Y, c0, aw int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, ax, ay, db, H, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, az, bk, bl, bm, do, dp int32
	var dq, aA, p, bn, bo, dr, ds, dt, aB, bp, du, aC, bq, dv, dw, aD int32
	var br, bs, dx, u, dy, dz, dA, dB, bt, dC, dD, dE, aE, dF, l, dG int32
	var A, Z, dH, dI, dJ, dK, dL, dM, bu, bv, dN, bw, aa, B, bx, by int32
	var ab, bz, dO, bA, dP, h, dQ, bB, dR, dS, dT, bC, dU, dV, dW, dX int32
	var aF, bD, v, bE, f, dY, dZ, d0, aG, bF, bG, aH, bH, bI, bJ, ac int32
	var bK, bL, aI, bM, bN, bO, bP, aJ, bQ, bR, bS, aK, bT, bU, d1, d2 int32
	var ad, d3, ae, aL, I, bV, af, d4, aM, aN, d5, d6, g, bW, d7, bX int32
	var bY, d8, d9, bZ, ea, eb, b0, ec, ed, ee, ef, aO, eg, eh, b1, ei int32
	var ej, ek, d, b2, el, J, em, aP, b3, b4, b5, en, b6, eo, ep, K int32
	var aQ, b7, b8, b9, eq, ca, er, es, L, aR, cb, cc, cd, et, ce, eu int32
	var aS, C, ev, aT, ew, aU, ex, c, q, cf, w, cg, ey, ez, ch, eA int32
	var ag, eB, eC, ah, eD, eE, ai, eF, eG, aj, eH, ci, N, aV, cj, O int32
	var ak, eI, aW, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, i, ck, D int32
	var cl, eT, eU, cm, aX, aY, aZ, cn, eV, eW, eX, eY, eZ, P, co, Q int32
	var al, e0, a0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, j, cp, E int32
	var cq, fb, fc, cr, a1, a2, a3, cs, fd, fe, ff, fg, fh, R, ct, S int32
	var am, fi, a4, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, k, cu, F int32
	var cv, ft, fu, cw, a5, a6, a7, cx, fv, fw, fx, fy, fz, fA, G, s int32
	var an, fB, a8, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, a9, ba, fM int32
	var T, fN, fO, cy, fP, fQ, fR, fS, cz, cA, cB, bb, cC, cD, fT, ao int32
	var fU int32
	var fV, ap, cE, cF, cG, cH, fW, cI, fX, cJ, cK, fY, aq, cL, ar, as int64
	var bc, fZ, cM, bd, cN, be, cO, bf int64
	var t, f0 float64
	_, _, _, _ = cT, d4, eg, ei
	cP = m.G0
	e = cP - 32
	m.G0 = e
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cQ == cR {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8617467
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fT = m.G0
	ao = fT - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(ao))) = cD
	m.StepsLeft = b - 1
	fU = Fn10873(m, 8584077, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fU
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = e + 32
	m.StepsLeft = b
	return bb
w:
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA
	bb = cz
	goto n
x:
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = cy
	cA = fS
	cB = fR
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(l0)
	N = 5
	aV = e + 24
	cj = f + 56
	cM = *(*int64)(unsafe.Add(a, uint32(cj)))
	if uint64(cM) < 18446743571198377984 {
		goto g
	}
	O = base.I32_wrap_i64(cM)
	ak = O & -1048576
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eI != 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if eJ == 0 {
		goto g
	}
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(eK)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		goto g
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if eL == 1 {
		goto I
	}
J:
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, eQ, O, eS)
	a = m.M
	b = m.StepsLeft
g:
	bd = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = bd
	if uint64(bd) < 18446743571198377984 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bd)&-1048576)))
	if i == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ck != f {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(N) < uint32(D) {
		goto K
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cm = eU + D
	if uint32(cm) < uint32(N) {
		goto o
	}
	aX = 6
	aY = cm
L:
	if uint32(N) < uint32(D) {
		goto M
	}
	aZ = D
N:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aZ
	if uint32(aX) < uint32(aY) {
		goto O
	}
	cn = aX
P:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cn - aZ
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(dz)
	P = 6
	co = f + 64
	cN = *(*int64)(unsafe.Add(a, uint32(co)))
	if uint64(cN) < 18446743571198377984 {
		goto h
	}
	Q = base.I32_wrap_i64(cN)
	al = Q & -1048576
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if e0 != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+32))
	e1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+8))))
	if e1 == 0 {
		goto h
	}
	e2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(Q)>>6)&16380-192)))))
	if int32(uint32(e2)>>(uint(int32(uint32(Q)>>3))%32))&1 != 0 {
		goto h
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if e3 == 1 {
		goto R
	}
S:
	e8 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q&-4096)+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, e8, Q, fa)
	a = m.M
	b = m.StepsLeft
h:
	be = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(co))) = be
	if uint64(be) < 18446743571198377984 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(be)&-1048576)))
	if j == 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if cp != f {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(P) < uint32(E) {
		goto T
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cr = fc + E
	if uint32(cr) < uint32(P) {
		goto p
	}
	a1 = 7
	a2 = cr
U:
	if uint32(P) < uint32(E) {
		goto V
	}
	a3 = E
W:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = a3
	if uint32(a1) < uint32(a2) {
		goto X
	}
	cs = a1
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = cs - a3
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(dE + dD + dC)
	R = 4
	ct = f + 48
	cO = *(*int64)(unsafe.Add(a, uint32(ct)))
	if uint64(cO) < 18446743571198377984 {
		goto i
	}
	S = base.I32_wrap_i64(cO)
	am = S & -1048576
	fi = *(*int32)(unsafe.Add(a, uint32(am)))
	if fi != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+32))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if fj == 0 {
		goto i
	}
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(S)>>6)&16380-192)))))
	if int32(uint32(fk)>>(uint(int32(uint32(S)>>3))%32))&1 != 0 {
		goto i
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	if fl == 1 {
		goto aa
	}
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(S&-4096)+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, fq, S, fs)
	a = m.M
	b = m.StepsLeft
i:
	bf = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = bf
	if uint64(bf) < 18446743571198377984 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bf)&-1048576)))
	if k == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if cu != f {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(R) < uint32(F) {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cw = fu + F
	if uint32(cw) < uint32(R) {
		goto q
	}
	a5 = 5
	a6 = cw
ad:
	if uint32(R) < uint32(F) {
		goto ae
	}
	a7 = F
af:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = a7
	if uint32(a5) < uint32(a6) {
		goto ag
	}
	cx = a5
ah:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cx - a7
ai:
	fA = m.G0
	G = fA - 16
	m.G0 = G
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if s == 0 {
		goto j
	}
	an = s & -1048576
	fB = *(*int32)(unsafe.Add(a, uint32(an)))
	if fB != 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	if fC == 0 {
		goto j
	}
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(fD)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto j
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if fE == 1 {
		goto aj
	}
ak:
	fJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, fJ, s, fL)
	a = m.M
	b = m.StepsLeft
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 == 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9&-1048576)))
	if ba == 0 {
		goto z
	}
	if s != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, ba, ba+128, G+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = G + 16
	cy = 1
	goto x
a:
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(l2<<(uint(ci)%32) | ci)
	goto y
an:
	eG = m.G0
	aj = eG - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aj))) = I
	m.StepsLeft = b - 1
	eH = Fn10873(m, 8584077, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = eH
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eE = m.G0
	ai = eE - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	m.StepsLeft = b - 1
	eF = Fn10873(m, 8584077, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = eF
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	eC = m.G0
	ah = eC - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ah))) = l2
	m.StepsLeft = b - 1
	eD = Fn10873(m, 8584077, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = eD
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eA = m.G0
	ag = eA - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	m.StepsLeft = b - 1
	eB = Fn10873(m, 8584077, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = eB
	base.Wasm_trap_unreachable()
	for {
	}
H:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	x = *(*int32)(unsafe.Add(a, uint32(n)+288))
	U = *(*int32)(unsafe.Add(a, uint32(x)+184))
	if U != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585064
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bg = l0 + 176
	cU = *(*int32)(unsafe.Add(a, uint32(x)+336))
	o = bg + cU + y<<2
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if bh != 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bi) <= uint32(l2) {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)+332))
	X = *(*int32)(unsafe.Add(a, uint32(bg+cV+l2*20)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)))
	if base.B2i32(bj != 25515568)&base.B2i32(bj != 25515592) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if cY != 0 {
		goto l
	}
	fV = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if fV&7 != 6 {
		goto l
	}
	cZ = m.G0
	z = cZ - 16
	m.G0 = z
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto k
	}
	Y = r & -1048576
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if c0 != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if c1 == 0 {
		goto k
	}
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(c2)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto k
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if c3 == 1 {
		goto ax
	}
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, c8, r, da)
	a = m.M
	b = m.StepsLeft
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax&-1048576)))
	if ay == 0 {
		goto A
	}
	if r != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, ay, ay+128, z+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = z + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	bb = 1
	goto n
at:
	cS = *(*int32)(unsafe.Add(a, uint32(x)+180))
	V = 0
	at = U
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(at-V)>>1) + V
	if uint32(U) <= uint32(y) {
		goto as
	}
	W = *(*int32)(unsafe.Add(a, uint32(cS+y<<2)))
	if l2 == W {
		goto av
	}
	cT = base.B2i32(uint32(l2) < uint32(W))
	if uint32(l2) < uint32(W) {
		goto aC
	}
	au = at
aD:
	if uint32(l2) < uint32(W) {
		goto aE
	}
	av = y + 1
aF:
	if au != av {
		V = av
		at = au
		goto aB
	}
	goto au
aC:
	au = y
	goto aD
aE:
	av = V
	goto aF
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bh
	bb = 1
	goto n
l:
	de = *(*int32)(unsafe.Add(a, uint32(n)+320))
	if uint32(l2) < uint32(de) {
		goto aG
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dg == 2 {
		goto aH
	}
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+308))))
	if dj != 0 {
		goto aI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+300))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	switch dn - 1 {
	case 0:
		az = 0
		goto r
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+172)))
	if c5 != c7 {
		goto k
	}
	goto ay
A:
	if r == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if H == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if dc != 1 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if o == dd {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+128, z+12)
	a = m.M
	b = m.StepsLeft
	goto f
az:
	db = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if db != 0 {
		goto f
	}
	goto aA
aJ:
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = 0
	goto f
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(dt+bo<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if uint32(bp) <= uint32(aB) {
		cC = bp
		cD = aB
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(du)+288))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	if uint32(bq) <= uint32(l2) {
		goto ar
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+l2<<2)))
	aD = dw & 16777215
	br = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	if uint32(bs) <= uint32(aD) {
		goto aq
	}
	dx = *(*int32)(unsafe.Add(a, uint32(br)+20))
	u = *(*int32)(unsafe.Add(a, uint32(dx+aD<<2)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	if dy != 1 {
		goto ap
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+72))
	bt = dB + aB*28
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(bt)))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	t = base.F64_convert_i32_u(l2)
	aE = 0
	dF = m.G0
	l = dF - 48
	m.G0 = l
	if base.B2i32(base.F64_ge(t, float64(-2.147483648e+09)) == aE)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807))|(base.B2i32(base.F64_le(t, float64(2.147483647e+09)) == aE)|base.F64_ne(t, base.F64_trunc(t))) == aE {
		goto aL
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+892))
	if Z == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)+888))
	if dH != 10 {
		goto s
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(A)+880))
	if base.F64_ne(t, f0) != 0 {
		goto s
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dI&8 != 0 {
		B = Z
		goto m
	}
	m.StepsLeft = b - 1
	dJ = Fn6706(m, l1, Z)
	a = m.M
	b = m.StepsLeft
	B = dJ
m:
	m.G0 = l + 48
	bx = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = by
	if B == 0 {
		goto aM
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	bz = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + bz
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dO
	bA = 20
	dP = m.G0
	h = dP - 32
	m.G0 = h
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + bz
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1 + bA
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dQ
	bB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bB == ab {
		goto aN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dW = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	dX = Fn5881(m, l1, 25515592, dV, bB, dW, 0)
	a = m.M
	b = m.StepsLeft
	aF = dX
aO:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	if aF != 0 {
		goto C
	}
	f = 0
D:
	dY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if f == 0 {
		cy = ab
		goto x
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	if d0 != 1 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = aG << 3
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aG != 0 {
		goto aP
	}
aQ:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+164))
	bK = ac << 3
	bL = *(*int32)(unsafe.Add(a, uint32(u)+160))
	if ac != 0 {
		goto aR
	}
aS:
	if aG != 0 {
		goto aT
	}
aU:
	if ac != 0 {
		goto aV
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if d2 != 1 {
		goto a
	}
aW:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+844))
	if ad != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585064
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(bn) <= uint32(l2) {
		goto aZ
	}
a0:
	ds = *(*int32)(unsafe.Add(a, uint32(p)+76))
	cC = ds
	cD = -1
	goto v
aG:
	df = *(*int32)(unsafe.Add(a, uint32(n)+296))
	p = df
	goto t
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+312))
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh+(l2-bi)<<3)))))
	p = di
	goto t
r:
	switch az {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
B:
	az = 1
	goto r
aI:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+304))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	switch dl - 1 {
	case 0:
		az = 0
		goto r
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	p = aA
	goto t
a4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607507
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto a3
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+300))
	do = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	switch do - 1 {
	case 0:
		goto a5
	case 1:
		aA = bm
		goto u
	default:
		goto E
	}
a1:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+300))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if bl == 1 {
		aA = bk
		goto u
	}
	if bl != 2 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591462
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+308))))
	if dp == 0 {
		goto a4
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+304))
	aA = dq
	goto u
aZ:
	bo = l2 - bn
	dr = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(bo) < uint32(dr) {
		goto aK
	}
	goto a0
aL:
	m.StepsLeft = b - 1
	dG = Fn1780(m, l1, base.I32_trunc_sat_f64_s(t))
	a = m.M
	b = m.StepsLeft
	B = dG
	goto m
s:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	dK = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dK&1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	dL = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 6
	*(*int64)(unsafe.Add(a, _consts[50])) = 94489280506
	dM = 101
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(dM)
	*(*int32)(unsafe.Add(a, _consts[52])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[53])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[54])) = 9
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
F:
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = l
	bu = l + 32
	m.StepsLeft = b - 1
	Fn10886(m, t, bu)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l)+40))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+dN))) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	m.StepsLeft = b - 1
	aa = Fn6707(m, l1, l, bv, bu)
	a = m.M
	b = m.StepsLeft
	if aa == bw {
		B = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A)+892)) = aa
	*(*float64)(unsafe.Add(a, uint32(A)+880)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+888)) = 10
	B = aa
	goto m
aM:
	cz = 0
	cA = by
	cB = bx
	goto w
C:
	bD = 0
	m.StepsLeft = b - 1
	v = Fn3237(m, l1, 1, 1, h+20)
	a = m.M
	b = m.StepsLeft
	if v == bD {
		f = bD
		goto D
	}
	cE = base.I64_extend_i32_u(14 | dA<<16)
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cE | -541165879296
	if base.B2i32(cE&96 == 0) == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(3842))
	m.StepsLeft = b - 1
	Fn1206(m, v, 1, h+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(v+32))) = 0
a7:
	bE = *(*int32)(unsafe.Add(a, uint32(e+bA)))
	if bE != 0 {
		goto a8
	}
a9:
	f = v
	goto D
aN:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+56)))
	bC = *(*int32)(unsafe.Add(a, uint32(dT+908)))
	if bC == 0 {
		m.StepsLeft = b - 1
		dU = Fn6768(m, l1, 1)
		a = m.M
		b = m.StepsLeft
		aF = dU
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bC
	goto C
a6:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(v+32))) = cF
	cG = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if cG == cF {
		goto ba
	}
	cH = cG | -498216206336
bb:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cH
	m.StepsLeft = b - 1
	Fn1206(m, v, 1, h+24)
	a = m.M
	b = m.StepsLeft
	goto a7
ba:
	cH = -532575944704
	goto bb
a8:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(bE) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, v, 3, h+24)
	a = m.M
	b = m.StepsLeft
	goto a9
aP:
	aH = bG
	bH = bF
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int64)(unsafe.Add(a, uint32(aH)))
	cI = fW & 510
	if base.B2i32(cI == 210)|base.B2i32(cI == 232) != 0 {
		goto a
	}
	bI = 8
	bJ = bH - bI
	if bJ != 0 {
		aH = aH + bI
		bH = bJ
		goto bc
	}
	goto aQ
aR:
	aI = bL
	bM = bK
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int64)(unsafe.Add(a, uint32(aI)))
	cJ = fX & 510
	if base.B2i32(cJ == 210)|base.B2i32(cJ == 232) != 0 {
		goto a
	}
	bN = 8
	bO = bM - bN
	if bO != 0 {
		aI = aI + bN
		bM = bO
		goto bd
	}
	goto aS
aT:
	bP = bF
	aJ = bG
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint64(cK&510) <= 237)&base.B2i32(cK&511 != 223) != 0 {
		goto a
	}
	bQ = 8
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		aJ = aJ + bQ
		goto be
	}
	goto aU
aV:
	bS = bK
	aK = bL
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int64)(unsafe.Add(a, uint32(aK)))
	if fY&510 == 200 {
		goto a
	}
	bT = 8
	bU = bS - bT
	if bU != 0 {
		bS = bU
		aK = aK + bT
		goto bf
	}
	if ac != 1 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if d1&1 == 0 {
		goto a
	}
	goto aW
bg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if d5 == -1 {
		goto bh
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+372))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(ez + l2<<2)
	ch = f + 16
	fZ = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = fZ&4294967167 | -541165879168
	goto y
aX:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+840))
	ae = 0
	aL = ad
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(uint32(aL-ae)>>1) + ae
	if uint32(ad) <= uint32(I) {
		goto an
	}
	bV = d3 + I<<3
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	if l2 == af {
		goto bg
	}
	d4 = base.B2i32(uint32(l2) < uint32(af))
	if uint32(l2) < uint32(af) {
		goto bj
	}
	aM = aL
bk:
	if uint32(l2) < uint32(af) {
		goto bl
	}
	aN = I + 1
bm:
	if aM != aN {
		ae = aN
		aL = aM
		goto bi
	}
	goto aY
bj:
	aM = I
	goto bk
bl:
	aN = ae
	goto bm
bh:
	d6 = m.G0
	g = d6 - 1952
	m.G0 = g
	m.StepsLeft = b - 1
	bW = Fn1044(m, 25954592)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto bn
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+1944)) = aq
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej+164))) = g + 1944
	*(*int64)(unsafe.Add(a, uint32(g)+1888)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+1896)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+1904)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+1928)) = 0
	ek = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(g)+1936)) = ek
	d = g + 1888
	b2 = 65536
	el = m.G0
	J = el - 16
	m.G0 = J
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if em != 0 {
		goto G
	}
bo:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ep != 0 {
		goto bp
	}
bq:
	es = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if es != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b2
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(g)+1864)) = d
	C = g + 1868
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = cL
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cL
	ev = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ev + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aT != 0 {
		goto bt
	}
bu:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aU != 0 {
		goto bv
	}
bw:
	c = g + 8
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	ar = 4
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, g+104)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = q
	bc = 8
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+792)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+804)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = ar
	*(*uint16)(unsafe.Add(a, uint32(c)+840)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(c)+828)) = bc
	w = g + 852
	*(*int64)(unsafe.Add(a, uint32(w)+460)) = as
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(w)+468)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = g + 864
	cg = g + 1332
	*(*int32)(unsafe.Add(a, uint32(w)+484)) = cg
	*(*int32)(unsafe.Add(a, uint32(w)+480)) = cg
	*(*int32)(unsafe.Add(a, uint32(w)+476)) = g + 1324
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	d7 = m.G1
	bX = 40
	*(*int32)(unsafe.Add(a, uint32(d7+bX))) = bW
	bY = 8530256
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+bX)))
	m.StepsLeft = b - 1
	bZ = Fn927(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, _consts[13]))
	if ea < 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eb = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b0 = eb
by:
	ec = *(*int32)(unsafe.Add(a, _consts[14]))
	ed = *(*int32)(unsafe.Add(a, _consts[15]))
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ee == 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	ef = Fn1018(m, bY)
	a = m.M
	b = m.StepsLeft
	aO = 25925896
	m.StepsLeft = b - 1
	eg = Fn985(m, bY, ef, 1, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aO)
	a = m.M
	b = m.StepsLeft
bz:
	m.StepsLeft = b - 1
	eh = Fn1018(m, bZ)
	a = m.M
	b = m.StepsLeft
	b1 = 25925896
	m.StepsLeft = b - 1
	ei = Fn985(m, bZ, eh, 1, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[15])) = ed
	*(*int32)(unsafe.Add(a, _consts[14])) = ec
	if base.B2i32(b0 == 0) == 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	b0 = 0
	goto by
bA:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bB
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b3
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b5 != 0 {
		goto bC
	}
	b6 = b4
bD:
	if b6 == 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aP)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eo != 0 {
		goto G
	}
	goto bo
bC:
	m.StepsLeft = b - 1
	Fn2133(m, b5)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = en
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto bF
bp:
	K = g + 1896
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b7
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b9 != 0 {
		goto bH
	}
	ca = b8
bI:
	if ca == 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aQ)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if er != 0 {
		goto bG
	}
	goto bq
bH:
	m.StepsLeft = b - 1
	Fn2133(m, b9)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	ca = eq
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto bK
br:
	L = g + 1904
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cd != 0 {
		goto bM
	}
	ce = cc
bN:
	if ce == 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aR)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eu != 0 {
		goto bL
	}
	goto bs
bM:
	m.StepsLeft = b - 1
	Fn2133(m, cd)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	ce = et
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto bP
bt:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	ew = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ew
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aU
	ex = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ex
	goto bw
I:
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+68))
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO+172)))
	if eN != eP {
		goto g
	}
	goto J
bQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto Q
o:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if eV != 1 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if eW != 0 {
		goto b
	}
	if ck != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = f
	eY = *(*int32)(unsafe.Add(a, uint32(i)+172))
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(eY) < uint32(eZ) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto b
K:
	cl = 6
	if uint32(cl) < uint32(D) {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aX = cl
	aY = eT + D
	goto L
M:
	aZ = N
	goto N
O:
	cn = aY
	goto P
bR:
	m.StepsLeft = b - 1
	eX = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if eX == 0 {
		goto bQ
	}
	goto bS
R:
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+68))
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+172)))
	if e5 != e7 {
		goto h
	}
	goto S
bT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto Z
p:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if fd != 1 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if fe != 0 {
		goto c
	}
	if cp != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = f
	fg = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fh = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(fg) < uint32(fh) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	cq = 7
	if uint32(cq) < uint32(E) {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)+196))
	a1 = cq
	a2 = fb + E
	goto U
V:
	a3 = P
	goto W
X:
	cs = a2
	goto Y
bU:
	m.StepsLeft = b - 1
	ff = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto bT
	}
	goto bV
aa:
	fm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+68))
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+172)))
	if fn != fp {
		goto i
	}
	goto ab
bW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ai
q:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fv != 1 {
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if fw != 0 {
		goto d
	}
	if cu != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = f
	fy = *(*int32)(unsafe.Add(a, uint32(k)+172))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fy) < uint32(fz) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ac:
	cv = 5
	if uint32(cv) < uint32(F) {
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(k)+196))
	a5 = cv
	a6 = ft + F
	goto ad
ae:
	a7 = R
	goto af
ag:
	cx = a6
	goto ah
bX:
	m.StepsLeft = b - 1
	fx = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		goto bW
	}
	goto bY
aj:
	fF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+68))
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH+172)))
	if fG != fI {
		goto j
	}
	goto ak
z:
	if s == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if fN != 1 {
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(T)+156))
	if o == fO {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn1413(m, T+128, G+12)
	a = m.M
	b = m.StepsLeft
	goto e
al:
	fM = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if fM != 0 {
		goto e
	}
	goto am
bZ:
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = 0
	goto e
}
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bI, c, ad, ae, af, bJ, h, ag, ah, z, bK, v, bL, H, ai, bM int32
	var aj, bN, ak, bO, w, bP, bQ, bR, bS, bT, bU, A, I, bV, J, bW int32
	var al, bX, bY, bZ, am, b0, b1, b2, B, b3, b4, b5, b6, b7, b8, b9 int32
	var j, an, ca, cb, ao, ap, f, s, t, cc, cd, aq, ar, as, at, au int32
	var K, L, av, aw, ce, cf, ax, ay, az, aA, aB, N, O, aC, aD, cg int32
	var ch, C, aE, aF, aG, d, D, aH, ci, cj, ck, P, cl, Q, cm, k int32
	var aI, cn, co, cp, aJ, cq, i, aK, cr, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, cs, R, aT, aU, ct, e, cu, aV, aW, cv, aX, cw, aY, cx, cy int32
	var cz, cA, aZ, a0, cB, a1, a2, cC, a3, cD, cE, cF, a4, cG, x, cH int32
	var cI, cJ, S, cK, a5, cL, g, a6, cM, E, cN, p, T, a7, a8, cO int32
	var l, a9, q, r, ba, bb, bc, cP, cQ, bd, U, cR, cS, cT, be, bf int32
	var bg, bh, cU, bi, cV, cW, cX, F, cY, cZ, c0, bj, bk, V, bl, bm int32
	var c1, c2, c3, c4, c5, c6, bn, bo, bp, c7, c8, bq, c9, br, W, da int32
	var n, bs, db, dc, dd, bt, de, X, bu, bv, df, Y, dg, dh, bw, di int32
	var dj, bx, dk, by, dl, bz, Z, dm, o, bA, dn, do, dp, bB, dq, aa int32
	var bC, bD, dr, bE, ab, bF, ds, dt, y, bG, ac, du, dv, dw, dx, G int32
	var dy, bH, dz, u, dA, dB, dC int64
	_, _, _, _, _ = cb, ci, ck, cK, c2
	bI = m.G0
	c = bI - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = l1
	ad = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = ad
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = base.B2i32(dy == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(c)+644)) = uint8(ae)
	if ae == 0 {
		goto y
	}
	if l1 == 0 {
		goto z
	}
	bH = *(*int64)(unsafe.Add(a, uint32(ad)))
	if bH&-4294967296 != -498216206336 {
		goto A
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+632)) = uint32(bH)
	z = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = z
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 624
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = bK
	v = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = -523986010112
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 608
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = bL
	H = 0
	ai = c + 616
	m.StepsLeft = b - 1
	bM = Fn5493(m, l0, c+632, 8435945, ai)
	a = m.M
	b = m.StepsLeft
	if bM == H {
		ac = H
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = 68719476736
	aj = c + 480
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = aj
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = c + 168
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak | 4
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 184
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = bO
	m.StepsLeft = b - 1
	bP = Fn6585(m, ak, ai, w)
	a = m.M
	b = m.StepsLeft
	if bP == w {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bU
	A = 0
	I = c + 32
	m.StepsLeft = b - 1
	bV = Fn6586(m, c+168, I, c+20)
	a = m.M
	b = m.StepsLeft
	if bV == A {
		B = A
		goto f
	}
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if J != 0 {
		B = J
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 510
	m.StepsLeft = b - 1
	bW = Fn7383(m, l0, I, c+648)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+468))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if al == bX {
		goto D
	}
	am = al
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+464))
	dz = *(*int64)(unsafe.Add(a, uint32(c)+648))
	*(*int64)(unsafe.Add(a, uint32(b0+am<<3))) = dz
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = b1 + 1
	m.StepsLeft = b - 1
	b2 = Fn6586(m, c+168, I, c+20)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto C
	}
	B = J
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if B == 0 {
		y = A
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if 1001 <= uint32(b9) {
		goto F
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto G
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(j))) = u
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 27
	an = 4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = j
	ca = 0
	cb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(int32(1))))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if ao == ca {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 68719476736
	ap = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	f = c + 168
	s = c + 464
	t = c + 24
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cd
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = c + 480
	if aq == ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 68719476736
k:
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = cf
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = c + 40
	if ax == ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ax
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 68719476736
l:
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = -1
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cg) < 1001 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8588968
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 656
	m.StepsLeft = b
	return G
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25519164
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+16, 1)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto d
z:
	af = 0
	bJ = m.G0
	h = bJ - 144
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	ag = h + 96
	m.StepsLeft = b - 1
	Fn1068(m, ag, h+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	ah = h + 48
	m.StepsLeft = b - 1
	Fn1068(m, ah, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(h))) = 8497224
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 144
	G = af
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8497014
	m.StepsLeft = b - 1
	Fn11038(m, l0, 387, c, 3)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto d
e:
	du = *(*int32)(unsafe.Add(a, uint32(c)+608))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+612))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+624))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+628))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	G = ac
	goto d
b:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if bG == aj {
		ac = y
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	ac = y
	goto e
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	y = H
	goto b
K:
	B = 0
	goto f
j:
	goto K
D:
	m.StepsLeft = b - 1
	bY = Fn11044(m, c+464, 1, 32)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+468))
	am = bZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 410, 0, 3)
	a = m.M
	b = m.StepsLeft
	y = A
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c+648)))
	if ab == 0 {
		goto n
	}
	bF = 1
	ds = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab))), base.Ui32(bF)))
	if ds != bF {
		goto n
	}
	m.StepsLeft = b - 1
	dt = Fn7358(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
n:
	y = bE
	goto b
c:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = 0
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 0
	goto c
L:
	m.StepsLeft = b - 1
	C = Fn7061(m, ao, f)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if aE != c+328 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF != c+184 {
		goto O
	}
P:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ap != aG {
		goto Q
	}
R:
	if C == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	aH = 1
	ci = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(aH)))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = C
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C-cj))), base.Ui32(aH)))
	P = c + 168
	m.StepsLeft = b - 1
	cl = Fn7349(m, d, P)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == D {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = Q - cm
	aI = 1
	cn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(aI)))
	if cn != aI {
		goto o
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if co == 1 {
		goto S
	}
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aJ != 0 {
		goto U
	}
V:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cq != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
o:
	if cl != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = D
Z:
	dk = 0
	by = 1
	dl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(by)))
	if dl == by {
		goto aa
	}
ab:
	bE = bx
	goto m
H:
	as = c + 184
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if at == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	K = au
	L = as
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(L))) = dA
	av = 8
	aw = K + av
	if uint32(aw) < uint32(au+at<<3) {
		K = aw
		L = L + av
		goto ac
	}
	goto k
I:
	az = c + 328
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aA == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	N = aB
	O = az
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(O))) = dB
	aC = 8
	aD = N + aC
	if uint32(aD) < uint32(aB+aA<<3) {
		N = aD
		O = O + aC
		goto ad
	}
	goto l
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587529
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if 1001 <= uint32(ch) {
		goto ae
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(cp)
	m.StepsLeft = b - 1
	Fn3820(m, k)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto V
W:
	i = k + 16
	aK = D
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	switch cr - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
g:
	aS = aK + 1
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aS) < uint32(cs) {
		i = i + 312
		aK = aS
		goto af
	}
	goto X
p:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto g
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aN != 4 {
		goto ai
	}
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if aO != i+60 {
		goto ak
	}
al:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if aP != i+40 {
		goto am
	}
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aQ == 16 {
		goto g
	}
	aR = aQ
	goto p
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if aL != i+176 {
		goto ao
	}
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM != i+32 {
		aR = aM
		goto p
	}
	goto g
ao:
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto an
Y:
	R = c + 636
	aT = 76
	aU = 0
	ct = m.G0
	e = ct - 32
	m.G0 = e
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	aW = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cv&1 == aU {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+cw<<3)))
	cx = *(*int32)(unsafe.Add(a, uint32(aX-16)))
	if aY == cx {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aV
	m.StepsLeft = b - 1
	cy = Fn6852(m, l0, e+28, aT, e+16)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cy == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aZ != 0 {
		x = aZ
		goto h
	}
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB+56)))
	a2 = 608
	cC = *(*int32)(unsafe.Add(a, uint32(a1+a2)))
	if cC != 0 {
		goto ar
	}
	a3 = a0 + 72
	m.StepsLeft = b - 1
	cD = Fn6632(m, l0, a3, aT, 1)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+56)))
	a4 = cF
at:
	cG = *(*int32)(unsafe.Add(a, uint32(a4+a2)+4))
	x = cG
h:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = x
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cJ
	if x == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	S = 0
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	a5 = c + 20
	cL = m.G0
	g = cL - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	cM = 25520368
	E = g + 4
	cN = m.G0
	p = cN - 16
	m.G0 = p
	T = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if a7 == a6 {
		goto av
	}
	l = a7
aw:
	switch l {
	case 0, 9, 10, 11:
		goto ax
	case 1:
		goto ay
	case 2, 3, 4:
		q = 0
		r = l
		goto a
	case 5, 6, 7:
		goto az
	default:
	case 13, 14, 15:
		goto aA
	case 17, 18, 19:
		goto aB
	case 21, 22, 23:
		goto aC
	case 25, 26, 27:
		a9 = l
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	x = 0
	goto h
ar:
	a4 = a1
	goto at
as:
	x = 0
	goto h
s:
	di = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	bx = bw
	goto Z
au:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = 0
	goto s
aD:
	bl = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = V
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bm
	if V != 0 {
		goto aE
	}
	bn = bm
	bo = S
	bp = bl
aF:
	*(*int32)(unsafe.Add(a, uint32(bp))) = bn
	m.G0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bo
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c7
	c8 = 0
	bq = 1
	c9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(bq)))
	if c9 == bq {
		goto aG
	}
aH:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y != 0 {
		goto aI
	}
aJ:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	bw = base.B2i32(Y != 0)
	goto s
a:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[57]))
	if bb == ba {
		U = ba
		goto t
	}
	bc = 0
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if cP == bc {
		U = bc
		goto t
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cQ&128 != 0 {
		goto aK
	}
	bd = 1
aL:
	U = bd
t:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cS = *(*int32)(unsafe.Add(a, uint32(c+176)))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	be = Fn5881(m, l0, cM, cR, cS, q, cT)
	a = m.M
	b = m.StepsLeft
	bf = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = be
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bg
	if be != 0 {
		goto aM
	}
	bj = bg
	bk = bf
	V = S
aN:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	m.G0 = p + 16
	goto aD
az:
	q = 2
	r = l
	goto a
r:
	q = 16
	r = a9
	goto a
av:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if 16 < uint32(a8) {
		a9 = 25
		goto r
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[60]))))
	l = cO
	goto aw
aC:
	q = 12
	r = l
	goto a
aB:
	q = 8
	r = l
	goto a
ay:
	q = 7
	r = l
	goto a
aA:
	q = 6
	r = l
	goto a
ax:
	q = 4
	r = l
	goto a
aK:
	bd = 2
	goto aL
aM:
	bh = 1
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if cU != 0 {
		F = bh
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, _consts[57]))
	if bi == 0 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	if cV == 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cW&16 == 0 {
		F = bh
		goto i
	}
u:
	if T == 0 {
		goto aO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	F = cX & 1
i:
	m.StepsLeft = b - 1
	cY = Fn1633(m, l0, (r+U)&255, F, p+12, T)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = c0
	bk = cZ
	V = cY
	goto aN
aO:
	F = 0
	goto i
aE:
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c1))), base.Ui32(int32(1))))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	*(*int64)(unsafe.Add(a, uint32(c3+16))) = dC
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bn = c6
	bo = c5
	bp = c4
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br != d+20 {
		goto aP
	}
aQ:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W == 0 {
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	n = W - da
	bs = 1
	db = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(bs)))
	if db != bs {
		goto v
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dc == 1 {
		goto aR
	}
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bt != 0 {
		goto aT
	}
aU:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if de != 0 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
v:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aH
aP:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(dd)
	m.StepsLeft = b - 1
	Fn3820(m, n)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	goto aU
aV:
	X = n + 16
	bu = c8
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, X)
	a = m.M
	b = m.StepsLeft
	bv = bu + 1
	df = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bv) < uint32(df) {
		X = X + 312
		bu = bv
		goto aX
	}
	goto aW
aI:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Y) | -498216206336
	goto aJ
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz != d+20 {
		goto aY
	}
aZ:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z == 0 {
		goto w
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Z - dm
	bA = 1
	dn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(bA)))
	if dn != bA {
		goto w
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if do == 1 {
		goto a0
	}
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bB != 0 {
		goto a2
	}
a3:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dq != 0 {
		goto a4
	}
x:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ab
aY:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dp)
	m.StepsLeft = b - 1
	Fn3820(m, o)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto a3
a4:
	aa = o + 16
	bC = dk
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, aa)
	a = m.M
	b = m.StepsLeft
	bD = bC + 1
	dr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bD) < uint32(dr) {
		aa = aa + 312
		bC = bD
		goto a5
	}
	goto x
	goto x
}
func Fn7304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, ca, E, R, cb, a5, a6, a7, a8, cc, a9, ac, cd, ce, cf int32
	var cg, ch, ci, cj, S, ad, c, ae, ck, T, cl, af, ba, ag, cm, s int32
	var ah, o, cn, ai, F, aj, co, bb, cp, g, bc, U, ak, cq, al, bd int32
	var cr, am, cs, t, an, p, ct, ao, G, ap, cu, be, cv, h, bf, aq int32
	var cw, u, H, ar, q, cx, as, I, at, cy, bg, cz, i, bh, bi, bj int32
	var cA, bk, au, cB, cC, cD, cE, cF, cG, cH, V, av, J, bl, bm, cI int32
	var bn, v, bo, cJ, cK, K, bp, cL, bq, br, bs, aw, cM, w, L, bt int32
	var ax, bu, cN, bv, bw, cO, cP, N, ay, bx, cQ, by, bz, bA, bB, az int32
	var aA, aB, cR, x, O, bC, bD, cS, bE, bF, cT, cU, P, bG, cV, bH int32
	var bI, bJ, aC, cW, cX, r, cY, k, cZ, c0, bK, c1, c2, bL, c3, c4 int32
	var bM, W, bN, aD, c5, c6, aE, aF, c7, l, c8, c9, y, da, aG, bO int32
	var db, aH, dc, aI, bP, dd, aJ, bQ, bR, de, df, aK, dg, dh, di, e int32
	var aL, aM, dj, bS, bT, dk, dl, bU, dm, dn, do, dp, dq, dr, ds, X int32
	var bV, dt, du, dv, Y, dw, dx, dy, dz, dA, aN, aO, dB, n, dC, dD int32
	var z, dE, aP, bW, dF, aQ, dG, aR, bX, dH, aS, bY, bZ, dI, dJ, aT int32
	var dK, dL, dM, f, aU, aV, dN, b0, b1, dO, dP, b2, dQ, dR, dS, dT int32
	var dU, dV, dW, Z, b3, dX, dY, aW, aX, dZ, d0, aY, aZ, Q, a0, d1 int32
	var d2, d3, b4, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, a1, ed, ee, ef, A, eg, eh, ei, ej, ek, el, B, em int64
	var en, eo, C, ep, eq, er, es, et, eu, a2, ev, ew, ex, D, ey, ez int64
	var eA, eB, eC, eD, b5, b6, b7, b8, b9, aa, eE, a3, eF, ab, eG, a4 int64
	var eH int64
	_, _, _, _, _ = cr, cK, cP, cU, d3
	j = m.G0
	d = j + -64
	m.G0 = d
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(ca+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	R = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = j + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cb
	ea = *(*int64)(unsafe.Add(a, uint32(E+24)))
	a6 = j + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(ea)
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(E+32))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	ec = *(*int64)(unsafe.Add(a, uint32(E+40)))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(ec)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	m.StepsLeft = b - 1
	a8 = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		c = a8
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a9 = 0
	ac = 360
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd+172)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, cc+832)
	a = m.M
	b = m.StepsLeft
	switch a9 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	m.G0 = d - -64
	m.StepsLeft = b
	return b4
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	b4 = a0
	goto l
m:
	if aY == 0 {
		b4 = aZ
		goto l
	}
	Q = aY
	a0 = aZ
	goto c
F:
	W = j + -32
	if l1 != 0 {
		goto G
	}
	bN = 8637704
H:
	b9 = *(*int64)(unsafe.Add(a, uint32(bN)))
	if b9&-4294967296 != -498216206336 {
		goto I
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(b9)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dv
	Y = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+304))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j+-56, Y, c+36)
	a = m.M
	b = m.StepsLeft
	if dy == Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aW = 0
	aX = 1
n:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	aY = aW
	aZ = aX
	goto m
a:
	cY = m.G0
	k = cY - 16
	m.G0 = k
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cZ {
		goto K
	}
	bM = 0
L:
	m.G0 = k + 16
	aY = r
	aZ = bM
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25455728
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ae)
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ae)
	T = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cl
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af + 3816
	ba = *(*int32)(unsafe.Add(a, uint32(af)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = T
	*(*int32)(unsafe.Add(a, uint32(af)+3820)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25520108
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25520076
	*(*int32)(unsafe.Add(a, uint32(c))) = 25520008
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ae)
	ag = c + 40
	cm = m.G0
	s = cm - 32
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a1
	ed = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(ag))) = ed
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = a1
	ee = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = a1
	ef = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = ef
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	o = c + 68
	cn = m.G0
	ai = cn - 16
	m.G0 = ai
	F = ai + 12
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	if base.B2i32(aj < ah)|base.B2i32(aj&2147483646 == 2) != 0 {
		goto M
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = co&-2147483648 | aj
	bb = 0
N:
	if bb == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if ad != 0 {
		c = ad
		goto k
	}
	r = 0
	goto a
o:
	goto P
b:
	ad = 0
	goto o
d:
	if S != 0 {
		ad = S
		goto o
	}
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	m.StepsLeft = b - 1
	cj = Fn1061(m, ac)
	a = m.M
	b = m.StepsLeft
	S = cj
	goto d
E:
	m.StepsLeft = b - 1
	ci = Fn1064(m, a9, ac)
	a = m.M
	b = m.StepsLeft
	S = ci
	goto d
D:
	m.StepsLeft = b - 1
	ch = Fn1063(m, ac, 1)
	a = m.M
	b = m.StepsLeft
	S = ch
	goto d
Q:
	U = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = U
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(base.B2i32(eb != B))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ak
	*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = U
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cq
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = al + 3816
	bd = *(*int32)(unsafe.Add(a, uint32(al)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = U
	*(*int32)(unsafe.Add(a, uint32(al)+3820)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a7
	cr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a7)+4)), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = B
	am = c + 164
	cs = m.G0
	t = cs - 32
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = B
	em = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(am))) = em
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = B
	en = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = B
	eo = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = eo
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = an
	p = c + 192
	ct = m.G0
	ao = ct - 16
	m.G0 = ao
	G = ao + 12
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	ap = *(*int32)(unsafe.Add(a, _consts[61]))
	if base.B2i32(ap < an)|base.B2i32(ap&2147483646 == 2) != 0 {
		goto R
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cu&-2147483648 | ap
	be = 0
S:
	if be == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bb = 28
	goto N
O:
	cp = m.G0
	g = cp - 48
	A = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	eg = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eg
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	eh = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = A
	ei = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ei
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	ej = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ej
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = A
	ek = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ek
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = A
	el = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = el
	if F == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bc & 2147483647
	if 0 <= bc {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
p:
	m.G0 = ai + 16
	goto Q
U:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	aq = c + 244
	cw = m.G0
	u = cw - 32
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a2
	ev = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(aq))) = ev
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = a2
	ew = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a2
	ex = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ex
	H = c + 144
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 0
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(ar)
	q = c + 280
	cx = m.G0
	as = cx - 16
	m.G0 = as
	I = as + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	at = *(*int32)(unsafe.Add(a, _consts[61]))
	if base.B2i32(at < ar)|base.B2i32(at&2147483646 == 2) != 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cy&-2147483648 | at
	bg = 0
W:
	if bg == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
R:
	be = 28
	goto S
T:
	cv = m.G0
	h = cv - 48
	C = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	ep = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ep
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = C
	eq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = C
	er = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = er
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = C
	es = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = C
	et = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = C
	eu = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eu
	if G == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bf & 2147483647
	if 0 <= bf {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
q:
	m.G0 = ao + 16
	goto U
Y:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = b5
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+332)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 4
	m.StepsLeft = b - 1
	bj = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		v = bj
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = 0
	au = 16
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB+172)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+968))
	if cE != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, cA+832)
	a = m.M
	b = m.StepsLeft
	switch bk {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bg = 28
	goto W
X:
	cz = m.G0
	i = cz - 48
	D = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	ey = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ey
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	ez = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = D
	eA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eA
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = D
	eB = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eB
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = D
	eC = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = eC
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = D
	eD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eD
	if I == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bh & 2147483647
	if 0 <= bh {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
s:
	m.G0 = as + 16
	goto Y
t:
	m.StepsLeft = b - 1
	w = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto ac
	}
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = b7
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b7
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bw
	cO = 0
	cP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(bw)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = w
	if N == cO {
		goto ad
	}
	ay = c + 156
	bx = 1
	cQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(bx)))
	if cQ != bx {
		aB = ay
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if by == 1 {
		az = ay
		aA = N
		goto v
	}
	bz = ay
	bA = N
	bB = by
ae:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	az = bz
	aA = bA
v:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = az
u:
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cR == 0 {
		r = c
		goto a
	}
ad:
	m.StepsLeft = b - 1
	x = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto af
	}
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = b8
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b8
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bF
	cT = 0
	cU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(bF)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = x
	if P == cT {
		goto ag
	}
	bG = 1
	cV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(bG)))
	if cV != bG {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bH == 1 {
		aC = P
		goto x
	}
	bI = bH
	bJ = P
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	aC = bJ
x:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
w:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if cW == 0 {
		r = c
		goto a
	}
ag:
	m.StepsLeft = b - 1
	cX = Fn5419(m, c, l0)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto F
	}
	r = c
	goto a
f:
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	if cM == 0 {
		r = c
		goto a
	}
	goto t
g:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto f
y:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	aw = bs
	goto g
r:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = b6
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = b6
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bo
	cJ = 0
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(bo)))
	K = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	if K == cJ {
		goto t
	}
	bp = 1
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(bp)))
	if cL != bp {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bq == 1 {
		aw = K
		goto g
	}
	br = bq
	bs = K
	goto y
ai:
	if av != 0 {
		v = av
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if J == bl {
		r = c
		goto a
	}
	bm = 1
	cI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(bm)))
	if cI != bm {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bn != 1 {
		br = bn
		bs = J
		goto y
	}
	aw = J
	goto g
z:
	goto ai
e:
	av = 0
	goto z
h:
	if V != 0 {
		av = V
		goto z
	}
	if l0 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
Z:
	m.StepsLeft = b - 1
	cH = Fn1061(m, au)
	a = m.M
	b = m.StepsLeft
	V = cH
	goto h
ab:
	m.StepsLeft = b - 1
	cG = Fn1064(m, bk, au)
	a = m.M
	b = m.StepsLeft
	V = cG
	goto h
aa:
	m.StepsLeft = b - 1
	cF = Fn1063(m, au, 1)
	a = m.M
	b = m.StepsLeft
	V = cF
	goto h
ac:
	L = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bt
	if L == bt {
		r = c
		goto a
	}
	ax = c + 156
	bu = 1
	cN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(bu)))
	if cN != bu {
		aB = ax
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bv != 1 {
		bz = ax
		bA = L
		bB = bv
		goto ae
	}
	az = ax
	aA = L
	goto v
af:
	O = *(*int32)(unsafe.Add(a, uint32(c)+240))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = bC
	if O == bC {
		r = c
		goto a
	}
	bD = 1
	cS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(bD)))
	if cS != bD {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bE != 1 {
		bI = bE
		bJ = O
		goto ah
	}
	aC = O
	goto x
K:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c0
	bK = k + 8
	m.StepsLeft = b - 1
	c1 = Fn5187(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		goto aj
	}
	bL = 0
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	bM = bL
	goto L
aj:
	m.StepsLeft = b - 1
	c2 = Fn1981(m, l0, j+-32, bK)
	a = m.M
	b = m.StepsLeft
	bL = c2
	goto ak
G:
	bN = l2 + 16
	goto H
I:
	aD = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 688, aD, 3)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if c5 < 2 {
		Q = c
		a0 = aD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0 + 52
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = c6
	aE = j + -8
	aF = 0
	c7 = m.G0
	l = c7 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c8
	m.StepsLeft = b - 1
	c9 = Fn6741(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	if c9 == aF {
		aK = aF
		goto A
	}
	y = l0 + 1128
	da = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == da {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = db
	aH = l0 + 1104
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aH == dc {
		goto an
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == dd {
		goto ap
	}
aq:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bR
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if de == bR {
		aK = 1
		goto A
	}
	m.StepsLeft = b - 1
	df = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = df
A:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	m.G0 = l + 16
	if aK != 0 {
		goto ar
	}
	bV = aD
as:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	du = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	Q = c
	a0 = bV
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aG + 3816
	bO = *(*int32)(unsafe.Add(a, uint32(aG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	*(*int32)(unsafe.Add(a, uint32(aG)+3820)) = y
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aI + 3936
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+3940)) = aH
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aJ + 3816
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ))) = y
	*(*int32)(unsafe.Add(a, uint32(aJ)+3820)) = y
	goto aq
ar:
	di = m.G0
	e = di - 96
	m.G0 = e
	aL = 1
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	aa = *(*int64)(unsafe.Add(a, uint32(aM+16)))
	if base.I32_wrap_i64(aa)&aL != 0 {
		X = aL
		goto i
	}
	if base.B2i32(aa&8 == 0) == 0 {
		goto at
	}
	bS = 32
	eE = *(*int64)(unsafe.Add(a, uint32(aM+bS)))
	bT = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bT
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT
	a3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = a3
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dl
	eF = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eF
	m.StepsLeft = b - 1
	dm = Fn5157(m, l0, e+bS, 8637704, e+40, e+16, bU)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(e)+60))
	do = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	X = dm
i:
	m.G0 = e + 96
	bV = X
	goto as
at:
	if aa&16 != 0 {
		X = aL
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(aM+16))) = aa&4294967278 | -541165879280
	m.StepsLeft = b - 1
	dj = Fn1950(m, l0, W, aE, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	X = dj
	goto i
J:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dz < 2 {
		aW = c
		aX = Y
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0 + 52
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dA
	aN = j + -8
	aO = 0
	dB = m.G0
	n = dB - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 12
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dC
	m.StepsLeft = b - 1
	dD = Fn6741(m, l0, aN)
	a = m.M
	b = m.StepsLeft
	if dD == aO {
		aT = aO
		goto B
	}
	z = l0 + 1128
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if z == dE {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dF
	aQ = l0 + 1104
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aQ == dG {
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if z == dH {
		goto ay
	}
az:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bZ
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dI == bZ {
		aT = 1
		goto B
	}
	m.StepsLeft = b - 1
	dJ = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = dJ
B:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	m.G0 = n + 16
	if aT != 0 {
		goto aA
	}
	b3 = Y
aB:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	aW = c
	aX = b3
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aP + 3816
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bW
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	*(*int32)(unsafe.Add(a, uint32(aP)+3820)) = z
	goto av
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aR + 3936
	bX = *(*int32)(unsafe.Add(a, uint32(aR)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bX
	*(*int32)(unsafe.Add(a, uint32(bX))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+3940)) = aQ
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aS + 3816
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bY
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	*(*int32)(unsafe.Add(a, uint32(aS)+3820)) = z
	goto az
aA:
	dM = m.G0
	f = dM - 96
	m.G0 = f
	aU = 1
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = *(*int64)(unsafe.Add(a, uint32(aV+16)))
	if base.I32_wrap_i64(ab)&aU != 0 {
		Z = aU
		goto j
	}
	if base.B2i32(ab&8 == 0) == 0 {
		goto aC
	}
	b0 = 32
	eG = *(*int64)(unsafe.Add(a, uint32(aV+b0)))
	b1 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eG
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dO
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b1
	a4 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dP
	eH = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = eH
	m.StepsLeft = b - 1
	dQ = Fn5157(m, l0, f+b0, 8637704, f+40, f+16, b2)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	Z = dQ
j:
	m.G0 = f + 96
	b3 = Z
	goto aB
aC:
	if ab&16 != 0 {
		Z = aU
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = ab&4294967278 | -541165879280
	m.StepsLeft = b - 1
	dN = Fn1950(m, l0, W, aN, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	Z = dN
	goto j
}
func Fn7427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, b1, c, u, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, b2, j, P, b3, b4, b5, au, av, aw, y, z int32
	var A, B, ax, ay, b6, k, Q, b7, b8, b9, az, aA, aB, aC, aD, i int32
	var g, aE, R, aF, aG, aH, aI, S, aJ, aK, aL, T, aM, aN, aO, U int32
	var aP, aQ, aR, aS, ca, l, V, cb, cc, cd, aT, aU, aV, C, D, E int32
	var F, e, v, aW, ce, n, W, cf, cg, ch, aX, aY, aZ, a0, ci, o int32
	var X, cj, ck, cl, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, cm, p, Y, cn, co, cp, bm int32
	var bn, bo, G, H, I, J, bp, bq, w, h, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, cq, q, Z, cr int32
	var cs, ct, bJ, bK, bL, K, L, N, x, bM, cu, r, aa, cv, cw, cx int32
	var bN, bO, bP, cy, bQ, cz, s, ab, cA, cB, cC, bR, bS, bT, bU, bV int32
	var bW, cD, t, ac, cE, cF, cG, bX, bY, bZ, ad, b0, d int32
	O = 0
	b1 = m.G0
	c = b1 - 160
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == f {
		goto b
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	af = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = ae & 255
	if 0 <= ae {
		goto u
	}
	if u == af {
		goto b
	}
	ah = ag & 127
	ai = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aj = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = ai & 255
	if 0 <= ai {
		goto v
	}
	if u == aj {
		goto b
	}
	al = ak<<7&16256 | ah
	am = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	an = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = am & 255
	if 0 <= am {
		goto w
	}
	if u == an {
		goto b
	}
	ap = ao<<14&2080768 | al
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	ar = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = aq & 255
	if 0 <= aq {
		goto x
	}
	if u == ar {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + 5
	if 15 < uint32(at) {
		goto b
	}
	B = as<<21&266338304 | at<<28 | ap
y:
	if uint32(B) <= 1000000 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	ax = 16
	ay = c + ax
	b6 = m.G0
	k = b6 - ax
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ay
	m.StepsLeft = b - 1
	Q = Fn5133(m, 8431732, ay)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto A
	}
B:
	m.G0 = k + 16
	d = 0
a:
	m.G0 = c + 160
	m.StepsLeft = b
	return d
C:
	aC = O
	aD = O
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == g {
		goto c
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	R = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	aF = aE & 255
	aG = 0
	if aG <= aE {
		goto E
	}
	if R == i {
		goto c
	}
	aH = aF & 127
	aI = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	S = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	aJ = aI & 255
	if 0 <= aI {
		goto F
	}
	if S == i {
		goto c
	}
	aK = aJ<<7&16256 | aH
	aL = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	T = g + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	aM = aL & 255
	if 0 <= aL {
		goto G
	}
	if T == i {
		goto c
	}
	aN = aM<<14&2080768 | aK
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	U = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	aP = aO & 255
	if 0 <= aO {
		goto H
	}
	if U == i {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aR = g + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	if 15 < uint32(aQ) {
		goto c
	}
	e = aR
	v = aP<<21&266338304 | aQ<<28 | aN
I:
	if 1000000 <= uint32(v) {
		goto J
	}
	if uint32(v) < uint32(aC) {
		goto K
	}
	if e == i {
		goto d
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a5 = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = a4 & 255
	a7 = 0
	if a7 <= a4 {
		goto L
	}
	if i == a5 {
		goto d
	}
	a8 = a6 & 127
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ba = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = a9 & 255
	if 0 <= a9 {
		goto M
	}
	if i == ba {
		goto d
	}
	bc = bb<<7&16256 | a8
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	be = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = bd & 255
	if 0 <= bd {
		goto N
	}
	if i == be {
		goto d
	}
	bg = bf<<14&2080768 | bc
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	bi = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = bh & 255
	if 0 <= bh {
		goto O
	}
	if i == bi {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 5
	if 15 < uint32(bk) {
		goto d
	}
	J = bj<<21&266338304 | bk<<28 | bg
P:
	if uint32(J) <= uint32(l4) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	bW = c + 96
	cD = m.G0
	t = cD - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bW
	m.StepsLeft = b - 1
	ac = Fn5133(m, 8445832, bW)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto R
	}
S:
	m.G0 = t + 16
	d = 0
	goto a
f:
	B = int32(int64(A<<(uint(y)%32)) | int64(z))
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	b2 = m.G0
	j = b2 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	m.StepsLeft = b - 1
	P = Fn5133(m, 8431755, c)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto T
	}
U:
	m.G0 = j + 16
	d = 0
	goto a
u:
	y = 0
	z = O
	A = ag
	goto f
v:
	y = 7
	z = ah
	A = ak
	goto f
w:
	y = 14
	z = al
	A = ao
	goto f
x:
	y = 21
	z = ap
	A = as
	goto f
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j))) = b4 + b5 - b3
	m.StepsLeft = b - 1
	au = Fn5132(m, 8452102, j)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	if aw == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto U
z:
	if B != 0 {
		goto C
	}
	d = 1
	goto a
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + b9 - b7
	m.StepsLeft = b - 1
	az = Fn5132(m, 8452102, k)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	if aB == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto B
V:
	d = ad
	goto a
g:
	e = C
	v = int32(int64(E<<(uint(D)%32)) | int64(F))
	goto I
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	aS = c + 32
	ca = m.G0
	l = ca - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aS
	m.StepsLeft = b - 1
	V = Fn5133(m, 8400175, aS)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto W
	}
X:
	m.G0 = l + 16
	d = 0
	goto a
E:
	C = R
	D = 0
	E = aF
	F = aG
	goto g
F:
	C = S
	D = 7
	E = aJ
	F = aH
	goto g
G:
	C = T
	D = 14
	E = aM
	F = aK
	goto g
H:
	C = U
	D = 21
	E = aP
	F = aN
	goto g
W:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + cd - cb
	m.StepsLeft = b - 1
	aT = Fn5132(m, 8452102, l)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	if aV == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto X
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	aW = c + 48
	ce = m.G0
	n = ce - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	m.StepsLeft = b - 1
	W = Fn5133(m, 8516604, aW)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto Y
	}
Z:
	m.G0 = n + 16
	d = 0
	goto a
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n))) = cg + ch - cf
	m.StepsLeft = b - 1
	aX = Fn5132(m, 8452102, n)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	if aZ == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto Z
K:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	a0 = c - -64
	ci = m.G0
	o = ci - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0
	m.StepsLeft = b - 1
	X = Fn5133(m, 8400153, a0)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto aa
	}
ab:
	m.G0 = o + 16
	d = 0
	goto a
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(o))) = ck + cl - cj
	m.StepsLeft = b - 1
	a1 = Fn5132(m, 8452102, o)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	if a3 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto ab
o:
	ad = 1
	b0 = aD + ad
	if b0 != B {
		aC = v + ad
		aD = b0
		goto D
	}
	goto V
h:
	J = int32(int64(H<<(uint(G)%32)) | int64(I))
	goto P
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	bl = c + 80
	cm = m.G0
	p = cm - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bl
	m.StepsLeft = b - 1
	Y = Fn5133(m, 8445850, bl)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto ac
	}
ad:
	m.G0 = p + 16
	d = 0
	goto a
L:
	G = 0
	H = a6
	I = a7
	goto h
M:
	G = 7
	H = bb
	I = a8
	goto h
N:
	G = 14
	H = bf
	I = bc
	goto h
O:
	G = 21
	H = bj
	I = bg
	goto h
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = co + cp - cn
	m.StepsLeft = b - 1
	bm = Fn5132(m, 8452102, p)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	if bo == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto ad
Q:
	if J == 0 {
		goto o
	}
	bp = J
	bq = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == h {
		goto e
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bs = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = br & 255
	bu = 0
	if bu <= br {
		goto af
	}
	if w == bs {
		goto e
	}
	bv = bt & 127
	bw = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	bx = h + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = bw & 255
	if 0 <= bw {
		goto ag
	}
	if w == bx {
		goto e
	}
	bz = by<<7&16256 | bv
	bA = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	bB = h + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = bA & 255
	if 0 <= bA {
		goto ah
	}
	if w == bB {
		goto e
	}
	bD = bC<<14&2080768 | bz
	bE = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	bF = h + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = bE & 255
	if 0 <= bE {
		goto ai
	}
	if w == bF {
		goto e
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + 5
	if 15 < uint32(bH) {
		goto e
	}
	x = bG<<21&266338304 | bH<<28 | bD
aj:
	if uint32(x) < uint32(l4) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	bQ = c + 144
	cz = m.G0
	s = cz - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bQ
	m.StepsLeft = b - 1
	ab = Fn5133(m, 8516604, bQ)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto al
	}
am:
	m.G0 = s + 16
	d = 0
	goto a
an:
	bU = 1
	bV = bp - bU
	if bV != 0 {
		bp = bV
		bq = x + bU
		goto ae
	}
	goto o
i:
	x = int32(int64(L<<(uint(K)%32)) | int64(N))
	goto aj
e:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	bI = c + 112
	cq = m.G0
	q = cq - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bI
	m.StepsLeft = b - 1
	Z = Fn5133(m, 8400175, bI)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto ao
	}
ap:
	m.G0 = q + 16
	d = 0
	goto a
af:
	K = 0
	L = bt
	N = bu
	goto i
ag:
	K = 7
	L = by
	N = bv
	goto i
ah:
	K = 14
	L = bC
	N = bz
	goto i
ai:
	K = 21
	L = bG
	N = bD
	goto i
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(q))) = cs + ct - cr
	m.StepsLeft = b - 1
	bJ = Fn5132(m, 8452102, q)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
	if bL == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ap
ak:
	if uint32(x) < uint32(bq) {
		goto aq
	}
	m.StepsLeft = b - 1
	cy = Fn7426(m, l0, l1, l3, c+152)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto an
	}
	d = 0
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l3
	bM = c + 128
	cu = m.G0
	r = cu - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bM
	m.StepsLeft = b - 1
	aa = Fn5133(m, 8400153, bM)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ar
	}
as:
	m.G0 = r + 16
	d = 0
	goto a
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + cx - cv
	m.StepsLeft = b - 1
	bN = Fn5132(m, 8452102, r)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	if bP == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto as
al:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = cB + cC - cA
	m.StepsLeft = b - 1
	bR = Fn5132(m, 8452102, s)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	if bT == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto am
R:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(t))) = cF + cG - cE
	m.StepsLeft = b - 1
	bX = Fn5132(m, 8452102, t)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	if bZ == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, eB, bW, eC, bX, eD, bY, eE, bZ, ac, p, b0, b1, b2, b3, eF int32
	var u, v, ad, au, av, b4, D, eG, aw, ax, ay, b5, E, b6, w, b7 int32
	var x, eH, b8, F, eI, b9, G, az, aA, k, ca, cb, cc, aB, aC, eJ int32
	var eK, cd, aD, ce, cf, aE, aF, eL, eM, cg, ch, ci, cj, aG, aH, eN int32
	var eO, ck, cl, cm, cn, aI, aJ, eP, eQ, co, cp, cq, H, cr, cs, ct int32
	var I, aK, ae, aL, l, aM, aN, aO, J, cu, cv, aP, aQ, cw, eR, aR int32
	var cx, cy, aS, cz, cA, cB, aT, aU, K, y, eS, cC, L, eT, cD, N int32
	var aV, aW, n, cE, cF, cG, aX, aY, eU, eV, cH, aZ, cI, cJ, a0, a1 int32
	var eW, eX, cK, cL, cM, cN, a2, a3, eY, eZ, cO, cP, cQ, cR, a4, a5 int32
	var e0, e1, cS, cT, cU, O, af, r, P, ag, Q, ah, z, a6, e2, cV int32
	var R, e3, cW, S, a7, a8, o, cX, cY, cZ, a9, ba, e4, e5, c0, bb int32
	var c1, c2, bc, bd, e6, e7, c3, c4, c5, c6, be, bf, e8, e9, c7, c8 int32
	var c9, da, bg, bh, fa, fb, db, dc, dd, T, bi, de, df, dg, dh, bj int32
	var di, dj, fc, bk, bl, bm, bn, dk, bo, dl, bp, fd, bq, dm, dn, do int32
	var dp, dq, ai, fe, br, dr, ds, dt, i, j, ff, du, fg, dv, fh, dw int32
	var fi, dx, fj, dy, fk, dz, fl, dA, fm, dB, dC, q, bs, dD, dE, U int32
	var bt, e, bu, h, bv, fn, fo, fp, fq, V, dF, dG, A, aj, fr, dH int32
	var fs, dI, ft, fu, dJ, fv, dK, bw, bx, by, dL, dM, dN, dO, fw, bz int32
	var fx, dP, fy, fz, dQ, bA, bB, bC, dR, dS, dT, dU, ak, W, dV, dW int32
	var dX, X, dY, fA, bD, f, Y, g, fB, fC, fD, fE, Z, dZ, d0, B int32
	var al, fF, d1, fG, d2, fH, fI, d3, fJ, d4, bE, bF, bG, d5, d6, d7 int32
	var d8, fK, bH, fL, d9, fM, fN, ea, bI, bJ, bK, eb, ec, ed, ee, am int32
	var aa, bL, an, ef, fO, eg, eh, ei, ao, ap, aq, ej, ek, el, em, s int32
	var fP, en, eo, ar, fQ, bM, ep, fR, ab, as, fS, bN, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, eq, f2, er, f3, bO, bP, bQ, bR, es, f4, f5 int32
	var et, d, at, t, eu, bS, C, ev, f6, f7, ew, bT, bU, bV, ex, f8 int32
	var f9, ga, gb, gc, ey, gd, ez int32
	var eA int64
	_ = eG
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(eB-c) < uint32(c) {
		goto y
	}
	if c != 0 {
		bY = c
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = bX
	ap = bX
	aq = l1 + 4
j:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = 2
	el = ej - (ao+ej<<(uint(ek)%32)-ap)>>(uint(ek)%32)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = el
	em = 0
	m.StepsLeft = b - 1
	s = Fn1181(m, l0, el, em, em)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto z
	}
	ez = 0
A:
	m.StepsLeft = b
	return ez
p:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = 2
	ac = eE + bY<<(uint(bZ)%32)
	p = c << (uint(bZ) % 32)
	b0 = ac + p
	b1 = ac + 4
	if uint32(b1) < uint32(b0) {
		goto B
	}
	b2 = b1
C:
	b3 = (b2+(ac^-1))&-4 + 4
	if b3 != 0 {
		goto D
	}
E:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eF + c
	u = l1 + 4
	if 2 <= uint32(c) {
		goto F
	}
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = ei
	ap = ei + p
	aq = u
	goto j
G:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = eD
	goto p
y:
	bW = 3
	m.StepsLeft = b - 1
	eC = Fn11042(m, l1, c, 2, bW, bW, 268435455, 4, 1)
	a = m.M
	b = m.StepsLeft
	if eC != 0 {
		goto G
	}
	m.StepsLeft = b
	return 0
B:
	b2 = b0
	goto C
D:
	base.MemoryFill(m, ac, int32(0), b3)
	goto E
F:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = v + p
	au = v
	av = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = av + 1
	D = av + 3
	eG = base.B2i32(uint32(D) < uint32(c))
	if uint32(D) < uint32(c) {
		goto I
	}
	aw = c
J:
	if b4 != aw {
		goto K
	}
L:
	if uint32(D) < uint32(c) {
		au = au + 12
		av = D
		goto H
	}
	if 4 <= uint32(c) {
		goto M
	}
	do = v
N:
	if do != ad {
		goto q
	}
	dp = c & 7
	if dp != 0 {
		goto O
	}
	ds = v
	dt = ad
P:
	if uint32((c-1)&1073741823) < 7 {
		goto q
	}
	i = dt
	j = ds
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	du = 4
	fg = *(*int32)(unsafe.Add(a, uint32(i+du)))
	*(*int32)(unsafe.Add(a, uint32(j+du))) = fg
	dv = 8
	fh = *(*int32)(unsafe.Add(a, uint32(i+dv)))
	*(*int32)(unsafe.Add(a, uint32(j+dv))) = fh
	dw = 12
	fi = *(*int32)(unsafe.Add(a, uint32(i+dw)))
	*(*int32)(unsafe.Add(a, uint32(j+dw))) = fi
	dx = 16
	fj = *(*int32)(unsafe.Add(a, uint32(i+dx)))
	*(*int32)(unsafe.Add(a, uint32(j+dx))) = fj
	dy = 20
	fk = *(*int32)(unsafe.Add(a, uint32(i+dy)))
	*(*int32)(unsafe.Add(a, uint32(j+dy))) = fk
	dz = 24
	fl = *(*int32)(unsafe.Add(a, uint32(i+dz)))
	*(*int32)(unsafe.Add(a, uint32(j+dz))) = fl
	dA = 28
	fm = *(*int32)(unsafe.Add(a, uint32(i+dA)))
	*(*int32)(unsafe.Add(a, uint32(j+dA))) = fm
	dB = 32
	dC = i + dB
	if dC != ad+c<<2 {
		i = dC
		j = j + dB
		goto Q
	}
q:
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = q + p
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	dE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dD != dE {
		goto R
	}
	X = q
S:
	dY = X + 8
	if bs != dY {
		goto T
	}
	eg = q
	eh = X
U:
	ao = eg
	ap = eh + 4
	aq = u
	goto j
I:
	aw = D
	goto J
K:
	ax = -1
	ay = au
	b5 = b4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ay
	b6 = ax
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	b7 = E + 4
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	if w == x {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b8&64 != 0 {
		goto X
	}
	F = eH
Y:
	eI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b9&64 != 0 {
		goto Z
	}
	G = eI
aa:
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(az) < uint32(aA) {
		goto ab
	}
	k = aA
ac:
	ca = 1024
	cb = b8 & ca
	if b9&ca != 0 {
		goto ad
	}
	if cb != 0 {
		goto ae
	}
	if k == 0 {
		goto a
	}
	cn = k
	aI = F
	aJ = G
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	co = eP - eQ
	if co != 0 {
		H = co
		goto e
	}
	cp = 2
	cq = cn - 1
	if cq != 0 {
		cn = cq
		aI = aI + cp
		aJ = aJ + cp
		goto af
	}
a:
	H = aA - az
e:
	if H <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	*(*int32)(unsafe.Add(a, uint32(b7))) = w
	cr = b6 + 1
	if cr != 0 {
		E = E - 4
		b6 = cr
		goto W
	}
r:
	cs = 1
	ct = b5 + cs
	if ct != aw {
		ax = ax - cs
		ay = ay + 4
		b5 = ct
		goto V
	}
	goto L
X:
	F = x + 8
	goto Y
Z:
	G = w + 8
	goto aa
ab:
	k = az
	goto ac
ad:
	if cb != 0 {
		goto ag
	}
	if k == 0 {
		goto a
	}
	cf = k
	aE = F
	aF = G
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cg = eL - eM
	if cg != 0 {
		H = cg
		goto e
	}
	ch = 1
	ci = cf - ch
	if ci != 0 {
		cf = ci
		aE = aE + 2
		aF = aF + ch
		goto ah
	}
	goto a
ag:
	if k == 0 {
		goto a
	}
	cc = k
	aB = F
	aC = G
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cd = eJ - eK
	if cd != 0 {
		H = cd
		goto e
	}
	aD = 1
	ce = cc - aD
	if ce != 0 {
		cc = ce
		aB = aB + aD
		aC = aC + aD
		goto ai
	}
	goto a
ae:
	if k == 0 {
		goto a
	}
	cj = k
	aG = F
	aH = G
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	ck = eN - eO
	if ck != 0 {
		H = ck
		goto e
	}
	cl = 1
	cm = cj - cl
	if cm != 0 {
		cj = cm
		aG = aG + cl
		aH = aH + 2
		goto aj
	}
	goto a
M:
	aK = ad
	aL = v
	aM = 3
	I = aK
	ae = aL
	l = aM
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = l << 1
	aO = p
	J = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = l + J
	if uint32(c) <= uint32(cu) {
		goto am
	}
	cy = c - cu
	if uint32(l) < uint32(cy) {
		goto an
	}
	aS = cy
ao:
	cz = 2
	cA = J << (uint(cz) % 32)
	cB = I + cA
	aT = cA + ae
	aU = aT + l<<(uint(cz)%32)
	K = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	y = *(*int32)(unsafe.Add(a, uint32(aU)))
	if K == y {
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC&64 != 0 {
		goto ap
	}
	L = eS
aq:
	eT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if cD&64 != 0 {
		goto ar
	}
	N = eT
as:
	aV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(aV) < uint32(aW) {
		goto at
	}
	n = aW
au:
	cE = 1024
	cF = cC & cE
	if cD&cE != 0 {
		goto av
	}
	if cF != 0 {
		goto aw
	}
	if n == 0 {
		goto b
	}
	cR = n
	a4 = L
	a5 = N
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	cS = e0 - e1
	if cS != 0 {
		O = cS
		goto f
	}
	cT = 2
	cU = cR - 1
	if cU != 0 {
		cR = cU
		a4 = a4 + cT
		a5 = a5 + cT
		goto ax
	}
b:
	O = aW - aV
f:
	if O <= 0 {
		goto s
	}
	af = l
	r = y
	P = cB
	ag = aU
	Q = aT
	ah = aS
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if r == z {
		goto az
	}
	a6 = P + 4
	e2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if cV&64 != 0 {
		goto aA
	}
	R = e2
aB:
	e3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if cW&64 != 0 {
		goto aC
	}
	S = e3
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(a7) < uint32(a8) {
		goto aE
	}
	o = a8
aF:
	cX = 1024
	cY = cV & cX
	if cW&cX != 0 {
		goto aG
	}
	if cY != 0 {
		goto aH
	}
	if o == 0 {
		goto c
	}
	da = o
	bg = R
	bh = S
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	db = fa - fb
	if db != 0 {
		T = db
		goto g
	}
	dc = 2
	dd = da - 1
	if dd != 0 {
		da = dd
		bg = bg + dc
		bh = bh + dc
		goto aI
	}
c:
	T = a8 - a7
g:
	if 0 < T {
		goto aJ
	}
	bi = a6
aK:
	*(*int32)(unsafe.Add(a, uint32(P))) = z
	de = af - 1
	if de == 0 {
		goto aL
	}
	dg = bi
	dh = de
	bj = ag
	di = Q + 4
	dj = ah
aM:
	fc = *(*int32)(unsafe.Add(a, uint32(bj)))
	af = dh
	r = fc
	P = dg
	ag = bj
	Q = di
	ah = dj
	goto ay
aN:
	do = I
	goto N
aO:
	if uint32(aN) < uint32(c) {
		aK = ae
		aL = I
		aM = aN
		I = aK
		ae = aL
		l = aM
		goto ak
	}
	goto aN
t:
	goto aO
am:
	cv = J << 2
	aP = ae + cv
	aQ = I + cv
	cw = aO
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eR
	aR = 4
	cx = cw - aR
	if cx != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cw = cx
		goto aP
	}
	goto t
an:
	aS = l
	goto ao
k:
	dk = 2
	bo = bk
	dl = bl<<(uint(dk)%32) + bn<<(uint(dk)%32)
	bp = bm
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = fd
	bq = 4
	dm = dl - bq
	if dm != 0 {
		bo = bo + bq
		dl = dm
		bp = bp + bq
		goto aQ
	}
	dn = J + aN
	if uint32(dn) < uint32(c) {
		aO = aO - l<<3
		J = dn
		goto al
	}
	goto t
s:
	bk = cB
	bl = l
	bm = aT
	bn = aS
	goto k
ap:
	L = y + 8
	goto aq
ar:
	N = K + 8
	goto as
at:
	n = aV
	goto au
av:
	if cF != 0 {
		goto aR
	}
	if n == 0 {
		goto b
	}
	cJ = n
	a0 = L
	a1 = N
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cK = eW - eX
	if cK != 0 {
		O = cK
		goto f
	}
	cL = 1
	cM = cJ - cL
	if cM != 0 {
		cJ = cM
		a0 = a0 + 2
		a1 = a1 + cL
		goto aS
	}
	goto b
aR:
	if n == 0 {
		goto b
	}
	cG = n
	aX = L
	aY = N
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cH = eU - eV
	if cH != 0 {
		O = cH
		goto f
	}
	aZ = 1
	cI = cG - aZ
	if cI != 0 {
		cG = cI
		aX = aX + aZ
		aY = aY + aZ
		goto aT
	}
	goto b
aw:
	if n == 0 {
		goto b
	}
	cN = n
	a2 = L
	a3 = N
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cO = eY - eZ
	if cO != 0 {
		O = cO
		goto f
	}
	cP = 1
	cQ = cN - cP
	if cQ != 0 {
		cN = cQ
		a2 = a2 + cP
		a3 = a3 + 2
		goto aU
	}
	goto b
aV:
	bk = a6
	bl = af
	bm = Q
	bn = 0
	goto k
aL:
	bk = bi
	bl = 0
	bm = ag
	bn = ah
	goto k
aJ:
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	df = ah - 1
	if df == 0 {
		goto aV
	}
	dg = a6
	dh = af
	bj = ag + 4
	di = Q
	dj = df
	goto aM
az:
	bi = P + 4
	goto aK
aA:
	R = r + 8
	goto aB
aC:
	S = z + 8
	goto aD
aE:
	o = a7
	goto aF
aG:
	if cY != 0 {
		goto aW
	}
	if o == 0 {
		goto c
	}
	c2 = o
	bc = R
	bd = S
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	c3 = e6 - e7
	if c3 != 0 {
		T = c3
		goto g
	}
	c4 = 1
	c5 = c2 - c4
	if c5 != 0 {
		c2 = c5
		bc = bc + 2
		bd = bd + c4
		goto aX
	}
	goto c
aW:
	if o == 0 {
		goto c
	}
	cZ = o
	a9 = R
	ba = S
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	c0 = e4 - e5
	if c0 != 0 {
		T = c0
		goto g
	}
	bb = 1
	c1 = cZ - bb
	if c1 != 0 {
		cZ = c1
		a9 = a9 + bb
		ba = ba + bb
		goto aY
	}
	goto c
aH:
	if o == 0 {
		goto c
	}
	c6 = o
	be = R
	bf = S
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	c7 = e8 - e9
	if c7 != 0 {
		T = c7
		goto g
	}
	c8 = 1
	c9 = c6 - c8
	if c9 != 0 {
		c6 = c9
		be = be + c8
		bf = bf + 2
		goto aZ
	}
	goto c
O:
	dq = dp
	ai = v
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ai+p)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fe
	br = ai + 4
	dr = dq - 1
	if dr != 0 {
		dq = dr
		ai = br
		goto a0
	}
	ds = br
	dt = br + p
	goto P
R:
	bt = 0
	bu = dE
	bv = dD
	U = bt
	e = bu
	h = bv
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fn != fo {
		goto u
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fp&8 != 0 {
		goto a2
	}
a3:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	dF = 1024
	dG = V & dF
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&dF == 0 {
		goto a4
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj&64 != 0 {
		goto a5
	}
	bz = fw
a6:
	if dG != 0 {
		goto a7
	}
	if A == 0 {
		goto a8
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V&64 != 0 {
		goto a9
	}
	dQ = fz
ba:
	bA = dQ
	bB = A - 1
	bC = bz
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dT = base.B2i32(dR == dS)
	if dR != dS {
		ak = dT
		goto l
	}
	dU = 1
	if bB != 0 {
		bA = bA + 2
		bB = bB - dU
		bC = bC + dU
		goto bb
	}
	ak = dT
l:
	W = ak
h:
	if W != 0 {
		dX = U
		goto bc
	}
u:
	if U == p-8 {
		ao = q
		ap = bs
		aq = u
		goto j
	}
	dV = U + 4
	dW = *(*int32)(unsafe.Add(a, uint32(U+q+8)))
	if dW != e {
		bt = dV
		bu = dW
		bv = e
		U = bt
		e = bu
		h = bv
		goto a1
	}
	dX = dV
bc:
	X = dX + q
	goto S
a2:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fq&8 != 0 {
		goto u
	}
	goto a3
a4:
	if dG == 0 {
		goto bd
	}
	if A == 0 {
		goto be
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V&64 != 0 {
		goto bf
	}
	dJ = fu
bg:
	fv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj&64 != 0 {
		goto bh
	}
	dK = fv
bi:
	bw = dK
	bx = A - 1
	by = dJ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dN = base.B2i32(dL == dM)
	if dL != dM {
		ak = dN
		goto l
	}
	dO = 1
	if bx != 0 {
		bw = bw + 2
		bx = bx - dO
		by = by + dO
		goto bj
	}
	ak = dN
	goto l
bd:
	fr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj&64 != 0 {
		goto bk
	}
	dH = fr
bl:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V&64 != 0 {
		goto bm
	}
	dI = fs
bn:
	m.StepsLeft = b - 1
	ft = Fn1011(m, dH, dI, A<<1)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(ft == 0)
	goto h
bk:
	dH = h + 8
	goto bl
bm:
	dI = e + 8
	goto bn
be:
	W = 1
	goto h
bf:
	dJ = e + 8
	goto bg
bh:
	dK = h + 8
	goto bi
a5:
	bz = h + 8
	goto a6
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V&64 != 0 {
		goto bo
	}
	dP = fx
bp:
	m.StepsLeft = b - 1
	fy = Fn1011(m, bz, dP, A)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(fy == 0)
	goto h
bo:
	dP = e + 8
	goto bp
a8:
	W = 1
	goto h
a9:
	dQ = e + 8
	goto ba
T:
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	bD = dY
	f = fA
	Y = X
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f == g {
		bL = f
		an = Y
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fB != fC {
		goto w
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fD&8 != 0 {
		goto br
	}
bs:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	dZ = 1024
	d0 = Z & dZ
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al&dZ == 0 {
		goto bt
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al&64 != 0 {
		goto bu
	}
	bH = fK
bv:
	if d0 != 0 {
		goto bw
	}
	if B == 0 {
		goto bx
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z&64 != 0 {
		goto by
	}
	ea = fN
bz:
	bI = ea
	bJ = B - 1
	bK = bH
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	ed = base.B2i32(eb == ec)
	if eb != ec {
		am = ed
		goto m
	}
	ee = 1
	if bJ != 0 {
		bI = bI + 2
		bJ = bJ - ee
		bK = bK + ee
		goto bA
	}
	am = ed
m:
	aa = am
i:
	if aa != 0 {
		bL = f
		an = Y
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = g
	bL = g
	an = Y + 4
v:
	ef = bD + 4
	if ef != bs {
		bD = ef
		f = bL
		Y = an
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	eg = fO
	eh = an
	goto U
br:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fE&8 != 0 {
		goto w
	}
	goto bs
bt:
	if d0 == 0 {
		goto bB
	}
	if B == 0 {
		goto bC
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z&64 != 0 {
		goto bD
	}
	d3 = fI
bE:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al&64 != 0 {
		goto bF
	}
	d4 = fJ
bG:
	bE = d4
	bF = B - 1
	bG = d3
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	d7 = base.B2i32(d5 == d6)
	if d5 != d6 {
		am = d7
		goto m
	}
	d8 = 1
	if bF != 0 {
		bE = bE + 2
		bF = bF - d8
		bG = bG + d8
		goto bH
	}
	am = d7
	goto m
bB:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al&64 != 0 {
		goto bI
	}
	d1 = fF
bJ:
	fG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z&64 != 0 {
		goto bK
	}
	d2 = fG
bL:
	m.StepsLeft = b - 1
	fH = Fn1011(m, d1, d2, B<<1)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(fH == 0)
	goto i
bI:
	d1 = f + 8
	goto bJ
bK:
	d2 = g + 8
	goto bL
bC:
	aa = 1
	goto i
bD:
	d3 = g + 8
	goto bE
bF:
	d4 = f + 8
	goto bG
bu:
	bH = f + 8
	goto bv
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z&64 != 0 {
		goto bM
	}
	d9 = fL
bN:
	m.StepsLeft = b - 1
	fM = Fn1011(m, bH, d9, B)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(fM == 0)
	goto i
bM:
	d9 = g + 8
	goto bN
bx:
	aa = 1
	goto i
by:
	ea = g + 8
	goto bz
z:
	fP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	en = fP - 16
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ar) < uint32(eo) {
		goto bO
	}
	er = en
bP:
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = ar
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f3 != 0 {
		goto bQ
	}
bR:
	ez = s
	goto A
bO:
	fQ = m.G1
	bM = ar << 3
	ep = eo - ar
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eA = *(*int64)(unsafe.Add(a, uint32(fR+bM)))
	if uint64(eA) < 18446743571198377984 {
		goto d
	}
	ab = base.I32_wrap_i64(eA)
	as = ab & -1048576
	fS = *(*int32)(unsafe.Add(a, uint32(as)))
	if fS != 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(as)+32))
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)+8))))
	if fT == 0 {
		goto d
	}
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(ab)>>6)&16380-192)))))
	if int32(uint32(fU)>>(uint(int32(uint32(ab)>>3))%32))&1 != 0 {
		goto d
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if fV == 1 {
		goto bT
	}
bU:
	fZ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab&-4096)+4)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	Fn3508(m, fZ, ab, f1)
	a = m.M
	b = m.StepsLeft
d:
	eq = ep - 1
	if eq != 0 {
		bM = bM + 8
		ep = eq
		goto bS
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	er = f2 - 16
	goto bP
bT:
	fW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+68))
	fY = *(*int32)(unsafe.Add(a, uint32(fQ+172)))
	if fX != fY {
		goto d
	}
	goto bU
bQ:
	bO = 0
	bP = bO
	bQ = bO
	bR = bO
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(es-16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	et = *(*int32)(unsafe.Add(a, uint32(f5+bP)))
	*(*int64)(unsafe.Add(a, uint32(es+bR))) = base.I64_extend_i32_u(et) | -489626271744
	d = *(*int32)(unsafe.Add(a, uint32(et&-1048576)))
	if d != 0 {
		goto bW
	}
bX:
	ey = bQ + 1
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ey) < uint32(gd) {
		bP = bP + 4
		bQ = ey
		bR = bR + 8
		goto bV
	}
	goto bR
bW:
	at = 1
	t = bQ + int32(uint32(f4)>>21)
	eu = *(*int32)(unsafe.Add(a, uint32(d)+188))
	bS = s | at
	if eu != bS {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(t) < uint32(C) {
		goto bY
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ew = f7 + C
	if uint32(ew) < uint32(t) {
		goto n
	}
	bT = t + at
	bU = ew
bZ:
	if uint32(t) < uint32(C) {
		goto b0
	}
	bV = C
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bV
	if uint32(bT) < uint32(bU) {
		goto b2
	}
	ex = bT
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ex - bV
b4:
	goto bX
n:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if f8 != 1 {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bS&-1048576)))
	if f9 != 0 {
		goto o
	}
	if eu != 0 {
		goto b5
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bS
	gb = *(*int32)(unsafe.Add(a, uint32(d)+172))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(gb) < uint32(gc) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
o:
	goto b4
bY:
	ev = t + at
	if uint32(ev) < uint32(C) {
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bT = ev
	bU = f6 + C
	goto bZ
b0:
	bV = t
	goto b1
b2:
	ex = bU
	goto b3
b6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	m.StepsLeft = b - 1
	ga = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		goto b6
	}
	goto x
	goto x
}
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, dI, d, c, dJ, bw, f, l, bx, by, bz, bA, n, j, dK, dL int32
	var dM, dN, o, p, bB, bC, bD, bE, q, dO, bF, bG, bH, bI, bJ, r int32
	var bK, s, bL, h, bM, bN, dP, bO, dQ, dR, dS, t, u, bP, bQ, v int32
	var bR, bS, dT, bT, bU, bV, w, i, x, k, dU, bW, dV, bX, dW, dX int32
	var y, z, A, B, bY, dY, bZ, b0, C, D, E, b1, b2, b3, F, b4 int32
	var G, H, I, J, b5, b6, b7, K, b8, L, N, O, P, b9, ca, cb int32
	var Q, cc, R, S, T, U, cd, ce, cf, V, cg, W, X, Y, Z, ch int32
	var ci, cj, aa, ck, ab, ac, ad, ae, cl, cm, cn, af, co, ag, ah, ai int32
	var aj, cp, cq, cr, ak, cs, al, am, an, ao, ct, cu, cv, ap, cw, aq int32
	var ar, as, at, cx, cy, cz, au, cA, av, aw, ax, ay, cB, cC, cD, az int32
	var cE, aA, aB, aC, aD, cF, cG, cH, aE, cI, aF, aG, aH, aI, cJ, cK int32
	var cL, aJ, cM, aK, aL, aM, aN, cN, cO, cP, aO, cQ, aP, aQ, aR, aS int32
	var cR, cS, cT, aT, cU, aU, aV, aW, aX, cV, cW, cX, aY, cY, aZ, a0 int32
	var a1, a2, cZ, c0, c1, a3, c2, a4, a5, a6, a7, c3, c4, c5, a8, c6 int32
	var a9, ba, bb, bc, c7, c8, c9, bd, da, be, bf, bg, bh, db, dc, dd int32
	var bi, de, bj, bk, bl, bm, df, dg, dh, bn, di, bo, bp, bq, br, dj int32
	var dk, dl, bs, dm, bt, bu, dZ, e, d0, bv int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH int64
	g = 0
	dI = m.G0
	d = dI - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if 12 < uint32(c) {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(b, uint32(l1)))
	if bw&64 != 0 {
		goto U
	}
	f = dJ
V:
	if bw&1024 != 0 {
		goto W
	}
	if c == 0 {
		goto d
	}
	if f != 0 {
		goto X
	}
	r = 2
Y:
	bK = 3
	s = c & bK
	bL = c - 1
	if uint32(bK) <= uint32(bL) {
		goto Z
	}
	bP = g
	bQ = g
aa:
	v = r + bP<<1
	bR = s
	bS = bQ
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	bT = dT | bS
	bU = bR - 1
	if bU != 0 {
		v = v + 2
		bR = bU
		bS = bT
		goto ab
	}
	bV = bT
ac:
	if 128 <= uint32(bV&65535) {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = 0
	if 3 <= uint32(bL) {
		goto ad
	}
	z = w
ae:
	A = f + z<<1
	B = d + 16 + z
	bY = s
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(dY)
	bZ = 1
	b0 = bY - bZ
	if b0 != 0 {
		A = A + 2
		B = B + bZ
		bY = b0
		goto af
	}
c:
	dn = *(*int64)(unsafe.Add(b, _consts[62]))
	if c != base.I32_wrap_i64(int64(uint64(dn)>>32)) {
		goto e
	}
	C = 0
	if c == C {
		G = C
		goto f
	}
	D = base.I32_wrap_i64(dn)
	E = d + 16
	b1 = c
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if b2 == b3 {
		goto ah
	}
	G = b2 - b3
f:
	if G != 0 {
		goto e
	}
	e = 25540080
a:
	d0 = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l3))) = d0
	bv = 1
g:
	m.G0 = d + 32
	m.StepsLeft = a
	return bv
b:
	m.StepsLeft = a - 1
	bu = Fn5450(m, l0, l1, 34)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		goto ai
	}
	if uint32(l2) < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8591744
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f = l1 + 8
	goto V
d:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = 0
	goto c
W:
	if c == 0 {
		goto d
	}
	if f != 0 {
		goto ak
	}
	l = 1
al:
	bx = 3
	by = c & bx
	bz = 0
	if uint32(bx) <= uint32(c-1) {
		goto am
	}
	bB = bz
	bC = g
an:
	bD = bB
	bE = by
	q = bC + l
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	bF = dO | bD
	bG = 1
	bH = bE - bG
	if bH != 0 {
		bD = bF
		bE = bH
		q = q + bG
		goto ao
	}
	bI = bF
ap:
	if base.I32_extend8_s(bI) < 0 {
		goto b
	}
	bJ = 0
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = 0
	if c == bJ {
		goto c
	}
	base.MemoryCopy(m, d+16, f, c)
	goto c
ak:
	l = f
	goto al
am:
	bA = bz
	n = g
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n + l
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(j+3))))
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(j+1))))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	o = dK | (dL | (dM | (dN | bA)))
	p = n + 4
	if c&12 != p {
		bA = o
		n = p
		goto aq
	}
	if by == 0 {
		bI = o
		goto ap
	}
	bB = o
	bC = p
	goto an
X:
	r = f
	goto Y
Z:
	h = r
	bM = g
	bN = g
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dP = int32(*(*uint16)(unsafe.Add(b, uint32(h+6))))
	bO = 4
	dQ = int32(*(*uint16)(unsafe.Add(b, uint32(h+bO))))
	dR = int32(*(*uint16)(unsafe.Add(b, uint32(h+2))))
	dS = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	t = dP | (dQ | (dR | (dS | bN)))
	u = bM + bO
	if c&12 != u {
		h = h + 8
		bM = u
		bN = t
		goto ar
	}
	if s == 0 {
		bV = t
		goto ac
	}
	bP = u
	bQ = t
	goto aa
ad:
	i = f
	x = w
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d + 16 + x
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(dU)
	bW = 2
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(i+bW))))
	*(*uint8)(unsafe.Add(b, uint32(k+1))) = uint8(dV)
	bX = 4
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(i+bX))))
	*(*uint8)(unsafe.Add(b, uint32(k+bW))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(i+6))))
	*(*uint8)(unsafe.Add(b, uint32(k+3))) = uint8(dX)
	y = x + bX
	if c&12 != y {
		i = i + 8
		x = y
		goto as
	}
	if c&3 == 0 {
		goto c
	}
	z = y
	goto ae
e:
	do = *(*int64)(unsafe.Add(b, _consts[63]))
	if c != base.I32_wrap_i64(int64(uint64(do)>>32)) {
		goto h
	}
	H = 0
	if c == H {
		L = H
		goto i
	}
	I = base.I32_wrap_i64(do)
	J = d + 16
	b5 = c
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if b6 == b7 {
		goto au
	}
	L = b6 - b7
i:
	if L != 0 {
		goto h
	}
	e = 25540092
	goto a
ah:
	F = 1
	b4 = b1 - F
	if b4 != 0 {
		D = D + F
		E = E + F
		b1 = b4
		goto ag
	}
	G = C
	goto f
h:
	dp = *(*int64)(unsafe.Add(b, _consts[64]))
	if c != base.I32_wrap_i64(int64(uint64(dp)>>32)) {
		goto j
	}
	N = 0
	if c == N {
		R = N
		goto k
	}
	O = base.I32_wrap_i64(dp)
	P = d + 16
	b9 = c
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ca == cb {
		goto aw
	}
	R = ca - cb
k:
	if R != 0 {
		goto j
	}
	e = 25540104
	goto a
au:
	K = 1
	b8 = b5 - K
	if b8 != 0 {
		I = I + K
		J = J + K
		b5 = b8
		goto at
	}
	L = H
	goto i
j:
	dq = *(*int64)(unsafe.Add(b, _consts[65]))
	if c != base.I32_wrap_i64(int64(uint64(dq)>>32)) {
		goto l
	}
	S = 0
	if c == S {
		W = S
		goto m
	}
	T = base.I32_wrap_i64(dq)
	U = d + 16
	cd = c
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if ce == cf {
		goto ay
	}
	W = ce - cf
m:
	if W != 0 {
		goto l
	}
	e = 25540116
	goto a
aw:
	Q = 1
	cc = b9 - Q
	if cc != 0 {
		O = O + Q
		P = P + Q
		b9 = cc
		goto av
	}
	R = N
	goto k
l:
	dr = *(*int64)(unsafe.Add(b, _consts[66]))
	if c != base.I32_wrap_i64(int64(uint64(dr)>>32)) {
		goto n
	}
	X = 0
	if c == X {
		ab = X
		goto o
	}
	Y = base.I32_wrap_i64(dr)
	Z = d + 16
	ch = c
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ci == cj {
		goto aA
	}
	ab = ci - cj
o:
	if ab != 0 {
		goto n
	}
	e = 25540128
	goto a
ay:
	V = 1
	cg = cd - V
	if cg != 0 {
		T = T + V
		U = U + V
		cd = cg
		goto ax
	}
	W = S
	goto m
n:
	ds = *(*int64)(unsafe.Add(b, _consts[67]))
	if c != base.I32_wrap_i64(int64(uint64(ds)>>32)) {
		goto p
	}
	ac = 0
	if c == ac {
		ag = ac
		goto q
	}
	ad = base.I32_wrap_i64(ds)
	ae = d + 16
	cl = c
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if cm == cn {
		goto aC
	}
	ag = cm - cn
q:
	if ag != 0 {
		goto p
	}
	e = 25540140
	goto a
aA:
	aa = 1
	ck = ch - aa
	if ck != 0 {
		Y = Y + aa
		Z = Z + aa
		ch = ck
		goto az
	}
	ab = X
	goto o
p:
	dt = *(*int64)(unsafe.Add(b, _consts[68]))
	if c != base.I32_wrap_i64(int64(uint64(dt)>>32)) {
		goto r
	}
	ah = 0
	if c == ah {
		al = ah
		goto s
	}
	ai = base.I32_wrap_i64(dt)
	aj = d + 16
	cp = c
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if cq == cr {
		goto aE
	}
	al = cq - cr
s:
	if al != 0 {
		goto r
	}
	e = 25540152
	goto a
aC:
	af = 1
	co = cl - af
	if co != 0 {
		ad = ad + af
		ae = ae + af
		cl = co
		goto aB
	}
	ag = ac
	goto q
r:
	du = *(*int64)(unsafe.Add(b, _consts[69]))
	if c != base.I32_wrap_i64(int64(uint64(du)>>32)) {
		goto t
	}
	am = 0
	if c == am {
		aq = am
		goto u
	}
	an = base.I32_wrap_i64(du)
	ao = d + 16
	ct = c
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cu == cv {
		goto aG
	}
	aq = cu - cv
u:
	if aq != 0 {
		goto t
	}
	e = 25540164
	goto a
aE:
	ak = 1
	cs = cp - ak
	if cs != 0 {
		ai = ai + ak
		aj = aj + ak
		cp = cs
		goto aD
	}
	al = ah
	goto s
t:
	dv = *(*int64)(unsafe.Add(b, _consts[70]))
	if c != base.I32_wrap_i64(int64(uint64(dv)>>32)) {
		goto v
	}
	ar = 0
	if c == ar {
		av = ar
		goto w
	}
	as = base.I32_wrap_i64(dv)
	at = d + 16
	cx = c
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if cy == cz {
		goto aI
	}
	av = cy - cz
w:
	if av != 0 {
		goto v
	}
	e = 25540176
	goto a
aG:
	ap = 1
	cw = ct - ap
	if cw != 0 {
		an = an + ap
		ao = ao + ap
		ct = cw
		goto aF
	}
	aq = am
	goto u
v:
	dw = *(*int64)(unsafe.Add(b, _consts[71]))
	if c != base.I32_wrap_i64(int64(uint64(dw)>>32)) {
		goto x
	}
	aw = 0
	if c == aw {
		aA = aw
		goto y
	}
	ax = base.I32_wrap_i64(dw)
	ay = d + 16
	cB = c
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if cC == cD {
		goto aK
	}
	aA = cC - cD
y:
	if aA != 0 {
		goto x
	}
	e = 25540188
	goto a
aI:
	au = 1
	cA = cx - au
	if cA != 0 {
		as = as + au
		at = at + au
		cx = cA
		goto aH
	}
	av = ar
	goto w
x:
	dx = *(*int64)(unsafe.Add(b, _consts[72]))
	if c != base.I32_wrap_i64(int64(uint64(dx)>>32)) {
		goto z
	}
	aB = 0
	if c == aB {
		aF = aB
		goto A
	}
	aC = base.I32_wrap_i64(dx)
	aD = d + 16
	cF = c
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if cG == cH {
		goto aM
	}
	aF = cG - cH
A:
	if aF != 0 {
		goto z
	}
	e = 25540200
	goto a
aK:
	az = 1
	cE = cB - az
	if cE != 0 {
		ax = ax + az
		ay = ay + az
		cB = cE
		goto aJ
	}
	aA = aw
	goto y
z:
	dy = *(*int64)(unsafe.Add(b, _consts[73]))
	if c != base.I32_wrap_i64(int64(uint64(dy)>>32)) {
		goto B
	}
	aG = 0
	if c == aG {
		aK = aG
		goto C
	}
	aH = base.I32_wrap_i64(dy)
	aI = d + 16
	cJ = c
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if cK == cL {
		goto aO
	}
	aK = cK - cL
C:
	if aK != 0 {
		goto B
	}
	e = 25540212
	goto a
aM:
	aE = 1
	cI = cF - aE
	if cI != 0 {
		aC = aC + aE
		aD = aD + aE
		cF = cI
		goto aL
	}
	aF = aB
	goto A
B:
	dz = *(*int64)(unsafe.Add(b, _consts[74]))
	if c != base.I32_wrap_i64(int64(uint64(dz)>>32)) {
		goto D
	}
	aL = 0
	if c == aL {
		aP = aL
		goto E
	}
	aM = base.I32_wrap_i64(dz)
	aN = d + 16
	cN = c
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cO == cP {
		goto aQ
	}
	aP = cO - cP
E:
	if aP != 0 {
		goto D
	}
	e = 25540224
	goto a
aO:
	aJ = 1
	cM = cJ - aJ
	if cM != 0 {
		aH = aH + aJ
		aI = aI + aJ
		cJ = cM
		goto aN
	}
	aK = aG
	goto C
D:
	dA = *(*int64)(unsafe.Add(b, _consts[75]))
	if c != base.I32_wrap_i64(int64(uint64(dA)>>32)) {
		goto F
	}
	aQ = 0
	if c == aQ {
		aU = aQ
		goto G
	}
	aR = base.I32_wrap_i64(dA)
	aS = d + 16
	cR = c
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cS == cT {
		goto aS
	}
	aU = cS - cT
G:
	if aU != 0 {
		goto F
	}
	e = 25540236
	goto a
aQ:
	aO = 1
	cQ = cN - aO
	if cQ != 0 {
		aM = aM + aO
		aN = aN + aO
		cN = cQ
		goto aP
	}
	aP = aL
	goto E
F:
	dB = *(*int64)(unsafe.Add(b, _consts[76]))
	if c != base.I32_wrap_i64(int64(uint64(dB)>>32)) {
		goto H
	}
	aV = 0
	if c == aV {
		aZ = aV
		goto I
	}
	aW = base.I32_wrap_i64(dB)
	aX = d + 16
	cV = c
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if cW == cX {
		goto aU
	}
	aZ = cW - cX
I:
	if aZ != 0 {
		goto H
	}
	e = 25540248
	goto a
aS:
	aT = 1
	cU = cR - aT
	if cU != 0 {
		aR = aR + aT
		aS = aS + aT
		cR = cU
		goto aR
	}
	aU = aQ
	goto G
H:
	dC = *(*int64)(unsafe.Add(b, _consts[77]))
	if c != base.I32_wrap_i64(int64(uint64(dC)>>32)) {
		goto J
	}
	a0 = 0
	if c == a0 {
		a4 = a0
		goto K
	}
	a1 = base.I32_wrap_i64(dC)
	a2 = d + 16
	cZ = c
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if c0 == c1 {
		goto aW
	}
	a4 = c0 - c1
K:
	if a4 != 0 {
		goto J
	}
	e = 25540260
	goto a
aU:
	aY = 1
	cY = cV - aY
	if cY != 0 {
		aW = aW + aY
		aX = aX + aY
		cV = cY
		goto aT
	}
	aZ = aV
	goto I
J:
	dD = *(*int64)(unsafe.Add(b, _consts[78]))
	if c != base.I32_wrap_i64(int64(uint64(dD)>>32)) {
		goto L
	}
	a5 = 0
	if c == a5 {
		a9 = a5
		goto M
	}
	a6 = base.I32_wrap_i64(dD)
	a7 = d + 16
	c3 = c
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if c4 == c5 {
		goto aY
	}
	a9 = c4 - c5
M:
	if a9 != 0 {
		goto L
	}
	e = 25540272
	goto a
aW:
	a3 = 1
	c2 = cZ - a3
	if c2 != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cZ = c2
		goto aV
	}
	a4 = a0
	goto K
L:
	dE = *(*int64)(unsafe.Add(b, _consts[79]))
	if c != base.I32_wrap_i64(int64(uint64(dE)>>32)) {
		goto N
	}
	ba = 0
	if c == ba {
		be = ba
		goto O
	}
	bb = base.I32_wrap_i64(dE)
	bc = d + 16
	c7 = c
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if c8 == c9 {
		goto a0
	}
	be = c8 - c9
O:
	if be != 0 {
		goto N
	}
	e = 25540284
	goto a
aY:
	a8 = 1
	c6 = c3 - a8
	if c6 != 0 {
		a6 = a6 + a8
		a7 = a7 + a8
		c3 = c6
		goto aX
	}
	a9 = a5
	goto M
N:
	dF = *(*int64)(unsafe.Add(b, _consts[80]))
	if c != base.I32_wrap_i64(int64(uint64(dF)>>32)) {
		goto P
	}
	bf = 0
	if c == bf {
		bj = bf
		goto Q
	}
	bg = base.I32_wrap_i64(dF)
	bh = d + 16
	db = c
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if dc == dd {
		goto a2
	}
	bj = dc - dd
Q:
	if bj != 0 {
		goto P
	}
	e = 25540296
	goto a
a0:
	bd = 1
	da = c7 - bd
	if da != 0 {
		bb = bb + bd
		bc = bc + bd
		c7 = da
		goto aZ
	}
	be = ba
	goto O
P:
	dG = *(*int64)(unsafe.Add(b, _consts[81]))
	if c != base.I32_wrap_i64(int64(uint64(dG)>>32)) {
		goto R
	}
	bk = 0
	if c == bk {
		bo = bk
		goto S
	}
	bl = base.I32_wrap_i64(dG)
	bm = d + 16
	df = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if dg == dh {
		goto a4
	}
	bo = dg - dh
S:
	if bo != 0 {
		goto R
	}
	e = 25540308
	goto a
a2:
	bi = 1
	de = db - bi
	if de != 0 {
		bg = bg + bi
		bh = bh + bi
		db = de
		goto a1
	}
	bj = bf
	goto Q
R:
	dH = *(*int64)(unsafe.Add(b, _consts[82]))
	if c != base.I32_wrap_i64(int64(uint64(dH)>>32)) {
		goto b
	}
	bp = 0
	if c == bp {
		bt = bp
		goto T
	}
	bq = base.I32_wrap_i64(dH)
	br = d + 16
	dj = c
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if dk == dl {
		goto a6
	}
	bt = dk - dl
T:
	if bt != 0 {
		goto b
	}
	e = 25540320
	goto a
a4:
	bn = 1
	di = df - bn
	if di != 0 {
		bl = bl + bn
		bm = bm + bn
		df = di
		goto a3
	}
	bo = bk
	goto S
a6:
	bs = 1
	dm = dj - bs
	if dm != 0 {
		bq = bq + bs
		br = br + bs
		dj = dm
		goto a5
	}
	bt = bp
	goto T
ai:
	bv = 0
	goto g
aj:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bu
	dZ = *(*int32)(unsafe.Add(b, uint32(l2<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(b, uint32(d))) = dZ
	m.StepsLeft = a - 1
	Fn11038(m, l0, 540, d, 3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, bu)
	b = m.M
	a = m.StepsLeft
	bv = 0
	goto g
}
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bC, c, bD, v, ax, w, bE, e, ay, x, az, aA, aB, bF, bG int32
	var aC, k, j, aD, aE, T, aF, U, V, W, y, aG, X, Y, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, f int32
	var ce, d, Z, aH, aa, ab, ac, z, aI, ad, ae, cf, cg, ch, ci, cj int32
	var aJ, ck, cl, cm, cn, q, co, A, aK, af, aL, ag, ah, B, aM, ai int32
	var p, aj, cp, C, r, aN, cq, D, aO, cr, cs, aP, ct, aQ, aR, ak int32
	var E, cu, aS, aT, aU, aV, aW, F, G, aX, H, cv, aY, I, cw, aZ int32
	var al, a0, cx, cy, a1, a2, a3, cz, cA, J, cB, a4, a5, am, an, ao int32
	var a6, a7, a8, ap, a9, aq, ar, cC, ba, as, bb, bc, K, cD, bd, at int32
	var be, L, bf, bg, cE, cF, bh, bi, bj, bk, bl, cG, bm, g, i, h int32
	var n, bn, N, cH, bo, au, bp, O, bq, br, cI, cJ, o, bs, P, cK int32
	var bt, av, bu, Q, bv, bw, cL, cM, l, s, bx, R, cN, by, aw, bz int32
	var S, bA, bB, cO, cP, t int32
	_, _ = bF, bG
	u = 0
	bC = m.G0
	c = bC - 288
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if u < bD {
		t = u
		goto e
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = v
	m.StepsLeft = b - 1
	ax = Fn8848(m, v, l0, l1, v, c+284)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if v < w {
		goto x
	}
	switch w + 128 {
	case 0:
		goto y
	case 1:
		goto h
	default:
	}
i:
	e = ax
	ay = u
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = c + 172
	az = 0
	aA = 112
	base.MemoryFill(m, x, az, aA)
	base.MemoryFill(m, c+60, az, aA)
	aB = c + 284
	m.StepsLeft = b - 1
	bF = Fn8850(m, e, l2, x, aB)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto A
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < aC {
		aL = aC
		ag = ay
		goto j
	}
	m.StepsLeft = b - 1
	k = Fn8849(m, c+172, l4, l5, c+284)
	a = m.M
	b = m.StepsLeft
	j = 0
	aD = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if aD <= j {
		g = e
		i = j
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = aD
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aE
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if base.B2i32(T == aE)|base.B2i32(T != aF) != 0 {
		X = T
		Y = aF
		goto k
	}
	U = l2 + 1
	V = 8446593
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if y == 0 {
		X = y
		Y = W
		goto k
	}
	aG = 1
	if y == W {
		U = U + aG
		V = V + aG
		goto C
	}
	X = y
	Y = W
k:
	if X-Y == 0 {
		goto D
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aH) != 0 {
		ad = Z
		ae = aH
		goto l
	}
	aa = l2 + 1
	ab = 8447457
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if z == 0 {
		ad = z
		ae = ac
		goto l
	}
	aI = 1
	if z == ac {
		aa = aa + aI
		ab = ab + aI
		goto E
	}
	ad = z
	ae = ac
l:
	if ad-ae != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	switch cf - 105 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		g = e
		i = j
		h = k
	case 4:
		goto H
	}
c:
	n = c + 60
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bn != 0 {
		goto I
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = 0
	if base.B2i32(au == bp)|base.B2i32(au == 25542640) == bp {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bq = 0
	if base.B2i32(O == 25542640)|base.B2i32(O == bq)|base.B2i32(O == c+80) == bq {
		goto M
	}
N:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = br
	cI = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(cI != 19700503) != 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if cJ != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
m:
	o = c + 172
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bs != 0 {
		goto O
	}
P:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = 0
	if base.B2i32(av == bu)|base.B2i32(av == 25542640) == bu {
		goto Q
	}
R:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bv = 0
	if base.B2i32(Q == 25542640)|base.B2i32(Q == bv)|base.B2i32(Q == c+192) == bv {
		goto S
	}
T:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bw
	cL = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(cL != 19700503) != 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if cM != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
n:
	if i != 0 {
		e = g
		ay = h
		goto z
	}
	l = g
	s = h
U:
	if l == 0 {
		t = s
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bx != 0 {
		goto V
	}
W:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bz = 0
	if base.B2i32(aw == bz)|base.B2i32(aw == 25542640) == bz {
		goto X
	}
Y:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bA = 0
	if base.B2i32(S == 25542640)|base.B2i32(S == bA)|base.B2i32(S == l+20) == bA {
		goto Z
	}
aa:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bB
	cO = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(cO != 19700503) != 0 {
		t = s
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if cP != 19641227 {
		t = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	t = s
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return t
x:
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	l = ax
	s = u
	goto U
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	goto i
y:
	bE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bE == -127 {
		goto i
	}
	goto h
A:
	m.StepsLeft = b - 1
	bG = Fn8850(m, x, l3, x, aB)
	a = m.M
	b = m.StepsLeft
	goto B
j:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aL
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = ah
	m.StepsLeft = b - 1
	B = Fn8849(m, c+172, 8486927, c+56, c+284)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if ah < aM {
		goto ab
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ai)
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aj = c + 284
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai < cp {
		goto f
	}
	C = B
	r = p
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r < 0 {
		goto ad
	}
	if r == 0 {
		goto o
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = cq
	aO = r - 1
ae:
	if uint32(D&65535) <= 127 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 26
ah:
	if l1 != 0 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cB != 0 {
		goto p
	}
	ar = 5
q:
	bi = e
	bj = ar
aj:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj
	bk = bi
	bl = 0
ak:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cG == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
r:
	g = bk
	i = bl
	h = ag
	goto c
s:
	if base.B2i32(A == 0)|base.B2i32(l4 == A) != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	m.StepsLeft = b - 1
	aK = Fn8849(m, c+172, A, l5, c+284)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < af {
		aL = af
		ag = aK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = af
	g = e
	i = j
	h = aK
	goto c
D:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	switch bH - 65 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
		d = l4
	case 5:
		goto ap
	case 7:
		goto aq
	case 13:
		goto ar
	case 17:
		goto as
	case 18:
		goto at
	case 19:
		goto au
	case 20:
		goto av
	case 21:
		goto aw
	case 24:
		goto ax
	case 25:
		goto ay
	}
a:
	A = d
	goto s
b:
	ce = *(*int32)(unsafe.Add(a, uint32((f-25799520)<<14>>16<<2)+uint32(_consts[86])))
	d = ce
	goto a
ay:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if cc != 82 {
		d = l4
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if cd != 0 {
		d = l4
		goto a
	}
	f = 25799580
	goto b
ax:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b8 != 68 {
		goto t
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if b9 != 0 {
		goto t
	}
	f = 25799572
	goto b
aw:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b6 != 68 {
		d = l4
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if b7 != 0 {
		d = l4
		goto a
	}
	f = 25799568
	goto b
av:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b4 != 75 {
		d = l4
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if b5 != 0 {
		d = l4
		goto a
	}
	f = 25799564
	goto b
au:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b2 != 80 {
		d = l4
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if b3 != 0 {
		d = l4
		goto a
	}
	f = 25799560
	goto b
at:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if b0 != 85 {
		d = l4
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if b1 != 0 {
		d = l4
		goto a
	}
	f = 25799556
	goto b
as:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bY != 72 {
		d = l4
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bZ != 0 {
		d = l4
		goto a
	}
	f = 25799552
	goto b
ar:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bW != 72 {
		d = l4
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bX != 0 {
		d = l4
		goto a
	}
	f = 25799548
	goto b
aq:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bU != 86 {
		d = l4
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bV != 0 {
		d = l4
		goto a
	}
	f = 25799544
	goto b
ap:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bS != 88 {
		d = l4
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bT != 0 {
		d = l4
		goto a
	}
	f = 25799540
	goto b
ao:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bO != 68 {
		goto u
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bP != 0 {
		goto u
	}
	f = 25799532
	goto b
an:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bM != 83 {
		d = l4
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bN != 0 {
		d = l4
		goto a
	}
	f = 25799528
	goto b
am:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bK != 85 {
		d = l4
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bL != 0 {
		d = l4
		goto a
	}
	f = 25799524
	goto b
al:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bI != 78 {
		d = l4
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bJ != 0 {
		d = l4
		goto a
	}
	f = 25799520
	goto b
u:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if bQ != 89 {
		d = l4
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if bR != 0 {
		d = l4
		goto a
	}
	f = 25799536
	goto b
t:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if ca != 85 {
		d = l4
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if cb != 0 {
		d = l4
		goto a
	}
	f = 25799576
	goto b
d:
	co = *(*int32)(unsafe.Add(a, uint32((q-25799680)<<14>>16<<2)+uint32(_consts[87])))
	A = co
	goto s
H:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if cm != 111 {
		g = e
		i = j
		h = k
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if cn != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	q = 25799696
	goto d
G:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	aJ = cj - 105
	if aJ != 0 {
		goto az
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if ck != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	q = 25799688
	goto d
F:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	switch cg - 110 {
	case 0:
		goto aA
	default:
		g = e
		i = j
		h = k
		goto c
	case 9:
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if ci != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	q = 25799684
	goto d
aA:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if ch != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	q = 25799680
	goto d
aB:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if cl != 0 {
		g = e
		i = j
		h = k
		goto c
	}
	q = 25799692
	goto d
az:
	if aJ == 14 {
		goto aB
	}
	g = e
	i = j
	h = k
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aM
	g = e
	i = 0
	h = ag
	goto c
f:
	goto ah
o:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = 0
	m.StepsLeft = b - 1
	ct = Fn8438(m, c, p+cs+1, aP, aj)
	a = m.M
	b = m.StepsLeft
	if ct == aP {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < p {
		goto aC
	}
	a1 = aR
	a2 = aQ
aD:
	a3 = p + a2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+a1))) = uint8(cz)
	goto f
ad:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aN != 0 {
		D = aN
		aO = r
		goto ae
	}
	goto o
af:
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(cr)>>(uint(D)%32))&1 != 0 {
		C = C + 2
		r = aO
		goto ac
	}
	goto ag
aC:
	ak = aR + aQ
	if p&1 != 0 {
		goto aE
	}
	aU = B
	aV = ak
	aW = p
aF:
	if p != 1 {
		goto aG
	}
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = cy
	a2 = cx
	goto aD
aE:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(E) <= 127 {
		goto aI
	}
aJ:
	aS = 0
aK:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aS)
	aT = 1
	aU = B + 2
	aV = ak + aT
	aW = p - aT
	goto aF
aI:
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(cu)>>(uint(E)%32))&1 != 0 {
		aS = E
		goto aK
	}
	goto aJ
aG:
	F = aU
	G = aV
	aX = aW + 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(H) <= 127 {
		goto aM
	}
aN:
	aY = 0
aO:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aY)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if uint32(I) <= 127 {
		goto aP
	}
aQ:
	aZ = 0
aR:
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(aZ)
	al = 2
	a0 = aX - al
	if al < a0 {
		F = F + 4
		G = G + al
		aX = a0
		goto aL
	}
	goto aH
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(cv)>>(uint(H)%32))&1 != 0 {
		aY = H
		goto aO
	}
	goto aN
aP:
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(cw)>>(uint(I)%32))&1 != 0 {
		aZ = I
		goto aR
	}
	goto aQ
v:
	as = 0
	m.StepsLeft = b - 1
	bb = Fn8848(m, as, l0, ba, as, c+284)
	a = m.M
	b = m.StepsLeft
	if e == as {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bc != 0 {
		goto aS
	}
aT:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = 0
	if base.B2i32(at == be)|base.B2i32(at == 25542640) == be {
		goto aU
	}
aV:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = 0
	if base.B2i32(L == 25542640)|base.B2i32(L == bf)|base.B2i32(L == e+20) == bf {
		goto aW
	}
aX:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bg
	cE = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(cE != 19700503) != 0 {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if cF != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if bh <= 0 {
		bk = bb
		bl = 1
		goto ak
	}
	bi = bb
	bj = bh
	goto aj
p:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cC
	goto v
aY:
	a4 = 5
	if J == 0 {
		ar = a4
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = 0
	if J == am {
		aq = am
		goto w
	}
	an = a5
	ao = l1
	a6 = J
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if a7 == a8 {
		goto a0
	}
	aq = a7 - a8
w:
	if aq != 0 {
		ba = a5
		goto v
	}
	ar = a4
	goto q
ai:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	J = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if cA == J {
		goto aY
	}
	goto p
a0:
	ap = 1
	a9 = a6 - ap
	if a9 != 0 {
		an = an + ap
		ao = ao + ap
		a6 = a9
		goto aZ
	}
	aq = am
	goto w
aS:
	K = bc
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(K)+64))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cD - 1
	bd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bd != 0 {
		K = bd
		goto a1
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto aX
I:
	N = bn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)+64))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = cH - 1
	bo = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bo != 0 {
		N = bo
		goto a2
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	P = bs
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+64))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cK - 1
	bt = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bt != 0 {
		P = bt
		goto a3
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto T
V:
	R = bx
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cN - 1
	by = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if by != 0 {
		R = by
		goto a4
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aa
}
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a2, b, a3, a4, t, s, g, a5, B, C, u, a6, D, S, i, T int32
	var U, V, W, X, a7, j, q, r, Y, a8, Z, aa, ab, k, d, x int32
	var a9, E, y, ba, F, ac, l, ad, ae, af, ag, ah, ai, aj, bb, h int32
	var n, o, p, ak, bc, al, G, am, bd, e, be, H, an, I, bf, bg int32
	var ao, ap, bh, bi, bj, J, aq, ar, as, bk, bl, z, bm, bn, at, bo int32
	var au, bp, av, bq, aw, ax, br, bs, ay, bt, az, bu, aA, bv, bw, K int32
	var aB, L, bx, v, by, N, aC, bz, aD, O, bA, A, aE, aF, P, aG int32
	var aH, aI, bB, bC, aJ, aK, w, aL, Q, bD, aM, bE, aN, aO, aP, bF int32
	var aQ, bG, aR, R, aS, bH, bI, bJ, bK, aT, bL, aU, bM, aV, bN, bO int32
	var aW, bP, aX, bQ, aY, bR, aZ, bS, a0, bT, a1, f int32
	_ = bB
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a3 {
		goto k
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a4)
	t = l0 + 16
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 0 {
		goto l
	}
	ab = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if E < 0 {
		goto m
	}
	y = E >> 5
n:
	if y <= d {
		goto o
	}
	if uint32(y) <= uint32(d) {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if E&2 != 0 {
		goto q
	}
	F = ba
r:
	ac = F + d<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if l&63488 != 55296 {
		goto s
	}
	if l&1024 == 0 {
		goto t
	}
	af = 1
	if d <= 0 {
		h = l
		n = af
		o = d
		p = k
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if ag&64512 != 55296 {
		h = l
		n = af
		o = d
		p = k
		goto b
	}
	ah = l + ag<<10 - 56613888
	if uint32(ah) < 65536 {
		goto u
	}
	ai = 2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = ah
	n = ai
	o = bb
	p = aj
b:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n + o
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(ak)+4)))
	if al < 0 {
		goto w
	}
	G = al >> 5
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bd <= G {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = G
	e = h
f:
	if base.B2i32(l1&1 == 0)|base.B2i32(e != 36) != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if be != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto g
	}
	an = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if ao < 0 {
		goto y
	}
	ap = ao >> 5
z:
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	m.StepsLeft = c - 1
	m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32))(m, an, H, I, bf, ap)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if J < 0 {
		goto A
	}
	aq = J >> 5
B:
	if aq == 0 {
		goto C
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	m.StepsLeft = c - 1
	z = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, as, an)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	if z == ar {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if aw < 0 {
		goto E
	}
	ax = aw >> 5
F:
	if ax == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if br&4 == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = bs - 4
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bt - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = bu - 4
	if aA == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto d
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return f
k:
	f = -1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if J&4 == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = bS - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = bT - 4
	if a1 == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
h:
	f = 36
	goto a
e:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bI)
	if w < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bN&4 == 0 {
		f = w
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aW = bO - 4
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = bP - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		f = w
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aY = bQ - 4
	if aY == 25542640 {
		f = w
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	f = w
	goto a
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bF + aL
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if aR < 0 {
		goto K
	}
	R = aR >> 5
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bH <= R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = R
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if B < 0 {
		goto M
	}
	C = B >> 5
N:
	if uint32(C) <= uint32(g) {
		goto O
	}
	u = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if B&2 != 0 {
		goto P
	}
	D = a6
Q:
	S = D + g<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if i&63488 != 55296 {
		j = i
		q = g
		r = u
		goto c
	}
	if i&1024 == 0 {
		goto R
	}
	if g <= 0 {
		j = i
		q = g
		r = u
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if V&64512 != 55296 {
		j = i
		q = g
		r = u
		goto c
	}
	W = i + V<<10 - 56613888
	if uint32(W) < 65536 {
		goto S
	}
	X = 2
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	j = W
	q = a7
	r = X
c:
	Y = q + r
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if Z < 0 {
		goto U
	}
	aa = Z >> 5
V:
	if Y != aa {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = j
	goto f
M:
	C = a5
	goto N
O:
	j = 65535
	q = g
	r = 1
	goto c
P:
	D = s + 6
	goto Q
R:
	T = g + 1
	if C == T {
		j = i
		q = g
		r = u
		goto c
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(D+T<<1))))
	if U&64512 != 56320 {
		j = i
		q = g
		r = u
		goto c
	}
	j = i<<10 + U - 56613888
	q = g
	r = 2
	goto c
S:
	X = 1
	goto T
U:
	aa = a8
	goto V
m:
	y = a9
	goto n
o:
	h = -1
	n = ab
	o = d
	p = k
	goto b
p:
	h = 65535
	n = 1
	o = d
	p = k
	goto b
q:
	F = x + 6
	goto r
s:
	h = l
	n = 1
	o = d
	p = k
	goto b
W:
	h = l<<10 + ae - 56613888
	n = ab
	o = d
	p = k
	goto b
t:
	ad = d + 1
	if y == ad {
		goto X
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(F+ad<<1))))
	if ae&64512 == 56320 {
		goto W
	}
	h = l
	n = 1
	o = d
	p = k
	goto b
X:
	h = l
	n = 1
	o = d
	p = k
	goto b
u:
	ai = 1
	goto v
w:
	G = bc
	goto x
g:
	if l1&4 != 0 {
		goto Y
	}
Z:
	if e != 92 {
		f = e
		goto a
	}
	if l1&2 == 0 {
		f = 92
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bw)
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aB = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto aa
	}
	v = bx
ab:
	by = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if N&2 != 0 {
		goto ac
	}
	aC = by
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L != 0 {
		goto ae
	}
	aD = bz + 4
af:
	O = *(*int32)(unsafe.Add(a, uint32(aD)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if N < 0 {
		goto ag
	}
	A = N >> 5
ah:
	if O < A {
		goto ai
	}
	aE = A
aj:
	aF = 0
	if aF <= O {
		goto ak
	}
	P = aF
al:
	aG = 12
	aH = A - P
	if aG <= aH {
		goto am
	}
	aI = aH
an:
	m.StepsLeft = c - 1
	bB = Fn8759(m, aB, K, K, aC, P, aI)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if aJ < 0 {
		goto ao
	}
	aK = aJ >> 5
ap:
	m.StepsLeft = c - 1
	w = Fn8917(m, 4831, b+12, aK, aB)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == 0 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = bD + aL
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	if aN < 0 {
		goto aq
	}
	aO = aN >> 5
ar:
	if aM != aO {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
y:
	ap = bg
	goto z
A:
	aq = bj
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65554
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bm&4 == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = bn - 4
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bo - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = bp - 4
	if av == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
i:
	f = -1
	goto a
E:
	ax = bq
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto H
as:
	if uint32(e-8234) < 4294967268 {
		f = e
		goto a
	}
	if 24 <= uint32(e-8208) {
		goto d
	}
	f = e
	goto a
Y:
	if e < 0 {
		goto at
	}
	if 255 < uint32(e) {
		goto as
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))))
	if bv&4 != 0 {
		goto d
	}
	goto Z
at:
	f = -1
	goto a
aa:
	v = L
	goto ab
ac:
	aC = v + 6
	goto ad
ae:
	aD = t
	goto af
ag:
	A = bA
	goto ah
ai:
	aE = O
	goto aj
ak:
	P = aE
	goto al
am:
	aI = aG
	goto an
ao:
	aK = bC
	goto ap
aq:
	aO = bE
	goto ar
K:
	R = bG
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65540
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bJ&4 == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aT = bK - 4
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bL - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aV = bM - 4
	if aV == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
j:
	f = -1
	goto a
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, au, av, aw, h, D, w, E, x, ax, F, ay, az, aA, G int32
	var aB, H, aC, I, aD, d, J, K, L, i, aE, aF, q, y, aG, r int32
	var N, aH, aI, O, aJ, P, aK, Q, aL, e, R, S, T, j, aM, aN int32
	var s, z, aO, t, U, aP, aQ, V, aR, W, aS, X, aT, f, Y, Z int32
	var aa, ab, k, aU, aV, u, A, aW, v, ac, aX, aY, ad, aZ, ae, a0 int32
	var af, a1, g, a2, ag, B, ah, C, a3, ai, a4, a5, a6, aj, a7, ak int32
	var a8, al, a9, am, ba, an, ao, ap, aq, bb, bc, l, n, o, p, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, ar, bm int32
	var as int64
	_, _, _, _, _, _, _, _, _, _ = ax, ay, aE, aF, aM, aN, aU, aV, a3, a4
	at = m.G0
	c = at - 80
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if av == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[94]))
	if ar <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25956644
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25956640
	bm = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	aw = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aw)
	m.StepsLeft = b - 1
	h = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aD {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 344)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aL {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.StepsLeft = b - 1
	e = Fn1061(m, 344)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aT {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	m.StepsLeft = b - 1
	f = Fn1061(m, 344)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	m.StepsLeft = b - 1
	g = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto n
	}
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ag)
	B = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	ah = c + 12
	C = 0
	m.StepsLeft = b - 1
	a3 = Fn8749(m, ah, 25867390, C, 10)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = 25906288
	ai = 4
	m.StepsLeft = b - 1
	a4 = Fn8750(m, g+ai, ah, C)
	a = m.M
	b = m.StepsLeft
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = 25894064
	*(*int64)(unsafe.Add(a, uint32(g)+77)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a5&ai == C {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = a6 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = a8 - 4
	if al == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a9 <= 0 {
		goto o
	}
	ao = f
	ap = e
	aq = d
p:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	l = ao
	n = ap
	o = aq
	p = 0
g:
	if l != 0 {
		goto q
	}
r:
	if n != 0 {
		goto s
	}
t:
	if o != 0 {
		goto u
	}
v:
	if p == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
h:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[94])) = bl
	goto e
j:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(D)
	w = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	E = c + 12
	x = 0
	m.StepsLeft = b - 1
	ax = Fn8749(m, E, 25867294, x, 5)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = 25908572
	F = 4
	m.StepsLeft = b - 1
	ay = Fn8750(m, h+F, E, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 25908624
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = 28800000
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if az&F == x {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = aC - 4
	if I == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(J)
	K = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	L = c + 12
	i = 0
	m.StepsLeft = b - 1
	aE = Fn8749(m, L, 25867306, i, 11)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908572
	m.StepsLeft = b - 1
	aF = Fn8750(m, d+4, L, i)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908728
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 25200000
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = -4431330874815938560
	y = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	m.StepsLeft = b - 1
	Fn8607(m, y, q, 8, 5165, i, q, c+76)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if i < aG {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aH&4 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = aI - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = aK - 4
	if Q == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)+84))
	N = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == N)|base.B2i32(y == r) == N {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto z
l:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(R)
	S = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	T = c + 12
	j = 0
	m.StepsLeft = b - 1
	aM = Fn8749(m, T, 25867330, j, 16)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908572
	m.StepsLeft = b - 1
	aN = Fn8750(m, e+4, T, j)
	a = m.M
	b = m.StepsLeft
	s = 1
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908728
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 28800000
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = -4431395460543938560
	z = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	m.StepsLeft = b - 1
	Fn8607(m, z, s, 8, 5165, j, s, c+76)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if j < aO {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aP&4 == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = aQ - 4
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aR - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = aS - 4
	if X == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	t = *(*int32)(unsafe.Add(a, uint32(e)+84))
	U = 0
	if base.B2i32(t == 25542640)|base.B2i32(t == U)|base.B2i32(t == z) == U {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto D
m:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(Y)
	Z = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aa = 12
	ab = c + aa
	k = 0
	m.StepsLeft = b - 1
	aU = Fn8749(m, ab, 25867364, k, aa)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = 25908572
	m.StepsLeft = b - 1
	aV = Fn8750(m, f+4, ab, k)
	a = m.M
	b = m.StepsLeft
	u = 1
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = 25908728
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = 32400000
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = -4433057288139309056
	A = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	m.StepsLeft = b - 1
	Fn8607(m, A, u, 8, 5165, k, u, c+76)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if k < aW {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aX&4 == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = a0 - 4
	if af == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	v = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ac = 0
	if base.B2i32(v == 25542640)|base.B2i32(v == ac)|base.B2i32(v == A) == ac {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto H
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a2 {
		l = f
		n = e
		o = d
		p = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = f
	n = e
	o = d
	p = h
	goto g
o:
	m.StepsLeft = b - 1
	Fn10014(m, g, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10014(m, g, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10014(m, g, f, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10008(m, g, l2)
	a = m.M
	b = m.StepsLeft
	am = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(ba <= am) {
		*(*int32)(unsafe.Add(a, _consts[93])) = 5166
		*(*int32)(unsafe.Add(a, _consts[91])) = 1363
		an = 0
		ao = am
		ap = an
		aq = an
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 1363
	*(*int32)(unsafe.Add(a, _consts[92])) = g
	*(*int32)(unsafe.Add(a, _consts[93])) = 5166
	goto h
q:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aT, k, x, c, d, V, W, X, Y, Z, aa, ab, y, ac, ad int32
	var aU, ae, z, aV, aW, aX, af, ag, p, aY, aZ, a0, a1, a2, a3, a4 int32
	var ah, a5, a6, e, a7, ai, aj, ak, al, L, a8, am, A, q, h, f int32
	var a9, an, ao, ap, aq, ar, as, l, B, n, ba, C, bb, bc, r, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, g, s, bm, bn, bo, bp, bq, t int32
	var br, N, at, bs, bt, bu, u, au, O, av, bv, bw, aw, bx, ax, by int32
	var ay, az, j, v, bz, bA, i, bB, aA, bC, bD, bE, aB, aC, D, bF int32
	var aD, P, aE, E, aF, bG, bH, aG, F, bI, aH, Q, aI, G, aJ, aK int32
	var bJ, bK, bL, aL, H, bM, aM, R, aN, I, aO, aP, bN, bO, bP, bQ int32
	var bR, aQ, aR, S, bS, bT, bU, J, aS, T, bV, bW, bX, o int32
	var U, w int64
	_, _ = aX, a0
	K = 0
	aT = m.G0
	k = aT - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	if l1 == -1 {
		goto m
	}
	x = l1 - 4
	if x&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		o = K
		goto b
	}
	d = k + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
	m.StepsLeft = b - 1
	V = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25543456
	if V != 0 {
		goto q
	}
	X = W
r:
	m.StepsLeft = b - 1
	Fn8478(m, c+8, V+X+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25543456
	if Y != 0 {
		goto s
	}
	aa = Z
t:
	ab = 4
	m.StepsLeft = b - 1
	Fn8478(m, c+44, Y+aa+ab)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1099511627776
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = U
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = y
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(ac)
	ad = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ad
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 25902720
	m.StepsLeft = b - 1
	Fn8478(m, c+236, l2+ab)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = U
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU <= y {
		goto u
	}
c:
	bP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bP <= 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
m:
	m.StepsLeft = b - 1
	aQ = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		o = K
		goto b
	}
	aR = k + 12
	m.StepsLeft = b - 1
	S = Fn10467(m, aQ, l0, l1, l2, aR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bS <= 0 {
		o = S
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	J = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	m.StepsLeft = b - 1
	aS = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if aS == J {
		o = J
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn10468(m, aS, l2, aR)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bV <= 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	o = J
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return o
q:
	X = 648
	goto r
s:
	aa = 648
	goto t
u:
	if uint32(x-132) <= 4294967291 {
		goto x
	}
	if uint32(l0-4) <= 4294967290 {
		goto y
	}
	m.StepsLeft = b - 1
	ae = Fn9233(m, -1, x&3|4, l2)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	z = Fn899(m, ae, 25868596, 25904588, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
	if z != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
A:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, z, c+96)
	a = m.M
	b = m.StepsLeft
	if l0 == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn9232(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto g
	}
	ag = 0
	m.StepsLeft = b - 1
	p = Fn899(m, af, 25868596, 25904588, ag)
	a = m.M
	b = m.StepsLeft
	if p == ag {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+120))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, p, c+160)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a3 {
		goto h
	}
	m.StepsLeft = b - 1
	a4 = Fn10588(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn8961(m, a4, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ah
	if ah != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a5 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
h:
	a6 = m.G0
	e = a6 - 80
	m.G0 = e
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	switch a7 {
	case 0:
		A = 8637602
		goto d
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto B
d:
	q = 0
	m.StepsLeft = b - 1
	h = Fn8848(m, q, q, A, q, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8850(m, h, 8440290, q, d)
	a = m.M
	b = m.StepsLeft
	if f == q {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a9 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if an < 9 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	if 13 <= uint32(an) {
		goto E
	}
	l = 8
F:
	B = e + 76
	n = 0
	ba = m.G0
	C = ba - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	if d == n {
		g = n
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bb {
		g = n
		goto a
	}
	if f == 0 {
		goto G
	}
	if l < 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if bc <= l {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(r) >> 28) {
	case 0, 6:
		goto H
	case 1, 7, 14:
		goto I
	case 2, 4, 5:
		goto J
	case 3:
		goto K
	case 8, 9:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	g = n
a:
	m.G0 = C + 16
	s = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(s < 3)|base.B2i32(0 < bm) != 0 {
		goto f
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bn != 123 {
		goto f
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bo != 49 {
		goto f
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bp != 125 {
		goto f
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(bq)
f:
	m.StepsLeft = b - 1
	t = Fn1061(m, 68)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25837860
	if g == 0 {
		goto N
	}
	if -1 <= s {
		goto O
	}
P:
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bu)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
o:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(O)
	av = 25837860
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	m.StepsLeft = b - 1
	Fn8545(m, t, e+12, O, O, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bv&4 == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aw = bw - 4
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bx - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ay = by - 4
	if ay == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
e:
	az = 6
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = az
	m.StepsLeft = b - 1
	j = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = j
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	w = -4294967296
	*(*int64)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25902920
	bz = 8499639
	bA = m.G0
	i = bA - 144
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if v < bB {
		goto j
	}
	aA = i + 32
	base.MemoryFill(m, aA, int32(0), int32(112))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bC != 0 {
		goto Q
	}
	aB = h
R:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, aB, i+12, e+12, d)
	a = m.M
	b = m.StepsLeft
S:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aC != 0 {
		goto T
	}
U:
	P = *(*int32)(unsafe.Add(a, uint32(i)+40))
	aE = 0
	if base.B2i32(P == aE)|base.B2i32(P == 25542640) == aE {
		goto V
	}
W:
	E = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aF = 0
	if base.B2i32(E == 25542640)|base.B2i32(E == aF)|base.B2i32(E == i+52) == aF {
		goto X
	}
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if bG != 19700503 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if bH != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, i+32)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = i + 144
	if h == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aG != 0 {
		goto Z
	}
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = 0
	if base.B2i32(Q == aI)|base.B2i32(Q == 25542640) == aI {
		goto ab
	}
ac:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = 0
	if base.B2i32(G == 25542640)|base.B2i32(G == aJ)|base.B2i32(G == h+20) == aJ {
		goto ad
	}
ae:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(bJ != 19700503) != 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if bK != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
k:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bL {
		goto af
	}
ag:
	if f == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != 0 {
		goto ah
	}
ai:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = 0
	if base.B2i32(R == aN)|base.B2i32(R == 25542640) == aN {
		goto aj
	}
ak:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = 0
	if base.B2i32(I == 25542640)|base.B2i32(I == aO)|base.B2i32(I == f+20) == aO {
		goto al
	}
am:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aP
	bN = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(bN != 19700503) != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if bO != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = e + 80
	goto c
C:
	A = c + 251
	goto d
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj != 0 {
		A = aj
		goto d
	}
	ak = 8637602
	al = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if al != 0 {
		goto an
	}
	L = ak
ao:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a8 == 64 {
		goto ap
	}
	am = L
aq:
	A = am
	goto d
an:
	L = al
	goto ao
ap:
	am = ak
	goto aq
E:
	ao = 8
	ap = *(*int32)(unsafe.Add(a, uint32(c)+228))
	aq = ap & -129
	if 132 <= aq {
		goto ar
	}
	ar = aq + 9
as:
	if ap < 0 {
		goto at
	}
	as = ar
au:
	l = as
	goto F
ar:
	ar = ao
	goto as
at:
	as = ao
	goto au
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	g = n
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	g = n
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	g = n
	goto a
K:
	m.StepsLeft = b - 1
	bl = Fn8843(m, f, r, l, B, d)
	a = m.M
	b = m.StepsLeft
	g = bl
	goto a
L:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bj = Fn8894(m, bi+20, r, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bk = Fn8843(m, f, bj, l, B, d)
	a = m.M
	b = m.StepsLeft
	g = bk
	goto a
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bg = Fn8892(m, bf+20, r, l, C+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn8843(m, f, bg, l, B, d)
	a = m.M
	b = m.StepsLeft
	g = bh
	goto a
H:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	be = Fn8876(m, bd+20, r, B)
	a = m.M
	b = m.StepsLeft
	g = be
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
	goto e
N:
	br = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	goto o
p:
	if u <= 1023 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	au = 65512
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u + 1
	goto o
O:
	if s == -1 {
		goto ax
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g+s<<1))))
	if bt == 0 {
		u = s
		goto p
	}
	goto P
ax:
	N = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = N + 2
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(N+g))))
	if bs != 0 {
		N = at
		goto ay
	}
	u = (at - 2) >> 1
	goto p
av:
	au = u<<5 | 8
	goto aw
Q:
	m.StepsLeft = b - 1
	bD = Fn8850(m, h, bz, aA, d)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bE {
		goto S
	}
	aB = bD
	goto R
T:
	D = aC
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)+64))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bF - 1
	aD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aD != 0 {
		D = aD
		goto az
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	F = aG
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bI - 1
	aH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aH != 0 {
		F = aH
		goto aA
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	goto ag
ah:
	H = aL
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bM - 1
	aM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aM != 0 {
		H = aM
		goto aB
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto am
v:
	o = c
	goto b
w:
	o = T
	goto b
}
func Fn9495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aD, bz, aE, aF, aG, aH, aI, V, bA, aJ, bB, bC, bD, E, F int32
	var aK, W, bE, aL, aM, G, aN, aO, X, Y, bF, f, s, d, aP, g int32
	var aQ, w, h, t, x, bG, bH, k, aR, H, Z, aa, aS, bI, bJ, bK int32
	var bL, aT, aU, aV, bM, bN, bO, bP, aW, aX, bQ, bR, bS, aY, bT, bU int32
	var aZ, ab, a0, a1, a2, bV, bW, a3, a4, I, J, K, ac, L, N, O int32
	var P, bX, bY, bZ, ad, ae, af, a5, a6, j, u, y, z, a7, b0, A int32
	var b1, a8, a9, c, e, v, i, b2, b3, b4, ag, ba, bb, bc, bd, B int32
	var be, bf, bg, bh, b5, ah, Q, bi, ai, b6, b7, C, aj, b8, R, bj int32
	var ak, bk, bl, b9, ca, bm, bn, D, bo, al, bp, cb, cc, cd, bq, am int32
	var l, n, o, br, an, ao, ap, aq, ar, as, S, at, au, av, aw, ax int32
	var ay, az, bs, bt, bu, ce, aA, bv, cf, bw, bx, by, p, q, r int32
	var T, aB, cg, aC, ch int64
	U = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if aD <= U {
		goto w
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I64_extend_i32_u(aD) <= T {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aF = base.I32_wrap_i64(T)
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<4)+8))
	if T <= 0 {
		E = aG
		F = 0
		goto e
	}
	aH = aF
	aI = aE
	V = aG
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = aI + aH<<4
	bB = *(*int32)(unsafe.Add(a, uint32(aJ-16)))
	if bA != bB {
		E = V
		F = 0
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ-12)))
	E = V
	F = base.B2i32(bC == bD)
e:
	aK = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(l2&255 == aK)|base.B2i32(W != int32(uint32(l2&240)>>4)) == aK {
		goto z
	}
	aL = U
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aM <= G {
		goto B
	}
	aA = G
	bv = W
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	p = aA
	q = aA
	r = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q
	m.StepsLeft = b
	return r
w:
	E = -1
	F = 0
	goto e
x:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aH = base.I32_wrap_i64(T)
	aI = bz
	V = -1
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = base.B2i32(bE == l2&15)
	goto A
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s & 15
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32(s&240) >> 4)
	p = bx
	q = by
	r = 1
	goto b
f:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ai
	bw = c - cf
	p = bw + Q
	q = bw
	r = 1
	goto b
B:
	aN = l2 & 15
	aO = l0 + 8
	X = int32(uint32(l2&240) >> 4)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Y + aM
	s = U
	d = Y
	aP = G
	g = -1
	aQ = Y + G
	w = F
	h = E
	t = aL
	x = base.B2i32(bF == 0) & base.B2i32(W == 2)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bH != 0 {
		goto E
	}
	k = l0 + 88
F:
	if aQ <= f {
		goto G
	}
	aR = k + f
H:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	Z = s & 255
	if Z != 0 {
		goto I
	}
	if base.B2i32(d < f)&w == 0 {
		goto J
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = 4
	ab = *(*int32)(unsafe.Add(a, uint32(bT+bU<<(uint(aZ)%32)-aZ)))
	a0 = f - ab
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a0))))
	if a1 != 49 {
		I = a0
		J = a1
		K = 1
		ac = aY
		goto n
	}
	switch aY {
	case 0:
		goto g
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
M:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = bu
	bv = ce
	goto C
o:
	goto N
E:
	k = bG
	goto F
G:
	aR = 25879688
	goto H
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bt = az + bs
	if S < bt {
		f = S + 1
		s = at
		d = bs
		aP = az
		g = au
		aQ = bt
		w = av
		h = aw
		t = ax
		x = ay
		goto D
	}
	bu = az
	goto o
i:
	S = an
	at = 0
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	goto h
I:
	if Z == H {
		goto O
	}
	aa = f - d
	if base.B2i32(Z == 38)|base.B2i32(s&240 == 48) == 0 {
		goto P
	}
	if g < aa {
		bx = aa
		by = g
		goto m
	}
Q:
	an = f - 1
	ao = -1
	ap = w
	aq = h
	ar = t
	as = x
	goto i
O:
	S = f
	at = s
	au = g
	av = w
	aw = h
	ax = t
	ay = x
	goto h
P:
	aS = 1
	m.StepsLeft = b - 1
	bI = Fn8579(m, aS)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bL != 0 {
		goto R
	}
	aT = aO
S:
	m.StepsLeft = b - 1
	aU = Fn8706(m, bI, bJ<<(uint(aS)%32)+aT, aa, 1)
	a = m.M
	b = m.StepsLeft
	if aU <= g {
		goto Q
	}
	aV = 1
	m.StepsLeft = b - 1
	bM = Fn8579(m, aV)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bP != 0 {
		goto T
	}
	aW = aO
U:
	aX = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	bR = Fn8681(m, bM, bN<<(uint(aV)%32)+aW+g<<(uint(aX)%32), bQ-g, aX)
	a = m.M
	b = m.StepsLeft
	bx = aU
	by = bR + g
	goto m
R:
	aT = bK
	goto S
T:
	aW = bO
	goto U
c:
	if l2&255 == 0 {
		goto d
	}
	switch i - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
p:
	if t|base.B2i32(c <= d) != 0 {
		goto d
	}
	ag = 1
	ba = c - ag
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k+ba))))
	bc = 240
	bd = 32
	if base.B2i32(bb != ag)&base.B2i32(bb&bc != bd)|(base.B2i32(e&255 == ag)|base.B2i32(e&bc == bd)) != 0 {
		goto d
	}
	B = ba
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B+k))))
	if base.B2i32(be != 1)&base.B2i32(be&240 != 32) != 0 {
		bf = B
		goto Y
	}
	if d < B {
		B = B - 1
		goto X
	}
	bf = d - 1
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	bg = 1
	p = c - d
	q = bf - d + bg
	r = bg
	goto b
j:
	if t|(base.B2i32(j <= d)|x) != 0 {
		c = j
		e = u
		v = y
		i = z
		goto c
	}
	a7 = j - 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a7))))
	switch b0 - 32 {
	case 0, 6:
		goto Z
	default:
		c = j
		e = u
		v = y
		i = z
		goto c
	}
q:
	a6 = 1
	if a5 == 2 {
		j = ad
		u = ae
		y = af
		z = a6
		goto j
	}
	c = ad
	e = ae
	v = af
	i = a6
	goto c
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = I
	ae = J
	af = K
	a5 = bZ
	goto q
r:
	P = 2
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bX != P {
		c = L
		e = N
		v = O
		i = P
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY != 0 {
		c = L
		e = N
		v = O
		i = P
		goto c
	}
	j = L
	u = N
	y = O
	z = P
	goto j
n:
	switch ac {
	case 0:
		j = I
		u = J
		y = K
		z = ac
		goto j
	case 1:
		goto aa
	case 2:
		L = I
		N = J
		O = K
		goto r
	default:
		goto M
	}
J:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	I = f
	J = H
	K = w
	ac = bS
	goto n
s:
	L = f
	N = H
	O = 0
	goto r
g:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	a4 = f - (d + ab)
	p = a4 + ab
	q = a4
	r = a3
	goto b
L:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bV != 3 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW != 1 {
		goto s
	}
	goto g
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a2 == 3 {
		goto g
	}
	ad = f
	ae = H
	af = 0
	a5 = a2
	goto q
Z:
	switch u&255 - 32 {
	case 0, 6:
		c = j
		e = u
		v = y
		i = z
		goto c
	default:
	}
	A = a7
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch b1 - 32 {
	case 0, 6:
		goto ac
	default:
		a8 = A
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	a9 = 1
	p = j - d
	q = a8 - d + a9
	r = a9
	goto b
ae:
	a8 = d - 1
	goto ad
ac:
	if d < A {
		A = A - 1
		goto ab
	}
	goto ae
d:
	if v != 0 {
		goto t
	}
	bh = base.B2i32(e&255 == 49)
	if base.B2i32(bh == 0)&base.B2i32(c-d != h) != 0 {
		goto t
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	cg = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if cg <= aB {
		bu = aP
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = b5 + base.I32_wrap_i64(aB)<<4
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aC = aB + 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = aC
	ch = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if aC < ch {
		goto af
	}
	C = h
ag:
	if Q == 0 {
		goto ah
	}
	switch i - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		goto f
	}
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b4 != X {
		goto d
	}
	goto p
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b2 != X {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b3 != aN {
		goto d
	}
	goto p
a:
	br = 0
	an = l
	ao = g
	ap = n
	aq = o
	ar = br
	as = br
	goto i
k:
	l = Q + c - 1
	n = am
	o = C
	goto a
ah:
	an = c - 1
	ao = g
	ap = 0
	aq = C
	ar = t
	as = x
	goto i
t:
	D = 0
	bo = 255
	al = e & bo
	if base.B2i32(uint32(al) < 16)|(base.B2i32(al == 32)|base.B2i32(al == bo)) != 0 {
		l = c
		n = D
		o = h
		goto a
	}
	bp = int32(uint32(e&240) >> 4)
	switch i - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
l:
	bq = 0
	S = c
	at = e
	au = c - d
	av = D
	aw = h
	ax = bq
	ay = bq
	goto h
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+base.I32_wrap_i64(aC)<<4)+8))
	C = b7
	goto ag
u:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	bn = c - ca
	p = bn + Q
	q = bn
	r = bm
	goto b
am:
	if aj != 3 {
		am = R
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b9 != 1 {
		am = R
		goto k
	}
	goto u
v:
	if bk == 3 {
		goto u
	}
	am = bl
	goto k
an:
	if i == 2 {
		goto am
	}
	bk = aj
	bl = R
	goto v
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bj == ai {
		goto f
	}
	ak = 0
	if bh == ak {
		l = c
		n = ak
		o = C
		goto a
	}
	bk = bj
	bl = ak
	goto v
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ai == aj {
		goto ao
	}
ap:
	R = 0
	if e&255 == 49 {
		goto an
	}
	l = c
	n = R
	o = C
	goto a
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b8 == bi {
		goto f
	}
	goto ap
al:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cc != bp {
		l = c
		n = D
		o = h
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cd != e&15 {
		l = c
		n = D
		o = h
		goto a
	}
	goto l
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cb != bp {
		l = c
		n = D
		o = h
		goto a
	}
	goto l
	goto l
}
func Fn9960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cg, b, ch, ci, cj, J, C, ck, aO, aP, aQ, cl, aR, cm, cn, co int32
	var aS, aa, aT, ao, aU, aV, cp, aW, cq, cr, aX, cs, ct, cu, cv, aY int32
	var ap, aZ, a0, cw, a1, cx, cy, a2, a3, cz, cA, K, cB, cC, ab, aq int32
	var a4, cD, cE, cF, L, a5, cG, d, a6, cH, g, cI, j, a7, cJ, a8 int32
	var a9, ba, bb, cK, ac, cL, cM, bc, cN, ar, D, cO, bd, as, cP, cQ int32
	var cR, N, cS, cT, cU, be, cV, at, q, cW, bf, ad, cX, cY, cZ, bg int32
	var c0, au, r, c1, bh, ae, c2, c3, c4, bi, c5, E, c6, c7, c8, c9 int32
	var bj, da, av, n, db, bk, O, dc, dd, de, df, dg, s, dh, di, dj int32
	var dk, dl, P, t, aw, dm, dn, bl, do, bm, dp, bn, dq, dr, bo, ax int32
	var bp, bq, ds, br, dt, du, bs, bt, dv, dw, Q, dx, dy, af, ay, bu int32
	var dz, dA, dB, R, bv, dC, e, bw, dD, h, dE, k, bx, dF, by, bz int32
	var bA, bB, dG, ag, dH, dI, bC, dJ, az, F, dK, bD, aA, dL, dM, dN int32
	var S, dO, dP, dQ, bE, dR, aB, u, dS, bF, ah, dT, dU, dV, bG, dW int32
	var aC, v, dX, bH, ai, dY, dZ, d0, bI, d1, G, d2, d3, d4, d5, bJ int32
	var d6, aD, o, d7, bK, T, d8, d9, ea, eb, ec, w, ed, ee, ef, eg int32
	var eh, U, x, aE, ei, ej, bL, ek, bM, el, bN, em, en, bO, aF, bP int32
	var bQ, eo, bR, ep, eq, bS, bT, er, es, V, et, eu, aj, aG, bU, ev int32
	var ew, ex, W, bV, ey, f, bW, ez, i, eA, l, bX, eB, bY, bZ, b0 int32
	var b1, eC, ak, eD, eE, b2, eF, aH, H, eG, b3, aI, eH, eI, eJ, X int32
	var eK, eL, eM, b4, eN, aJ, y, eO, b5, al, eP, eQ, eR, b6, eS, aK int32
	var z, eT, b7, am, eU, eV, eW, b8, eX, I, eY, eZ, e0, e1, b9, e2 int32
	var aL, p, e3, ca, Y, e4, e5, e6, e7, e8, A, e9, fa, fb, fc, fd int32
	var Z, B, aM, fe, ff, cb, fg, cc, fh, cd, fi, an, fj, fk, aN, fl int32
	var ce, cf, fm int32
	cg = m.G0
	b = cg - 112
	m.G0 = b
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+40))
	m.StepsLeft = c - 1
	m.T0[ci].(func(*base.Module, int32, int32, int32))(m, b+92, l2, l4)
	a = m.M
	c = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cj {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ck < J {
		goto au
	}
	aS = J
av:
	if aS <= 0 {
		goto a
	}
	aa = 0
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT != 0 {
		goto ax
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aa<<2)))
	aX = cr
ay:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aX
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+40))
	m.StepsLeft = c - 1
	m.T0[ct].(func(*base.Module, int32, int32, int32))(m, b+76, l2, l4)
	a = m.M
	c = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cu {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cv != 3 {
		goto az
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY != 0 {
		goto aA
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a2 = cy
aB:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	m.StepsLeft = c - 1
	K = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+108, l4)
	a = m.M
	c = m.StepsLeft
	cB = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if K == a3 {
		goto aC
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if -1 <= ab {
		goto aD
	}
aE:
	cF = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	cG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cG {
		aw = 5
		goto S
	}
	d = b + 12
	a6 = 0
	cH = m.G0
	g = cH + -64
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if j < a6 {
		goto aF
	}
	a7 = j >> 5
aG:
	switch a7 - 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	default:
	}
b:
	P = -1
t:
	t = P
h:
	if 0 <= t {
		aw = t
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aw = 5
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dm&4 == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = dn - 4
	do = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = do - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = dp - 4
	if bn == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, bn)
	a = m.M
	c = m.StepsLeft
F:
	dq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dq {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 2 <= dr {
		goto aM
	}
aN:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	m.StepsLeft = c - 1
	Q = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+108, l4)
	a = m.M
	c = m.StepsLeft
	dx = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if Q == bt {
		goto aO
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if -1 <= af {
		goto aP
	}
aQ:
	dB = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dB)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	dC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dC {
		aE = 5
		goto U
	}
	e = b + 12
	bw = 0
	dD = m.G0
	h = dD + -64
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < bw {
		goto aR
	}
	bx = k >> 5
aS:
	switch bx - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	default:
	}
c:
	U = -1
u:
	x = U
i:
	if 0 <= x {
		aE = x
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aE = 5
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ei&4 == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = ej - 4
	ek = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = ek - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto G
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = el - 4
	if bN == 25542640 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn1062(m, bN)
	a = m.M
	c = m.StepsLeft
G:
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < em {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 3 <= en {
		goto aY
	}
aZ:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	er = *(*int32)(unsafe.Add(a, uint32(l2)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+16))
	m.StepsLeft = c - 1
	V = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+108, l4)
	a = m.M
	c = m.StepsLeft
	et = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(et)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if V == bT {
		goto a0
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if -1 <= aj {
		goto a1
	}
a2:
	ex = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ex)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	ey = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ey {
		aM = 5
		goto W
	}
	f = b + 12
	bW = 0
	ez = m.G0
	i = ez + -64
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if l < bW {
		goto a3
	}
	bX = l >> 5
a4:
	switch bX - 1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	default:
	}
d:
	Z = -1
v:
	B = Z
j:
	if 0 <= B {
		aM = B
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aM = 5
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if fe&4 == 0 {
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cb = ff - 4
	fg = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fg - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto H
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cd = fh - 4
	if cd == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, cd)
	a = m.M
	c = m.StepsLeft
H:
	fi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fi {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(an)))
	fk = *(*int32)(unsafe.Add(a, uint32(an)+48))
	aN = fj + fk*12
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aN))) = aw
	fl = *(*int32)(unsafe.Add(a, uint32(an)+48))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(an)+48)) = fl + ce
	cf = aa + ce
	fm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cf < fm {
		aa = cf
		goto aw
	}
a:
	m.G0 = b + 112
	m.StepsLeft = c
	return
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
au:
	if J <= 0 {
		goto X
	}
	aO = J * 12
	if aO == 0 {
		goto ba
	}
	m.StepsLeft = c - 1
	aP = Fn1061(m, aO)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto X
	}
	aQ = aP
bb:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cl == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR == 25542640 {
		goto Y
	}
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
Y:
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cn {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aS = co
	goto av
ba:
	aQ = 25542640
	goto bb
ax:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aT+aa<<1))))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	if aV <= ao {
		goto bc
	}
	aW = ao
bd:
	aX = aW | 1610612736
	goto ay
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	aW = cp + (ao - aV)
	goto bd
az:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	goto a
aA:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if a0 <= ap {
		goto be
	}
	a1 = ap
bf:
	a2 = a1 | 1610612736
	goto aB
be:
	cw = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	a1 = cw + (ap - a0)
	goto bf
aC:
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cC)
	goto R
Z:
	if L <= 1023 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	a5 = 65512
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 1
	goto R
aD:
	if ab == -1 {
		goto bi
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(K+ab<<1))))
	if cE == 0 {
		L = ab
		goto Z
	}
	goto aE
bi:
	aq = 0
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = aq + 2
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aq+K))))
	if cD != 0 {
		aq = a4
		goto bj
	}
	L = (a4 - 2) >> 1
	goto Z
bg:
	a5 = L<<5 | 8
	goto bh
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25905956
	t = 4
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25905932
	t = 1
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25905920
	t = 6
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25905926
	if D == 2 {
		P = 7
		goto t
	}
	goto b
aL:
	if j&1 != 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j&2 != 0 {
		goto bk
	}
	s = dg
bl:
	if s == 25905976 {
		goto ad
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if dh != 111 {
		goto k
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if di != 116 {
		goto k
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if dj != 104 {
		goto k
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if dk != 101 {
		goto k
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	if dl == 114 {
		goto ad
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 25905976
	goto b
aK:
	if j&1 != 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j&2 != 0 {
		goto bm
	}
	E = c5
bn:
	if E == 25905956 {
		goto aa
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c6 != 109 {
		goto x
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if c7 != 97 {
		goto x
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if c8 != 110 {
		goto x
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if c9 == 121 {
		goto aa
	}
x:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 25905956
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bj&1 != 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = base.I32_extend16_s(bj)
	if av < 0 {
		goto bo
	}
	n = av >> 5
bp:
	if n <= 0 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if av&2 != 0 {
		goto bq
	}
	bk = db
br:
	O = n>>31&n<<1 + bk
	if O == 25905966 {
		goto e
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if dc != 122 {
		goto y
	}
	if uint32(n) < 2 {
		goto e
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	if dd != 101 {
		goto y
	}
	if n == 2 {
		goto e
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if de != 114 {
		goto y
	}
	if uint32(n) < 4 {
		goto e
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if df == 111 {
		goto e
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 25905966
	goto b
aJ:
	if j&1 != 0 {
		goto I
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j&2 != 0 {
		goto bs
	}
	N = cR
bt:
	if N == 25905932 {
		goto ab
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cS != 111 {
		goto I
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if cT != 110 {
		goto I
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if cU == 101 {
		goto ab
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25905932
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if be&1 != 0 {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = base.I32_extend16_s(be)
	if at < 0 {
		goto bu
	}
	q = at >> 5
bv:
	if q <= 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if at&2 != 0 {
		goto bw
	}
	bf = cW
bx:
	ad = q>>31&q<<1 + bf
	if ad == 25905940 {
		goto l
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if cX != 116 {
		goto J
	}
	if uint32(q) < 2 {
		goto l
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	if cY != 119 {
		goto J
	}
	if q == 2 {
		goto l
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	if cZ == 111 {
		goto l
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 25905940
by:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bg&1 != 0 {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = base.I32_extend16_s(bg)
	if au < 0 {
		goto bz
	}
	r = au >> 5
bA:
	if r <= 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if au&2 != 0 {
		goto bB
	}
	bh = c1
bC:
	ae = r>>31&r<<1 + bh
	if ae == 25905948 {
		goto m
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if c2 != 102 {
		goto K
	}
	if uint32(r) < 2 {
		goto m
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if c3 != 101 {
		goto K
	}
	if r == 2 {
		goto m
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	if c4 == 119 {
		goto m
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25905948
	goto b
aI:
	if j&1 != 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j&2 != 0 {
		goto bD
	}
	ac = cK
bE:
	if ac == 25905920 {
		goto ac
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if cL != 61 {
		goto ae
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if cM == 48 {
		goto ac
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 25905920
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bc&1 != 0 {
		goto af
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = base.I32_extend16_s(bc)
	if ar < 0 {
		goto bF
	}
	D = ar >> 5
bG:
	if D <= 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar&2 != 0 {
		goto bH
	}
	bd = cO
bI:
	as = D>>31&D<<1 + bd
	if as == 25905926 {
		goto w
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if cP != 61 {
		goto af
	}
	if uint32(D) < 2 {
		goto w
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if cQ == 49 {
		goto w
	}
af:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25905926
	goto b
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j&2 != 0 {
		goto bJ
	}
	a8 = cJ
bK:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if a9 == 49 {
		goto bL
	}
	ba = -1
bM:
	if a9 == 48 {
		goto bN
	}
	bb = ba
bO:
	t = bb
	goto h
aF:
	a7 = cI
	goto aG
bJ:
	a8 = b + 18
	goto bK
bL:
	ba = 7
	goto bM
bN:
	bb = 6
	goto bO
bD:
	ac = b + 18
	goto bE
bF:
	D = cN
	goto bG
bH:
	bd = b + 18
	goto bI
bs:
	N = b + 18
	goto bt
l:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 25905940
	if q == 3 {
		P = 2
		goto t
	}
	goto by
bu:
	q = cV
	goto bv
bw:
	bf = b + 18
	goto bx
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 25905948
	bi = 3
	if r != bi {
		goto b
	}
	P = bi
	goto t
bz:
	r = c0
	goto bA
bB:
	bh = b + 18
	goto bC
bm:
	E = b + 18
	goto bn
e:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 25905966
	if n != 4 {
		goto b
	}
	P = a6
	goto t
bo:
	n = da
	goto bp
bq:
	bk = b + 18
	goto br
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25905976
	t = 5
	goto h
bk:
	s = b + 18
	goto bl
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo != 0 {
		goto bP
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bs = du
bQ:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bs
	goto aN
bP:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	if bq <= ax {
		goto bR
	}
	br = ax
bS:
	bs = br | 1610612736
	goto bQ
bR:
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	br = ds + (ax - bq)
	goto bS
aO:
	dy = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dy)
	goto T
ag:
	if R <= 1023 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	bv = 65512
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R + 1
	goto T
aP:
	if af == -1 {
		goto bV
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(Q+af<<1))))
	if dA == 0 {
		R = af
		goto ag
	}
	goto aQ
bV:
	ay = 0
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = ay + 2
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ay+Q))))
	if dz != 0 {
		ay = bu
		goto bW
	}
	R = (bu - 2) >> 1
	goto ag
bT:
	bv = R<<5 | 8
	goto bU
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25905956
	x = 4
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25905932
	x = 1
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25905920
	x = 6
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25905926
	if F == 2 {
		U = 7
		goto u
	}
	goto c
aX:
	if k&1 != 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto bX
	}
	w = ec
bY:
	if w == 25905976 {
		goto ak
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ed != 111 {
		goto n
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if ee != 116 {
		goto n
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if ef != 104 {
		goto n
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	if eg != 101 {
		goto n
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	if eh == 114 {
		goto ak
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 25905976
	goto c
aW:
	if k&1 != 0 {
		goto A
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto bZ
	}
	G = d1
b0:
	if G == 25905956 {
		goto ah
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if d2 != 109 {
		goto A
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if d3 != 97 {
		goto A
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if d4 != 110 {
		goto A
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if d5 == 121 {
		goto ah
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 25905956
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bJ&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = base.I32_extend16_s(bJ)
	if aD < 0 {
		goto b1
	}
	o = aD >> 5
b2:
	if o <= 0 {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD&2 != 0 {
		goto b3
	}
	bK = d7
b4:
	T = o>>31&o<<1 + bK
	if T == 25905966 {
		goto f
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if d8 != 122 {
		goto B
	}
	if uint32(o) < 2 {
		goto f
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if d9 != 101 {
		goto B
	}
	if o == 2 {
		goto f
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if ea != 114 {
		goto B
	}
	if uint32(o) < 4 {
		goto f
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if eb == 111 {
		goto f
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 25905966
	goto c
aV:
	if k&1 != 0 {
		goto L
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto b5
	}
	S = dN
b6:
	if S == 25905932 {
		goto ai
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dO != 111 {
		goto L
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if dP != 110 {
		goto L
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if dQ == 101 {
		goto ai
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25905932
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bE&1 != 0 {
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = base.I32_extend16_s(bE)
	if aB < 0 {
		goto b7
	}
	u = aB >> 5
b8:
	if u <= 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aB&2 != 0 {
		goto b9
	}
	bF = dS
ca:
	ah = u>>31&u<<1 + bF
	if ah == 25905940 {
		goto o
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if dT != 116 {
		goto M
	}
	if uint32(u) < 2 {
		goto o
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if dU != 119 {
		goto M
	}
	if u == 2 {
		goto o
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	if dV == 111 {
		goto o
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 25905940
cb:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bG&1 != 0 {
		goto N
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = base.I32_extend16_s(bG)
	if aC < 0 {
		goto cc
	}
	v = aC >> 5
cd:
	if v <= 0 {
		goto p
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aC&2 != 0 {
		goto ce
	}
	bH = dX
cf:
	ai = v>>31&v<<1 + bH
	if ai == 25905948 {
		goto p
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if dY != 102 {
		goto N
	}
	if uint32(v) < 2 {
		goto p
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	if dZ != 101 {
		goto N
	}
	if v == 2 {
		goto p
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if d0 == 119 {
		goto p
	}
N:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25905948
	goto c
aU:
	if k&1 != 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto cg
	}
	ag = dG
ch:
	if ag == 25905920 {
		goto aj
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dH != 61 {
		goto al
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	if dI == 48 {
		goto aj
	}
al:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25905920
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bC&1 != 0 {
		goto am
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = base.I32_extend16_s(bC)
	if az < 0 {
		goto ci
	}
	F = az >> 5
cj:
	if F <= 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if az&2 != 0 {
		goto ck
	}
	bD = dK
cl:
	aA = F>>31&F<<1 + bD
	if aA == 25905926 {
		goto z
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if dL != 61 {
		goto am
	}
	if uint32(F) < 2 {
		goto z
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	if dM == 49 {
		goto z
	}
am:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25905926
	goto c
aT:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto cm
	}
	by = dF
cn:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if bz == 49 {
		goto co
	}
	bA = -1
cp:
	if bz == 48 {
		goto cq
	}
	bB = bA
cr:
	x = bB
	goto i
aR:
	bx = dE
	goto aS
cm:
	by = b + 18
	goto cn
co:
	bA = 7
	goto cp
cq:
	bB = 6
	goto cr
cg:
	ag = b + 18
	goto ch
ci:
	F = dJ
	goto cj
ck:
	bD = b + 18
	goto cl
b5:
	S = b + 18
	goto b6
o:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 25905940
	if u == 3 {
		U = 2
		goto u
	}
	goto cb
b7:
	u = dR
	goto b8
b9:
	bF = b + 18
	goto ca
p:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 25905948
	bI = 3
	if v != bI {
		goto c
	}
	U = bI
	goto u
cc:
	v = dW
	goto cd
ce:
	bH = b + 18
	goto cf
bZ:
	G = b + 18
	goto b0
f:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 25905966
	if o != 4 {
		goto c
	}
	U = bw
	goto u
b1:
	o = d6
	goto b2
b3:
	bK = b + 18
	goto b4
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 25905976
	x = 5
	goto i
bX:
	w = b + 18
	goto bY
aY:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bO != 0 {
		goto cs
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	bS = eq
ct:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bS
	goto aZ
cs:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	if bQ <= aF {
		goto cu
	}
	bR = aF
cv:
	bS = bR | 1610612736
	goto ct
cu:
	eo = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	bR = eo + (aF - bQ)
	goto cv
a0:
	eu = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eu)
	goto V
an:
	if W <= 1023 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	bV = 65512
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W + 1
	goto V
a1:
	if aj == -1 {
		goto cy
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(V+aj<<1))))
	if ew == 0 {
		W = aj
		goto an
	}
	goto a2
cy:
	aG = 0
cz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bU = aG + 2
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(aG+V))))
	if ev != 0 {
		aG = bU
		goto cz
	}
	W = (bU - 2) >> 1
	goto an
cw:
	bV = W<<5 | 8
	goto cx
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 25905956
	B = 4
	goto j
ap:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25905932
	B = 1
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25905920
	B = 6
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25905926
	if H == 2 {
		Z = 7
		goto v
	}
	goto d
a9:
	if l&1 != 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto cA
	}
	A = e8
cB:
	if A == 25905976 {
		goto ar
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if e9 != 111 {
		goto q
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	if fa != 116 {
		goto q
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if fb != 104 {
		goto q
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if fc != 101 {
		goto q
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	if fd == 114 {
		goto ar
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 25905976
	goto d
a8:
	if l&1 != 0 {
		goto D
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto cC
	}
	I = eX
cD:
	if I == 25905956 {
		goto ao
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if eY != 109 {
		goto D
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	if eZ != 97 {
		goto D
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if e0 != 110 {
		goto D
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if e1 == 121 {
		goto ao
	}
D:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 25905956
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if b9&1 != 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = base.I32_extend16_s(b9)
	if aL < 0 {
		goto cE
	}
	p = aL >> 5
cF:
	if p <= 0 {
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aL&2 != 0 {
		goto cG
	}
	ca = e3
cH:
	Y = p>>31&p<<1 + ca
	if Y == 25905966 {
		goto g
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if e4 != 122 {
		goto E
	}
	if uint32(p) < 2 {
		goto g
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if e5 != 101 {
		goto E
	}
	if p == 2 {
		goto g
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if e6 != 114 {
		goto E
	}
	if uint32(p) < 4 {
		goto g
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if e7 == 111 {
		goto g
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 25905966
	goto d
a7:
	if l&1 != 0 {
		goto O
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto cI
	}
	X = eJ
cJ:
	if X == 25905932 {
		goto ap
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if eK != 111 {
		goto O
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if eL != 110 {
		goto O
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if eM == 101 {
		goto ap
	}
O:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 25905932
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if b4&1 != 0 {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = base.I32_extend16_s(b4)
	if aJ < 0 {
		goto cK
	}
	y = aJ >> 5
cL:
	if y <= 0 {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ&2 != 0 {
		goto cM
	}
	b5 = eO
cN:
	al = y>>31&y<<1 + b5
	if al == 25905940 {
		goto r
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if eP != 116 {
		goto P
	}
	if uint32(y) < 2 {
		goto r
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if eQ != 119 {
		goto P
	}
	if y == 2 {
		goto r
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if eR == 111 {
		goto r
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 25905940
cO:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if b6&1 != 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = base.I32_extend16_s(b6)
	if aK < 0 {
		goto cP
	}
	z = aK >> 5
cQ:
	if z <= 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aK&2 != 0 {
		goto cR
	}
	b7 = eT
cS:
	am = z>>31&z<<1 + b7
	if am == 25905948 {
		goto s
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if eU != 102 {
		goto Q
	}
	if uint32(z) < 2 {
		goto s
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	if eV != 101 {
		goto Q
	}
	if z == 2 {
		goto s
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if eW == 119 {
		goto s
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25905948
	goto d
a6:
	if l&1 != 0 {
		goto as
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto cT
	}
	ak = eC
cU:
	if ak == 25905920 {
		goto aq
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if eD != 61 {
		goto as
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	if eE == 48 {
		goto aq
	}
as:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25905920
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if b2&1 != 0 {
		goto at
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = base.I32_extend16_s(b2)
	if aH < 0 {
		goto cV
	}
	H = aH >> 5
cW:
	if H <= 0 {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aH&2 != 0 {
		goto cX
	}
	b3 = eG
cY:
	aI = H>>31&H<<1 + b3
	if aI == 25905926 {
		goto C
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if eH != 61 {
		goto at
	}
	if uint32(H) < 2 {
		goto C
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+2)))
	if eI == 49 {
		goto C
	}
at:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25905926
	goto d
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l&2 != 0 {
		goto cZ
	}
	bY = eB
c0:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if bZ == 49 {
		goto c1
	}
	b0 = -1
c2:
	if bZ == 48 {
		goto c3
	}
	b1 = b0
c4:
	B = b1
	goto j
a3:
	bX = eA
	goto a4
cZ:
	bY = b + 18
	goto c0
c1:
	b0 = 7
	goto c2
c3:
	b1 = 6
	goto c4
cT:
	ak = b + 18
	goto cU
cV:
	H = eF
	goto cW
cX:
	b3 = b + 18
	goto cY
cI:
	X = b + 18
	goto cJ
r:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 25905940
	if y == 3 {
		Z = 2
		goto v
	}
	goto cO
cK:
	y = eN
	goto cL
cM:
	b5 = b + 18
	goto cN
s:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25905948
	b8 = 3
	if z != b8 {
		goto d
	}
	Z = b8
	goto v
cP:
	z = eS
	goto cQ
cR:
	b7 = b + 18
	goto cS
cC:
	I = b + 18
	goto cD
g:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 25905966
	if p != 4 {
		goto d
	}
	Z = bW
	goto v
cE:
	p = e2
	goto cF
cG:
	ca = b + 18
	goto cH
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 25905976
	B = 5
	goto j
cA:
	A = b + 18
	goto cB
}
func Fn10856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var i, z, a8, a9, H, ab, ac, I, ad, ba, J, bb, K, ae, L, af int32
	var bc, bd, N, O, ag, P, ah, be, bf, ai, s, p, t, Q, aj, ak int32
	var q, al, am, an, ao, ap, bg, A, u, e, bh, v, w, bi, x, bj int32
	var y, bk, aq, bl, B, bm, bn, bo, bp, ar, bq, C, br, bs, bt, bu int32
	var as, bv, D, bw, bx, by, bz, at, bA, E, bB, bC, bD, bE, au, av int32
	var aw, ax, r, ay, az, aA, aB, bF, bG, bH, bI, bJ, aC, b, c, d int32
	var bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP, aI, bQ, aJ, bR, aK int32
	var bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX, aQ, bY, aR, bZ, aS int32
	var b0, aT, b1, aU, b2, aV, b3, R, S, F, T, f, aW, b4, k, j int32
	var b5, g, aX, b6, b7, aY, b8, b9, aZ, ca, cb, a0, cc, cd, a1, ce int32
	var cf, a2, cg, ch, a3, a4, ci, cj, a5, a6, U, G, l, n, ck, cl int32
	var V, cm, a7, cn, W, co, cp, X, cq, cr, Y, cs, ct, Z, cu, cv int32
	var aa, cw, cx, o int32
	i = 0
	if l1 == i {
		m.StepsLeft = h
		return 0
	}
	z = l0 ^ -1
	if 23 <= uint32(l2) {
		if l1&3 == 0 {
			s = z
			p = l1
			t = l2
		} else {
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			a9 = *(*int32)(unsafe.Add(a, uint32((a8^z)&255<<2)+uint32(_consts[96])))
			H = a9 ^ int32(uint32(z)>>8)
			ab = 1
			ac = l2 - ab
			I = 0
			ad = l1 + ab
			if base.B2i32(ac == I)|base.B2i32(ad&3 == I) == I {
				ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				J = 2
				bb = *(*int32)(unsafe.Add(a, uint32((ba^H)&255<<(uint(J)%32))+uint32(_consts[96])))
				K = bb ^ int32(uint32(H)>>8)
				ae = l2 - J
				L = 0
				af = l1 + J
				if base.B2i32(ae == L)|base.B2i32(af&3 == L) == L {
					bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[96])))
					N = bd ^ int32(uint32(K)>>8)
					O = 3
					ag = l2 - O
					P = 0
					ah = l1 + O
					if base.B2i32(ag == P)|base.B2i32(ah&O == P) == P {
						be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
						bf = *(*int32)(unsafe.Add(a, uint32((be^N)&255<<2)+uint32(_consts[96])))
						ai = 4
						s = bf ^ int32(uint32(N)>>8)
						p = l1 + ai
						t = l2 - ai
					} else {
						s = N
						p = ah
						t = ag
					}
				} else {
					s = K
					p = af
					t = ae
				}
			} else {
				s = H
				p = ad
				t = ac
			}
		}
		Q = base.I32_div_u_s(t, int32(20))
		aj = Q - 1
		if aj != 0 {
			ak = s
			q = p
			al = aj
			am = i
			an = i
			ao = i
			ap = i
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				bg = *(*int32)(unsafe.Add(a, uint32(q)))
				A = bg ^ ak
				u = 6
				e = 1020
				bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[97])))
				v = 255
				w = 2
				bi = *(*int32)(unsafe.Add(a, uint32(A&v<<(uint(w)%32))+uint32(_consts[98])))
				x = 14
				bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(x)%32))&e)+uint32(_consts[99])))
				y = 22
				bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(y)%32))&e)+uint32(_consts[100])))
				aq = bh ^ bi ^ bj ^ bk
				bl = *(*int32)(unsafe.Add(a, uint32(q+16)))
				B = bl ^ am
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[97])))
				bn = *(*int32)(unsafe.Add(a, uint32(B&v<<(uint(w)%32))+uint32(_consts[98])))
				bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(x)%32))&e)+uint32(_consts[99])))
				bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&e)+uint32(_consts[100])))
				ar = bm ^ bn ^ bo ^ bp
				bq = *(*int32)(unsafe.Add(a, uint32(q+12)))
				C = bq ^ an
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[97])))
				bs = *(*int32)(unsafe.Add(a, uint32(C&v<<(uint(w)%32))+uint32(_consts[98])))
				bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[99])))
				bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[100])))
				as = br ^ bs ^ bt ^ bu
				bv = *(*int32)(unsafe.Add(a, uint32(q+8)))
				D = bv ^ ao
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[97])))
				bx = *(*int32)(unsafe.Add(a, uint32(D&v<<(uint(w)%32))+uint32(_consts[98])))
				by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[99])))
				bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[100])))
				at = bw ^ bx ^ by ^ bz
				bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
				E = bA ^ ap
				bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[97])))
				bC = *(*int32)(unsafe.Add(a, uint32(E&v<<(uint(w)%32))+uint32(_consts[98])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[99])))
				bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[100])))
				au = bB ^ bC ^ bD ^ bE
				av = al - 1
				if av != 0 {
					ak = aq
					q = q + 20
					al = av
					am = ar
					an = as
					ao = at
					ap = au
					continue
				}
				break
				break
			}
			aw = 20
			ax = aq
			r = p + Q*aw - aw
			ay = ar
			az = as
			aA = at
			aB = au
		} else {
			ax = s
			r = p
			ay = i
			az = i
			aA = i
			aB = i
		}
		bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
		bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
		bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
		bI = *(*int32)(unsafe.Add(a, uint32(r)+4))
		bJ = *(*int32)(unsafe.Add(a, uint32(r)))
		aC = bJ ^ ax
		b = 8
		c = 255
		d = 2
		bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[96])))
		aD = int32(uint32(aC)>>(uint(b)%32)) ^ bK
		bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[96])))
		aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
		bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[96])))
		aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
		bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[96])))
		aG = bI ^ (bN ^ aB) ^ int32(uint32(aF)>>(uint(b)%32))
		bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[96])))
		aH = int32(uint32(aG)>>(uint(b)%32)) ^ bO
		bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[96])))
		aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
		bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[96])))
		aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
		bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[96])))
		aK = bH ^ (bR ^ aA) ^ int32(uint32(aJ)>>(uint(b)%32))
		bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[96])))
		aL = int32(uint32(aK)>>(uint(b)%32)) ^ bS
		bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[96])))
		aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
		bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[96])))
		aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
		bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[96])))
		aO = bG ^ (bV ^ az) ^ int32(uint32(aN)>>(uint(b)%32))
		bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[96])))
		aP = int32(uint32(aO)>>(uint(b)%32)) ^ bW
		bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[96])))
		aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
		bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[96])))
		aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
		bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[96])))
		aS = bF ^ (bZ ^ ay) ^ int32(uint32(aR)>>(uint(b)%32))
		b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[96])))
		aT = int32(uint32(aS)>>(uint(b)%32)) ^ b0
		b1 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[96])))
		aU = int32(uint32(aT)>>(uint(b)%32)) ^ b1
		b2 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[96])))
		aV = int32(uint32(aU)>>(uint(b)%32)) ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[96])))
		R = int32(uint32(aV)>>(uint(b)%32)) ^ b3
		S = r + 20
		F = Q*-20 + t
	} else {
		R = z
		S = l1
		F = l2
	}
	if 8 <= uint32(F) {
		T = R
		f = S
		aW = F
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			k = 255
			j = 2
			b5 = *(*int32)(unsafe.Add(a, uint32((b4^T)&k<<(uint(j)%32))+uint32(_consts[96])))
			g = 8
			aX = b5 ^ int32(uint32(T)>>(uint(g)%32))
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
			b7 = *(*int32)(unsafe.Add(a, uint32((b6^aX)&k<<(uint(j)%32))+uint32(_consts[96])))
			aY = int32(uint32(aX)>>(uint(g)%32)) ^ b7
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
			b9 = *(*int32)(unsafe.Add(a, uint32((b8^aY)&k<<(uint(j)%32))+uint32(_consts[96])))
			aZ = int32(uint32(aY)>>(uint(g)%32)) ^ b9
			ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
			cb = *(*int32)(unsafe.Add(a, uint32((ca^aZ)&k<<(uint(j)%32))+uint32(_consts[96])))
			a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cb
			cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
			cd = *(*int32)(unsafe.Add(a, uint32((cc^a0)&k<<(uint(j)%32))+uint32(_consts[96])))
			a1 = int32(uint32(a0)>>(uint(g)%32)) ^ cd
			ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
			cf = *(*int32)(unsafe.Add(a, uint32((ce^a1)&k<<(uint(j)%32))+uint32(_consts[96])))
			a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cf
			cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
			ch = *(*int32)(unsafe.Add(a, uint32((cg^a2)&k<<(uint(j)%32))+uint32(_consts[96])))
			a3 = int32(uint32(a2)>>(uint(g)%32)) ^ ch
			a4 = 7
			ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+a4))))
			cj = *(*int32)(unsafe.Add(a, uint32((ci^a3)&k<<(uint(j)%32))+uint32(_consts[96])))
			a5 = int32(uint32(a3)>>(uint(g)%32)) ^ cj
			a6 = f + g
			U = aW - g
			if uint32(a4) < uint32(U) {
				T = a5
				f = a6
				aW = U
				continue
			}
			break
			break
		}
		G = a5
		l = a6
		n = U
	} else {
		G = R
		l = S
		n = F
	}
	if n == 0 {
		o = G
	} else {
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		cl = *(*int32)(unsafe.Add(a, uint32((ck^G)&255<<2)+uint32(_consts[96])))
		V = cl ^ int32(uint32(G)>>8)
		if n == 1 {
			o = V
		} else {
			cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
			a7 = 2
			cn = *(*int32)(unsafe.Add(a, uint32((cm^V)&255<<(uint(a7)%32))+uint32(_consts[96])))
			W = cn ^ int32(uint32(V)>>8)
			if n == a7 {
				o = W
			} else {
				co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
				cp = *(*int32)(unsafe.Add(a, uint32((co^W)&255<<2)+uint32(_consts[96])))
				X = cp ^ int32(uint32(W)>>8)
				if n == 3 {
					o = X
				} else {
					cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
					cr = *(*int32)(unsafe.Add(a, uint32((cq^X)&255<<2)+uint32(_consts[96])))
					Y = cr ^ int32(uint32(X)>>8)
					if n == 4 {
						o = Y
					} else {
						cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
						ct = *(*int32)(unsafe.Add(a, uint32((cs^Y)&255<<2)+uint32(_consts[96])))
						Z = ct ^ int32(uint32(Y)>>8)
						if n == 5 {
							o = Z
						} else {
							cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
							cv = *(*int32)(unsafe.Add(a, uint32((cu^Z)&255<<2)+uint32(_consts[96])))
							aa = cv ^ int32(uint32(Z)>>8)
							if n == 6 {
								o = aa
							} else {
								cw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
								cx = *(*int32)(unsafe.Add(a, uint32((cw^aa)&255<<2)+uint32(_consts[96])))
								o = cx ^ int32(uint32(aa)>>8)
							}
						}
					}
				}
			}
		}
	}
	m.StepsLeft = h
	return o ^ -1
}
