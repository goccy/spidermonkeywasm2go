//go:build !arm64 && !amd64

package p92

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p91"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bC, c, ax, ay, az, i, aA, B, bD, J, bE, bF, Y, Z, bG int32
	var aa, bH, C, bI, s, y, aB, aC, ab, bJ, bK, z, bL, bM, bN, aD int32
	var bO, bP, ac, bQ, D, bR, k, bS, bT, bU, bV, bW, bX, E, aE, aF int32
	var K, bY, bZ, b0, ad, b1, aG, b2, d, t, L, b3, b4, aH, N, O int32
	var b5, b6, b7, P, b8, b9, e, ca, f, aI, cb, ae, aJ, cc, cd, ce int32
	var aK, cf, p, cg, aL, aM, F, ch, af, w, ag, ci, cj, aN, aO, ck int32
	var cl, cm, cn, co, cp, ah, aP, aQ, cq, l, cr, aR, ai, aS, cs, Q int32
	var aT, aU, ct, aV, aW, aX, aY, aZ, cu, cv, cw, a0, a1, a2, cx, R int32
	var cy, cz, a3, a4, cA, cB, u, cC, cD, aj, cE, g, ak, cF, al, a5 int32
	var am, cG, an, a6, a7, cH, cI, ao, q, a8, cJ, a9, cK, cL, cM, cN int32
	var cO, cP, j, ap, cQ, ba, cR, bb, bc, cS, cT, bd, be, cU, cV, x int32
	var n, bf, cW, cX, aq, h, S, cY, cZ, c0, ar, c1, A, c2, c3, bg int32
	var c4, c5, c6, c7, v, bh, c8, c9, bi, da, db, dc, dd, de, df, dg int32
	var dh, G, bj, bk, bl, bm, bn, T, di, as, U, dj, r, dk, dl, dm int32
	var dn, do, at, au, av, dp, bo, dq, dr, ds, bp, o, aw, bq, br, bs int32
	var dt, du int32
	var H, I, bt, dv, dw, dx, dy, dz, dA, dB, V, bu, bv, bw, dC, bx int64
	var by, W, bz, bA, bB int64
	_, _, _, _, _ = bI, bJ, bR, df, dA
	X = 0
	H = 0
	bC = m.G0
	c = bC - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	ax = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	ay = l0
	az = ax
	i = X
	I = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(ay) {
		goto g
	}
	aA = 16
	B = c + aA
	bD = m.G0
	J = bD - aA
	m.G0 = J
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(bF) <= uint32(bE) {
		Z = 0
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn33(m, B, J+8)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		Z = Y
		goto h
	}
	bt = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dv = int64(uint64(bt) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(dv)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = base.I32_wrap_i64(bt) & 7
	Z = Y
h:
	m.G0 = J + 16
	if Z == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch bG - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	k = c + 16
	bS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch bS {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	case 5:
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = bX
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	aE = E
x:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(aF) < uint32(aE) {
		goto y
	}
z:
	K = i
	V = I
f:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = bZ
	az = bY
	i = K
	I = V
	goto p
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = c + 32
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+43)))
	if b1 < 0 {
		goto B
	}
	aG = ad
C:
	b2 = m.G0
	d = b2 - 48
	m.G0 = d
	t = base.I32_wrap_i64(I)
	if t == 0 {
		W = H
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L == 0 {
		W = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b4
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d + 36
	N = d + 28
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	P = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = P
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+84)) = b9
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	ca = m.G0
	f = ca - 32
	m.G0 = f
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e + 12
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	if i < aI {
		goto D
	}
	if 97 <= uint32(i) {
		goto E
	}
F:
	aP = 16
	aQ = f + aP
	cq = m.G0
	l = cq - aP
	m.G0 = l
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cr != 0 {
		Q = 9
		goto j
	}
	aR = 1
	if uint32(i) <= uint32(aR) {
		goto G
	}
	ai = i
H:
	aS = (0-ai)&7 + ai
	if 103 < uint32(aS) {
		Q = 25
		goto j
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>3))+uint32(_consts[0]))))
	Q = cs
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	cx = Fn6082(m, e, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = cx
J:
	if R != 0 {
		goto K
	}
	a4 = 0
L:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+796))
	if cB != 0 {
		goto M
	}
N:
	m.G0 = l + 16
	u = a4
k:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj + 12
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cE
	if u == 0 {
		goto O
	}
	if i != 0 {
		goto P
	}
	as = u
Q:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = m.G0
	r = dj - 16
	m.G0 = r
	if as != 0 {
		goto R
	}
	bx = 0
S:
	m.G0 = r + 16
	by = bx
T:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	do = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+88))
	av = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = av
	if av != 0 {
		goto U
	}
	bo = 0
V:
	*(*int32)(unsafe.Add(a, uint32(at)+84)) = bo
	if au != 0 {
		goto W
	}
X:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	W = by
i:
	m.G0 = d + 48
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bp
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bz
	o = c + 4
	if base.B2i32(W == bz) == bp {
		goto Y
	}
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bq == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	bA = base.I64_extend_i32_u(bq) | base.I64_extend_i32_u(aw)<<32
ab:
	bB = bA
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if bs != 0 {
		goto ad
	}
ae:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ad)+11)))
	if dt < 0 {
		goto af
	}
ag:
	m.G0 = c + 48
	m.StepsLeft = b
	return bB
g:
	goto A
s:
	ac = 16
	bQ = m.G0
	D = bQ - ac
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	bR = Fn33(m, c+ac, D+8)
	a = m.M
	b = m.StepsLeft
	dz = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + ac
	K = base.I32_wrap_i64(dz)
	V = I
	goto f
r:
	s = c + 4
	y = c + 16
	m.StepsLeft = b - 1
	dx = Fn28(m, y)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = base.I32_wrap_i64(dx)
	if uint32(aB) < uint32(aC+ab) {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn609(m, s, aC, ab)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + ab
ai:
	z = c + 32
	bL = int32(*(*int8)(unsafe.Add(a, uint32(z)+11)))
	if bL < 0 {
		goto aj
	}
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
	dy = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(z))) = dy
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+11)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aD)
	bO = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	if bO < 0 {
		goto al
	}
am:
	K = i
	V = I
	goto f
q:
	aa = 16
	bH = m.G0
	C = bH - aa
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = b - 1
	bI = Fn33(m, c+aa, C+8)
	a = m.M
	b = m.StepsLeft
	dw = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + aa
	K = i
	V = dw
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	m.StepsLeft = b - 1
	bJ = Fn40(m, s, 8637602)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto am
w:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bW + 4
	goto e
v:
	m.StepsLeft = b - 1
	dB = Fn28(m, k)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bV + base.I32_wrap_i64(dB)
	goto e
u:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bU + 8
	goto e
t:
	m.StepsLeft = b - 1
	dA = Fn28(m, k)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = bT
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	goto z
B:
	aG = b0
	goto C
D:
	m.StepsLeft = b - 1
	Fn11038(m, e, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = X
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	ae = f + 28
	m.StepsLeft = b - 1
	Fn5282(m, f+20, e, i, 8637760)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+796))
	if ce != 0 {
		goto an
	}
ao:
	if aJ == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aJ
	goto F
an:
	aK = 0
	cf = m.G0
	p = cf - 16
	m.G0 = p
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+248))
	*(*int32)(unsafe.Add(a, uint32(aL)+248)) = aK
	if aM == aK {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	ch = *(*int32)(unsafe.Add(a, uint32(F)+1100))
	if 1 < ch {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+160))
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = af + 1
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+84))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1304)))
	if ci != 0 {
		ah = af
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if cj == 4 {
		ah = af
		goto m
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+1304)) = uint8(aN)
	aO = 12
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w + aO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cl, w, p+aO)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+1304)) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(F)+160))
	ah = cp - aN
m:
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = ah
l:
	m.G0 = p + 16
	goto ao
ap:
	u = 0
	goto k
G:
	ai = aR
	goto H
I:
	aU = 0
	ct = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aV = 4
	m.StepsLeft = b - 1
	aW = Fn5881(m, e, 25493816, ct, aT, aV, aU)
	a = m.M
	b = m.StepsLeft
	aX = e + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aW
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l + aV
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	if aW != 0 {
		goto aq
	}
	a0 = aU
	a1 = aY
	a2 = aX
ar:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	R = a0
	goto J
aq:
	aZ = 0
	m.StepsLeft = b - 1
	cu = Fn1633(m, e, (Q+2)&255, aZ, l+12, aZ)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = cu
	a1 = cw
	a2 = cv
	goto ar
K:
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	cz = Fn5318(m, R, e, cy, 0, i, 1)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		goto as
	}
	a3 = 0
at:
	a4 = a3
	goto L
as:
	a3 = R
	goto at
M:
	m.StepsLeft = b - 1
	Fn5496(m, l)
	a = m.M
	b = m.StepsLeft
	goto N
n:
	by = 0
	goto T
O:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 0
	ak = g + 1104
	cF = *(*int32)(unsafe.Add(a, uint32(g)+1104))
	if ak == cF {
		goto au
	}
av:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	am = g + 1128
	cG = *(*int32)(unsafe.Add(a, uint32(g)+1128))
	if am == cG {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	goto n
au:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	al = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1104)) = al + 3936
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+3940))
	*(*int32)(unsafe.Add(a, uint32(g)+1108)) = a5
	*(*int32)(unsafe.Add(a, uint32(a5))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+3940)) = ak
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1128)) = an + 3816
	a6 = *(*int32)(unsafe.Add(a, uint32(an)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1132)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+3820)) = am
	goto ax
P:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(a7)
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	if base.B2i32(uint32(ao) < 25493792)|base.B2i32(25494656 <= uint32(ao)) == a7 {
		goto ay
	}
	q = u
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if cJ&48 != 0 {
		goto aA
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cK != 25437567 {
		goto aB
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+672))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cM == cO {
		goto aC
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+9)))
	if cP != 0 {
		x = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if j == 0 {
		x = j
		goto b
	}
	ap = j & -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cQ != 0 {
		x = j
		goto b
	}
	ba = ap - -64
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(j)>>6)&16380-256)))))
	bb = int32(uint32(j) >> 3)
	if int32(uint32(cR)>>(uint(bb)%32))&1 != 0 {
		x = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if cS != 0 {
		goto aD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if cT == 1 {
		x = j
		goto b
	}
	bd = 1
	be = bb&131071 + bd
	cU = 0
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(be)>>3)&32764-256)))))
	if int32(uint32(cV)>>(uint(be)%32))&bd == cU {
		x = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, j)
	a = m.M
	b = m.StepsLeft
	x = j
b:
	n = x
d:
	if n != 0 {
		goto aE
	}
aF:
	bf = 0
	if n == bf {
		T = bf
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if base.B2i32(uint32(aq) < 25493792)|base.B2i32(25494656 <= uint32(aq)) != 0 {
		goto aG
	}
	h = n
	S = aq
aH:
	if base.B2i32(S == 25493816)|base.B2i32(S == 25494392)|base.B2i32(S == 25494104) == 0 {
		T = 1
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY-16))))
	c0 = int32(uint32(cZ)>>3) & 1
	*(*uint8)(unsafe.Add(a, uint32(d+14))) = uint8(c0)
	bu = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if bu&-4294967296 != -523986010112 {
		goto aI
	}
	ar = 0
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if c1 != 0 {
		goto c
	}
	A = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2-16))))
	if c3&8 != 0 {
		v = A
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if bv&-4294967296 == -515396075520 {
		v = A
		goto a
	}
	bg = base.I32_wrap_i64(bv)
	if bg == 0 {
		v = A
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(bg+40)))
	if base.B2i32(bw&8 == 0) == 0 {
		goto aK
	}
	if bw&16 == 0 {
		v = A
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if c4 != 0 {
		v = A
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if c5 != 0 {
		v = A
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if c6 != 0 {
		v = 1
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	v = base.B2i32(c7 != 0)
a:
	bh = v
aL:
	if bh != 0 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8-16))))
	if c9&8 == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	da = *(*int32)(unsafe.Add(a, uint32(bi)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != 25489056 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if dd == 0 {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(de)+8))))
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	G = *(*int32)(unsafe.Add(a, uint32(dh)))
	if base.B2i32(uint32(G) < 25493792)|base.B2i32(25494656 <= uint32(G)) != 0 {
		goto aM
	}
	bj = 25494368
	if uint32(G) < uint32(bj) {
		goto aN
	}
	bk = bj
aO:
	if uint32(G) < 25494080 {
		goto aP
	}
	bl = bk
aQ:
	bm = base.I32_div_s(G-bl, int32(24))
	if base.B2i32(14 < uint32(bm))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bm)%32))&1 == 0) != 0 {
		goto aR
	}
c:
	if ar != 0 {
		goto aS
	}
	bn = 1
aT:
	T = bn
o:
	if T == 0 {
		goto n
	}
	if i != 0 {
		goto aU
	}
aV:
	di = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = di
	goto Q
aG:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	h = u
	S = ao
	goto aH
aA:
	n = q
	goto d
aB:
	n = q
	goto d
aC:
	n = q
	goto d
aD:
	m.StepsLeft = b - 1
	Fn3537(m, j)
	a = m.M
	b = m.StepsLeft
	n = j
	goto d
aE:
	if q != n {
		q = n
		goto az
	}
	goto aF
aI:
	ar = base.I32_wrap_i64(bu)
	goto aJ
aK:
	bh = 1
	goto aL
aR:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto c
aN:
	bk = 25494080
	goto aO
aP:
	bl = 25493792
	goto aQ
aS:
	bn = ar
	goto aT
aU:
	base.MemoryCopy(m, T, aG, i)
	goto aV
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 52
	dk = *(*int32)(unsafe.Add(a, uint32(U)+52))
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dk
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(as) | -498216206336
	m.StepsLeft = b - 1
	dC = Fn81(m, U, r+8)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	bx = dC
	goto S
U:
	dp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bo = dp
	goto V
W:
	dq = *(*int32)(unsafe.Add(a, uint32(au)+792))
	*(*int32)(unsafe.Add(a, uint32(au)+792)) = dq - 1
	goto X
Y:
	m.StepsLeft = b - 1
	Fn34(m, o, 1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn35(m, o, W)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	if aw == 0 {
		bA = 0
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	br = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	bB = 0
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto ae
af:
	du = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto ag
}
func Fn356(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var L, N, aZ, a0, a1, O, k, l, a2, P, Q, a3, a4, R, n, o int32
	var a5, S, T, h, p, U, V, W, q, X, i, a6, r, a7, Y, a8 int32
	var Z, aa, ab, a9, ba, bb, d, ac, bc, ad, j, ae, bd, f, g, af int32
	var ag, be, bf, ah, bg, bh, bi, ai, bj, bk, bl, bm, aj, bn, bo, ak int32
	var s, c, t, al, bp, u, am, bq, v, an, br, w, ao, ap, bs, x int32
	var aq, bt, y, ar, bu, as, bv, z, at, bw, A, au, bx, B, av, by int32
	var C, aw, ax, bz, D, ay, bA, E, az, bB, aA, bC, aB, aC, aD, F int32
	var G, bD, bE, aE, H, I, J, K, bF, aF, bG, aG, aH, aI, bH, aJ int32
	var aK, aL, bI, aM, aN, aO, bJ, aP, aQ, aR, bK, aS, aT, aU, bL, aV int32
	var aW, b int32
	var bM, aX, aY int64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N == aZ {
		goto d
	}
e:
	bb = m.G0
	d = bb - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 21525133
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 21525236
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	bc = m.G0
	ad = 16
	j = bc - ad
	m.G0 = j
	ae = d + 20
	bM = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = bM
	bd = m.G0
	f = bd - ad
	m.G0 = f
	g = j + 4
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag&ac != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	m.StepsLeft = e - 1
	Fn535(m, f, 25335264, bi, bj, bk)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = e
	return b & 255
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = base.I32_rem_s(aU, int32(25))
	if bL != 0 {
		goto h
	}
	aV = 15
i:
	if aV&aU != 0 {
		goto j
	}
	aW = 29
k:
	b = aW
	goto a
l:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = base.I32_rem_s(aR, int32(25))
	if bK != 0 {
		goto m
	}
	aS = 15
n:
	if aS&aR != 0 {
		goto o
	}
	aT = 29
p:
	b = aT
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = base.I32_rem_s(aO, int32(25))
	if bJ != 0 {
		goto r
	}
	aP = 15
s:
	if aP&aO != 0 {
		goto t
	}
	aQ = 29
u:
	b = aQ
	goto a
v:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = base.I32_rem_s(aL, int32(25))
	if bI != 0 {
		goto w
	}
	aM = 15
x:
	if aM&aL != 0 {
		goto y
	}
	aN = 29
z:
	b = aN
	goto a
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = base.I32_rem_s(aI, int32(25))
	if bH != 0 {
		goto B
	}
	aJ = 15
C:
	if aJ&aI != 0 {
		goto D
	}
	aK = 29
E:
	b = aK
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = base.I32_rem_s(aF, int32(25))
	if bG != 0 {
		goto G
	}
	aG = 15
H:
	if aG&aF != 0 {
		goto I
	}
	aH = 29
J:
	b = aH
	goto a
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))))
	b = bF
	goto a
L:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K == 2 {
		goto F
	}
	b = int32(uint32(K)>>3) ^ K | 30
	goto a
M:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if J == 2 {
		goto A
	}
	b = int32(uint32(J)>>3) ^ J | 30
	goto a
N:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I == 2 {
		goto v
	}
	b = int32(uint32(I)>>3) ^ I | 30
	goto a
O:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H == 2 {
		goto q
	}
	b = int32(uint32(H)>>3) ^ H | 30
	goto a
P:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aE = 1
	b = int32(uint32(bD)>>(uint((bE-aE)&15)%32))&aE + 29
	goto a
Q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G == 2 {
		goto l
	}
	b = int32(uint32(G)>>3) ^ G | 30
	goto a
R:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F == 2 {
		goto g
	}
	b = int32(uint32(F)>>3) ^ F | 30
	goto a
S:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32((s-1)&255) < 6 {
		goto T
	}
	if uint32((s-7)&255) < 5 {
		goto U
	}
	if s != 12 {
		goto V
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 1501 {
		goto b
	}
	if 2488 <= uint32(c) {
		goto W
	}
	t = 0
X:
	al = t + 19
	bp = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[4])))
	if c < bp {
		goto Y
	}
	u = al
Z:
	am = u + 10
	bq = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[4])))
	if c < bq {
		goto aa
	}
	v = am
ab:
	an = v + 5
	br = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[4])))
	if c < br {
		goto ac
	}
	w = an
ad:
	ao = 2
	ap = w + ao
	bs = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(ao)%32))+uint32(_consts[4])))
	if c < bs {
		goto ae
	}
	x = ap
af:
	aq = x + 1
	bt = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[4])))
	if c < bt {
		goto ag
	}
	y = aq
ah:
	ar = y + 1
	bu = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[4])))
	if c < bu {
		goto ai
	}
	as = ar
aj:
	bv = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[4])))
	if c != bv {
		goto ak
	}
	aB = 0
al:
	aC = aB
am:
	if aC != 0 {
		goto an
	}
	aD = 29
ao:
	b = aD
	goto a
ap:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	ak = 1
	b = int32(uint32(bn)>>(uint((bo-ak)&15)%32))&ak + 29
	goto a
aq:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aj = 1
	b = int32(uint32(bl)>>(uint((bm-aj)&15)%32))&aj + 29
	goto a
d:
	switch N - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto Q
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
	case 8:
		goto aq
	case 9:
		goto ap
	case 10:
		goto O
	case 11:
		goto N
	case 12:
		goto M
	case 13:
		goto S
	case 14:
		goto L
	default:
		goto R
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L+9))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a9 == ba {
		goto P
	}
	goto e
aw:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch r {
	case 0:
		b = 0
		goto a
	case 1:
		goto ax
	default:
	}
	if uint32(r) < 7 {
		goto ay
	}
	if uint32(r) < 13 {
		goto az
	}
	ab = 0
aA:
	b = ab
	goto a
av:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(p) < 7 {
		q = h
		goto c
	}
	U = 255
	V = h & U
	W = 6
	switch (base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))) & U {
	case 0:
		b = 30
		goto a
	case 1:
		goto aB
	default:
		q = h
	}
c:
	X = 30
	i = q & 255
	if 12 < uint32(i) {
		b = X
		goto a
	}
	if int32(1)<<(uint(i)%32)&5456 == 0 {
		goto aC
	}
	b = 29
	goto a
au:
	n = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == n {
		b = n
		goto a
	}
	if uint32(o) < 13 {
		goto aD
	}
	if o != 13 {
		b = n
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = 3
	if a5&S == S {
		goto aE
	}
	T = 5
aF:
	b = T
	goto a
at:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	R = 1
	b = int32(uint32(a3)>>(uint((a4-R)&15)%32))&R + 29
	goto a
as:
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == k {
		b = k
		goto a
	}
	if uint32(l) < 13 {
		goto aG
	}
	if l != 13 {
		b = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 3
	if a2&P == P {
		goto aH
	}
	Q = 5
aI:
	b = Q
	goto a
ar:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	O = 1
	b = int32(uint32(a0)>>(uint((a1-O)&15)%32))&O + 29
	goto a
aG:
	b = 30
	goto a
aH:
	Q = 6
	goto aI
aD:
	b = 30
	goto a
aE:
	T = 6
	goto aF
aB:
	q = h - 1
	goto c
aC:
	if i == 2 {
		goto K
	}
	if i != 3 {
		b = X
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))))
	b = a6
	goto a
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = a7 + 78
	a8 = base.I32_rem_s(Y, int32(25))
	if a8 != 0 {
		goto aJ
	}
	Z = 15
aK:
	if Z&Y != 0 {
		goto aL
	}
	aa = 31
aM:
	b = aa
	goto a
aJ:
	Z = 3
	goto aK
aL:
	aa = 30
	goto aM
ay:
	b = 31
	goto a
az:
	ab = 30
	goto aA
f:
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(ag) >> 1)
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	m.StepsLeft = e - 1
	Fn535(m, f, 25335236, bf, bg, bh)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b = 31
	goto a
U:
	b = 30
	goto a
V:
	b = 0
	goto a
b:
	aX = 33
	aY = base.I64_rem_s(base.I64_extend_i32_s(c)*25+11, aX)
	aC = base.B2i32(uint64(aY>>63&aX+aY) < 8)
	goto am
W:
	t = 39
	goto X
Y:
	u = t
	goto Z
aa:
	v = u
	goto ab
ac:
	w = v
	goto ad
ae:
	x = w
	goto af
ag:
	y = x
	goto ah
ai:
	as = y
	goto aj
ak:
	if c == 1502 {
		goto b
	}
	if 2489 <= uint32(c) {
		goto aN
	}
	z = 0
aO:
	at = z + 19
	bw = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[4])))
	if bw < c {
		goto aP
	}
	A = z
aQ:
	au = A + 10
	bx = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[4])))
	if bx < c {
		goto aR
	}
	B = A
aS:
	av = B + 5
	by = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[4])))
	if by < c {
		goto aT
	}
	C = B
aU:
	aw = 2
	ax = C + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(aw)%32))+uint32(_consts[4])))
	if bz < c {
		goto aV
	}
	D = C
aW:
	ay = D + 1
	bA = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[4])))
	if bA < c {
		goto aX
	}
	E = D
aY:
	az = E + 1
	bB = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[4])))
	if bB < c {
		goto aZ
	}
	aA = E
a0:
	bC = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[4])))
	if bC != c-1 {
		goto b
	}
	aB = 1
	goto al
aN:
	z = 39
	goto aO
aP:
	A = at
	goto aQ
aR:
	B = au
	goto aS
aT:
	C = av
	goto aU
aV:
	D = ax
	goto aW
aX:
	E = ay
	goto aY
aZ:
	aA = az
	goto a0
an:
	aD = 30
	goto ao
G:
	aG = 3
	goto H
I:
	aH = 28
	goto J
B:
	aJ = 3
	goto C
D:
	aK = 28
	goto E
w:
	aM = 3
	goto x
y:
	aN = 28
	goto z
r:
	aP = 3
	goto s
t:
	aQ = 28
	goto u
m:
	aS = 3
	goto n
o:
	aT = 28
	goto p
h:
	aV = 3
	goto i
j:
	aW = 28
	goto k
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, g, aj, ak, al, G, am, an, e, s, c, ao, H, I, ap, aq int32
	var ar, a5, as, h, a6, a7, at, i, a8, J, au, av, a9, aw, ba, j int32
	var bb, ax, t, K, L, bc, bd, be, N, ay, az, bf, k, bg, O, aA int32
	var aB, bh, aC, bi, l, bj, aD, u, P, Q, bk, bl, bm, R, aE, aF int32
	var bn, S, aG, aH, aI, T, v, n, w, x, d, f, y, bo, U, bp int32
	var z, V, W, X, aJ, Y, aK, A, B, C, bq, D, E, br, aL, Z int32
	var aa, ab, ac, aM, aN, aO, aP, aQ, bs, ad, aR, aS, aT, ae, aU, aV int32
	var o, bt, af, aW, aX, bu, aY, bv, p, bw, aZ, F, ag, ah, bx, by int32
	var bz, ai, a0, a1, a2, bA, a3, q, r int32
	_, _, _, _, _ = a8, bg, bo, bq, bt
	a4 = m.G0
	g = a4 - 16
	m.G0 = g
	aj = l2 + l3
	if base.B2i32(uint32(aj) < uint32(l3))|base.B2i32(uint32(l6) < uint32(aj)) == 0 {
		goto f
	}
	aI = 65533
	T = 0
	if l4 == T {
		q = T
		r = aI
		goto a
	}
	v = 1
	n = T
	w = aI
g:
	x = l1 + 60
	d = l1 + 52
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	y = 2
	bo = base.B2i32(uint32(y) < uint32(f))
	if uint32(y) < uint32(f) {
		goto h
	}
	U = y
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(y) < uint32(f) {
		goto j
	}
	z = f
k:
	if uint32(U-z) < uint32(n) {
		goto l
	}
	A = f
	B = U
m:
	C = l1 + 56
	bq = base.B2i32(2 < uint32(A))
	if 2 < uint32(A) {
		goto n
	}
	D = x
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) <= uint32(E) {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(A) {
		goto q
	}
	aL = d
r:
	Z = v
	aa = n << 1
	ab = E<<2 + aL
	ac = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto t
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(aM^-1058816) < 4293855232 {
		goto u
	}
	aN = aM | -16777216
v:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	aO = 2
	aP = Z + aO
	aQ = ac + 1
	if B != aQ {
		Z = aP
		aa = aa - aO
		ab = ab + 4
		ac = aQ
		goto s
	}
	ad = aP
	aR = B
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	aS = 0
	aT = v + n<<1
	if ad == aT {
		q = aS
		r = w
		goto a
	}
	ae = ad
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32(aU^-1058816) < 4293855232 {
		goto y
	}
	aV = aU | -16777216
z:
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		goto A
	}
	af = x
B:
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 2 < uint32(o) {
		goto C
	}
	aX = 2
D:
	if aW != aX {
		goto E
	}
	bv = m.G0
	p = bv - 16
	m.G0 = p
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aZ) {
		goto F
	}
	F = aZ
G:
	if F == -1 {
		goto b
	}
	if F != 0 {
		goto H
	}
	ag = 0
I:
	if ag == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn394(m, p+8, d, ag+1)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ah != -2147483647 {
		goto J
	}
	m.G0 = p + 16
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = C
	a0 = by
	a1 = bz
K:
	a2 = 2
	*(*int32)(unsafe.Add(a, uint32(a1+a0<<(uint(a2)%32)))) = aV
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
	a3 = ae + a2
	if a3 != aT {
		ae = a3
		goto x
	}
	q = aS
	r = w
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	ak = l5 + l2<<1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(al^-1058816) < 4293855232 {
		goto L
	}
	G = al
M:
	am = l3 - 1
	an = ak + 2
	if l4 != 0 {
		v = an
		n = am
		w = G
		goto g
	}
	e = l1 + 56
	s = l1 + 60
	c = l1 + 52
	ao = 1
	H = an
	I = ao
	ap = am << (uint(ao) % 32)
	aq = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(as^-1058816) < 4293855232 {
		goto O
	}
	h = as
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+int32(uint32(h)>>5)&2046))))
	at = *(*int32)(unsafe.Add(a, uint32(a5+(h&63+a7)<<2)))
	if at&1073741312 == 55296 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = base.B2i32(2 < uint32(k))
	if 2 < uint32(k) {
		goto R
	}
	O = s
S:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2 < uint32(k) {
		goto T
	}
	aB = 2
U:
	if aA != aB {
		goto V
	}
	bi = m.G0
	l = bi - 16
	m.G0 = l
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aD) {
		goto W
	}
	u = aD
X:
	if u == -1 {
		goto c
	}
	if u != 0 {
		goto Y
	}
	P = 0
Z:
	if P == -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn394(m, l+8, c, P+1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != -2147483647 {
		goto aa
	}
	m.G0 = l + 16
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e
	aE = bl
	aF = bm
ab:
	*(*int32)(unsafe.Add(a, uint32(aF+aE<<2))) = h
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
	S = I
ac:
	aG = 2
	aH = ap - aG
	if aH != 0 {
		H = H + aG
		I = I + 1
		ap = aH
		aq = S
		goto N
	}
	q = S
	r = G
	goto a
L:
	G = 65533
	goto M
O:
	h = 65533
	goto P
Q:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = base.B2i32(2 < uint32(i))
	if 2 < uint32(i) {
		goto ad
	}
	J = s
ae:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 2 < uint32(i) {
		goto af
	}
	av = 2
ag:
	if au != av {
		goto ah
	}
	ba = m.G0
	j = ba - 16
	m.G0 = j
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ax) {
		goto ai
	}
	t = ax
aj:
	if t == -1 {
		goto d
	}
	if t != 0 {
		goto ak
	}
	K = 0
al:
	if K == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn394(m, j+8, c, K+1)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != -2147483647 {
		goto am
	}
	m.G0 = j + 16
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	N = e
	ay = bd
	az = be
an:
	*(*int32)(unsafe.Add(a, uint32(az+ay<<2))) = at<<24 | h
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bf + 1
	S = aq
	goto ac
ad:
	J = e
	goto ae
af:
	av = i
	goto ag
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(i) {
		goto ao
	}
	aw = c
ap:
	N = J
	ay = au
	az = aw
	goto an
ao:
	aw = a9
	goto ap
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn193(m, L, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	t = bb
	goto aj
ak:
	K = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(t)) % 32))
	goto al
am:
	if L != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	O = e
	goto S
T:
	aB = k
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(k) {
		goto ar
	}
	aC = c
as:
	R = O
	aE = aA
	aF = aC
	goto ab
ar:
	aC = bh
	goto as
at:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn193(m, Q, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	u = bj
	goto X
Y:
	P = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(u)) % 32))
	goto Z
aa:
	if Q != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn193(m, X, bs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	U = f
	goto i
j:
	z = bp
	goto k
l:
	V = z + n
	if uint32(V) < uint32(z) {
		goto e
	}
	if 2 <= uint32(V) {
		goto av
	}
	W = 0
aw:
	if W == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11165(m, g+8, d, W+1, 22688760)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X == -2147483647 {
		goto ax
	}
	if X != 0 {
		goto au
	}
e:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aJ = 2
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(Y) <= uint32(aJ) {
		goto ay
	}
	aK = Y
az:
	A = Y
	B = aK
	goto m
av:
	W = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(V-1)) % 32))
	goto aw
ay:
	aK = aJ
	goto az
n:
	D = C
	goto o
p:
	ad = v
	aR = E
	goto w
q:
	aL = br
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	q = 0
	r = w
	goto a
u:
	aN = -16711683
	goto v
y:
	aV = -16711683
	goto z
A:
	af = C
	goto B
C:
	aX = o
	goto D
E:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(o) {
		goto aA
	}
	aY = d
aB:
	ai = af
	a0 = aW
	a1 = aY
	goto K
aA:
	aY = bu
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn193(m, ah, bx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bw
	goto G
H:
	ag = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto I
J:
	if ah != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, g, aj, ak, al, G, am, an, e, s, c, ao, H, I, ap, aq int32
	var ar, a5, as, h, a6, a7, at, i, a8, J, au, av, a9, aw, ba, j int32
	var bb, ax, t, K, L, bc, bd, be, N, ay, az, bf, k, bg, O, aA int32
	var aB, bh, aC, bi, l, bj, aD, u, P, Q, bk, bl, bm, R, aE, aF int32
	var bn, S, aG, aH, aI, T, v, n, w, x, d, f, y, bo, U, bp int32
	var z, V, W, X, aJ, Y, aK, A, B, C, bq, D, E, br, aL, Z int32
	var aa, ab, ac, aM, aN, aO, aP, aQ, bs, ad, aR, aS, aT, ae, aU, aV int32
	var o, bt, af, aW, aX, bu, aY, bv, p, bw, aZ, F, ag, ah, bx, by int32
	var bz, ai, a0, a1, a2, bA, a3, q, r int32
	_, _, _, _, _ = a8, bg, bo, bq, bt
	a4 = m.G0
	g = a4 - 16
	m.G0 = g
	aj = l2 + l3
	if base.B2i32(uint32(aj) < uint32(l3))|base.B2i32(uint32(l6) < uint32(aj)) == 0 {
		goto f
	}
	aI = 65533
	T = 0
	if l4 == T {
		q = T
		r = aI
		goto a
	}
	v = 1
	n = T
	w = aI
g:
	x = l1 + 60
	d = l1 + 52
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	y = 2
	bo = base.B2i32(uint32(y) < uint32(f))
	if uint32(y) < uint32(f) {
		goto h
	}
	U = y
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(y) < uint32(f) {
		goto j
	}
	z = f
k:
	if uint32(U-z) < uint32(n) {
		goto l
	}
	A = f
	B = U
m:
	C = l1 + 56
	bq = base.B2i32(2 < uint32(A))
	if 2 < uint32(A) {
		goto n
	}
	D = x
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) <= uint32(E) {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(A) {
		goto q
	}
	aL = d
r:
	Z = v
	aa = n << 1
	ab = E<<2 + aL
	ac = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto t
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(aM^-1058816) < 4293855232 {
		goto u
	}
	aN = aM | -16777216
v:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	aO = 2
	aP = Z + aO
	aQ = ac + 1
	if B != aQ {
		Z = aP
		aa = aa - aO
		ab = ab + 4
		ac = aQ
		goto s
	}
	ad = aP
	aR = B
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	aS = 0
	aT = v + n<<1
	if ad == aT {
		q = aS
		r = w
		goto a
	}
	ae = ad
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32(aU^-1058816) < 4293855232 {
		goto y
	}
	aV = aU | -16777216
z:
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		goto A
	}
	af = x
B:
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 2 < uint32(o) {
		goto C
	}
	aX = 2
D:
	if aW != aX {
		goto E
	}
	bv = m.G0
	p = bv - 16
	m.G0 = p
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aZ) {
		goto F
	}
	F = aZ
G:
	if F == -1 {
		goto b
	}
	if F != 0 {
		goto H
	}
	ag = 0
I:
	if ag == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn493(m, p+8, d, ag+1)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ah != -2147483647 {
		goto J
	}
	m.G0 = p + 16
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = C
	a0 = by
	a1 = bz
K:
	a2 = 2
	*(*int32)(unsafe.Add(a, uint32(a1+a0<<(uint(a2)%32)))) = aV
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
	a3 = ae + a2
	if a3 != aT {
		ae = a3
		goto x
	}
	q = aS
	r = w
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	ak = l5 + l2<<1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(al^-1058816) < 4293855232 {
		goto L
	}
	G = al
M:
	am = l3 - 1
	an = ak + 2
	if l4 != 0 {
		v = an
		n = am
		w = G
		goto g
	}
	e = l1 + 56
	s = l1 + 60
	c = l1 + 52
	ao = 1
	H = an
	I = ao
	ap = am << (uint(ao) % 32)
	aq = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(as^-1058816) < 4293855232 {
		goto O
	}
	h = as
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+int32(uint32(h)>>5)&2046))))
	at = *(*int32)(unsafe.Add(a, uint32(a5+(h&63+a7)<<2)))
	if at&1073741312 == 55296 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = base.B2i32(2 < uint32(k))
	if 2 < uint32(k) {
		goto R
	}
	O = s
S:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2 < uint32(k) {
		goto T
	}
	aB = 2
U:
	if aA != aB {
		goto V
	}
	bi = m.G0
	l = bi - 16
	m.G0 = l
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aD) {
		goto W
	}
	u = aD
X:
	if u == -1 {
		goto c
	}
	if u != 0 {
		goto Y
	}
	P = 0
Z:
	if P == -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn493(m, l+8, c, P+1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != -2147483647 {
		goto aa
	}
	m.G0 = l + 16
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e
	aE = bl
	aF = bm
ab:
	*(*int32)(unsafe.Add(a, uint32(aF+aE<<2))) = h
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
	S = I
ac:
	aG = 2
	aH = ap - aG
	if aH != 0 {
		H = H + aG
		I = I + 1
		ap = aH
		aq = S
		goto N
	}
	q = S
	r = G
	goto a
L:
	G = 65533
	goto M
O:
	h = 65533
	goto P
Q:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = base.B2i32(2 < uint32(i))
	if 2 < uint32(i) {
		goto ad
	}
	J = s
ae:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 2 < uint32(i) {
		goto af
	}
	av = 2
ag:
	if au != av {
		goto ah
	}
	ba = m.G0
	j = ba - 16
	m.G0 = j
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ax) {
		goto ai
	}
	t = ax
aj:
	if t == -1 {
		goto d
	}
	if t != 0 {
		goto ak
	}
	K = 0
al:
	if K == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn493(m, j+8, c, K+1)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != -2147483647 {
		goto am
	}
	m.G0 = j + 16
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	N = e
	ay = bd
	az = be
an:
	*(*int32)(unsafe.Add(a, uint32(az+ay<<2))) = at<<24 | h
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bf + 1
	S = aq
	goto ac
ad:
	J = e
	goto ae
af:
	av = i
	goto ag
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(i) {
		goto ao
	}
	aw = c
ap:
	N = J
	ay = au
	az = aw
	goto an
ao:
	aw = a9
	goto ap
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn193(m, L, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	t = bb
	goto aj
ak:
	K = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(t)) % 32))
	goto al
am:
	if L != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	O = e
	goto S
T:
	aB = k
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(k) {
		goto ar
	}
	aC = c
as:
	R = O
	aE = aA
	aF = aC
	goto ab
ar:
	aC = bh
	goto as
at:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn193(m, Q, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	u = bj
	goto X
Y:
	P = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(u)) % 32))
	goto Z
aa:
	if Q != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn193(m, X, bs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	U = f
	goto i
j:
	z = bp
	goto k
l:
	V = z + n
	if uint32(V) < uint32(z) {
		goto e
	}
	if 2 <= uint32(V) {
		goto av
	}
	W = 0
aw:
	if W == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11165(m, g+8, d, W+1, 22689136)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X == -2147483647 {
		goto ax
	}
	if X != 0 {
		goto au
	}
e:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aJ = 2
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(Y) <= uint32(aJ) {
		goto ay
	}
	aK = Y
az:
	A = Y
	B = aK
	goto m
av:
	W = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(V-1)) % 32))
	goto aw
ay:
	aK = aJ
	goto az
n:
	D = C
	goto o
p:
	ad = v
	aR = E
	goto w
q:
	aL = br
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	q = 0
	r = w
	goto a
u:
	aN = -16711683
	goto v
y:
	aV = -16711683
	goto z
A:
	af = C
	goto B
C:
	aX = o
	goto D
E:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(o) {
		goto aA
	}
	aY = d
aB:
	ai = af
	a0 = aW
	a1 = aY
	goto K
aA:
	aY = bu
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn193(m, ah, bx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bw
	goto G
H:
	ag = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto I
J:
	if ah != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, g, aj, ak, al, G, am, an, e, s, c, ao, H, I, ap, aq int32
	var ar, a5, as, h, a6, a7, at, i, a8, J, au, av, a9, aw, ba, j int32
	var bb, ax, t, K, L, bc, bd, be, N, ay, az, bf, k, bg, O, aA int32
	var aB, bh, aC, bi, l, bj, aD, u, P, Q, bk, bl, bm, R, aE, aF int32
	var bn, S, aG, aH, aI, T, v, n, w, x, d, f, y, bo, U, bp int32
	var z, V, W, X, aJ, Y, aK, A, B, C, bq, D, E, br, aL, Z int32
	var aa, ab, ac, aM, aN, aO, aP, aQ, bs, ad, aR, aS, aT, ae, aU, aV int32
	var o, bt, af, aW, aX, bu, aY, bv, p, bw, aZ, F, ag, ah, bx, by int32
	var bz, ai, a0, a1, a2, bA, a3, q, r int32
	_, _, _, _, _ = a8, bg, bo, bq, bt
	a4 = m.G0
	g = a4 - 16
	m.G0 = g
	aj = l2 + l3
	if base.B2i32(uint32(aj) < uint32(l3))|base.B2i32(uint32(l6) < uint32(aj)) == 0 {
		goto f
	}
	aI = 65533
	T = 0
	if l4 == T {
		q = T
		r = aI
		goto a
	}
	v = 1
	n = T
	w = aI
g:
	x = l1 + 60
	d = l1 + 52
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	y = 2
	bo = base.B2i32(uint32(y) < uint32(f))
	if uint32(y) < uint32(f) {
		goto h
	}
	U = y
i:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(y) < uint32(f) {
		goto j
	}
	z = f
k:
	if uint32(U-z) < uint32(n) {
		goto l
	}
	A = f
	B = U
m:
	C = l1 + 56
	bq = base.B2i32(2 < uint32(A))
	if 2 < uint32(A) {
		goto n
	}
	D = x
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) <= uint32(E) {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(A) {
		goto q
	}
	aL = d
r:
	Z = v
	aa = n << 1
	ab = E<<2 + aL
	ac = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto t
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(aM^-1058816) < 4293855232 {
		goto u
	}
	aN = aM | -16777216
v:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	aO = 2
	aP = Z + aO
	aQ = ac + 1
	if B != aQ {
		Z = aP
		aa = aa - aO
		ab = ab + 4
		ac = aQ
		goto s
	}
	ad = aP
	aR = B
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	aS = 0
	aT = v + n<<1
	if ad == aT {
		q = aS
		r = w
		goto a
	}
	ae = ad
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32(aU^-1058816) < 4293855232 {
		goto y
	}
	aV = aU | -16777216
z:
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		goto A
	}
	af = x
B:
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 2 < uint32(o) {
		goto C
	}
	aX = 2
D:
	if aW != aX {
		goto E
	}
	bv = m.G0
	p = bv - 16
	m.G0 = p
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aZ) {
		goto F
	}
	F = aZ
G:
	if F == -1 {
		goto b
	}
	if F != 0 {
		goto H
	}
	ag = 0
I:
	if ag == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn530(m, p+8, d, ag+1)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ah != -2147483647 {
		goto J
	}
	m.G0 = p + 16
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = C
	a0 = by
	a1 = bz
K:
	a2 = 2
	*(*int32)(unsafe.Add(a, uint32(a1+a0<<(uint(a2)%32)))) = aV
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
	a3 = ae + a2
	if a3 != aT {
		ae = a3
		goto x
	}
	q = aS
	r = w
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	ak = l5 + l2<<1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(al^-1058816) < 4293855232 {
		goto L
	}
	G = al
M:
	am = l3 - 1
	an = ak + 2
	if l4 != 0 {
		v = an
		n = am
		w = G
		goto g
	}
	e = l1 + 56
	s = l1 + 60
	c = l1 + 52
	ao = 1
	H = an
	I = ao
	ap = am << (uint(ao) % 32)
	aq = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(as^-1058816) < 4293855232 {
		goto O
	}
	h = as
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+int32(uint32(h)>>5)&2046))))
	at = *(*int32)(unsafe.Add(a, uint32(a5+(h&63+a7)<<2)))
	if at&1073741312 == 55296 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = base.B2i32(2 < uint32(k))
	if 2 < uint32(k) {
		goto R
	}
	O = s
S:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2 < uint32(k) {
		goto T
	}
	aB = 2
U:
	if aA != aB {
		goto V
	}
	bi = m.G0
	l = bi - 16
	m.G0 = l
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aD) {
		goto W
	}
	u = aD
X:
	if u == -1 {
		goto c
	}
	if u != 0 {
		goto Y
	}
	P = 0
Z:
	if P == -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn530(m, l+8, c, P+1)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q != -2147483647 {
		goto aa
	}
	m.G0 = l + 16
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e
	aE = bl
	aF = bm
ab:
	*(*int32)(unsafe.Add(a, uint32(aF+aE<<2))) = h
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
	S = I
ac:
	aG = 2
	aH = ap - aG
	if aH != 0 {
		H = H + aG
		I = I + 1
		ap = aH
		aq = S
		goto N
	}
	q = S
	r = G
	goto a
L:
	G = 65533
	goto M
O:
	h = 65533
	goto P
Q:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = base.B2i32(2 < uint32(i))
	if 2 < uint32(i) {
		goto ad
	}
	J = s
ae:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 2 < uint32(i) {
		goto af
	}
	av = 2
ag:
	if au != av {
		goto ah
	}
	ba = m.G0
	j = ba - 16
	m.G0 = j
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ax) {
		goto ai
	}
	t = ax
aj:
	if t == -1 {
		goto d
	}
	if t != 0 {
		goto ak
	}
	K = 0
al:
	if K == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn530(m, j+8, c, K+1)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != -2147483647 {
		goto am
	}
	m.G0 = j + 16
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	N = e
	ay = bd
	az = be
an:
	*(*int32)(unsafe.Add(a, uint32(az+ay<<2))) = at<<24 | h
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bf + 1
	S = aq
	goto ac
ad:
	J = e
	goto ae
af:
	av = i
	goto ag
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(i) {
		goto ao
	}
	aw = c
ap:
	N = J
	ay = au
	az = aw
	goto an
ao:
	aw = a9
	goto ap
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn193(m, L, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	t = bb
	goto aj
ak:
	K = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(t)) % 32))
	goto al
am:
	if L != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	O = e
	goto S
T:
	aB = k
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(k) {
		goto ar
	}
	aC = c
as:
	R = O
	aE = aA
	aF = aC
	goto ab
ar:
	aC = bh
	goto as
at:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn193(m, Q, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	u = bj
	goto X
Y:
	P = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(u)) % 32))
	goto Z
aa:
	if Q != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn193(m, X, bs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	U = f
	goto i
j:
	z = bp
	goto k
l:
	V = z + n
	if uint32(V) < uint32(z) {
		goto e
	}
	if 2 <= uint32(V) {
		goto av
	}
	W = 0
aw:
	if W == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11165(m, g+8, d, W+1, 25311832)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X == -2147483647 {
		goto ax
	}
	if X != 0 {
		goto au
	}
e:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aJ = 2
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(Y) <= uint32(aJ) {
		goto ay
	}
	aK = Y
az:
	A = Y
	B = aK
	goto m
av:
	W = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(V-1)) % 32))
	goto aw
ay:
	aK = aJ
	goto az
n:
	D = C
	goto o
p:
	ad = v
	aR = E
	goto w
q:
	aL = br
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	q = 0
	r = w
	goto a
u:
	aN = -16711683
	goto v
y:
	aV = -16711683
	goto z
A:
	af = C
	goto B
C:
	aX = o
	goto D
E:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(o) {
		goto aA
	}
	aY = d
aB:
	ai = af
	a0 = aW
	a1 = aY
	goto K
aA:
	aY = bu
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn193(m, ah, bx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bw
	goto G
H:
	ag = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto I
J:
	if ah != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var H, g, l, s, I, b, c, f, d, t, J, u, i, v, w, x int32
	var K, n, o, p, q, y, z, A, B, L, C, D, E, N, j, k int32
	var F, r, e, G, O, P int32
	H = m.G0
	g = H - 16
	m.G0 = g
	l = g + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = l5
	s = g + 12
	*(*int32)(unsafe.Add(a, uint32(s))) = l2
	if uint32(l2) < uint32(l3) {
		goto f
	}
g:
	e = 0
b:
	G = e
h:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l7))) = P
	m.G0 = g + 16
	m.StepsLeft = h
	return G
a:
	G = 2
	goto h
f:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	b = I
	c = l2
i:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	f = 1
	if uint32(l6) <= uint32(b) {
		e = f
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 0 <= base.I32_extend8_s(d) {
		goto j
	}
	if uint32(d) < 194 {
		goto a
	}
	if uint32(d) <= 223 {
		goto k
	}
	if uint32(d) <= 239 {
		goto l
	}
	if 244 < uint32(d) {
		goto a
	}
	n = l3 - c
	if n < 2 {
		e = f
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p = base.I32_extend8_s(o)
	switch d - 240 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	if p <= -65 {
		goto d
	}
	goto a
c:
	F = j + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	r = c + k
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if uint32(r) < uint32(l3) {
		b = F
		c = r
		goto i
	}
	goto g
j:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	j = b
	k = 1
	goto c
k:
	if l3-c < 2 {
		e = f
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if t&192 != 128 {
		goto a
	}
	J = t&63 | d<<6&1984
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(J)
	j = b
	k = 2
	goto c
l:
	u = l3 - c
	if u < 2 {
		e = f
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	v = d - 224
	if v != 0 {
		goto o
	}
	if i&-32 != -96 {
		goto a
	}
e:
	if u == 2 {
		e = f
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if w&192 != 128 {
		goto a
	}
	x = 63
	K = w&x | (i&x<<6 | d<<12)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(K)
	j = b
	k = 3
	goto c
p:
	if i <= -65 {
		goto e
	}
	goto a
q:
	if i < -96 {
		goto e
	}
	goto a
o:
	if v == 13 {
		goto q
	}
	goto p
d:
	if n == 2 {
		e = f
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if q&192 != 128 {
		goto a
	}
	if n == 3 {
		e = f
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if y&192 != 128 {
		goto a
	}
	if l6-b < 3 {
		e = f
		goto b
	}
	z = y & 63
	A = q << 6
	B = d & 7
	if 1114111 < uint32(z|(A&4032|(o<<12&258048|B<<18))) {
		e = 2
		goto b
	}
	L = z | A&960 | 56320
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(L)
	C = 4
	D = 2
	E = o << (uint(D) % 32)
	N = int32(uint32(q)>>(uint(C)%32))&3 | (E&192 | B<<8 | E&60) + 16320 | 55296
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(N)
	j = b + D
	k = C
	goto c
n:
	if p < -112 {
		goto d
	}
	goto a
m:
	if uint32((p+112)&255) < 48 {
		goto d
	}
	goto a
	goto a
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bu, z, ah, t, h, bv, bw, bx, by, ai, aj, bz, ak, al, F int32
	var i, bA, bB, G, bC, bD, bE, am, an, bF, H, bG, bH, bI, ao, A int32
	var bJ, ap, I, aq, J, ar, K, as, bK, at, au, av, aw, c, bL, k int32
	var bM, bN, bO, bP, bQ, bR, bS, ax, bT, bU, bV, bW, bX, L, bY, bZ int32
	var ay, r, u, d, b0, b1, b2, b3, az, aA, b4, aB, aC, N, j, b5 int32
	var b6, O, b7, b8, b9, aD, aE, ca, P, cb, cc, cd, aF, B, ce, aG int32
	var Q, aH, R, aI, S, aJ, cf, aK, aL, aM, aN, e, cg, l, ch, ci int32
	var cj, ck, cl, cm, cn, aO, co, cp, cq, cr, cs, T, ct, cu, v, cv int32
	var aP, aQ, cw, cx, cy, cz, cA, cB, U, C, n, cC, cD, cE, cF, aR int32
	var aS, cG, aT, aU, V, w, D, o, aV, aW, f, g, aX, p, W, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, X, Y, a6, a7, a8, a9, ba, E, s int32
	var bb, bc, bd, be, Z, bf, aa, bg, ab, bh, bi, bj, bk, ac, bl, bm int32
	var ad, bn, ae, af, bo, cH, bp, ag, cI, bq, cJ, br, cK, cL, x int32
	var bs, bt, q, cM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bv, bw, bx, bJ, bT, bY, b0, b1, b2, ce, co, ct, cC, cD, cE, cL
	y = 2
	if 1073741824 < uint32(l1) {
		x = y
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto o
	}
	ay = 0
	bt = base.I64_extend_i32_u(l1) * 12
	if base.B2i32(int64(uint64(bt)>>32) == 0) == ay {
		D = ay
		goto d
	}
	r = base.I32_wrap_i64(bt)
	m.StepsLeft = b - 1
	u = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto p
	}
	v = 0
	cv = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cv+172)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	if aP != cw {
		U = v
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+968))
	if cy != 0 {
		U = v
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aQ+832)
	a = m.M
	b = m.StepsLeft
	switch v {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return x
b:
	if l1 == 0 {
		goto j
	}
	aV = l1 & 7
	aW = o + l1<<2
	if uint32(l1) < 8 {
		goto t
	}
	f = o
	g = aW
	aX = l1 & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(f+4))) = p
	W = 8
	*(*int64)(unsafe.Add(a, uint32(g+W))) = q
	*(*int32)(unsafe.Add(a, uint32(f+W))) = p
	aY = 16
	*(*int64)(unsafe.Add(a, uint32(g+aY))) = q
	*(*int32)(unsafe.Add(a, uint32(f+12))) = p
	aZ = 24
	*(*int64)(unsafe.Add(a, uint32(g+aZ))) = q
	*(*int32)(unsafe.Add(a, uint32(f+aY))) = p
	a0 = 32
	*(*int64)(unsafe.Add(a, uint32(g+a0))) = q
	*(*int32)(unsafe.Add(a, uint32(f+20))) = p
	*(*int64)(unsafe.Add(a, uint32(g+40))) = q
	*(*int32)(unsafe.Add(a, uint32(f+aZ))) = p
	*(*int64)(unsafe.Add(a, uint32(g+48))) = q
	*(*int32)(unsafe.Add(a, uint32(f+28))) = p
	*(*int64)(unsafe.Add(a, uint32(g+56))) = q
	a1 = f + a0
	a2 = g - -64
	a3 = aX - W
	if a3 != 0 {
		f = a1
		g = a2
		aX = a3
		goto u
	}
	if aV == 0 {
		goto j
	}
	a4 = a1
	a5 = a2
v:
	X = a4
	Y = a5
	a6 = aV
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	a7 = a6 - 1
	if a7 != 0 {
		X = X + 4
		Y = Y + 8
		a6 = a7
		goto w
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	if uint32(l1) < 2 {
		goto x
	}
	a8 = base.I32_clz(l1 - 1)
y:
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a8) | cM&-256 + 256
	if z != 0 {
		goto z
	}
A:
	x = 1
	goto a
o:
	bs = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bs)>>32)) != 0 {
		x = y
		goto a
	}
	ah = base.I32_wrap_i64(bs)
	m.StepsLeft = b - 1
	t = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		x = y
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = 48
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(ah)))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(by) < uint32(ai) {
		o = t
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+968))
	if bz != 0 {
		o = t
		goto b
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	al = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if al == -1 {
		goto B
	}
	F = al
C:
	if uint32(ak) < uint32(F) {
		o = t
		goto b
	}
	i = aj + 832
	bA = 5
	bB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bB+172)))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+968))
	if bD != 0 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(am)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(ak) | base.I64_extend_i32_u(F)<<32
	if bE == an {
		goto D
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2316)) = uint8(bV)
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if bW != 99 {
		goto f
	}
E:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(bA))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(bX)+68))
	bY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(L)+1260)), base.Ui32(int32(2))))
	bZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L)+1276)), uint32(bZ))
	m.StepsLeft = b - 1
	Fn7353(m, L)
	a = m.M
	b = m.StepsLeft
f:
	o = t
	goto b
B:
	F = ai
	goto C
D:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	if H != G {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+968))
	if bH&-2 == 2 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+112))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+3668)) = uint8(ao)
	A = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+4020)), base.Ui32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+944))
	if ap == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(A)+940))
	aq = ap << 2
	J = aq - 4
	ar = 28
	if J&ar != ar {
		goto F
	}
	aw = I
G:
	if uint32(J) < 28 {
		goto l
	}
	c = aw
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+2316)) = uint8(k)
	bM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(bM)+2316)) = uint8(k)
	bN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(bN)+2316)) = uint8(k)
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bO)+2316)) = uint8(k)
	bP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(k)
	bQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(k)
	bR = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(k)
	bS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(k)
	ax = c + 32
	if ax != I+aq {
		c = ax
		goto H
	}
l:
	bT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+4020)), base.Ui32(int32(1))))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if bU == 99 {
		goto E
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
F:
	K = I
	as = 0 - (int32(uint32(J)>>2)+1)&7
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+2316)) = uint8(at)
	au = K + 4
	av = as + at
	if av != 0 {
		K = au
		as = av
		goto I
	}
	aw = au
	goto G
d:
	if D == 0 {
		x = y
		goto a
	}
	o = D
	goto b
c:
	D = w
	goto d
p:
	b0 = 48
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	b2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+48)), base.Ui32(r)))
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(b3) < uint32(az) {
		w = u
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if b4 != 0 {
		w = u
		goto c
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aC == -1 {
		goto J
	}
	N = aC
K:
	if uint32(aB) < uint32(N) {
		w = u
		goto c
	}
	j = aA + 832
	b5 = 5
	b6 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b6+172)))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+968))
	if b8 != 0 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(aD)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(aB) | base.I64_extend_i32_u(N)<<32
	if b9 == aE {
		goto L
	}
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2316)) = uint8(cq)
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cr != 99 {
		goto g
	}
M:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(b5))
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	ct = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(T)+1260)), base.Ui32(int32(2))))
	cu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T)+1276)), uint32(cu))
	m.StepsLeft = b - 1
	Fn7353(m, T)
	a = m.M
	b = m.StepsLeft
g:
	D = u
	goto d
J:
	N = az
	goto K
L:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(ca)+68))
	if P != O {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+968))
	if cc&-2 == 2 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)+112))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+3668)) = uint8(aF)
	B = *(*int32)(unsafe.Add(a, uint32(P)+112))
	ce = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+944))
	if aG == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+940))
	aH = aG << 2
	R = aH - 4
	aI = 28
	if R&aI != aI {
		goto N
	}
	aN = Q
O:
	if uint32(R) < 28 {
		goto n
	}
	e = aN
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+2316)) = uint8(l)
	ch = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(ch)+2316)) = uint8(l)
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(ci)+2316)) = uint8(l)
	cj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(cj)+2316)) = uint8(l)
	ck = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(l)
	cl = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(l)
	cm = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(l)
	cn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(l)
	aO = e + 32
	if aO != Q+aH {
		e = aO
		goto P
	}
n:
	co = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(int32(1))))
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cp == 99 {
		goto M
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
N:
	S = Q
	aJ = 0 - (int32(uint32(R)>>2)+1)&7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+2316)) = uint8(aK)
	aL = S + 4
	aM = aJ + aK
	if aM != 0 {
		S = aL
		aJ = aM
		goto Q
	}
	aN = aL
	goto O
h:
	if C == 0 {
		w = v
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = 48
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	cE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(r)))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(cF) < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	cG = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if cG != 0 {
		goto i
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if aU == -1 {
		goto R
	}
	V = aU
S:
	if uint32(aT) < uint32(V) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3485(m, aS+832, n, 5, aT, V)
	a = m.M
	b = m.StepsLeft
i:
	w = C
	goto c
e:
	C = U
	goto h
q:
	m.StepsLeft = b - 1
	cB = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	U = cB
	goto e
s:
	m.StepsLeft = b - 1
	cA = Fn1064(m, v, r)
	a = m.M
	b = m.StepsLeft
	C = cA
	goto h
r:
	m.StepsLeft = b - 1
	cz = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	C = cz
	goto h
R:
	V = aR
	goto S
t:
	a4 = o
	a5 = aW
	goto v
x:
	a8 = 32
	goto y
z:
	a9 = 32 - bu
	ba = int32(1) << (uint(a9) % 32)
	E = z
	s = z + ba<<2
	bb = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 2 <= uint32(bc) {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	br = bb + 1
	if ba != br {
		E = E + 4
		s = s + 8
		bb = br
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK)+48)), base.Ui32(int32(12)<<(uint(a9)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto A
U:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	be = 32 - bd
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = bc & -2
	aa = int32(uint32(bf) >> (uint(bd) % 32))
	bg = 2
	ab = Z + aa<<(uint(bg)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(bh) < uint32(bg) {
		goto W
	}
	bj = -1
	bk = aa
	ac = 1
	bl = ab
	bm = bh
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm | ad
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = (bk + ac) & int32(int64(bj<<(uint(be)%32))^int64(bj))
	af = bn + ae<<2
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(bo) {
		bk = ae
		ac = ac + ad
		bl = af
		bm = bo
		goto X
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bp = af
	ag = bn + int32(1)<<(uint(32-cH)%32)<<2 + ae<<3
Y:
	*(*int32)(unsafe.Add(a, uint32(bp))) = bf
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cJ
	goto V
W:
	if Z != 0 {
		goto Z
	}
	bi = 0
aa:
	bp = ab
	ag = Z + bi<<2 + aa<<3
	goto Y
Z:
	bi = int32(1) << (uint(be) % 32)
	goto aa
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cn, d, i, ah, co, cp, cq, cr, ai, cs, aj, e, ct, ak, al, cu int32
	var J, am, cv, w, C, cw, K, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var an, cG, ao, cH, cI, cJ, ap, cK, cL, L, N, cM, cN, cO, aq, cP int32
	var cQ, ar, x, D, cR, O, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, f, as, at, c3, c4, c5, au, P, av, c6, c7, c8, aw, ax, c9 int32
	var h, Q, c, da, db, ay, R, dc, dd, de, az, df, dg, S, dh, aA int32
	var aB, aC, aD, di, dj, T, dk, aE, aF, aG, aH, dl, dm, U, dn, aI int32
	var aJ, aK, V, do, aL, aM, aN, aO, dp, dq, E, dr, aP, aQ, aR, ds int32
	var aS, aT, aU, aV, dt, du, W, dv, aW, aX, aY, F, dw, aZ, a0, a1 int32
	var dx, a2, a3, a4, a5, dy, dz, y, dA, a6, a7, a8, dB, a9, ba, bb int32
	var dC, bc, bd, be, bf, dD, dE, k, X, bg, z, bh, dF, dG, bi, dH int32
	var g, dI, dJ, dK, dL, dM, dN, dO, dP, bj, dQ, bk, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, j, d3, d4, Y, d5, d6, G, bl int32
	var bm, d7, d8, d9, bn, bo, bp, bq, ea, eb, Z, H, ec, p, br, ed int32
	var q, ee, bs, ef, r, A, eg, bt, bu, bv, eh, bw, bx, by, ei, bz int32
	var bA, bB, bC, ej, ek, bD, bE, aa, el, em, en, eo, ep, eq, bF, bG int32
	var ab, er, l, es, I, bH, et, eu, ev, bI, ew, bJ, ex, bK, ey, bL int32
	var bM, bN, bO, ez, eA, bP, bQ, bR, ac, eB, eC, eD, bS, eE, bT, eF int32
	var eG, eH, eI, eJ, bU, eK, eL, eM, n, eN, eO, eP, eQ, eR, eS, eT int32
	var bV, bW, eU, s, eV, bX, eW, t, B, eX, bY, bZ, b0, eY, b1, b2 int32
	var b3, eZ, b4, b5, b6, b7, e0, e1, b8, b9, ad, e2, ca, e3, e4, u int32
	var cb, cc, cd, ae, e5, o, v, ce, cf, af, cg, ch, ci, cj, ck, ag int64
	var cl, cm int64
	cn = m.G0
	d = cn - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 25358736 {
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if cq&4 != 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = cr - 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cs&32 != 0 {
		goto g
	}
	if 4294967295 < uint64(l2) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e = base.I32_wrap_i64(l2)
	if uint32(aj) <= uint32(e) {
		goto h
	}
	if aj == e+1 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = cO - 16
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cP | 128
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = cQ + e<<3
	cc = *(*int64)(unsafe.Add(a, uint32(ar)))
	if uint64(cc) < 18446743571198377984 {
		goto e
	}
	x = base.I32_wrap_i64(cc)
	D = x & -1048576
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if cR != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if cS == 0 {
		goto e
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(cT)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if cU == 1 {
		goto r
	}
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cZ, x, c1)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(ar))) = -506806140927
t:
	c2 = m.G0
	f = c2 - 32
	m.G0 = f
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c5)))
	P = *(*int32)(unsafe.Add(a, uint32(au)+96))
	av = au + 92
	if P == av {
		Z = as
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if av == c6 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 48
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c8
	aw = 0
	ax = f + 12
	c9 = m.G0
	h = c9 - 32
	m.G0 = h
	if aw <= e {
		goto w
	}
	c = h + 22
	if uint32(e) <= 999999 {
		goto x
	}
	if uint32(e) <= 99999999 {
		goto y
	}
	W = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto z
	}
	y = 1
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dA)
	a6 = e - W*100000000
	a7 = 1000000
	a8 = base.I32_div_u_s(a6, a7)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(dB)
	a9 = a6 - a8*a7
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dC)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(dD)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dE)
	k = h + 32
a:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	X = Fn6707(m, l0, c, k-c, h+8)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto A
	}
B:
	bg = base.B2i32(X != 0)
C:
	m.G0 = h + 32
	if bg != 0 {
		goto D
	}
	bq = aw
E:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	Z = bq
i:
	m.G0 = f + 32
	if Z != 0 {
		goto h
	}
	u = 0
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	H = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ec
	p = d + 12
	if uint64(l2) <= 2147483647 {
		goto F
	}
	ed = m.G0
	q = ed - 48
	m.G0 = q
	if uint64(l2) <= 4294967295 {
		goto G
	}
	bs = q + 16
	if 10000000000 <= uint64(l2) {
		goto H
	}
	af = l2
	r = bs
I:
	cg = 100000000
	ch = base.I64_div_u_s(af, cg)
	A = 1
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ch)<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eg)
	bt = base.I32_wrap_i64(af - ch*cg)
	bu = 1000000
	bv = base.I32_div_u_s(bt, bu)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(eh)
	bw = bt - bv*bu
	bx = 10000
	by = base.I32_div_u_s(bw, bx)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(by<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(ei)
	bz = bw - by*bx
	bA = 65535
	bB = 100
	bC = base.I32_div_u_s(bz&bA, bB)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(ej)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32((bz-bC*bB)&bA<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(ek)
	bD = r + 10
J:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	bE = q + 16
	m.StepsLeft = b - 1
	aa = Fn6707(m, l0, bE, bD-bE, q+8)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto K
	}
L:
	m.G0 = q + 48
	if aa != 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	u = 0
	goto d
h:
	u = 1
	goto d
q:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = ct - 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if uint32(e) < uint32(al) {
		goto M
	}
	ao = ak
N:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+8)))
	if cI&2 == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = cJ - 16
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 2097152 <= uint32(cK) {
		goto O
	}
	L = ap
P:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N == cM {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6983(m, i, l0, N)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(cN-8))) = N
k:
	goto t
M:
	cu = m.G1
	J = e << 3
	am = al - e
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int64)(unsafe.Add(a, uint32(cv+J)))
	if uint64(cb) < 18446743571198377984 {
		goto f
	}
	w = base.I32_wrap_i64(cb)
	C = w & -1048576
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if cw != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)+32))
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if cx == 0 {
		goto f
	}
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cy)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if cz == 1 {
		goto R
	}
S:
	cD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cD, w, cF)
	a = m.M
	b = m.StepsLeft
f:
	an = am - 1
	if an != 0 {
		J = J + 8
		am = an
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = cG - 16
	goto N
R:
	cA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(cu+172)))
	if cB != cC {
		goto f
	}
	goto S
O:
	m.StepsLeft = b - 1
	Fn6982(m, i)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = cL - 16
	goto P
r:
	cV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX+172)))
	if cW != cY {
		goto e
	}
	goto s
u:
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if c7 != at {
		Z = as
		goto i
	}
	goto v
w:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e<<(uint(Q)%32) | Q
	bg = Q
	goto C
x:
	if uint32(e) <= 9999 {
		goto T
	}
	S = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto U
	}
	T = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dk)
	aE = e - S*10000
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(dl)
	dm = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dm)
	k = h + 28
	goto a
T:
	if uint32(e) <= 99 {
		goto V
	}
	ay = e & 65535
	R = base.I32_div_u_s(ay, int32(100))
	if uint32(e) <= 999 {
		goto W
	}
	az = 1
	df = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(df)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32((e-R*100)&65535<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(dg)
	k = h + 26
	goto a
V:
	if !(uint32(e) <= 9) {
		db = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(db)
		k = h + 24
		goto a
	}
	da = e | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(da)
	k = h + 23
	goto a
W:
	dc = R | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dc)
	dd = base.I32_rem_u_s(ay, int32(100))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(de)
	k = h + 25
	goto a
U:
	dh = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dh)
	aA = base.I32_rem_u_s(e, int32(10000))
	aB = 100
	aC = base.I32_div_u_s(aA, aB)
	aD = 1
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(aD)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(di)
	dj = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aC*aB)&65535<<(uint(aD)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dj)
	k = h + 27
	goto a
y:
	U = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		E = 1
		dr = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(E)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dr)
		aP = e - U*1000000
		aQ = 10000
		aR = base.I32_div_u_s(aP, aQ)
		ds = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(E)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ds)
		aS = aP - aR*aQ
		aT = 65535
		aU = 100
		aV = base.I32_div_u_s(aS&aT, aU)
		dt = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(E)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dt)
		du = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(E)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(du)
		k = h + 30
		goto a
	}
	dn = U + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dn)
	aI = base.I32_rem_u_s(e, int32(1000000))
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	V = 1
	do = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(do)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(dq)
	k = h + 29
	goto a
z:
	dv = W | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dv)
	aW = base.I32_rem_u_s(e, int32(100000000))
	aX = 1000000
	aY = base.I32_div_u_s(aW, aX)
	F = 1
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(dw)
	aZ = aW - aY*aX
	a0 = 10000
	a1 = base.I32_div_u_s(aZ, a0)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dx)
	a2 = aZ - a1*a0
	a3 = 65535
	a4 = 100
	a5 = base.I32_div_u_s(a2&a3, a4)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32((a2-a5*a4)&a3<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(dz)
	k = h + 31
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(ax))) = X
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = z & 7
	if bh == 0 {
		G = z
		goto l
	}
	if z&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dG
	bi = 4
	if bh != bi {
		goto Y
	}
	cd = base.I64_extend_i32_u(z^bi) | -485331304448
Z:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cd
	dH = m.G0
	g = dH - 16
	m.G0 = g
	ae = *(*int64)(unsafe.Add(a, uint32(f+24)))
	if ae&-4294967296 == -498216206336 {
		goto aa
	}
	o = ae
ab:
	v = o & -4294967296
	if v != -541165879296 {
		goto ac
	}
	m.StepsLeft = b - 1
	dM = Fn1778(m, l0, base.I32_wrap_i64(o), 0)
	a = m.M
	b = m.StepsLeft
	j = dM
b:
	m.G0 = g + 16
	if j == 0 {
		goto ad
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d3&16 != 0 {
		Y = j
		goto m
	}
	m.StepsLeft = b - 1
	d4 = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	Y = d4
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	G = Y
l:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	bl = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bm
	if G == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	d7 = Fn6705(m, l0, l1, f+24)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = d7
	bo = d9
	bp = d8
af:
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	bq = bn
	goto E
X:
	m.StepsLeft = b - 1
	dF = Fn1778(m, l0, int32(uint32(z)>>1), 0)
	a = m.M
	b = m.StepsLeft
	G = dF
	goto l
Y:
	cd = -523986010112
	goto Z
ag:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[8])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+1300))
	j = d2
	goto b
ah:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	j = 0
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dI
	m.StepsLeft = b - 1
	dJ = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto ah
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	o = e5
	goto ab
ai:
	if uint64(o) <= 18446743528248705023 {
		goto aj
	}
	if v <= -493921239041 {
		goto ak
	}
	if v != -493921239040 {
		goto al
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dR
	m.StepsLeft = b - 1
	dS = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	j = dS
	goto b
ac:
	if v != -489626271744 {
		goto ai
	}
	j = base.I32_wrap_i64(o)
	goto b
aj:
	m.StepsLeft = b - 1
	dN = Fn1790(m, l0, base.F64_reinterpret_i64(o), 10)
	a = m.M
	b = m.StepsLeft
	j = dN
	goto b
n:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[8])))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+2112))
	j = dX
	goto b
ak:
	if v == -532575944704 {
		goto ag
	}
	if v != -515396075520 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[8])))
	if base.I32_wrap_i64(o) != 0 {
		goto am
	}
	bj = 544
an:
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+bj)))
	j = dQ
	goto b
am:
	bj = 1876
	goto an
al:
	if v != -485331304448 {
		goto n
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bk)
	a = m.M
	b = m.StepsLeft
	j = bk
	goto b
ad:
	Y = 0
	goto m
ae:
	bn = 0
	bo = bm
	bp = bl
	goto af
j:
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	if bF != 0 {
		goto ao
	}
ap:
	ab = 0
	er = m.G0
	l = er - 16
	m.G0 = l
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(ab)
	m.StepsLeft = b - 1
	es = Fn6997(m, l0, l1, p, l+8)
	a = m.M
	b = m.StepsLeft
	if es == ab {
		n = ab
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if bH == 0 {
		goto aq
	}
	bK = 1
	ci = *(*int64)(unsafe.Add(a, uint32(l)+8))
	switch base.I32_wrap_i64(int64(uint64(ci)>>32))&255 - 3 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	ac = base.I32_wrap_i64(ci)
o:
	if ac&1 == 0 {
		goto at
	}
	if bH == 4 {
		goto au
	}
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bS = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	if bS != 0 {
		goto av
	}
	bT = 0
aw:
	m.StepsLeft = b - 1
	eF = Fn7018(m, l0, bT, l1, p, d)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		n = 0
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if eG != 0 {
		n = 1
		goto c
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if eH == 3 {
		goto ax
	}
	bU = 0
	m.StepsLeft = b - 1
	eK = Fn5900(m, l0, l1, p)
	a = m.M
	b = m.StepsLeft
	if eK == bU {
		n = bU
		goto c
	}
ay:
	eL = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	eM = Fn6704(m, l0, l1, eL)
	a = m.M
	b = m.StepsLeft
	n = eM
c:
	m.G0 = l + 16
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	if n != 0 {
		goto p
	}
	u = 0
	goto d
F:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(l2)<<(uint(br)%32) | br
	goto j
G:
	m.StepsLeft = b - 1
	ee = Fn622(m, q+16, base.I32_wrap_i64(l2))
	a = m.M
	b = m.StepsLeft
	bD = ee
	goto J
H:
	ce = 10000000000
	cf = base.I64_div_u_s(l2, ce)
	m.StepsLeft = b - 1
	ef = Fn622(m, bs, base.I32_wrap_i64(cf))
	a = m.M
	b = m.StepsLeft
	af = l2 - cf*ce
	r = ef
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	goto L
p:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if eS == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eT
	bV = d + 12
	if uint64(l2) <= 2147483647 {
		goto aA
	}
	eU = m.G0
	s = eU - 48
	m.G0 = s
	if uint64(l2) <= 4294967295 {
		goto aB
	}
	bX = s + 16
	if 10000000000 <= uint64(l2) {
		goto aC
	}
	ag = l2
	t = bX
aD:
	cl = 100000000
	cm = base.I64_div_u_s(ag, cl)
	B = 1
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cm)<<(uint(B)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eX)
	bY = base.I32_wrap_i64(ag - cm*cl)
	bZ = 1000000
	b0 = base.I32_div_u_s(bY, bZ)
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<(uint(B)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(eY)
	b1 = bY - b0*bZ
	b2 = 10000
	b3 = base.I32_div_u_s(b1, b2)
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<(uint(B)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(eZ)
	b4 = b1 - b3*b2
	b5 = 65535
	b6 = 100
	b7 = base.I32_div_u_s(b4&b5, b6)
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<(uint(B)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(e0)
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32((b4-b7*b6)&b5<<(uint(B)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(e1)
	b8 = t + 10
aE:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	b9 = s + 16
	m.StepsLeft = b - 1
	ad = Fn6707(m, l0, b9, b8-b9, s+8)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto aF
	}
aG:
	m.G0 = s + 48
	if base.B2i32(ad != 0) == 0 {
		ca = 0
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	e2 = Fn1070(m, d, l0, l1, bV)
	a = m.M
	b = m.StepsLeft
	ca = e2
aH:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	u = ca
	goto d
aJ:
	m.StepsLeft = b - 1
	eP = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, p, d)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if eP != 0 {
		goto p
	}
	u = 0
	goto d
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != 0 {
		goto aJ
	}
	goto ap
aq:
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bI = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if bI != 0 {
		goto aK
	}
	bJ = 0
aL:
	m.StepsLeft = b - 1
	ex = Fn7018(m, l0, bJ, l1, p, d)
	a = m.M
	b = m.StepsLeft
	n = ex
	goto c
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = ew
	goto aL
as:
	bO = 7
	ez = *(*int32)(unsafe.Add(a, uint32(I)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bP = *(*int32)(unsafe.Add(a, uint32(eA)))
	if uint32(bP) < 25494368 {
		goto aM
	}
	bQ = bO
aN:
	if uint32(bP) < 25494080 {
		goto aO
	}
	bR = bQ
aP:
	ac = bR
	goto o
ar:
	ey = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(ey-16)))
	if bL&32 != 0 {
		goto aQ
	}
	bM = 7
aR:
	if bL&64 != 0 {
		goto aS
	}
	bN = bM
aT:
	ac = bN
	goto o
aQ:
	bM = 6
	goto aR
aS:
	bN = 2
	goto aT
aM:
	bQ = 2
	goto aN
aO:
	bR = bO
	goto aP
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	n = bK
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	n = bK
	goto c
av:
	eE = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = eE
	goto aw
ax:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn1165(m, eI, eJ)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	u = 1
	goto d
aA:
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(l2)<<(uint(bW)%32) | bW
	goto aI
aB:
	m.StepsLeft = b - 1
	eV = Fn622(m, s+16, base.I32_wrap_i64(l2))
	a = m.M
	b = m.StepsLeft
	b8 = eV
	goto aE
aC:
	cj = 10000000000
	ck = base.I64_div_u_s(l2, cj)
	m.StepsLeft = b - 1
	eW = Fn622(m, bX, base.I32_wrap_i64(ck))
	a = m.M
	b = m.StepsLeft
	ag = l2 - ck*cj
	t = eW
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(bV))) = ad
	goto aG
}
func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ai, b, aj, y, ak, h, z, al, am, an, ao, ap, D, x, E int32
	var aq, ar, F, G, H, as, I, at, au, av, J, K, L, A, N, O int32
	var aw, ax, ay, az, u, aA, v, g, w, e, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, P, i, ba int32
	var bb, bc, bd, be, bf, bg, bh, Q, j, bi, bj, bk, bl, bm, bn, bo int32
	var bp, R, k, bq, br, bs, bt, bu, bv, bw, bx, S, l, by, bz, bA int32
	var bB, bC, bD, bE, bF, T, n, bG, bH, bI, bJ, bK, bL, bM, bN, U int32
	var o, bO, bP, bQ, bR, bS, bT, bU, bV, V, p, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, W, q, b4, b5, b6, b7, b8, b9, ca, cb, X, r, cc int32
	var cd, ce, cf, cg, ch, ci, cj, Y, s, ck, cl, cm, cn, co, cp, cq int32
	var cr, Z, t, cs, ct, cu, cv, cw, cx, cy, cz, cA, B, cB, C, aa int32
	var cC, cD, ab, ac, cE, ad, ae, cF, cG, f, cH, cI, cJ, cK, af, ag int32
	var ah int32
	var cL int64
	d = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aj = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	y = b + 8
	ak = m.G0
	h = ak - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == d {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	am = *(*int32)(unsafe.Add(a, uint32(al)+72))
	an = *(*int32)(unsafe.Add(a, uint32(am+56)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if z != ao {
		goto b
	}
	m.StepsLeft = c - 1
	ap = Fn5435(m, l0, y)
	a = m.M
	c = m.StepsLeft
	A = ap
c:
	m.G0 = h + 16
	N = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	if A != 0 {
		goto d
	}
	af = O
	ag = N
	ah = d
e:
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	m.G0 = b + 48
	m.StepsLeft = c
	return ah
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if D == 45 {
		goto g
	}
	x = D
h:
	if base.B2i32(28 <= uint32(x))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(x)%32))&1 == 0) != 0 {
		goto f
	}
	E = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	F = Fn5881(m, l0, 25377512, aq, z, ar, E)
	a = m.M
	c = m.StepsLeft
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	if F != 0 {
		goto i
	}
	J = E
	K = H
	L = G
j:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	A = J
	goto c
g:
	x = 2
	goto h
i:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	I = 0
	m.StepsLeft = c - 1
	at = Fn1633(m, l0, x, base.B2i32(as != I), h+12, I)
	a = m.M
	c = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = at
	K = av
	L = au
	goto j
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -515396075519
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	u = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	g = b + 32
	w = b + 44
	e = b + 16
	m.StepsLeft = c - 1
	aB = Fn6838(m, l0, g, w, e, 1)
	a = m.M
	c = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aB == 0 {
		f = d
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	m.StepsLeft = c - 1
	aI = Fn6838(m, l0, g, w, e, 1)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aI == 0 {
		f = d
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	m.StepsLeft = c - 1
	aP = Fn6838(m, l0, g, w, e, 1)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aP == 0 {
		f = d
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	m.StepsLeft = c - 1
	aW = Fn6838(m, l0, g, w, e, 1)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aW == 0 {
		f = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[8])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	m.StepsLeft = c - 1
	a3 = Fn6838(m, l0, g, w, e, 1)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if a3 == 0 {
		f = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+568))
	a9 = m.G0
	P = 16
	i = a9 - P
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 48
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	m.StepsLeft = c - 1
	bb = Fn6838(m, l0, g, i+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	m.G0 = i + P
	if bb == 0 {
		f = d
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+572))
	bh = m.G0
	Q = 16
	j = bh - Q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 48
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bi
	m.StepsLeft = c - 1
	bj = Fn6838(m, l0, g, j+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = j + Q
	if bj == 0 {
		f = d
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[8])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+576))
	bp = m.G0
	R = 16
	k = bp - R
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 48
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq
	m.StepsLeft = c - 1
	br = Fn6838(m, l0, g, k+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	m.G0 = k + R
	if br == 0 {
		f = d
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+592))
	bx = m.G0
	S = 16
	l = bx - S
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 48
	by = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = by
	m.StepsLeft = c - 1
	bz = Fn6838(m, l0, g, l+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	m.G0 = l + S
	if bz == 0 {
		f = d
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[8])))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+596))
	bF = m.G0
	T = 16
	n = bF - T
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 48
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bG
	m.StepsLeft = c - 1
	bH = Fn6838(m, l0, g, n+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	m.G0 = n + T
	if bH == 0 {
		f = d
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[8])))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+840))
	bN = m.G0
	U = 16
	o = bN - U
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0 + 48
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bO
	m.StepsLeft = c - 1
	bP = Fn6838(m, l0, g, o+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	m.G0 = o + U
	if bP == 0 {
		f = d
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[8])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+976))
	bV = m.G0
	V = 16
	p = bV - V
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0 + 48
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bW
	m.StepsLeft = c - 1
	bX = Fn6838(m, l0, g, p+12, e, 1)
	a = m.M
	c = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	m.G0 = p + V
	if bX == 0 {
		f = d
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[8])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+2060))
	b3 = m.G0
	W = 16
	q = b3 - W
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0 + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b4
	m.StepsLeft = c - 1
	b5 = Fn6838(m, l0, g, q+12, e, 1)
	a = m.M
	c = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	m.G0 = q + W
	if b5 == 0 {
		f = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[8])))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+2064))
	cb = m.G0
	X = 16
	r = cb - X
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l0 + 48
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cc
	m.StepsLeft = c - 1
	cd = Fn6838(m, l0, g, r+12, e, 1)
	a = m.M
	c = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	m.G0 = r + X
	if cd == 0 {
		f = d
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[8])))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+2068))
	cj = m.G0
	Y = 16
	s = cj - Y
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l0 + 48
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ck
	m.StepsLeft = c - 1
	cl = Fn6838(m, l0, g, s+12, e, 1)
	a = m.M
	c = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	m.G0 = s + Y
	if cl == 0 {
		f = d
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[8])))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+1984))
	cr = m.G0
	Z = 16
	t = cr - Z
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l0 + 48
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cs
	m.StepsLeft = c - 1
	ct = Fn6838(m, l0, g, t+12, e, 1)
	a = m.M
	c = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	m.G0 = t + Z
	if ct == 0 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL | -498216206336
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz | 4
	m.StepsLeft = c - 1
	cA = Fn6838(m, l0, l2, w, e, 2)
	a = m.M
	c = m.StepsLeft
	if cA != 0 {
		goto k
	}
	ae = d
l:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	f = ae
a:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = cK
	ag = cJ
	ah = f
	goto e
k:
	B = 16384
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(cB)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if B != aa&B {
		goto m
	}
	ad = 1
n:
	ae = ad
	goto l
m:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ac = 31
	m.StepsLeft = c - 1
	cE = Fn5878(m, l0, l2, B|aa, cD, int32(uint32(ab)>>6)&(ab<<27>>(uint(ac)%32))&ac)
	a = m.M
	c = m.StepsLeft
	ad = cE
	goto n
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, o, w, ac, ad, ae, af, ag, f, x, ah, y, ai, aj, ak int32
	var al, am, an, d, r, ao, z, ap, A, B, aq, ar, C, D, as, at int32
	var h, e, au, av, aw, E, ax, ay, az, aA, g, aB, s, aC, F, t int32
	var G, aD, H, I, J, K, L, N, O, aE, P, Q, i, R, aF, aG int32
	var S, T, U int32
	var l, aH, j, p, V, aI, W, X, k int64
	var u, Y, aJ, Z, q, aa, n, v float64
	ab = m.G0
	c = ab - 48
	m.G0 = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&-4294967296 != -498216206336 {
		j = l
		goto d
	}
	o = base.I32_wrap_i64(l)
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 25361976 {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ae&48 != 0 {
		j = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag != 25437567 {
		j = l
		goto d
	}
	f = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ah&48 != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ai != 25437567 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+672))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if ak == am {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if an != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	r = d & -1048576
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao != 0 {
		h = d
		goto b
	}
	z = r - -64
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(d)>>6)&16380-256)))))
	A = int32(uint32(d) >> 3)
	if int32(uint32(ap)>>(uint(A)%32))&1 != 0 {
		h = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aq != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ar == 1 {
		h = d
		goto b
	}
	C = 1
	D = A&131071 + C
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(at)>>(uint(D)%32))&C == as {
		h = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	h = d
b:
	e = h
c:
	if e != 0 {
		goto o
	}
p:
	if e == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 25361976 {
		s = e
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = aH
d:
	if 18446743528248705024 <= uint64(j) {
		goto r
	}
	E = 0
s:
	switch E {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto t
	case 6:
		goto u
	case 8:
		goto v
	case 10:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.G0 = c + 48
	m.StepsLeft = b
	return S
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	F = 16
	u = *(*float64)(unsafe.Add(a, uint32(s+F)))
	if l1 != 0 {
		goto B
	}
	t = 8637704
C:
	p = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(p) <= 18446743536838639615 {
		goto D
	}
	G = 0
	m.StepsLeft = b - 1
	aD = Fn1672(m, l0, t, c+24)
	a = m.M
	b = m.StepsLeft
	if aD == G {
		R = G
		goto E
	}
F:
	if base.F64_ne(u, u) != 0 {
		goto G
	}
	V = base.I64_trunc_sat_f64_s(u)
	aI = base.I64_div_u_s(V+46387767571200000, int64(86400000))
	H = 3
	I = base.I32_wrap_i64(aI)<<2 | H
	J = 146097
	K = base.I32_div_u_s(I, J)
	L = I - K*J | H
	W = base.I64_extend_i32_u(L) * 2939745
	N = -696719417
	O = L * 2939745
	aE = base.I32_div_u_s(O, int32(11758980))
	P = int32(uint32(aE*2141+132377) >> 16)
	if uint32(N) < uint32(O) {
		goto H
	}
	Q = P
I:
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Z = Fn1377(m, base.F64_convert_i32_s(K*100+base.I32_wrap_i64(int64(uint64(W)>>32))+base.B2i32(uint32(N) < uint32(base.I32_wrap_i64(W)))-1468000), base.F64_convert_i32_s(Q), aJ)
	a = m.M
	b = m.StepsLeft
	X = base.I64_rem_s(V, int64(86400000))
	if uint64(base.I64_reinterpret_f64(Z)&9223372036854775807) < 9218868437227405312 {
		goto J
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
K:
	if base.F64_le(base.F64_abs(q), float64(8.64e+15)) == 0 {
		n = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	aa = float64(0)
	if base.F64_eq(q, aa) != 0 {
		n = aa
		goto g
	}
	n = base.F64_add(base.F64_trunc(q), float64(0))
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i+72))) = k
	*(*int64)(unsafe.Add(a, uint32(i - -64))) = k
	*(*int64)(unsafe.Add(a, uint32(i+56))) = k
	*(*int64)(unsafe.Add(a, uint32(i+48))) = k
	*(*int64)(unsafe.Add(a, uint32(i+40))) = k
	*(*int64)(unsafe.Add(a, uint32(i+32))) = k
	if base.F64_ne(n, n) != 0 {
		goto L
	}
	v = n
M:
	*(*float64)(unsafe.Add(a, uint32(i+16))) = v
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
N:
	R = 1
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = R
	T = aF
	U = aG
	goto f
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	S = 0
	T = aB
	U = l0 + 12
	goto f
i:
	s = o
	goto e
k:
	e = f
	goto c
l:
	e = f
	goto c
m:
	e = f
	goto c
n:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
o:
	if f != e {
		f = e
		goto j
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8503605
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto h
v:
	g = 8477382
	goto a
w:
	g = 8534366
	goto a
x:
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = aA
	goto a
y:
	g = 8411591
	goto a
A:
	g = 8479425
	goto a
z:
	g = 8493787
	goto a
t:
	g = 8480040
	goto a
u:
	g = 8529440
	goto a
r:
	E = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto s
B:
	t = l2 + F
	goto C
D:
	if uint64(p) < 18446743528248705024 {
		goto O
	}
	Y = base.F64_convert_i32_s(base.I32_wrap_i64(p))
P:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Y
	goto F
O:
	Y = base.F64_reinterpret_i64(p)
	goto P
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto N
H:
	Q = P - 12
	goto I
J:
	q = base.F64_add(base.F64_mul(Z, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(X>>63)&86400000+base.I32_wrap_i64(X)))
	goto K
L:
	v = math.Float64frombits(uint64(0x7ff8000000000000))
	goto M
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, ak, E, F, G, H, al, am, k, I, J, K, L, an, N int32
	var ao, ap, aq, O, ar, as, r, at, s, au, av, aw, P, ax, g, Q int32
	var ay, t, R, d, j, h, l, az, u, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, n, v, aK, S, T, aL, aM, aN, aO, U, V, w, x int32
	var W, aP, aQ, aR, aS, X, aT, y, z, Y, Z, o, aU, aV, aW, aa int32
	var aX, aY, ab, aZ, a0, A, B, ac, a1, a2, a3, e int32
	var C, i, D, p, ad, a4, ae, af, ag, a5 int64
	var a6, f, q, ah, ai float64
	aj = m.G0
	c = aj - 128
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = ak + 16
	C = *(*int64)(unsafe.Add(a, uint32(E)))
	if C&-4294967296 == -541165879296 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	am = m.G0
	k = am - 16
	m.G0 = k
	I = c + 32
	i = *(*int64)(unsafe.Add(a, uint32(I)))
	if i&-4294967296 == -541165879296 {
		goto j
	}
	if uint64(i) < 18446743528248705024 {
		f = base.F64_reinterpret_i64(i)
		goto d
	}
	if uint64(i) <= 18446743536838639615 {
		f = base.F64_convert_i32_s(base.I32_wrap_i64(i))
		goto d
	}
	m.StepsLeft = b - 1
	an = Fn1672(m, l0, I, k+8)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		N = 0
		goto k
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	f = a6
d:
	D = 0
	if base.F64_eq(f, float64(0)) != 0 {
		p = D
		goto c
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto l
	}
	q = base.F64_add(base.F64_trunc(f), float64(0))
m:
	if base.F64_le(q, float64(0)) != 0 {
		p = D
		goto c
	}
	ah = float64(9.007199254740991e+15)
	if base.F64_gt(q, ah) != 0 {
		goto n
	}
	ai = q
o:
	p = base.I64_trunc_sat_f64_u(ai)
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = p
p:
	N = 1
k:
	m.G0 = k + 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if N == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = aq + 16
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if ar&10 == 0 {
		goto s
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(as)+4)))
	if uint64(ad) <= uint64(a4) {
		af = ad
		goto e
	}
	r = 0
	m.StepsLeft = b - 1
	at = Fn2299(m, l0, l1, r)
	a = m.M
	b = m.StepsLeft
	if at == r {
		e = r
		goto a
	}
	if l3 != 0 {
		goto t
	}
	ae = -532575944704
u:
	*(*int64)(unsafe.Add(a, uint32(l4))) = ae
	e = 1
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
i:
	F = base.I32_wrap_i64(C)
	G = 0
	if G < F {
		goto v
	}
	H = G
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(H)
	O = E
	goto r
v:
	H = F
	goto w
j:
	J = base.I32_wrap_i64(i)
	K = 0
	if K < J {
		goto x
	}
	L = K
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(L)
	goto p
x:
	L = J
	goto y
l:
	if base.F64_eq(f, f) != 0 {
		q = f
		goto m
	}
	p = D
	goto c
n:
	ai = ah
	goto o
q:
	e = 0
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(s)+72))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+920))
	if aw != 0 {
		goto f
	}
	P = 0
	ax = m.G0
	g = ax - 16
	m.G0 = g
	m.StepsLeft = b - 1
	Q = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if Q == P {
		goto z
	}
	d = Q
A:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672960
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = ag
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	m.StepsLeft = b - 1
	Fn2303(m, d+100, g+12)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if h == j {
		goto b
	}
	l = h & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if az != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aA == 0 {
		goto b
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aC == 1 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, h, aJ)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	m.StepsLeft = b - 1
	Fn2303(m, d+116, g+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = n
	v = d
D:
	m.G0 = g + 16
	if v == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+72))
	S = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+920))
	*(*int32)(unsafe.Add(a, uint32(S)+920)) = v
	if T == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aL = Fn6637(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
f:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+56)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+920))
	if aO == 0 {
		goto F
	}
	U = base.I32_wrap_i64(af)
	if l3 != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	Z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	o = 0
	m.StepsLeft = b - 1
	aU = Fn2319(m, l0, l1, l2, U, c+24)
	a = m.M
	b = m.StepsLeft
	switch aU + 1 {
	case 0:
		A = o
		B = o
		goto g
	case 1:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 36
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aW+40)))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(a5)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + 12
	m.StepsLeft = b - 1
	aa = Fn2278(m, l0, c+20, l2, c+24, l4)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto I
	}
	ab = o
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	A = ab
	B = aa
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z != ac {
		goto K
	}
L:
	if B == 0 {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+32))))
	if a2&10 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	a3 = Fn2299(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	e = a3
	goto a
s:
	af = 0
	goto e
t:
	ae = -515396075520
	goto u
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = 0
	m.StepsLeft = b - 1
	R = Fn5610(m, ay, t, 128, t, l0)
	a = m.M
	b = m.StepsLeft
	if R == t {
		v = P
		goto D
	}
	d = R
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto b
	}
	goto C
E:
	e = 0
	goto a
F:
	e = 0
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	V = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	m.StepsLeft = b - 1
	w = Fn2319(m, l0, l1, l2, U, c+24)
	a = m.M
	b = m.StepsLeft
	if w == -1 {
		y = l3
		z = 0
		goto h
	}
	x = 1
	W = base.B2i32(w == x)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+32))))
	if aQ&10 == 0 {
		y = W
		z = x
		goto h
	}
	if w == x {
		goto O
	}
	X = 0
P:
	m.StepsLeft = b - 1
	aT = Fn2299(m, l0, l1, X)
	a = m.M
	b = m.StepsLeft
	y = W
	z = aT
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if V != Y {
		goto Q
	}
R:
	if z == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(y)&1 | -515396075520
	e = 1
	goto a
O:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	X = aS
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	e = 0
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -532575944704
	A = o
	B = 1
	goto g
I:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ab = aY
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	e = 0
	goto a
N:
	e = 1
	goto a
}
func Fn2435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, ck, B, aM, e, g, aN, O, cl, aO, s, aP, aQ, aR, P int32
	var cm, aS, aT, aU, C, Q, R, S, aV, aW, aX, T, aY, U, aZ, a0 int32
	var V, W, a1, a2, X, a3, Y, a4, l, n, a5, cn, co, a6, cp, cq int32
	var Z, cr, a7, a8, cs, a9, t, ba, bb, bc, aa, ct, bd, be, bf, D int32
	var ab, ac, ad, bg, bh, bi, ae, bj, af, bk, bl, ag, ah, bm, bn, ai int32
	var bo, aj, bp, o, p, bq, cu, ak, cv, cw, j, al, cx, br, bs, bt int32
	var bu, bv, bw, k, cy, E, u, am, cz, v, F, cA, G, cB, cC, d int32
	var w, cD, x, H, cE, an, cF, cG, cH, cI, cJ, cK, cL, cM, cN, h int32
	var bx, ao, by, bz, bA, ap, cO, bB, bC, bD, I, aq, bE, ar, as, bF int32
	var bG, at, bH, bI, bJ, au, bK, av, aw, ax, cP, bL, bM, ay, cQ, bN int32
	var bO, cR, cS, cT, cU, az, cV, cW, cX, cY, cZ, bP, aA, bQ, bR, aB int32
	var aC, bS, bT, bU, J, aD, bV, aE, c0, c1, aF, bW, c2, aG, aH, bX int32
	var bY, bZ, c3, i, c4, b0, c5, b1, K, c6, b2, c7, c8, b3, c9, da int32
	var b4, L, q, db, y, dc, b5, r, b6, dd, de, b7, b8, df, aI, b9 int32
	var ca, dg, dh, N, di, cb, cc, dj, aJ, dk, dl, dm, dn, cd, do, ce int32
	var cf int32
	var z, dp, dq, aK, A, dr, ds, cg, dt, du, ch, dv, ci, cj, dw, dx int64
	var aL, dy, dz, dA, dB int64
	_ = dm
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ck == 1 {
		goto l
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bw)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k != 0 {
		goto m
	}
	E = 0
n:
	u = k + E<<2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	am = u + E<<4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	if k == 0 {
		G = u
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(cz) {
		G = u
		goto j
	}
	v = E<<2 + k + 16
	F = k + 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(v) {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cA) < 2 {
		v = v + 16
		F = F + 4
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	G = v
j:
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 32
	if G != am {
		goto q
	}
r:
	y = f + -40
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if dc != 1 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dB = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = dB + 256
	r = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	b7 = 32 - de
	b8 = int32(1) << (uint(b7) % 32)
	df = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if df != 0 {
		goto s
	}
	aI = 0
t:
	if uint32(b6+dd) < uint32(int32(uint32(aI*3)>>2)) {
		goto e
	}
	b9 = 2
	if uint32(b6) < uint32(int32(uint32(aI)>>(uint(b9)%32))) {
		goto u
	}
	ca = b8
v:
	m.StepsLeft = b - 1
	dg = Fn2367(m, r, ca)
	a = m.M
	b = m.StepsLeft
	if dg != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2442(m, r)
	a = m.M
	b = m.StepsLeft
e:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if dh != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+16))
	di = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cb = di << 2
	if 12 <= uint32(cb) {
		goto w
	}
	aJ = 4
x:
	dk = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dk == 0 {
		goto f
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if int32(uint32(aJ)>>(uint(32-dl)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	dm = Fn2367(m, N, aJ)
	a = m.M
	b = m.StepsLeft
f:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cd = dn
y:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	ce = 1
	cf = do ^ ce | base.B2i32(cd != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cf)
	m.G0 = c - -64
	m.StepsLeft = b
	return (cf ^ -1) & ce
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aM == 0 {
		goto z
	}
	e = B
	g = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = f + -40
	O = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cl == O {
		l = O
		n = O
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	aO = base.I32_wrap_i64(z)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aQ = 32 - aP
	if s != 0 {
		goto B
	}
	aR = 0
C:
	P = s + aR<<2
	if z&-4294967296 == -485331304448 {
		goto D
	}
	aS = -1640531527
	aT = (base.I32_wrap_i64(int64(uint64(z)>>32)) ^ base.I32_rotl(aO*aS, int32(5))) * aS
E:
	aU = aT * -1640531527
	if uint32(aU) <= 1 {
		goto F
	}
	C = aU & -2
G:
	Q = int32(uint32(C) >> (uint(aP) % 32))
	R = P + Q<<4
	S = s + Q<<2
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if aV == 0 {
		l = R
		n = S
		goto a
	}
	if C == aV&-2 {
		goto H
	}
I:
	aW = -1
	aX = int32(int64(aW<<(uint(aQ)%32)) ^ int64(aW))
	T = aX & (Q + 1)
	aY = P + T<<4
	U = s + T<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aZ == 0 {
		l = aY
		n = U
		goto a
	}
	a0 = T
	V = 2
	W = aY
	a1 = aZ
	a2 = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == a1&-2 {
		goto K
	}
L:
	X = (a0 + V) & aX
	a3 = P + X<<4
	Y = s + X<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4 != 0 {
		a0 = X
		V = V + 1
		W = a3
		a1 = a4
		a2 = Y
		goto J
	}
	l = a3
	n = Y
a:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a5 != 0 {
		goto M
	}
N:
	aK = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(aK) < 18446743571198377984 {
		j = g
		goto b
	}
	a6 = base.I32_wrap_i64(aK)
	cp = 0
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	if cq&1 == cp {
		j = g
		goto b
	}
	Z = 0
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	a7 = -8
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(cr&a7) | aK&-4294967296
	a8 = f + a7
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cs == Z {
		o = Z
		p = Z
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	a9 = base.I32_wrap_i64(A)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bb = 32 - ba
	if t != 0 {
		goto O
	}
	bc = 0
P:
	aa = t + bc<<2
	if A&-4294967296 == -485331304448 {
		goto Q
	}
	bd = -1640531527
	be = (base.I32_wrap_i64(int64(uint64(A)>>32)) ^ base.I32_rotl(a9*bd, int32(5))) * bd
R:
	bf = be * -1640531527
	if uint32(bf) <= 1 {
		goto S
	}
	D = bf & -2
T:
	ab = int32(uint32(D) >> (uint(ba) % 32))
	ac = aa + ab<<4
	ad = t + ab<<2
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bg == 0 {
		o = ac
		p = ad
		goto c
	}
	if D == bg&-2 {
		goto U
	}
V:
	bh = -1
	bi = int32(int64(bh<<(uint(bb)%32)) ^ int64(bh))
	ae = bi & (ab + 1)
	bj = aa + ae<<4
	af = t + ae<<2
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if bk == 0 {
		o = bj
		p = af
		goto c
	}
	bl = ae
	ag = 2
	ah = bj
	bm = bk
	bn = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == bm&-2 {
		goto X
	}
Y:
	ai = (bl + ag) & bi
	bo = aa + ai<<4
	aj = t + ai<<2
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bp != 0 {
		bl = ai
		ag = ag + 1
		ah = bo
		bm = bp
		bn = aj
		goto W
	}
	o = bo
	p = aj
c:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(a8))) = o
	cg = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bq = base.I32_wrap_i64(cg)
	if bq == 0 {
		j = g
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(cg)>>32)))))
	if uint32(cu) < 2 {
		j = g
		goto b
	}
	ak = bq
Z:
	m.StepsLeft = b - 1
	Fn2436(m, f+-8, f+-12, e, ak)
	a = m.M
	b = m.StepsLeft
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if cv == 1 {
		goto aa
	}
ab:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if cw != 1 {
		j = g
		goto b
	}
	if e != g {
		goto ac
	}
ad:
	j = g + 8
b:
	al = e + 8
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if al != cx+br<<3 {
		e = al
		g = j
		goto A
	}
	bs = al
	bt = br
	bu = j
ae:
	bv = bt - (bs-bu)>>3
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bv
	cd = bv
	goto y
z:
	bs = B + aM<<3
	bt = 0
	bu = B
	goto ae
B:
	aR = int32(1) << (uint(aQ) % 32)
	goto C
D:
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = cm
	goto E
F:
	C = -2
	goto G
H:
	dp = *(*int64)(unsafe.Add(a, uint32(R)))
	if dp == z {
		l = R
		n = S
		goto a
	}
	goto I
K:
	dq = *(*int64)(unsafe.Add(a, uint32(W)))
	if dq == z {
		l = W
		n = a2
		goto a
	}
	goto L
M:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1 < uint32(co) {
		ak = a5
		goto Z
	}
	goto N
O:
	bc = int32(1) << (uint(bb) % 32)
	goto P
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	be = ct
	goto R
S:
	D = -2
	goto T
U:
	dr = *(*int64)(unsafe.Add(a, uint32(ac)))
	if dr == A {
		o = ac
		p = ad
		goto c
	}
	goto V
X:
	ds = *(*int64)(unsafe.Add(a, uint32(ah)))
	if ds == A {
		o = ah
		p = bn
		goto c
	}
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn2437(m, l0+32, ak, e, e)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	dt = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dt
	goto ad
m:
	E = bw << (uint(32-cy) % 32)
	goto n
q:
	cC = m.G1
	d = l0 - -64
	w = G
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = du
	m.StepsLeft = b - 1
	Fn2436(m, f+-50, f+-12, f+-48, w)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if cD == 1 {
		goto ag
	}
ah:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if cT != 1 {
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cU&1 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(cV)>>1)) <= uint32(az) {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cW == az {
		goto ai
	}
	b2 = az
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c7+b2<<3))) = dA
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c8 + 1
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = da + 4
	q = c9 + 16
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b4) <= uint32(q) {
		goto al
	}
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(db) < 2 {
		L = L + 4
		q = q + 16
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	if q != b4 {
		w = q
		goto af
	}
	goto r
ag:
	ch = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(ch) < 18446743571198377984 {
		goto d
	}
	x = base.I32_wrap_i64(ch)
	H = x & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if cE != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+32))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if cF == 0 {
		goto d
	}
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(cG)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if cH == 1 {
		goto am
	}
an:
	cL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cL, x, cN)
	a = m.M
	b = m.StepsLeft
d:
	dv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = dv
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ci
	*(*int64)(unsafe.Add(a, uint32(c))) = ci
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bx = f + -48
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ao))) = cj
	dw = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cj
	dx = *(*int64)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	Fn2366(m, h, c)
	a = m.M
	b = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(bx)))
	by = base.I32_wrap_i64(aL)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bA = 32 - bz
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aL&-4294967296 == -485331304448 {
		goto ao
	}
	bB = -1640531527
	bC = (base.I32_wrap_i64(int64(uint64(aL)>>32)) ^ base.I32_rotl(by*bB, int32(5))) * bB
ap:
	bD = bC * -1640531527
	if uint32(bD) <= 1 {
		goto aq
	}
	I = bD & -2
ar:
	aq = int32(uint32(I) >> (uint(bz) % 32))
	bE = 2
	ar = ap + aq<<(uint(bE)%32)
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(as) < uint32(bE) {
		goto as
	}
	bG = -1
	at = 1
	bH = as
	bI = ar
	bJ = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH | au
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = (at + bJ) & int32(int64(bG<<(uint(bA)%32))^int64(bG))
	aw = bK + av<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(au) < uint32(ax) {
		at = at + au
		bH = ax
		bI = aw
		bJ = av
		goto at
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bL = ax
	bM = aw
	ay = bK + int32(1)<<(uint(32-cP)%32)<<2 + av<<4
au:
	if bL == 1 {
		goto av
	}
	bO = I
aw:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(ay))) = dx
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cR + 1
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(cS)
	goto ah
am:
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(cC+172)))
	if cJ != cK {
		goto d
	}
	goto an
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bC = cO
	goto ap
aq:
	I = -2
	goto ar
as:
	if ap != 0 {
		goto ax
	}
	bF = 0
ay:
	bL = as
	bM = ar
	ay = ap + bF<<2 + aq<<4
	goto au
ax:
	bF = int32(1) << (uint(bA) % 32)
	goto ay
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cQ - bN
	bO = I | bN
	goto aw
k:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b3
	goto g
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cX == 8 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto aA
	}
	aE = 1
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	m.StepsLeft = b - 1
	aF = Fn3406(m, c0+996, aE<<3, c1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto aC
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c2 == 0 {
		goto aD
	}
	aG = aF
	aH = bW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = dz
	bX = 8
	bY = aH + bX
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bY) < uint32(bZ+c3<<3) {
		aG = aG + bX
		aH = bY
		goto aE
	}
	i = bZ
aF:
	if i == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = c4 + 996
	if i&1048575 == 0 {
		goto aG
	}
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i&-1048576|int32(uint32(i)>>17)&4)+192))))
	if int32(uint32(c5)>>(uint(int32(uint32(i)>>14))%32))&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3417(m, b0, i)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF
	b1 = 1
aH:
	K = b1
i:
	if K == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b2 = c6
	goto aj
az:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bP = 0
	m.StepsLeft = b - 1
	aA = Fn3408(m, cY+996, 8, cZ, bP)
	a = m.M
	b = m.StepsLeft
	if aA == bP {
		b1 = 0
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != 0 {
		goto aI
	}
aJ:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	K = bU
	goto i
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = aA
	aC = bR
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = dy
	bS = 8
	bT = aC + bS
	if uint32(bT) < uint32(bR+bQ<<3) {
		aB = aB + bS
		aC = bT
		goto aK
	}
	goto aJ
aA:
	if !(134217727 < uint32(J)) {
		aD = 1
		bV = J << 4
		aE = J<<(uint(aD)%32) | base.B2i32(7 < uint32(aD<<(uint(0-base.I32_clz(bV-aD))%32)-bV))
		goto aB
	}
	K = 0
	goto i
aC:
	K = 0
	goto i
aD:
	i = bW
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3416(m, b0, i)
	a = m.M
	b = m.StepsLeft
	goto h
s:
	aI = b8
	goto t
u:
	ca = b9 << (uint(b7) % 32)
	goto v
w:
	cc = 1
	dj = base.I32_div_u_s(cb|2, int32(3))
	aJ = cc << (uint(0-base.I32_clz(dj-cc)) % 32)
	goto x
}
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ca, k, am, cb, w, an, q, h, cc, cd, ce, cf, ao, ap, cg, aq int32
	var ar, F, i, ch, ci, G, cj, ck, cl, as, at, cm, H, cn, co, cp int32
	var au, x, cq, av, I, aw, J, ax, K, ay, cr, az, aA, aB, aC, e int32
	var cs, l, ct, cu, cv, cw, cx, cy, cz, aD, cA, cB, cC, cD, cE, L int32
	var cF, cG, aE, aF, d, aG, c, n, aH, N, aI, aJ, aK, aL, aM, O int32
	var aN, aO, aP, P, Q, aQ, aR, aS, aT, aU, aV, aW, r, j, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, y, a5, a6, a7, R, a8, a9, ba, S, bb int32
	var bc, bd, T, be, cH, bf, z, U, bg, s, cI, cJ, f, cK, t, bh int32
	var V, bi, A, bj, bk, bl, bm, W, bn, bo, bp, cL, bq, br, bs, bt int32
	var bu, X, Y, Z, bv, cM, bw, bx, by, aa, ab, bz, cN, cO, bA, bB int32
	var cP, cQ, B, cR, o, p, bC, cS, bD, C, bE, cT, ac, bF, cU, bG int32
	var bH, bI, cV, ad, bJ, cW, bK, bL, cX, cY, cZ, c0, c1, c2, bM, u int32
	var c3, c4, g, c5, v, bN, ae, bO, D, bP, bQ, bR, bS, af, bT, bU int32
	var bV, c6, bW, bX, bY, bZ, b0, ag, ah, ai, b1, c7, b2, b3, b4, aj int32
	var ak, b5, c8, c9, b6, b7, da, db, E, dc, b8, b9, dd, de, al int32
	var df int64
	_, _, _, _, _, _, _, _, _ = cc, cd, ce, cq, cA, cF, cR, dc, de
	ca = m.G0
	k = ca - 16
	m.G0 = k
	am = 2
	if base.B2i32(1073741824 < uint32(l1))|base.B2i32(536870911 < uint32(l1)) != 0 {
		al = am
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = l1 << 3
	m.StepsLeft = b - 1
	q = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		al = am
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = 48
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ce = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(an)))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(cf) < uint32(ao) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+968))
	if cg != 0 {
		goto c
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if ar == -1 {
		goto l
	}
	F = ar
m:
	if uint32(aq) < uint32(F) {
		goto c
	}
	i = ap + 832
	ch = 5
	ci = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ci+172)))
	cj = *(*int32)(unsafe.Add(a, uint32(G)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+968))
	if ck != 0 {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(as)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(aq) | base.I64_extend_i32_u(F)<<32
	if cl == at {
		goto n
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2316)) = uint8(cC)
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if cD != 99 {
		goto c
	}
o:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(ch))
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(cE)+68))
	cF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(L)+1260)), base.Ui32(int32(2))))
	cG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L)+1276)), uint32(cG))
	m.StepsLeft = b - 1
	Fn7353(m, L)
	a = m.M
	b = m.StepsLeft
c:
	if l1 == 0 {
		goto f
	}
	aE = l1 & 7
	aF = l1 << 2
	if uint32(l1) < 8 {
		goto p
	}
	d = q
	aG = l1 & 536870904
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	n = d + aF
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(d+aH))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aH))) = c
	N = 8
	*(*int32)(unsafe.Add(a, uint32(d+N))) = c
	*(*int32)(unsafe.Add(a, uint32(n+N))) = c
	aI = 12
	*(*int32)(unsafe.Add(a, uint32(d+aI))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aI))) = c
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(d+aJ))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aJ))) = c
	aK = 20
	*(*int32)(unsafe.Add(a, uint32(d+aK))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aK))) = c
	aL = 24
	*(*int32)(unsafe.Add(a, uint32(d+aL))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aL))) = c
	aM = 28
	*(*int32)(unsafe.Add(a, uint32(d+aM))) = c
	*(*int32)(unsafe.Add(a, uint32(n+aM))) = c
	O = d + 32
	aN = aG - N
	if aN != 0 {
		d = O
		aG = aN
		goto q
	}
	if aE == 0 {
		goto f
	}
	aO = O
	aP = O + l1<<2
r:
	P = aO
	Q = aP
	aQ = aE
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR
	aS = 4
	aT = aQ - 1
	if aT != 0 {
		P = P + aS
		Q = Q + aS
		aQ = aT
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	if uint32(l1) < 2 {
		goto t
	}
	aU = base.I32_clz(l1 - 1)
u:
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aU) | df&-256 + 256
	if w != 0 {
		goto v
	}
w:
	al = 1
e:
	m.G0 = k + 16
	m.StepsLeft = b
	return al
l:
	F = ao
	goto m
n:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	if H != G {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+112))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+968))
	if co&-2 == 2 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+112))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+3668)) = uint8(au)
	x = *(*int32)(unsafe.Add(a, uint32(H)+112))
	cq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(x)+944))
	if av == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+940))
	aw = av << 2
	J = aw - 4
	ax = 28
	if J&ax != ax {
		goto x
	}
	aC = I
y:
	if uint32(J) < 28 {
		goto h
	}
	e = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(l)
	ct = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(ct)+2316)) = uint8(l)
	cu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(cu)+2316)) = uint8(l)
	cv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(cv)+2316)) = uint8(l)
	cw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(cw)+2316)) = uint8(l)
	cx = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(cx)+2316)) = uint8(l)
	cy = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(cy)+2316)) = uint8(l)
	cz = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(cz)+2316)) = uint8(l)
	aD = e + 32
	if aD != I+aw {
		e = aD
		goto z
	}
h:
	cA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(int32(1))))
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if cB == 99 {
		goto o
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = I
	ay = 0 - (int32(uint32(J)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(az)
	aA = K + 4
	aB = ay + az
	if aB != 0 {
		K = aA
		ay = aB
		goto A
	}
	aC = aA
	goto y
p:
	aO = q
	aP = aF + q
	goto r
t:
	aU = 32
	goto u
v:
	aV = 32 - cb
	aW = int32(1) << (uint(aV) % 32)
	r = w
	j = w + aW<<2
	aX = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aY) < 2 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a0 = 32 - aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = aY & -2
	a3 = int32(uint32(a2) >> (uint(aZ) % 32))
	a4 = 2
	y = a1 + a3<<(uint(a4)%32)
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(a5) < uint32(a4) {
		goto C
	}
	a7 = -1
	R = 1
	a8 = y
	a9 = a3
	ba = a5
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba | S
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = (R + a9) & int32(int64(a7<<(uint(a0)%32))^int64(a7))
	bd = bc << 2
	T = bb + bd
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(S) < uint32(be) {
		R = R + S
		a8 = T
		a9 = bc
		ba = be
		goto D
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bf = T
	z = bb + int32(1)<<(uint(32-cH)%32)<<2 + bd
E:
	*(*int32)(unsafe.Add(a, uint32(bf))) = a2
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if U != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(c2) < 2 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if bM == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(bM&-1048576)))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if c3 != 1 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if j == c4 {
		goto G
	}
	g = u + 128
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c5 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bN = -2
	ae = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bO = ae * -480352335
	if uint32(bO) <= 1 {
		goto H
	}
	D = bO & bN
I:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bQ = int32(uint32(D) >> (uint(bP) % 32))
	bR = bQ << 2
	bS = v + bR
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if af == 0 {
		goto a
	}
	bT = 32 - bP
	if v != 0 {
		goto J
	}
	bU = 0
K:
	bV = v + bU<<2
	if D == af&-2 {
		goto L
	}
M:
	bW = -1
	bX = int32(int64(bW<<(uint(bT)%32)) ^ int64(bW))
	bY = bX & (bQ + 1)
	bZ = v + bY<<2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		goto a
	}
	ag = 2
	ah = b0
	ai = bY
	b1 = bZ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == ah&-2 {
		goto O
	}
P:
	b2 = (ag + ai) & bX
	b3 = v + b2<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 != 0 {
		ag = ag + 1
		ah = b4
		ai = b2
		b1 = b3
		goto N
	}
a:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	b8 = 4
	b9 = aX + 1
	if b9 != aW {
		r = r + b8
		j = j + b8
		aX = b9
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dd)+48)), base.Ui32(int32(8)<<(uint(aV)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto w
C:
	if a1 != 0 {
		goto Q
	}
	a6 = 0
R:
	bf = y
	z = y + a6<<2
	goto E
Q:
	a6 = int32(1) << (uint(a0) % 32)
	goto R
F:
	bg = U & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cI != 1 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if j == cJ {
		goto S
	}
	f = s + 128
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cK == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = -2
	V = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bi = V * -480352335
	if uint32(bi) <= 1 {
		goto T
	}
	A = bi & bh
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bk = int32(uint32(A) >> (uint(bj) % 32))
	bl = bk << 2
	bm = t + bl
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if W == 0 {
		goto b
	}
	bn = 32 - bj
	if t != 0 {
		goto V
	}
	bo = 0
W:
	bp = t + bo<<2
	if A == W&-2 {
		goto X
	}
Y:
	bq = -1
	br = int32(int64(bq<<(uint(bn)%32)) ^ int64(bq))
	bs = br & (bk + 1)
	bt = t + bs<<2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		goto b
	}
	X = 2
	Y = bu
	Z = bs
	bv = bt
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == Y&-2 {
		goto aa
	}
ab:
	bw = (X + Z) & br
	bx = t + bw<<2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by != 0 {
		X = X + 1
		Y = by
		Z = bw
		bv = bx
		goto Z
	}
b:
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	p = o + 128
	bC = k + 8
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if cS != 1 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+256))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bE != 0 {
		goto ac
	}
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if bI != 0 {
		goto ae
	}
af:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if cX != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(c0) < uint32(c1) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 20)
	a = m.M
	b = m.StepsLeft
d:
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto b
T:
	A = bh
	goto U
V:
	bo = int32(1) << (uint(bn) % 32)
	goto W
j:
	if uint32(aa) < 2 {
		goto b
	}
	if aa&1 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = 1
	bB = cO - bA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bB
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ != 0 {
		goto ak
	}
	B = 0
al:
	if base.B2i32(uint32(B) < 5)|base.B2i32(uint32(int32(uint32(B)>>2)) < uint32(bB)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cR = Fn1135(m, f, int32(uint32(B)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
X:
	cL = *(*int32)(unsafe.Add(a, uint32(bl+bp)))
	if cL == V {
		aa = W
		ab = bm
		goto j
	}
	goto Y
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(bp+Z<<2)))
	if cM == V {
		aa = Y
		ab = bv
		goto j
	}
	goto ab
ai:
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	cN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cN + bz
	goto aj
ak:
	B = bA << (uint(32-cP) % 32)
	goto al
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ac = cT
	bF = bE << 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bD-cU) <= 1048575 {
		goto d
	}
	bG = 4
	bH = bF - bG
	if bH != 0 {
		ac = ac + bG
		bF = bH
		goto an
	}
	goto ad
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(C)+80))
	ad = cV
	bJ = bI << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bD-cW) <= 1048575 {
		goto d
	}
	bK = 4
	bL = bJ - bK
	if bL != 0 {
		ad = ad + bK
		bJ = bL
		goto ao
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cY = Fn1535(m, p, o+156)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto am
	}
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto a
H:
	D = bN
	goto I
J:
	bU = int32(1) << (uint(bT) % 32)
	goto K
k:
	if uint32(aj) < 2 {
		goto a
	}
	if aj&1 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = 1
	b7 = c9 - b6
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b7
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if db != 0 {
		goto ar
	}
	E = 0
as:
	if base.B2i32(uint32(E) < 5)|base.B2i32(uint32(int32(uint32(E)>>2)) < uint32(b7)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dc = Fn1135(m, g, int32(uint32(E)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(bR+bV)))
	if c6 == ae {
		aj = af
		ak = bS
		goto k
	}
	goto M
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(bV+ai<<2)))
	if c7 == ae {
		aj = ah
		ak = b1
		goto k
	}
	goto P
ap:
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b5
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c8 + b5
	goto aq
ar:
	E = b6 << (uint(32-da) % 32)
	goto as
}
func Fn2550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aw, c, ax, ay, O, P, az, aA, e, aB, s, j, k, aC, l int32
	var n, aD, B, t, aE, Q, R, u, v, aF, C, D, E, w, F, aG int32
	var aH, S, T, U, V, W, X, aI, aJ, Y, Z, aa, ab, aK, aL, d int32
	var f, G, ac, H, I, aM, J, aN, ad, ae, af, ag, ah, ai, aO, aP int32
	var aj, ak, aQ, aR, o, al, aS, aT, aU, x, g, y, p, am, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, K, a6, q, h, a7, an, r int32
	var a8, ao, i, ap, a9, ba, aq, ar, bb, L, as, at, bc, bd, z, be int32
	var au, av, bf, N, bg, bh, bi int32
	var bj int64
	_, _, _ = aU, a5, bi
	A = 0
	aw = m.G0
	c = aw - 32
	m.G0 = c
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if ax == A {
		goto h
	}
	O = 1
i:
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = aA
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto j
	}
	s = 0
k:
	j = e + s<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = j + s<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if e == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aC) {
		B = e
		t = j
		goto g
	}
	l = s<<2 + e + 8
	n = e + 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(l) {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aD) < 2 {
		l = l + 8
		n = n + 4
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	B = n
	t = l
g:
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if t != k {
		goto o
	}
	an = A
p:
	r = c + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if a8 != 1 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bj + 256
	i = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	aq = 32 - ba
	ar = int32(1) << (uint(aq) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bb != 0 {
		goto q
	}
	L = 0
r:
	if uint32(ap+a9) < uint32(int32(uint32(L*3)>>2)) {
		goto c
	}
	as = 2
	if uint32(ap) < uint32(int32(uint32(L)>>(uint(as)%32))) {
		goto s
	}
	at = ar
t:
	m.StepsLeft = b - 1
	bc = Fn2503(m, i, at, 0)
	a = m.M
	b = m.StepsLeft
	if bc != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2583(m, i)
	a = m.M
	b = m.StepsLeft
c:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	if bd != 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	be = *(*int32)(unsafe.Add(a, uint32(z)+20))
	au = be << 2
	if 12 <= uint32(au) {
		goto u
	}
	N = 4
v:
	bg = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bg == 0 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if int32(uint32(N)>>(uint(32-bh)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bi = Fn2503(m, z, N, 0)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = az
	m.G0 = c + 32
	m.StepsLeft = b
	return an
h:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	O = base.B2i32(ay == 6)
	goto i
j:
	s = int32(1) << (uint(32-aB) % 32)
	goto k
l:
	B = 0
	t = j
	goto g
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = l1 + 12
	R = B
	u = t
	v = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(aF) {
		goto x
	}
	C = u + 4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	E = 2
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	F = w & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG != 0 {
		d = E
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)+32))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if D == 2 {
		goto z
	}
	T = base.B2i32(S == 3)
A:
	if T != 1 {
		d = E
		goto e
	}
	U = int32(uint32(w) >> 3)
	V = int32(1) << (uint(U) % 32)
	W = F - -64
	X = W + int32(uint32(w)>>6)&16380 - 256
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if V&aI != 0 {
		d = E
		goto e
	}
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if aJ&V != 0 {
		goto B
	}
	aa = 1
	ab = U&131071 + aa
	aK = 0
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(ab)>>3)&32764-256)))))
	d = base.B2i32(aL&(aa<<(uint(ab)%32)) != aK)
e:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	G = 0
	if base.B2i32(d == G)|base.B2i32(f == G) != 0 {
		x = base.B2i32(f != G)
		g = f
		y = d
		p = v
		goto f
	}
	ac = P & 255
	if uint32(d) < uint32(ac) {
		goto C
	}
	H = ac
D:
	I = f & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if aM != 0 {
		goto E
	}
	J = 2
	aN = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if D == J {
		goto F
	}
	ae = base.B2i32(ad == 3)
G:
	if ae != 1 {
		o = J
		goto a
	}
	af = int32(uint32(f) >> 3)
	ag = int32(1) << (uint(af) % 32)
	ah = I - -64
	ai = ah + int32(uint32(f)>>6)&16380 - 256
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if ag&aO != 0 {
		o = J
		goto a
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if aP&ag != 0 {
		goto H
	}
	aj = 1
	ak = af&131071 + aj
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(ak)>>3)&32764-256)))))
	o = base.B2i32(aR&(aj<<(uint(ak)%32)) != aQ)
a:
	al = 1
	if base.B2i32(D != H)|base.B2i32(uint32(H) <= uint32(o)) != 0 {
		x = al
		g = f
		y = d
		p = v
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l1, C, 8500832)
	a = m.M
	b = m.StepsLeft
	x = al
	g = f
	y = d
	p = 1
f:
	am = P & 255
	if base.B2i32(x == 0)|(base.B2i32(O == 0)|base.B2i32(uint32(am) <= uint32(y))) != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aV|base.B2i32(g == 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn3802(m, am, w, g)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11]))), uint32(aY))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if aZ != 6 {
		goto b
	}
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(a1) {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(K)
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+25)) = uint16(a6)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25400680
b:
	q = R + 4
	h = u + 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(h) {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(a7) < 2 {
		q = q + 4
		h = h + 8
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if h != k {
		R = q
		u = h
		v = p
		goto y
	}
	an = p
	goto p
z:
	T = base.B2i32(int32(1)<<(uint(S)%32)&140 != 0)
	goto A
B:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	x = base.B2i32(Z != Y)
	g = Z
	y = Y
	p = v
	goto f
C:
	H = d
	goto D
E:
	o = 2
	goto a
F:
	ae = base.B2i32(int32(1)<<(uint(ad)%32)&140 != 0)
	goto G
H:
	o = 0
	goto a
q:
	L = ar
	goto r
s:
	at = as << (uint(aq) % 32)
	goto t
u:
	av = 1
	bf = base.I32_div_u_s(au|2, int32(3))
	N = av << (uint(0-base.I32_clz(bf-av)) % 32)
	goto v
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, k, i, cd, e, o, aO, ce, cf, A, X, cg, ch, ci, Y, aP int32
	var p, cj, ck, cl, aQ, aR, cm, cn, co, aS, aT, cp, aU, Z, aV, cq int32
	var aa, aW, cr, cs, ct, ab, f, aX, cu, cv, cw, aY, cx, cy, aZ, a0 int32
	var cz, cA, cB, g, a1, cC, ac, cD, a2, a3, a4, a5, cE, ad, a6, ae int32
	var cF, q, d, l, n, cG, cH, r, a7, a8, a9, af, ba, bb, B, ag int32
	var ah, ai, aj, cI, bc, bd, ak, be, al, bf, bg, am, an, ao, bh, cJ int32
	var ap, bi, aq, bj, ar, bk, bl, bm, s, t, u, bn, bo, v, bp, cK int32
	var cL, bq, br, cM, bs, cN, bt, bu, bv, bw, bx, cO, as, cP, cQ, at int32
	var by, bz, bA, C, cR, bB, au, av, cS, D, cT, cU, aw, cV, cW, c int32
	var w, bC, j, cX, E, F, bD, bE, cY, x, y, cZ, G, H, c0, c1 int32
	var bF, c2, I, c3, c4, c5, c6, c7, c8, J, c9, da, db, dc, dd, K int32
	var L, de, ax, bG, df, bH, dg, bI, dh, ay, bJ, az, di, dj, dk, aA int32
	var bK, bL, bM, N, dl, bN, aB, aC, dm, z, bO, aD, bP, O, bQ, aE int32
	var aF, bR, bS, bT, bU, dn, aG, bV, bW, bX, bY, aH, aI, aJ, bZ, do int32
	var b0, b1, b2, P, aK, dp, Q, aL, aM, dq, dr, b3, b4, b5, b6, ds int32
	var dt, du, b7, aN, b8, dv, h, b9, dw, dx, dy, dz, dA, R, S, dB int32
	var dC, T, dD, dE, dF, dG, dH, dI, U, dJ, dK, dL, dM, dN, V, W int32
	var dO int32
	var ca, cb int64
	_, _ = cR, dl
	cc = m.G0
	k = cc - 48
	m.G0 = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = m.G0
	e = cd - 16
	m.G0 = e
	o = 1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+5)))
	if ce&o != 0 {
		g = o
		goto c
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+33)))
	if cf&64 != 0 {
		g = o
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A == 0 {
		g = o
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if X == 0 {
		g = o
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if cg == l1 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	aU = X << 2
	Z = cp
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn3157(m, i, aV, l0, e+6)
	a = m.M
	b = m.StepsLeft
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if cq == 1 {
		goto t
	}
u:
	aZ = 4
	a0 = aU - aZ
	if a0 != 0 {
		aU = a0
		Z = Z + aZ
		goto s
	}
	g = 1
c:
	m.G0 = e + 16
	if g == 0 {
		goto a
	}
	a1 = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if cC == a1 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+96))
	if l1 != cT {
		goto w
	}
	aw = a1
x:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(D)+160))
	c = k + 12
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+392)))
	if bC != 0 {
		goto y
	}
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = cb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(c1)
	bF = w + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + c2<<4
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(aw)
	if aw != 0 {
		goto d
	}
	I = base.B2i32(bC == 0)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I&1 != 0 {
		goto A
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if c5 == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c6 == c7 {
		goto d
	}
C:
	m.StepsLeft = b - 1
	c8 = Fn2621(m, c)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if J == 1 {
		goto D
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if da == 0 {
		goto E
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = db + 16
	L = dc + 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if uint32(dd) <= uint32(K) {
		I = J
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(de) <= 1 {
		K = K + 16
		L = L + 4
		goto F
	}
	I = J
	goto g
a:
	m.G0 = k + 48
	m.StepsLeft = b
	return g
h:
	g = 0
	goto c
r:
	ch = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = ci
	aP = X << 2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn3157(m, i, p, l0, e+7)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if cj == 1 {
		goto H
	}
I:
	aS = 4
	aT = aP - aS
	if aT != 0 {
		Y = Y + aS
		aP = aT
		goto G
	}
	g = 1
	goto c
H:
	ck = *(*int32)(unsafe.Add(a, uint32(p)+60))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(p)+68)))
	if cl&6144 != 0 {
		goto J
	}
	aQ = ck
K:
	aR = 14
	m.StepsLeft = b - 1
	cm = Fn3158(m, i, aQ, l0, aR, -1, e+aR, e+8)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto h
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(p)+88)))
	co = cn | 4
	*(*uint16)(unsafe.Add(a, uint32(p)+88)) = uint16(co)
	goto I
J:
	aQ = 0
	goto K
L:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+73)) = uint8(cB)
	goto h
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aW == 0 {
		goto M
	}
	f = aW
N:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX == cu {
		goto O
	}
	aY = aX
P:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(cx+aY<<2))) = aV
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cy + 1
	goto u
M:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	ab = Fn3154(m, cr+560, ct)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ab
	if ab == 0 {
		goto h
	}
	f = ab
	goto N
O:
	m.StepsLeft = b - 1
	cv = Fn3155(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = cw
	goto P
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+392)))
	if cD != 0 {
		goto Q
	}
	a2 = ac
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+936))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	cE = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if uint32(cE) <= uint32(a4) {
		as = a3
		goto l
	}
	ad = a4
	a6 = a5
	ae = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+936)) = ad + 1
	q = *(*int32)(unsafe.Add(a, uint32(cF+ad<<2)))
	if q == 0 {
		as = ae
		goto l
	}
	d = k + 12
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if cG != 0 {
		goto T
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if bo != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(d))) = ca
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cM)
m:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bs != 0 {
		goto W
	}
	bt = cN
X:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+13)) = uint8(bu)
	bv = ae - bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+936))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	cO = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	if uint32(bw) < uint32(cO) {
		ad = bw
		a6 = bx
		ae = bv
		goto S
	}
	as = bv
l:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	at = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	by = 32772
	bz = 0
	if base.B2i32(at&by != by)&(base.B2i32(at&6 == bz)|base.B2i32(at&16384 == bz)) != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = bA + as
	cR = base.B2i32(256 < uint32(C))
	if 256 < uint32(C) {
		goto Y
	}
	bB = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bB
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au == 0 {
		goto a
	}
	if 256 < uint32(C) {
		goto aa
	}
	av = C
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if uint32(av) <= uint32(cS) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = av
	goto a
Q:
	a2 = ac + 12
	goto R
T:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cH == 0 {
		s = l
		t = l
		u = l
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	a8 = 32 - a7
	if r != 0 {
		goto ac
	}
	a9 = 0
ad:
	af = r + a9<<2
	ba = -2
	bb = q * -1640531527
	if uint32(bb) <= 1 {
		goto ae
	}
	B = bb & ba
af:
	ag = int32(uint32(B) >> (uint(a7) % 32))
	ah = af + ag<<4
	ai = r + ag<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		s = ah
		t = ai
		u = l
		goto e
	}
	if B == aj&-2 {
		goto ag
	}
ah:
	bc = -1
	bd = int32(int64(bc<<(uint(a8)%32)) ^ int64(bc))
	ak = bd & (ag + 1)
	be = af + ak<<4
	al = r + ak<<2
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if bf == 0 {
		s = be
		t = al
		u = l
		goto e
	}
	bg = ak
	am = be
	an = 2
	ao = bf
	bh = al
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ao&-2 {
		goto aj
	}
ak:
	ap = (bg + an) & bd
	bi = af + ap<<4
	aq = r + ap<<2
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bj != 0 {
		bg = ap
		am = bi
		an = an + 1
		ao = bj
		bh = aq
		goto ai
	}
	s = bi
	t = aq
	u = l
e:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	goto m
ac:
	a9 = int32(1) << (uint(a8) % 32)
	goto ad
ae:
	B = ba
	goto af
n:
	if 1 < uint32(bk) {
		goto al
	}
	bm = 0
am:
	s = ar
	t = bl
	u = bm
	goto e
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if q == cI {
		ar = ah
		bk = aj
		bl = ai
		goto n
	}
	goto ah
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if q == cJ {
		ar = am
		bk = ao
		bl = bh
		goto n
	}
	goto ak
al:
	bm = ar
	goto am
U:
	v = n + 8
	bp = bo << 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if cK == q {
		goto ao
	}
	bq = 16
	br = bp - bq
	if br != 0 {
		v = v + bq
		bp = br
		goto an
	}
	goto V
ao:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto m
W:
	bt = bs
	goto X
Y:
	bB = -1
	goto Z
aa:
	av = bA
	goto ab
w:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+92)))
	aw = base.B2i32(D+60 == l1) & base.B2i32(cU != 0)
	goto x
ap:
	ax = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bG == 0 {
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bH == dg {
		goto o
	}
	ay = 0
	bJ = bH
as:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	di = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if di != 0 {
		goto at
	}
	h = 1
b:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if b9 == 1 {
		goto au
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dx == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dy + 16
	S = dz + 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if uint32(dA) <= uint32(R) {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dB) < 2 {
		R = R + 16
		S = S + 4
		goto av
	}
p:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if dC != 0 {
		goto f
	}
	T = b9
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&1 != 0 {
		goto aw
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dF == 0 {
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG == dH {
		goto f
	}
ax:
	m.StepsLeft = b - 1
	dI = Fn2621(m, c)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if U == 1 {
		goto ay
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dK == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = dL + 16
	W = dM + 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if uint32(dN) <= uint32(V) {
		T = U
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(dO) <= 1 {
		V = V + 16
		W = W + 4
		goto az
	}
	T = U
	goto j
y:
	j = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if j != 0 {
		goto aA
	}
	E = 0
aB:
	F = j + E<<2
	bD = F + E<<4
	bE = 0
	if j == bE {
		G = bE
		H = F
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 < uint32(cY) {
		goto aC
	}
	x = E<<2 + j + 16
	y = j + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bD) <= uint32(x) {
		G = y
		H = x
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(cZ) < 2 {
		x = x + 16
		y = y + 4
		goto aD
	}
	G = y
	H = x
k:
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = 0
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = 0
	goto z
aA:
	E = int32(1) << (uint(32-cX) % 32)
	goto aB
aC:
	G = j
	H = F
	goto k
d:
	goto ap
E:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto aE
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c3 != c4 {
		goto C
	}
	goto d
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c9 + 16
	I = J
	goto g
aF:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	goto aF
at:
	z = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if ay != 0 {
		goto aH
	}
	bO = bJ
aI:
	aD = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = aD * -1640531527
	if uint32(bP) <= 1 {
		goto aJ
	}
	O = bP & -2
aK:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	aE = int32(uint32(O) >> (uint(bQ) % 32))
	aF = *(*int32)(unsafe.Add(a, uint32(z+aE<<2)))
	if aF == 0 {
		goto aL
	}
	bR = 32 - bQ
	if z != 0 {
		goto aM
	}
	bS = 0
aN:
	bT = z + bS<<2
	if O == aF&-2 {
		goto aO
	}
aP:
	aG = 1
	bV = -1
	bW = int32(int64(bV<<(uint(bR)%32)) ^ int64(bV))
	bX = bW & (aE + aG)
	bY = *(*int32)(unsafe.Add(a, uint32(z+bX<<2)))
	if bY == 0 {
		h = aG
		goto b
	}
	aH = 2
	aI = bY
	aJ = bX
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == aI&-2 {
		goto aR
	}
aS:
	b0 = (aH + aJ) & bW
	b1 = *(*int32)(unsafe.Add(a, uint32(z+b0<<2)))
	if b1 != 0 {
		aH = aH + 1
		aI = b1
		aJ = b0
		goto aQ
	}
	h = aG
	goto b
o:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	bK = 32772
	bL = 0
	if base.B2i32(aA&bK != bK)&(base.B2i32(aA&6 == bL)|base.B2i32(aA&16384 == bL)) != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = bM + ax
	dl = base.B2i32(256 < uint32(N))
	if 256 < uint32(N) {
		goto aT
	}
	bN = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bN
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB == 0 {
		goto a
	}
	if 256 < uint32(N) {
		goto aV
	}
	aC = N
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if uint32(aC) <= uint32(dm) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = aC
	goto a
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI == dh {
		goto o
	}
	ay = bI
	bJ = 0
	goto as
ar:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if df != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bN = -1
	goto aU
aV:
	aC = bM
	goto aW
aH:
	bO = ay
	goto aI
aJ:
	O = -2
	goto aK
aL:
	h = 1
	goto b
aM:
	bS = int32(1) << (uint(bR) % 32)
	goto aN
q:
	if uint32(b2) < 2 {
		goto aY
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aK == 0 {
		h = 1
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = dp + aK<<3 - 8
	aL = 0
	aM = aK - 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(cV) <= uint32(dq) {
		goto a0
	}
	b5 = aL
a1:
	b6 = 1
	if b5&b6 == 0 {
		h = b6
		goto b
	}
	if bG != 0 {
		goto a2
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dt == 0 {
		goto aG
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = 0
	aN = du
a3:
	if aN != 0 {
		goto a4
	}
	b8 = b7
a5:
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+13)) = uint8(dv)
	h = 0
	goto b
aO:
	bU = bT + aE*84
	dn = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aD == dn {
		b2 = aF
		P = bU
		goto q
	}
	goto aP
aR:
	bZ = bT + aJ*84
	do = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aD == do {
		b2 = aI
		P = bZ
		goto q
	}
	goto aS
aY:
	h = 1
	goto b
a0:
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aM
	b3 = base.B2i32(uint32(cW) < uint32(dr)) | aL
	b4 = aM - 1
	if b4 != -1 {
		Q = Q - 8
		aL = b3
		aM = b4
		goto aZ
	}
	b5 = b3
	goto a1
a2:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = ds
	aN = 0
	goto a3
a4:
	b8 = aN
	goto a5
a6:
	ax = h + ax
	goto aq
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dw + 16
	goto p
f:
	goto a6
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dD != dE {
		goto ax
	}
	goto f
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dJ + 16
	T = U
	goto j
}
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, o, ac, d, e, g, ad, h, ae, af, i, p, q, r, ag, ah int32
	var s, ai, aj, c, ak, al, j, k, z, A, am, B, C, t, an, ao int32
	var u, D, E, F, l, ap, aq, ar, as, G, H, at, I, J, au, K int32
	var av, L, N, aw, O, P, v, ax, ay, Q, w, R, S, x, T, n int32
	var az, aA, aB, aC, U, V, aD, W, X, aE, Y, aF, aG, Z, aH, aa int32
	var f int32
	var aI, ab int64
	y = l2
	o = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	switch y - 1057 {
	case 0:
		e = 3
		g = o
		goto b
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	case 21:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604369
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = *(*int64)(unsafe.Add(a, uint32(l0+ad<<5+628)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ae) <= 31 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = (0-p)&7 + p
	r = q + 32
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(ag) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	if q != 0 {
		c = q
		goto e
	}
d:
	m.StepsLeft = b - 1
	ah = Fn2611(m, h, 32)
	a = m.M
	b = m.StepsLeft
	s = ah
n:
	if s != 0 {
		c = s
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(aj)
	f = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
i:
	e = 5
	g = o
	goto b
k:
	e = 7
	g = 1
	goto b
j:
	e = 6
	g = 1
	goto b
l:
	e = 4
	g = o
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = ak & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(al)
	j = l0 + 624
	k = l0 + 948
	z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if z != 0 {
		goto o
	}
	t = 0
	m.StepsLeft = b - 1
	an = Fn3324(m, k, d+14, t)
	a = m.M
	b = m.StepsLeft
	if an == t {
		f = t
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	u = ao
p:
	D = u & 255
	switch D - 11 {
	case 0, 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	F = Fn2738(m, l0, e, D, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto c
	}
	l = F
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aq))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 12
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar + 1
	if l3 != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if G != 0 {
		goto u
	}
	J = d + 15
	m.StepsLeft = b - 1
	au = Fn3324(m, k, J, 1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto c
	}
	K = J
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if av == 3 {
		goto f
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aG + Z
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aH - Z) & 3
g:
	f = c
	goto a
m:
	m.StepsLeft = b - 1
	af = Fn2612(m, h, 32)
	a = m.M
	b = m.StepsLeft
	s = af
	goto n
o:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z - A
	am = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = (am + A) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+B<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(C)
	u = C
	goto p
c:
	f = 0
	goto a
h:
	aa = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 154, aa, 1)
	a = m.M
	b = m.StepsLeft
	f = aa
	goto a
q:
	if g != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn2737(m, l0, e, u&255, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		l = E
		goto r
	}
	goto c
s:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if as != 1095 {
		goto g
	}
	goto t
u:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G - H
	at = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	I = (at + H) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = I
	K = j + I<<5
	goto v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if L != 0 {
		goto x
	}
	v = 0
	m.StepsLeft = b - 1
	ax = Fn3324(m, k, d+14, v)
	a = m.M
	b = m.StepsLeft
	if ax == v {
		f = v
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	Q = ay
y:
	w = Q & 255
	switch w - 11 {
	case 0, 2:
		goto z
	default:
	}
	x = 0
	m.StepsLeft = b - 1
	T = Fn2738(m, l0, e, w, x, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if T == x {
		f = x
		goto a
	}
	n = T
A:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aA))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 12
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 1
	if l3 != 0 {
		goto B
	}
C:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto D
	}
	X = d + 15
	m.StepsLeft = b - 1
	aE = Fn3324(m, k, X, 1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto c
	}
	Y = X
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aF == 3 {
		goto f
	}
	goto w
x:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L - N
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = (aw + N) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+O<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(P)
	Q = P
	goto y
z:
	if g != 0 {
		goto h
	}
	R = 0
	m.StepsLeft = b - 1
	S = Fn2737(m, l0, e, w, R, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		n = S
		goto A
	}
	f = R
	goto a
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if aC != 1095 {
		goto g
	}
	goto C
D:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aD + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = j + W<<5
	goto E
}
func Fn2790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aI, c, u, D, E, F, v, aJ, w, aK, G, aL, aM, f, H int32
	var I, J, aN, K, L, aO, aP, N, i, O, P, Q, aQ, R, S, aR int32
	var aS, T, j, x, y, U, aT, aU, aV, aW, aX, V, aY, W, X, aZ int32
	var a0, a1, Y, a2, a3, Z, a4, a5, a6, aa, a7, a8, ab, a9, ba, bb int32
	var ac, bc, bd, ad, ae, be, af, ag, bf, ah, bg, ai, aj, bh, ak, al int32
	var bi, am, bj, an, bk, ao, ap, bl, bm, bn, bo, g, aq, ar, as, bp int32
	var at, au, bq, br, av, k, aw, ax, ay, bs, az, aA, bt, bu, aB, l int32
	var bv, aC, bw, z, n, o, A, h, bx, q, by, bz, r, bA, B, p int32
	var bB, s, bC, aD, bD, t, bE, d, bF, bG, aE, aF, aG int32
	var C, bH, aH, bI int64
	e = 0
	aI = m.G0
	c = aI - 128
	m.G0 = c
	C = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = C
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	D = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	E = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	F = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c + w
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	G = l0 + 628
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bH = *(*int64)(unsafe.Add(a, uint32(G+aL<<5)))
	aM = m.G0
	f = aM - w
	m.G0 = f
	H = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aO = Fn3341(m, H, f+14, 2)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	N = aP
h:
	if N&255 == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
g:
	j = 0
b:
	m.G0 = f + 16
	if j == 0 {
		d = e
		goto a
	}
	x = l0 + 624
	y = l0 + 936
	U = j
	aH = bH
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aT != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn3341(m, y, c+15, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		d = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aX + V
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aY - V) & 3
l:
	m.StepsLeft = b - 1
	W = Fn2808(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if X == aZ {
		goto m
	}
	Y = X
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(a2+Y<<2))) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a3 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == a4 {
		goto o
	}
	aa = Z
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a7+aa<<2))) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a8 + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab == a9 {
		goto q
	}
	ac = ab
r:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(bc+ac<<2))) = uint32(aH)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto s
	}
	ag = c + 127
	m.StepsLeft = b - 1
	bf = Fn3341(m, y, ag, 1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		d = e
		goto a
	}
	ah = ag
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bg == 31 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bv + aC
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bw - aC) & 3
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(o) < uint32(n) {
		goto w
	}
	B = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	if p < 0 {
		goto d
	}
	if uint32(p) < uint32(n) {
		goto y
	}
	bB = m.G0
	s = bB - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s))) = B - 1
	m.StepsLeft = b - 1
	bC = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F != aE {
		goto z
	}
A:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if E != aF {
		goto B
	}
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if D != aG {
		goto D
	}
E:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
i:
	i = 0
	m.StepsLeft = b - 1
	O = Fn2780(m, l0, i, l1, 1, i)
	a = m.M
	b = m.StepsLeft
	if O == i {
		j = i
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if P != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn3341(m, H, f+15, 2)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		j = i
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	T = aS
G:
	if T != 16 {
		goto H
	}
	j = O
	goto b
f:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (aN + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(L)
	N = L
	goto h
F:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = P - Q
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = (aQ + Q) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(S)
	T = S
	goto G
H:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
k:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+(aU+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aV)
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn11117(m, c+92, 8, 32)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		d = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Y = a1
	goto n
o:
	m.StepsLeft = b - 1
	a5 = Fn11117(m, c+60, 8, 32)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		d = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aa = a6
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn11117(m, c+28, 8, 32)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		d = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = bb
	goto r
s:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (be + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ah = x + af<<5
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ai != 0 {
		goto I
	}
	al = c + 127
	m.StepsLeft = b - 1
	bi = Fn3341(m, y, al, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		d = e
		goto a
	}
	am = al
J:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bj != 30 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = *(*int64)(unsafe.Add(a, uint32(G+bn<<5)))
	bo = m.G0
	g = bo - 16
	m.G0 = g
	aq = l0 + 936
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ar != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bq = Fn3341(m, aq, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto M
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	av = br
N:
	if av&255 == 15 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
M:
	l = 0
c:
	m.G0 = g + 16
	if l != 0 {
		U = l
		aH = bI
		goto j
	}
	d = e
	goto a
I:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ai - aj
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ak = (bh + aj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ak
	am = x + ak<<5
	goto J
K:
	an = l0 + 756
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + ao
	ap = l0 + 752
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = (bl - ao) & 3
	m.StepsLeft = b - 1
	bm = Fn2808(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto v
	}
	d = e
	goto a
O:
	k = 0
	m.StepsLeft = b - 1
	aw = Fn2780(m, l0, k, l1, 1, k)
	a = m.M
	b = m.StepsLeft
	if aw == k {
		l = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ax != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bt = Fn3341(m, aq, g+15, 2)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		l = k
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	aB = bu
Q:
	if aB != 16 {
		goto R
	}
	l = aw
	goto c
L:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ar - as
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = (bp + as) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+at<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(au)
	av = au
	goto N
P:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ax - ay
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = (bs + ay) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+az<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aA)
	aB = aA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	l = k
	goto c
d:
	d = 1
	goto a
e:
	bD = m.G0
	t = bD - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	m.StepsLeft = b - 1
	bE = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bE
	base.Wasm_trap_unreachable()
	for {
	}
w:
	A = o
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = A - 1
	if h < 0 {
		goto d
	}
	if uint32(n) <= uint32(h) {
		goto T
	}
	if uint32(h) < uint32(o) {
		goto U
	}
	bz = m.G0
	r = bz - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r))) = A - 1
	m.StepsLeft = b - 1
	bA = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bA
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bx = m.G0
	q = bx - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = b - 1
	by = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = by
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if uint32(h) < uint32(z) {
		A = h
		goto S
	}
	aD = h
	goto e
y:
	if uint32(p) < uint32(z) {
		B = p
		goto x
	}
	aD = p
	goto e
z:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, o, ac, d, e, g, ad, h, ae, af, i, p, q, r, ag, ah int32
	var s, ai, aj, c, ak, al, j, k, z, A, am, B, C, t, an, ao int32
	var u, D, E, F, l, ap, aq, ar, as, G, H, at, I, J, au, K int32
	var av, L, N, aw, O, P, v, ax, ay, Q, w, R, S, x, T, n int32
	var az, aA, aB, aC, U, V, aD, W, X, aE, Y, aF, aG, Z, aH, aa int32
	var f int32
	var aI, ab int64
	y = l2
	o = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	switch y - 1057 {
	case 0:
		e = 3
		g = o
		goto b
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	case 21:
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604369
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = *(*int64)(unsafe.Add(a, uint32(l0+ad<<5+628)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ae) <= 31 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = (0-p)&7 + p
	r = q + 32
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(ag) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	if q != 0 {
		c = q
		goto e
	}
d:
	m.StepsLeft = b - 1
	ah = Fn2611(m, h, 32)
	a = m.M
	b = m.StepsLeft
	s = ah
n:
	if s != 0 {
		c = s
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(aj)
	f = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
i:
	e = 5
	g = o
	goto b
k:
	e = 7
	g = 1
	goto b
j:
	e = 6
	g = 1
	goto b
l:
	e = 4
	g = o
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = ak & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(al)
	j = l0 + 624
	k = l0 + 948
	z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if z != 0 {
		goto o
	}
	t = 0
	m.StepsLeft = b - 1
	an = Fn3351(m, k, d+14, t)
	a = m.M
	b = m.StepsLeft
	if an == t {
		f = t
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	u = ao
p:
	D = u & 255
	switch D - 11 {
	case 0, 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	F = Fn2891(m, l0, e, D, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto c
	}
	l = F
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aq))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l + 12
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar + 1
	if l3 != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if G != 0 {
		goto u
	}
	J = d + 15
	m.StepsLeft = b - 1
	au = Fn3351(m, k, J, 1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto c
	}
	K = J
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if av == 3 {
		goto f
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aG + Z
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aH - Z) & 3
g:
	f = c
	goto a
m:
	m.StepsLeft = b - 1
	af = Fn2612(m, h, 32)
	a = m.M
	b = m.StepsLeft
	s = af
	goto n
o:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z - A
	am = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = (am + A) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+B<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(C)
	u = C
	goto p
c:
	f = 0
	goto a
h:
	aa = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 154, aa, 1)
	a = m.M
	b = m.StepsLeft
	f = aa
	goto a
q:
	if g != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn2890(m, l0, e, u&255, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		l = E
		goto r
	}
	goto c
s:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if as != 1095 {
		goto g
	}
	goto t
u:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G - H
	at = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	I = (at + H) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = I
	K = j + I<<5
	goto v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if L != 0 {
		goto x
	}
	v = 0
	m.StepsLeft = b - 1
	ax = Fn3351(m, k, d+14, v)
	a = m.M
	b = m.StepsLeft
	if ax == v {
		f = v
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	Q = ay
y:
	w = Q & 255
	switch w - 11 {
	case 0, 2:
		goto z
	default:
	}
	x = 0
	m.StepsLeft = b - 1
	T = Fn2891(m, l0, e, w, x, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if T == x {
		f = x
		goto a
	}
	n = T
A:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aA))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 12
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 1
	if l3 != 0 {
		goto B
	}
C:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto D
	}
	X = d + 15
	m.StepsLeft = b - 1
	aE = Fn3351(m, k, X, 1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto c
	}
	Y = X
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aF == 3 {
		goto f
	}
	goto w
x:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L - N
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	O = (aw + N) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+O<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(P)
	Q = P
	goto y
z:
	if g != 0 {
		goto h
	}
	R = 0
	m.StepsLeft = b - 1
	S = Fn2890(m, l0, e, w, R, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		n = S
		goto A
	}
	f = R
	goto a
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if aC != 1095 {
		goto g
	}
	goto C
D:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aD + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = j + W<<5
	goto E
}
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aI, c, u, D, E, F, v, aJ, w, aK, G, aL, aM, f, H int32
	var I, J, aN, K, L, aO, aP, N, i, O, P, Q, aQ, R, S, aR int32
	var aS, T, j, x, y, U, aT, aU, aV, aW, aX, V, aY, W, X, aZ int32
	var a0, a1, Y, a2, a3, Z, a4, a5, a6, aa, a7, a8, ab, a9, ba, bb int32
	var ac, bc, bd, ad, ae, be, af, ag, bf, ah, bg, ai, aj, bh, ak, al int32
	var bi, am, bj, an, bk, ao, ap, bl, bm, bn, bo, g, aq, ar, as, bp int32
	var at, au, bq, br, av, k, aw, ax, ay, bs, az, aA, bt, bu, aB, l int32
	var bv, aC, bw, z, n, o, A, h, bx, q, by, bz, r, bA, B, p int32
	var bB, s, bC, aD, bD, t, bE, d, bF, bG, aE, aF, aG int32
	var C, bH, aH, bI int64
	e = 0
	aI = m.G0
	c = aI - 128
	m.G0 = c
	C = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = C
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	D = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	E = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	F = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c + w
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	G = l0 + 628
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bH = *(*int64)(unsafe.Add(a, uint32(G+aL<<5)))
	aM = m.G0
	f = aM - w
	m.G0 = f
	H = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aO = Fn3359(m, H, f+14, 2)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	N = aP
h:
	if N&255 == 15 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
g:
	j = 0
b:
	m.G0 = f + 16
	if j == 0 {
		d = e
		goto a
	}
	x = l0 + 624
	y = l0 + 936
	U = j
	aH = bH
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aT != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn3359(m, y, c+15, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		d = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aX + V
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aY - V) & 3
l:
	m.StepsLeft = b - 1
	W = Fn2932(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if X == aZ {
		goto m
	}
	Y = X
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(a2+Y<<2))) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a3 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == a4 {
		goto o
	}
	aa = Z
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a7+aa<<2))) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a8 + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab == a9 {
		goto q
	}
	ac = ab
r:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(bc+ac<<2))) = uint32(aH)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto s
	}
	ag = c + 127
	m.StepsLeft = b - 1
	bf = Fn3359(m, y, ag, 1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		d = e
		goto a
	}
	ah = ag
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bg == 31 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bv + aC
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bw - aC) & 3
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(o) < uint32(n) {
		goto w
	}
	B = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	if p < 0 {
		goto d
	}
	if uint32(p) < uint32(n) {
		goto y
	}
	bB = m.G0
	s = bB - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s))) = B - 1
	m.StepsLeft = b - 1
	bC = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F != aE {
		goto z
	}
A:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if E != aF {
		goto B
	}
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if D != aG {
		goto D
	}
E:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
i:
	i = 0
	m.StepsLeft = b - 1
	O = Fn2906(m, l0, i, l1, 1, i)
	a = m.M
	b = m.StepsLeft
	if O == i {
		j = i
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if P != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn3359(m, H, f+15, 2)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		j = i
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	T = aS
G:
	if T != 16 {
		goto H
	}
	j = O
	goto b
f:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (aN + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(L)
	N = L
	goto h
F:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = P - Q
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = (aQ + Q) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(S)
	T = S
	goto G
H:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
k:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+(aU+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aV)
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn11117(m, c+92, 8, 32)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		d = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Y = a1
	goto n
o:
	m.StepsLeft = b - 1
	a5 = Fn11117(m, c+60, 8, 32)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		d = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aa = a6
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn11117(m, c+28, 8, 32)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		d = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = bb
	goto r
s:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (be + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ah = x + af<<5
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ai != 0 {
		goto I
	}
	al = c + 127
	m.StepsLeft = b - 1
	bi = Fn3359(m, y, al, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		d = e
		goto a
	}
	am = al
J:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bj != 30 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = *(*int64)(unsafe.Add(a, uint32(G+bn<<5)))
	bo = m.G0
	g = bo - 16
	m.G0 = g
	aq = l0 + 936
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ar != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bq = Fn3359(m, aq, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto M
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	av = br
N:
	if av&255 == 15 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
M:
	l = 0
c:
	m.G0 = g + 16
	if l != 0 {
		U = l
		aH = bI
		goto j
	}
	d = e
	goto a
I:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ai - aj
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ak = (bh + aj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ak
	am = x + ak<<5
	goto J
K:
	an = l0 + 756
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + ao
	ap = l0 + 752
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = (bl - ao) & 3
	m.StepsLeft = b - 1
	bm = Fn2932(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto v
	}
	d = e
	goto a
O:
	k = 0
	m.StepsLeft = b - 1
	aw = Fn2906(m, l0, k, l1, 1, k)
	a = m.M
	b = m.StepsLeft
	if aw == k {
		l = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ax != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bt = Fn3359(m, aq, g+15, 2)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		l = k
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	aB = bu
Q:
	if aB != 16 {
		goto R
	}
	l = aw
	goto c
L:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ar - as
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = (bp + as) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+at<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(au)
	av = au
	goto N
P:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ax - ay
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = (bs + ay) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+az<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aA)
	aB = aA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	l = k
	goto c
d:
	d = 1
	goto a
e:
	bD = m.G0
	t = bD - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	m.StepsLeft = b - 1
	bE = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bE
	base.Wasm_trap_unreachable()
	for {
	}
w:
	A = o
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = A - 1
	if h < 0 {
		goto d
	}
	if uint32(n) <= uint32(h) {
		goto T
	}
	if uint32(h) < uint32(o) {
		goto U
	}
	bz = m.G0
	r = bz - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r))) = A - 1
	m.StepsLeft = b - 1
	bA = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bA
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bx = m.G0
	q = bx - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = b - 1
	by = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = by
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if uint32(h) < uint32(z) {
		A = h
		goto S
	}
	aD = h
	goto e
y:
	if uint32(p) < uint32(z) {
		B = p
		goto x
	}
	aD = p
	goto e
z:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn3000(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, u, S, T, U, v, V, W, X, h, Y, i, w, Z int32
	var aa, ab, x, ac, ad, ae, j, af, k, y, ag, ah, ai, z, aj, A int32
	var ak, al, l, am, n, B, an, ao, ap, C, aq, o, D, ar, as, p int32
	var at, E, d, F, au, av, aw, G, ax, ay, az, q, aA, aB, H, aC int32
	var I, aD, aE, aF, J, aG, aH, aI, r, aJ, aK, s, K, aL, aM, aN int32
	var L, aO, N, aP, aQ, t, aR, aS, aT, e int32
	var O, P, Q int64
	var R float64
	f = 0
	O = base.I64_reinterpret_f64(l1)
	P = O & 9223372036854775807
	Q = 9218868437227405312
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == f)|(base.B2i32(O == int64(-9223372036854775807-1))|base.B2i32(P == Q)|base.B2i32(uint64(Q) < uint64(P)))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == f)|base.F64_ne(l1, base.F64_trunc(l1))) == f {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = s + 9
	if K < 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aL-s) <= 8 {
		goto f
	}
	L = K
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = aO + s
	aP = 10
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aP)
	if base.F64_ne(l1, l1) != 0 {
		goto h
	}
	R = l1
i:
	*(*float64)(unsafe.Add(a, uint32(N)+1)) = R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	t = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = t
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(t) <= uint32(aR) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = t
c:
	m.StepsLeft = b
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+74)) = uint8(aT)
	goto a
e:
	c = base.I32_trunc_sat_f64_s(l1)
	switch c {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if uint32(c+128) <= 255 {
		goto l
	}
	if uint32(c) <= 65535 {
		goto m
	}
	E = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) <= 16777215 {
		goto n
	}
	I = d + 5
	if I < 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aD-d) <= 4 {
		goto o
	}
	J = I
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = 4
	*(*uint8)(unsafe.Add(a, uint32(aG+d))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	r = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aJ) < uint32(r) {
		goto q
	}
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aK+d)+1)) = c
	m.StepsLeft = b
	return 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = i + 1
	if w < 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == Z {
		goto s
	}
	x = w
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = 6
	*(*uint8)(unsafe.Add(a, uint32(ac+i))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	j = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = j
	af = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(j) <= uint32(af) {
		goto c
	}
	e = j
	goto d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = g + 1
	if u < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == S {
		goto u
	}
	v = u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = 5
	*(*uint8)(unsafe.Add(a, uint32(V+g))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(h) <= uint32(Y) {
		goto c
	}
	e = h
	goto d
u:
	m.StepsLeft = b - 1
	T = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = U + 1
	goto v
s:
	m.StepsLeft = b - 1
	aa = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = ab + 1
	goto t
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = k + 2
	if y < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ag-k) <= 1 {
		goto w
	}
	z = y
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = aj + k
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(c)
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	l = al + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l
	am = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(l) <= uint32(am) {
		goto c
	}
	e = l
	goto d
w:
	m.StepsLeft = b - 1
	ah = Fn11124(m, l0+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = ai + 2
	goto x
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = n + 3
	if B < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(an-n) <= 2 {
		goto y
	}
	C = B
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = aq + n
	D = 8
	ar = int32(uint32(c) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(D)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = as + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	at = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(p) <= uint32(at) {
		goto c
	}
	e = p
	goto d
y:
	m.StepsLeft = b - 1
	ao = Fn11124(m, l0+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = ap + 3
	goto z
n:
	F = d + 4
	if F < 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(au-d) <= 3 {
		goto A
	}
	G = F
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 9
	*(*uint8)(unsafe.Add(a, uint32(ax+d))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	q = az + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = q
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aA) < uint32(q) {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = aB + d
	*(*uint16)(unsafe.Add(a, uint32(H)+1)) = uint16(c)
	aC = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(aC)
	m.StepsLeft = b
	return 1
A:
	m.StepsLeft = b - 1
	av = Fn11124(m, E, 4, 128)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = aw + 4
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = q
	goto D
o:
	m.StepsLeft = b - 1
	aE = Fn11124(m, E, 5, 128)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = aF + 5
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	goto r
f:
	m.StepsLeft = b - 1
	aM = Fn11124(m, l0+12, 9, 128)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = aN + 9
	goto g
h:
	R = math.Float64frombits(uint64(0x7ff8000000000000))
	goto i
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, N, aR, O, q, j, h, r, P, c, k, Q, R, d, e int32
	var S, f, s, T, U, V, W, X, Y, Z, aa, t, u, ab, ac, ad int32
	var l, ae, v, af, ag, ah, w, ai, x, aj, y, ak, al, am, z, an int32
	var ao, ap, A, aq, B, C, ar, aS, as, at, au, av, aw, aT, ax, ay int32
	var n, az, aA, aB, o, D, aC, E, F, aD, aE, G, aF, aG, aH, H int32
	var aI, I, J, K, aU, aJ, aK, L, aL, aV, aW, aM, aN, aX, aY, aZ int32
	var a0, p int32
	var aO, aP, g, a1 int64
	_, _ = aV, aZ
	i = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = *(*int64)(unsafe.Add(a, _consts[14]))
	O = base.I32_wrap_i64(aO) & 255
	q = 32 - O
	j = int32(1) << (uint(q) % 32)
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != 0 {
		goto c
	}
	r = i
d:
	if uint32(int32(uint32(r*3)>>2)) <= uint32(N+aR) {
		goto e
	}
	ax = O
	ay = q
	n = h
	az = j
f:
	aA = -2
	aB = aQ * -1640531527
	if uint32(aB) <= 1 {
		goto g
	}
	o = aB & aA
h:
	D = int32(uint32(o) >> (uint(ax) % 32))
	aC = 2
	E = n + D<<(uint(aC)%32)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(F) < uint32(aC) {
		goto i
	}
	aE = -1
	G = 1
	aF = D
	aG = E
	aH = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH | H
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
	I = (G + aF) & int32(int64(aE<<(uint(ay)%32))^int64(aE))
	J = aI + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(H) < uint32(K) {
		G = G + H
		aF = I
		aG = J
		aH = K
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aJ = J
	aK = K
	L = aI + int32(1)<<(uint(32-aU)%32)<<2 + I<<3
k:
	aL = 1
	if aK == aL {
		goto l
	}
	aN = o
m:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aN
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aY
	aZ = 25927172
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = a0 + 1
	p = aL
a:
	m.StepsLeft = b
	return p
c:
	r = j
	goto d
e:
	P = 2
	if uint32(N) < uint32(int32(uint32(r)>>(uint(P)%32))) {
		goto n
	}
	c = j
o:
	if 1073741824 < uint32(c) {
		p = i
		goto a
	}
	aP = base.I64_extend_i32_u(c) * 12
	if base.I32_wrap_i64(int64(uint64(aP)>>32)) != 0 {
		p = i
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, base.I32_wrap_i64(aP))
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		p = i
		goto a
	}
	if c == 0 {
		goto b
	}
	Q = c & 7
	R = k + c<<2
	if uint32(c) < 8 {
		goto p
	}
	d = R
	e = k
	S = c & 2147483640
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(e+4))) = f
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d+s))) = g
	*(*int32)(unsafe.Add(a, uint32(e+s))) = f
	T = 16
	*(*int64)(unsafe.Add(a, uint32(d+T))) = g
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	U = 24
	*(*int64)(unsafe.Add(a, uint32(d+U))) = g
	*(*int32)(unsafe.Add(a, uint32(e+T))) = f
	V = 32
	*(*int64)(unsafe.Add(a, uint32(d+V))) = g
	*(*int32)(unsafe.Add(a, uint32(e+20))) = f
	*(*int64)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(e+U))) = f
	*(*int64)(unsafe.Add(a, uint32(d+48))) = g
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f
	*(*int64)(unsafe.Add(a, uint32(d+56))) = g
	W = e + V
	X = d - -64
	Y = S - s
	if Y != 0 {
		d = X
		e = W
		S = Y
		goto q
	}
	if Q == 0 {
		goto b
	}
	Z = X
	aa = W
r:
	t = Z
	u = aa
	ab = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	ac = ab - 1
	if ac != 0 {
		t = t + 8
		u = u + 4
		ab = ac
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, _consts[15])) = k
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	if uint32(c) < 2 {
		goto t
	}
	ad = base.I32_clz(c - 1)
u:
	*(*int64)(unsafe.Add(a, _consts[14])) = base.I64_extend_i32_u(ad) | aO&-256 + 256
	if h != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aw = 32 - av
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = av
	ay = aw
	n = aT
	az = int32(1) << (uint(aw) % 32)
	goto f
n:
	c = P << (uint(q) % 32)
	goto o
p:
	Z = R
	aa = k
	goto r
t:
	ad = 32
	goto u
v:
	l = h
	ae = i
	v = h + j<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(af) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	au = ae + 1
	if j != au {
		l = l + 4
		ae = au
		v = v + 8
		goto x
	}
	goto w
y:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ah = 32 - ag
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = af & -2
	x = int32(uint32(ai) >> (uint(ag) % 32))
	aj = 2
	y = w + x<<(uint(aj)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ak) < uint32(aj) {
		goto A
	}
	am = -1
	z = 1
	an = y
	ao = x
	ap = ak
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ap | A
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	B = (z + ao) & int32(int64(am<<(uint(ah)%32))^int64(am))
	C = aq + B<<2
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(A) < uint32(ar) {
		z = z + A
		an = C
		ao = B
		ap = ar
		goto B
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	as = C
	at = aq + int32(1)<<(uint(32-aS)%32)<<2 + B<<3
C:
	*(*int32)(unsafe.Add(a, uint32(as))) = ai
	a1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(at))) = a1
	goto z
A:
	if w != 0 {
		goto D
	}
	al = 0
E:
	as = y
	at = w + al<<2 + x<<3
	goto C
D:
	al = int32(1) << (uint(ah) % 32)
	goto E
g:
	o = aA
	goto h
i:
	if n != 0 {
		goto F
	}
	aD = 0
G:
	aJ = E
	aK = F
	L = n + aD<<2 + D<<3
	goto k
F:
	aD = az
	goto G
l:
	aV = 25927176
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aW - aM
	aN = o | aM
	goto m
}
func Fn3468(m *base.Module, l0 int32, l1 int32) {
	var x uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bf, d, e, j, ag, bg, ah, ai, k, bh, aj, ak, al, am, y int32
	var z, A, B, C, bi, D, l, bj, E, F, bk, an, G, bl, bm, bn int32
	var bo, ao, bp, ap, bq, br, aq, ar, as, bs, at, au, bt, bu, bv, bw int32
	var av, H, bx, n, by, aw, bz, bA, ax, ay, c, I, bB, az, bC, aA int32
	var J, bD, aB, bE, g, aC, aD, K, L, N, o, aE, p, bF, aF, bG int32
	var O, aG, bH, q, aH, P, bI, aI, bJ, h, aJ, aK, Q, R, S, r int32
	var aL, s, bK, aM, aN, bL, t, bM, f, T, u, aO, bN, aP, aQ, v int32
	var bO, aR, aS, aT, aU, U, V, W, X, Y, bP, Z, w, bQ, aa, ab int32
	var bR, aV, aW, ac, bS, bT, bU, bV, aX, bW, aY, bX, aZ, bY, bZ, a0 int32
	var b0, a1, a2, b1, b2, a3, b3, b4, a4, b5, b6, b7, b8, ad, b9, ca int32
	var a5, cb, a6, cc, cd, a7, ce, cf, a8, cg, ch, ci, cj, ae, ck, cl int32
	var a9, cm int32
	var cn, ba, bb, bc, bd, co, cp, cq, cr, cs, af, be int64
	_, _, _, _, _, _ = bj, bQ, b9, cb, ck, cm
	i = 0
	bf = m.G0
	d = bf - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = j & 128
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = j & 15
	if ah == i {
		z = i
		A = i
		goto c
	}
	ai = m.G1
	k = ai + 52
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bh != aj&1073741823 {
		E = 63
		goto d
	}
	if j&3 != 1 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak - 1
	F = 0
o:
	if F == 0 {
		goto p
	}
	a0 = F
q:
	b0 = m.G1
	a1 = 40
	*(*int32)(unsafe.Add(a, uint32(b0+a1))) = a0
	a2 = 8530192
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+a1)))
	m.StepsLeft = b - 1
	a3 = Fn927(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if b3 < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	b4 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a4 = b4
s:
	b5 = *(*int32)(unsafe.Add(a, _consts[17]))
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if b7 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	b8 = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	b9 = Fn985(m, a2, b8, 1, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ad)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	ca = Fn1018(m, a3)
	a = m.M
	b = m.StepsLeft
	a5 = 25925896
	m.StepsLeft = b - 1
	cb = Fn985(m, a3, ca, 1, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = b6
	*(*int32)(unsafe.Add(a, _consts[17])) = b5
	if base.B2i32(a4 == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = 8530256
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc+40)))
	m.StepsLeft = b - 1
	a7 = Fn927(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, _consts[16]))
	if ce < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cf = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a8 = cf
x:
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	ch = *(*int32)(unsafe.Add(a, _consts[18]))
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if ci == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	cj = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	ae = 25925896
	m.StepsLeft = b - 1
	ck = Fn985(m, a6, cj, 1, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ae)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	cl = Fn1018(m, a7)
	a = m.M
	b = m.StepsLeft
	a9 = 25925896
	m.StepsLeft = b - 1
	cm = Fn985(m, a7, cl, 1, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ch
	*(*int32)(unsafe.Add(a, _consts[17])) = cg
	if base.B2i32(a8 == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ+40))) = aZ
	goto k
C:
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bY+40))) = ay
	goto k
D:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = E
	goto o
c:
	B = e + 4
E:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(C), base.Ui32(z)))
	if C != bi {
		goto E
	}
	D = 0
	if base.B2i32(ah == D)|base.B2i32(ag == D) == D {
		goto F
	}
G:
	l = 0
	if base.B2i32(bg == l)&base.B2i32(l <= C) != 0 {
		E = l
		goto d
	}
	bj = base.AtomicNotify(m, B, int32(0), int32(1))
	E = l
	goto d
j:
	if ag != 0 {
		goto H
	}
I:
	al = aj << 1 & (j << 29) >> 31 & 2147483647
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	if y == ai+124 {
		z = al
		A = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y-4))) = am
	z = al
	A = k
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = e + 16
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = 0
	goto G
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bk != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	ap = d + 20
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	aq = m.T0[br].(func(*base.Module, int32, int32) int32)(m, bq, l0+120)
	a = m.M
	b = m.StepsLeft
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ar = 1
	if uint32(aq) <= uint32(ar) {
		goto M
	}
	as = aq
N:
	ba = cn - base.I64_extend_i32_u(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ba
	if 0 < ba {
		goto l
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	if bs&1 != 0 {
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if au == 0 {
		goto m
	}
	bt = 0
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)))))
	if bu == bt {
		goto m
	}
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(bv)
m:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if bw != 0 {
		goto e
	}
	if at == 0 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 1000
l:
	ax = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	m.StepsLeft = b - 1
	ay = Fn1044(m, ax)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto C
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I != 0 {
		goto Q
	}
R:
	f = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = u & 128
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = u & 15
	if aP == T {
		V = T
		W = T
		goto f
	}
	aQ = m.G1
	v = aQ + 52
	bO = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bO != aR&1073741823 {
		aa = 63
		goto g
	}
	if u&3 != 1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aS == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aS - 1
	ab = 0
S:
	if ab != 0 {
		a0 = ab
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bR != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != aY {
		goto V
	}
W:
	if I != 0 {
		goto L
	}
e:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aZ = Fn1044(m, bX)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto B
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return
J:
	an = i
	G = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+G)))
	bn = *(*int32)(unsafe.Add(a, _consts[21]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+324))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, bm)
	a = m.M
	b = m.StepsLeft
	ao = an + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ao) < uint32(bp) {
		an = ao
		G = G + 4
		goto X
	}
	goto K
M:
	as = ar
	goto N
O:
	av = 8
	H = d + av
	bx = m.G0
	n = bx - 16
	m.G0 = n
	by = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	aw = Fn918(m, by, 1, n+av)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(n)+8))
	bc = 1000000000
	bd = base.I64_div_u_s(bb, bc)
	*(*int64)(unsafe.Add(a, uint32(H))) = bd
	co = bb - bd*bc
	*(*uint32)(unsafe.Add(a, uint32(H)+8)) = uint32(co)
Z:
	m.G0 = n + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bA != 0 {
		goto D
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cq = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	cr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cp) <= uint64(cq+cr*1000000000) {
		goto e
	}
	goto P
Y:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bz+40))) = aw
	goto Z
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = I
	az = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bC == az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	O = bG + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	aG = O & 255
	if uint32(aG) <= 44 {
		goto ab
	}
h:
	goto R
ac:
	bL = m.G0
	t = bL - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	m.StepsLeft = b - 1
	bM = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bM
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 45 <= uint32(J) {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(bD+J<<2)+572))
	if aB != 0 {
		goto ad
	}
	g = 0
ae:
	aC = aA
	aD = 256
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if K == g {
		p = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L == g {
		p = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N == g {
		p = N
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if o == g {
		p = o
		goto a
	}
	aE = aD - 4
	if aE != 0 {
		aC = o
		aD = aE
		goto af
	}
	aF = o
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	goto h
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	g = bE
	goto ae
ah:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bF)
	aF = p
	goto ag
a:
	goto ah
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(c)))
	q = bH + aG<<2 + 572
	af = base.I64_extend_i32_u(O) & 255
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int64(uint64(cs)>>(uint(af)%64))&1 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if aH == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if P == 0 {
		goto i
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if aI != 0 {
		goto aj
	}
	h = az
ak:
	aJ = 256
	aK = P
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if Q == h {
		s = Q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R == h {
		s = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S == h {
		s = S
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if r == h {
		s = r
		goto b
	}
	aL = aJ - 4
	if aL != 0 {
		aJ = aL
		aK = r
		goto al
	}
	aM = r
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	goto h
i:
	be = af + 1
	aN = base.I32_wrap_i64(be)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aN)
	if aN&255 != 45 {
		q = q + 4
		af = be
		goto ai
	}
	goto h
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h = bJ
	goto ak
an:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bK)
	aM = s
	goto am
b:
	goto an
g:
	ab = aa
	goto S
f:
	X = f + 4
ao:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	bP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(Y), base.Ui32(V)))
	if Y != bP {
		goto ao
	}
	Z = 0
	if base.B2i32(aP == Z)|base.B2i32(aO == Z) == Z {
		goto ap
	}
aq:
	w = 0
	if base.B2i32(bN == w)&base.B2i32(w <= Y) != 0 {
		aa = w
		goto g
	}
	bQ = base.AtomicNotify(m, X, int32(0), int32(1))
	aa = w
	goto g
n:
	if aO != 0 {
		goto ar
	}
as:
	aT = aR << 1 & (u << 29) >> 31 & 2147483647
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aU))) = U
	if U == aQ+124 {
		V = aT
		W = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U-4))) = aU
	V = aT
	W = v
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = f + 16
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = 0
	goto aq
T:
	aV = 0
	aW = aV
	ac = aV
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+ac)))
	bU = *(*int32)(unsafe.Add(a, _consts[21]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+324))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32))(m, bT)
	a = m.M
	b = m.StepsLeft
	aX = aW + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aX) < uint32(bW) {
		aW = aX
		ac = ac + 4
		goto at
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto W
r:
	a4 = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	a8 = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn3540(m *base.Module, l0 int32, l1 int32) {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, bz, ab, ac, ad, w, bA, bB, bC, bD, ae, af, x, bE, ag int32
	var bF, bG, bH, bI, l, ah, ai, aj, y, bJ, bK, bL, bM, ak, al, z int32
	var bN, am, bO, bP, bQ, bR, an, ao, bS, n, bT, ap, aq, ar, A, bU int32
	var bV, bW, bX, as, at, B, bY, au, bZ, b0, b1, d, b2, b3, f, av int32
	var b4, g, b5, b6, aw, b7, b8, ax, ay, b9, ca, cb, C, cc, az, aA int32
	var aB, cd, ce, aC, aD, cf, cg, ch, ci, D, h, aE, cj, ck, aF, aG int32
	var aH, E, cl, cm, cn, co, aI, aJ, F, cp, aK, cq, cr, cs, ct, G int32
	var aL, cu, cv, aM, cw, aN, cx, aO, H, i, aP, cy, cz, aQ, aR, aS int32
	var I, cA, cB, cC, cD, aT, aU, J, cE, aV, cF, cG, cH, cI, K, aW int32
	var cJ, cK, aX, cL, aY, cM, L, o, aZ, cN, cO, a0, a1, a2, N, cP int32
	var cQ, cR, cS, a3, a4, O, cT, a5, cU, cV, cW, cX, P, a6, cY, cZ int32
	var a7, c0, a8, c1, a9, ba, c2, bb, p, j, Q, c3, R, s, t, bc int32
	var c4, bd, S, c5, c6, c7, c8, be, bf, q, bg, bh, c9, bi, T, da int32
	var db, dc, dd, bj, U, bk, V, u, bl, de, bm, W, df, dg, dh, di int32
	var X, bn, bo, r, bp, bq, dj, br, Y, dk, dl, dm, dn, bs, k, do int32
	var bt, bu, bv, Z, dp, dq, dr, ds, bw, bx, aa, dt, by, du, dv, dw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bF, bK, bO, bV, bZ, ca, cb, ce, cg, cm, cq, cB, cF, cQ, cU
	_, _, _, _, _, _ = c6, db, dg, dl, dq, du
	c = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ab = int32(uint32(e) >> 3)
	ac = int32(1) << (uint(ab) % 32)
	ad = e&-1048576 | 64
	w = ad + int32(uint32(e)>>6)&16380 - 256
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if ac&bA != 0 {
		goto b
	}
	if bz == 2 {
		goto p
	}
	ae = 1
	af = ab&131071 + ae
	x = ad + int32(uint32(af)>>3)&32764 - 256
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	ag = ae << (uint(af) % 32)
	if bE&ag != 0 {
		goto b
	}
	bF = 0
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	bH = int32(int64(bG) | int64(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(bH))
q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = int32(uint32(l) >> 3)
	ai = int32(1) << (uint(ah) % 32)
	aj = l&-1048576 | 64
	y = aj + int32(uint32(l)>>6)&16380 - 256
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if ai&bJ != 0 {
		goto j
	}
	if bI == 2 {
		goto r
	}
	ak = 1
	al = ah&131071 + ak
	z = aj + int32(uint32(al)>>3)&32764 - 256
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	am = ak << (uint(al) % 32)
	if bN&am != 0 {
		goto j
	}
	bO = 0
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	bQ = int32(int64(bP) | int64(am))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(bQ))
s:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if an != 0 {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ao) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, ao)
	a = m.M
	b = m.StepsLeft
j:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bS&16 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if n == 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ap = int32(uint32(n) >> 3)
	aq = int32(1) << (uint(ap) % 32)
	ar = n&-1048576 | 64
	A = ar + int32(uint32(n)>>6)&16380 - 256
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if aq&bU != 0 {
		goto b
	}
	if bT == 2 {
		goto v
	}
	as = 1
	at = ap&131071 + as
	B = ar + int32(uint32(at)>>3)&32764 - 256
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	au = as << (uint(at) % 32)
	if bY&au != 0 {
		goto b
	}
	bZ = 0
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	b1 = int32(int64(b0) | int64(au))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(b1))
w:
	m.StepsLeft = b - 1
	Fn3548(m, l0, n)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto x
	}
y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch ci {
	case 0:
		goto z
	case 1, 16:
		a9 = 8
		goto m
	case 2, 3, 4, 5, 6, 7, 12, 13:
		goto A
	case 8:
		goto B
	default:
	case 10, 11:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto k
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bt = int32(uint32(k) >> 3)
	bu = int32(1) << (uint(bt) % 32)
	bv = k&-1048576 | 64
	Z = bv + int32(uint32(k)>>6)&16380 - 256
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if bu&dp != 0 {
		goto k
	}
	if do == 2 {
		goto F
	}
	bw = 1
	bx = bt&131071 + bw
	aa = bv + int32(uint32(bx)>>3)&32764 - 256
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	by = bw << (uint(bx) % 32)
	if dt&by != 0 {
		goto k
	}
	du = 0
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	dw = int32(int64(dv) | int64(by))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(dw))
	c = k
	goto l
G:
	m.StepsLeft = b
	return
p:
	bB = 0
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	bD = int32(int64(bC) | int64(ac))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(bD))
	goto q
r:
	bK = 0
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	bM = int32(int64(bL) | int64(ai))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(bM))
	goto s
t:
	m.StepsLeft = b - 1
	Fn3530(m, l0, an)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	bV = 0
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	bX = int32(int64(bW) | int64(aq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bX))
	goto w
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	b3 = m.G0
	f = b3 - 16
	m.G0 = f
	if d&1048575 == 0 {
		goto H
	}
	C = d & -1048576
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C|int32(uint32(d)>>17)&4)+192))))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+152))))
	if int32(uint32(cc)>>(uint(int32(uint32(d)>>14))%32))&1 != 0 {
		goto I
	}
	if az != 0 {
		goto c
	}
	aC = int32(1) << (uint(int32(uint32(d)>>12)) % 32)
	aD = C + int32(uint32(d)>>15)&28
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+20))))
	if aC&cf != 0 {
		goto c
	}
	cg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aD+20))), base.Ui32(aC)))
c:
	m.G0 = f + 16
	goto y
J:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = aw
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(av)
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+996)+8))
	m.StepsLeft = b - 1
	g = Fn3405(m, b4+6328, d, f+8)
	a = m.M
	b = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if b5 != 0 {
		goto K
	}
L:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if b7 != 0 {
		goto c
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g&-1048576)+152))))
	if b8 != 0 {
		goto n
	}
	ax = int32(1) << (uint(int32(uint32(g)>>4)) % 32)
	ay = g&-16384 | int32(uint32(g)>>7)&124
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if ax&b9 != 0 {
		goto n
	}
	ca = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay))), base.Ui32(ax)))
n:
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto c
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aw = Fn1046(m, b6)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto J
	}
	goto L
I:
	if az != 0 {
		goto c
	}
	aA = int32(1) << (uint(int32(uint32(d)>>4)) % 32)
	aB = d&-16384 | int32(uint32(d)>>7)&124
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	if aA&cd != 0 {
		goto c
	}
	ce = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aB))), base.Ui32(aA)))
	goto c
o:
	if U == 0 {
		goto f
	}
	V = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bk+V<<2)))
	bl = u & -1048576
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	if de != 0 {
		goto d
	}
	bm = int32(1) << (uint(int32(uint32(u)>>3)) % 32)
	W = bl + int32(uint32(u)>>6)&16380 - 192
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if bm&df != 0 {
		goto d
	}
	dg = 0
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	di = int32(int64(dh) | int64(bm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(di))
	X = u & -4
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	if bn&16 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, X)
	a = m.M
	b = m.StepsLeft
d:
	bs = V + 1
	if bs != U {
		V = bs
		goto M
	}
	goto f
e:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c3 != 0 {
		U = Q
		bk = j
		goto o
	}
	if Q == 0 {
		goto f
	}
	R = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+R<<2)))
	t = s & -4
	if t == 0 {
		goto a
	}
	bc = s & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if c4 != 0 {
		goto a
	}
	bd = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	S = bc + int32(uint32(s)>>6)&16380 - 192
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if bd&c5 != 0 {
		goto a
	}
	c6 = 0
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	c8 = int32(int64(c7) | int64(bd))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(c8))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be&16 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, t)
	a = m.M
	b = m.StepsLeft
a:
	bj = R + 1
	if bj != Q {
		R = bj
		goto O
	}
	goto f
A:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bb
	j = bb + 16
	goto e
m:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	U = c2
	bk = a9 + ba
	goto o
B:
	a9 = 16
	goto m
E:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aZ = o & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cN != 0 {
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	a0 = int32(uint32(o) >> 3)
	a1 = int32(1) << (uint(a0) % 32)
	a2 = aZ - -64
	N = a2 + int32(uint32(o)>>6)&16380 - 256
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if a1&cP != 0 {
		goto g
	}
	if cO == 2 {
		goto Q
	}
	a3 = 1
	a4 = a0&131071 + a3
	O = a2 + int32(uint32(a4)>>3)&32764 - 256
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	a5 = a3 << (uint(a4) % 32)
	if cT&a5 != 0 {
		goto g
	}
	cU = 0
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	cW = int32(int64(cV) | int64(a5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(cW))
R:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cX) < uint32(P+1) {
		goto S
	}
	a7 = P
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c0+a7<<2))) = o | a8
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c1 + a8
U:
	p = L
	j = L + 24
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if i != 0 {
		goto V
	}
W:
	p = H
	j = H + 32
	goto e
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aO
	j = aO + 8
	goto e
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h != 0 {
		goto X
	}
Y:
	p = D
	j = D + 24
	goto e
X:
	aE = h & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cj != 0 {
		goto h
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aF = int32(uint32(h) >> 3)
	aG = int32(1) << (uint(aF) % 32)
	aH = aE - -64
	E = aH + int32(uint32(h)>>6)&16380 - 256
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if aG&cl != 0 {
		goto h
	}
	if ck == 2 {
		goto Z
	}
	aI = 1
	aJ = aF&131071 + aI
	F = aH + int32(uint32(aJ)>>3)&32764 - 256
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	aK = aI << (uint(aJ) % 32)
	if cp&aK != 0 {
		goto h
	}
	cq = 0
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	cs = int32(int64(cr) | int64(aK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F))), uint32(cs))
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ct) < uint32(G+1) {
		goto ab
	}
	aM = G
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(cw+aM<<2))) = h | aN
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cx + aN
ad:
	goto Y
h:
	goto ad
Z:
	cm = 0
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	co = int32(int64(cn) | int64(aG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(co))
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn3529(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto h
ab:
	aL = 0
	m.StepsLeft = b - 1
	cu = Fn3528(m, l0+36, int32(1)<<(uint(aL-base.I32_clz(G))%32))
	a = m.M
	b = m.StepsLeft
	if cu == aL {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aM = cv
	goto ac
V:
	aP = i & -1048576
	cy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cy != 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aQ = int32(uint32(i) >> 3)
	aR = int32(1) << (uint(aQ) % 32)
	aS = aP - -64
	I = aS + int32(uint32(i)>>6)&16380 - 256
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if aR&cA != 0 {
		goto i
	}
	if cz == 2 {
		goto af
	}
	aT = 1
	aU = aQ&131071 + aT
	J = aS + int32(uint32(aU)>>3)&32764 - 256
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	aV = aT << (uint(aU) % 32)
	if cE&aV != 0 {
		goto i
	}
	cF = 0
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	cH = int32(int64(cG) | int64(aV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(cH))
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cI) < uint32(K+1) {
		goto ah
	}
	aX = K
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(cL+aX<<2))) = i | aY
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cM + aY
aj:
	goto W
i:
	goto aj
af:
	cB = 0
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	cD = int32(int64(cC) | int64(aR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(cD))
	goto ag
ak:
	m.StepsLeft = b - 1
	Fn3529(m, l0, i)
	a = m.M
	b = m.StepsLeft
	goto i
ah:
	aW = 0
	m.StepsLeft = b - 1
	cJ = Fn3528(m, l0+36, int32(1)<<(uint(aW-base.I32_clz(K))%32))
	a = m.M
	b = m.StepsLeft
	if cJ == aW {
		goto ak
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aX = cK
	goto ai
g:
	goto U
Q:
	cQ = 0
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	cS = int32(int64(cR) | int64(a1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(cS))
	goto R
al:
	m.StepsLeft = b - 1
	Fn3529(m, l0, o)
	a = m.M
	b = m.StepsLeft
	goto g
S:
	a6 = 0
	m.StepsLeft = b - 1
	cY = Fn3528(m, l0+36, int32(1)<<(uint(a6-base.I32_clz(P))%32))
	a = m.M
	b = m.StepsLeft
	if cY == a6 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = cZ
	goto T
P:
	if be&32 == 0 {
		goto a
	}
	bf = t
am:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if bg&16 == 0 {
		goto a
	}
	bh = q & -1048576
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c9 != 0 {
		goto a
	}
	bi = int32(1) << (uint(int32(uint32(q)>>3)) % 32)
	T = bh + int32(uint32(q)>>6)&16380 - 192
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if bi&da != 0 {
		goto a
	}
	db = 0
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	dd = int32(int64(dc) | int64(bi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T))), uint32(dd))
	if bg&32 != 0 {
		bf = q
		goto am
	}
	goto a
N:
	if bn&32 == 0 {
		goto d
	}
	bo = X
an:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp&16 == 0 {
		goto d
	}
	bq = r & -1048576
	dj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dj != 0 {
		goto d
	}
	br = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	Y = bq + int32(uint32(r)>>6)&16380 - 192
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if br&dk != 0 {
		goto d
	}
	dl = 0
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	dn = int32(int64(dm) | int64(br))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y))), uint32(dn))
	if bp&32 != 0 {
		bo = r
		goto an
	}
	goto d
k:
	goto G
F:
	dq = 0
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	ds = int32(int64(dr) | int64(bu))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z))), uint32(ds))
	c = k
	goto l
}
func Fn3556(m *base.Module, l0 int32, l1 int32) {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, bz, ab, ac, ad, w, bA, bB, bC, bD, ae, af, x, bE, ag int32
	var bF, bG, bH, bI, l, ah, ai, aj, y, bJ, bK, bL, bM, ak, al, z int32
	var bN, am, bO, bP, bQ, bR, an, ao, bS, n, bT, ap, aq, ar, A, bU int32
	var bV, bW, bX, as, at, B, bY, au, bZ, b0, b1, d, b2, b3, f, av int32
	var b4, g, b5, b6, aw, b7, b8, ax, ay, b9, ca, cb, C, cc, az, aA int32
	var aB, cd, ce, aC, aD, cf, cg, ch, ci, D, h, aE, cj, ck, aF, aG int32
	var aH, E, cl, cm, cn, co, aI, aJ, F, cp, aK, cq, cr, cs, ct, G int32
	var aL, cu, cv, aM, cw, aN, cx, aO, H, i, aP, cy, cz, aQ, aR, aS int32
	var I, cA, cB, cC, cD, aT, aU, J, cE, aV, cF, cG, cH, cI, K, aW int32
	var cJ, cK, aX, cL, aY, cM, L, o, aZ, cN, cO, a0, a1, a2, N, cP int32
	var cQ, cR, cS, a3, a4, O, cT, a5, cU, cV, cW, cX, P, a6, cY, cZ int32
	var a7, c0, a8, c1, a9, ba, c2, bb, p, j, Q, c3, R, s, t, bc int32
	var c4, bd, S, c5, c6, c7, c8, be, bf, q, bg, bh, c9, bi, T, da int32
	var db, dc, dd, bj, U, bk, V, u, bl, de, bm, W, df, dg, dh, di int32
	var X, bn, bo, r, bp, bq, dj, br, Y, dk, dl, dm, dn, bs, k, do int32
	var bt, bu, bv, Z, dp, dq, dr, ds, bw, bx, aa, dt, by, du, dv, dw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bF, bK, bO, bV, bZ, ca, cb, ce, cg, cm, cq, cB, cF, cQ, cU
	_, _, _, _, _, _ = c6, db, dg, dl, dq, du
	c = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ab = int32(uint32(e) >> 3)
	ac = int32(1) << (uint(ab) % 32)
	ad = e&-1048576 | 64
	w = ad + int32(uint32(e)>>6)&16380 - 256
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if ac&bA != 0 {
		goto b
	}
	if bz == 2 {
		goto p
	}
	ae = 1
	af = ab&131071 + ae
	x = ad + int32(uint32(af)>>3)&32764 - 256
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	ag = ae << (uint(af) % 32)
	if bE&ag != 0 {
		goto b
	}
	bF = 0
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	bH = int32(int64(bG) | int64(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(bH))
q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = int32(uint32(l) >> 3)
	ai = int32(1) << (uint(ah) % 32)
	aj = l&-1048576 | 64
	y = aj + int32(uint32(l)>>6)&16380 - 256
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if ai&bJ != 0 {
		goto j
	}
	if bI == 2 {
		goto r
	}
	ak = 1
	al = ah&131071 + ak
	z = aj + int32(uint32(al)>>3)&32764 - 256
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	am = ak << (uint(al) % 32)
	if bN&am != 0 {
		goto j
	}
	bO = 0
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	bQ = int32(int64(bP) | int64(am))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(bQ))
s:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if an != 0 {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ao) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, ao)
	a = m.M
	b = m.StepsLeft
j:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bS&16 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if n == 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ap = int32(uint32(n) >> 3)
	aq = int32(1) << (uint(ap) % 32)
	ar = n&-1048576 | 64
	A = ar + int32(uint32(n)>>6)&16380 - 256
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if aq&bU != 0 {
		goto b
	}
	if bT == 2 {
		goto v
	}
	as = 1
	at = ap&131071 + as
	B = ar + int32(uint32(at)>>3)&32764 - 256
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	au = as << (uint(at) % 32)
	if bY&au != 0 {
		goto b
	}
	bZ = 0
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	b1 = int32(int64(b0) | int64(au))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(b1))
w:
	m.StepsLeft = b - 1
	Fn3558(m, l0, n)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto x
	}
y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch ci {
	case 0:
		goto z
	case 1, 16:
		a9 = 8
		goto m
	case 2, 3, 4, 5, 6, 7, 12, 13:
		goto A
	case 8:
		goto B
	default:
	case 10, 11:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto k
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bt = int32(uint32(k) >> 3)
	bu = int32(1) << (uint(bt) % 32)
	bv = k&-1048576 | 64
	Z = bv + int32(uint32(k)>>6)&16380 - 256
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if bu&dp != 0 {
		goto k
	}
	if do == 2 {
		goto F
	}
	bw = 1
	bx = bt&131071 + bw
	aa = bv + int32(uint32(bx)>>3)&32764 - 256
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	by = bw << (uint(bx) % 32)
	if dt&by != 0 {
		goto k
	}
	du = 0
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	dw = int32(int64(dv) | int64(by))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(dw))
	c = k
	goto l
G:
	m.StepsLeft = b
	return
p:
	bB = 0
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	bD = int32(int64(bC) | int64(ac))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(bD))
	goto q
r:
	bK = 0
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	bM = int32(int64(bL) | int64(ai))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(bM))
	goto s
t:
	m.StepsLeft = b - 1
	Fn3530(m, l0, an)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	bV = 0
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	bX = int32(int64(bW) | int64(aq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(bX))
	goto w
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	b3 = m.G0
	f = b3 - 16
	m.G0 = f
	if d&1048575 == 0 {
		goto H
	}
	C = d & -1048576
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C|int32(uint32(d)>>17)&4)+192))))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+152))))
	if int32(uint32(cc)>>(uint(int32(uint32(d)>>14))%32))&1 != 0 {
		goto I
	}
	if az != 0 {
		goto c
	}
	aC = int32(1) << (uint(int32(uint32(d)>>12)) % 32)
	aD = C + int32(uint32(d)>>15)&28
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+20))))
	if aC&cf != 0 {
		goto c
	}
	cg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aD+20))), base.Ui32(aC)))
c:
	m.G0 = f + 16
	goto y
J:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = aw
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(av)
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+996)+8))
	m.StepsLeft = b - 1
	g = Fn3405(m, b4+6328, d, f+8)
	a = m.M
	b = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if b5 != 0 {
		goto K
	}
L:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if b7 != 0 {
		goto c
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g&-1048576)+152))))
	if b8 != 0 {
		goto n
	}
	ax = int32(1) << (uint(int32(uint32(g)>>4)) % 32)
	ay = g&-16384 | int32(uint32(g)>>7)&124
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if ax&b9 != 0 {
		goto n
	}
	ca = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay))), base.Ui32(ax)))
n:
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto c
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aw = Fn1046(m, b6)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto J
	}
	goto L
I:
	if az != 0 {
		goto c
	}
	aA = int32(1) << (uint(int32(uint32(d)>>4)) % 32)
	aB = d&-16384 | int32(uint32(d)>>7)&124
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	if aA&cd != 0 {
		goto c
	}
	ce = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aB))), base.Ui32(aA)))
	goto c
o:
	if U == 0 {
		goto f
	}
	V = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bk+V<<2)))
	bl = u & -1048576
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	if de != 0 {
		goto d
	}
	bm = int32(1) << (uint(int32(uint32(u)>>3)) % 32)
	W = bl + int32(uint32(u)>>6)&16380 - 192
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if bm&df != 0 {
		goto d
	}
	dg = 0
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	di = int32(int64(dh) | int64(bm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(di))
	X = u & -4
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	if bn&16 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, X)
	a = m.M
	b = m.StepsLeft
d:
	bs = V + 1
	if bs != U {
		V = bs
		goto M
	}
	goto f
e:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c3 != 0 {
		U = Q
		bk = j
		goto o
	}
	if Q == 0 {
		goto f
	}
	R = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+R<<2)))
	t = s & -4
	if t == 0 {
		goto a
	}
	bc = s & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if c4 != 0 {
		goto a
	}
	bd = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	S = bc + int32(uint32(s)>>6)&16380 - 192
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if bd&c5 != 0 {
		goto a
	}
	c6 = 0
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	c8 = int32(int64(c7) | int64(bd))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(c8))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be&16 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, t)
	a = m.M
	b = m.StepsLeft
a:
	bj = R + 1
	if bj != Q {
		R = bj
		goto O
	}
	goto f
A:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bb
	j = bb + 16
	goto e
m:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	U = c2
	bk = a9 + ba
	goto o
B:
	a9 = 16
	goto m
E:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aZ = o & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cN != 0 {
		goto g
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	a0 = int32(uint32(o) >> 3)
	a1 = int32(1) << (uint(a0) % 32)
	a2 = aZ - -64
	N = a2 + int32(uint32(o)>>6)&16380 - 256
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if a1&cP != 0 {
		goto g
	}
	if cO == 2 {
		goto Q
	}
	a3 = 1
	a4 = a0&131071 + a3
	O = a2 + int32(uint32(a4)>>3)&32764 - 256
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	a5 = a3 << (uint(a4) % 32)
	if cT&a5 != 0 {
		goto g
	}
	cU = 0
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	cW = int32(int64(cV) | int64(a5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(cW))
R:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cX) < uint32(P+1) {
		goto S
	}
	a7 = P
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c0+a7<<2))) = o | a8
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c1 + a8
U:
	p = L
	j = L + 24
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if i != 0 {
		goto V
	}
W:
	p = H
	j = H + 32
	goto e
C:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aO
	j = aO + 8
	goto e
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h != 0 {
		goto X
	}
Y:
	p = D
	j = D + 24
	goto e
X:
	aE = h & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cj != 0 {
		goto h
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aF = int32(uint32(h) >> 3)
	aG = int32(1) << (uint(aF) % 32)
	aH = aE - -64
	E = aH + int32(uint32(h)>>6)&16380 - 256
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if aG&cl != 0 {
		goto h
	}
	if ck == 2 {
		goto Z
	}
	aI = 1
	aJ = aF&131071 + aI
	F = aH + int32(uint32(aJ)>>3)&32764 - 256
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	aK = aI << (uint(aJ) % 32)
	if cp&aK != 0 {
		goto h
	}
	cq = 0
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	cs = int32(int64(cr) | int64(aK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F))), uint32(cs))
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ct) < uint32(G+1) {
		goto ab
	}
	aM = G
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(cw+aM<<2))) = h | aN
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cx + aN
ad:
	goto Y
h:
	goto ad
Z:
	cm = 0
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	co = int32(int64(cn) | int64(aG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(co))
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn3529(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto h
ab:
	aL = 0
	m.StepsLeft = b - 1
	cu = Fn3528(m, l0+36, int32(1)<<(uint(aL-base.I32_clz(G))%32))
	a = m.M
	b = m.StepsLeft
	if cu == aL {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aM = cv
	goto ac
V:
	aP = i & -1048576
	cy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cy != 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aQ = int32(uint32(i) >> 3)
	aR = int32(1) << (uint(aQ) % 32)
	aS = aP - -64
	I = aS + int32(uint32(i)>>6)&16380 - 256
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if aR&cA != 0 {
		goto i
	}
	if cz == 2 {
		goto af
	}
	aT = 1
	aU = aQ&131071 + aT
	J = aS + int32(uint32(aU)>>3)&32764 - 256
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	aV = aT << (uint(aU) % 32)
	if cE&aV != 0 {
		goto i
	}
	cF = 0
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	cH = int32(int64(cG) | int64(aV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(cH))
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cI) < uint32(K+1) {
		goto ah
	}
	aX = K
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(cL+aX<<2))) = i | aY
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cM + aY
aj:
	goto W
i:
	goto aj
af:
	cB = 0
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	cD = int32(int64(cC) | int64(aR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(cD))
	goto ag
ak:
	m.StepsLeft = b - 1
	Fn3529(m, l0, i)
	a = m.M
	b = m.StepsLeft
	goto i
ah:
	aW = 0
	m.StepsLeft = b - 1
	cJ = Fn3528(m, l0+36, int32(1)<<(uint(aW-base.I32_clz(K))%32))
	a = m.M
	b = m.StepsLeft
	if cJ == aW {
		goto ak
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aX = cK
	goto ai
g:
	goto U
Q:
	cQ = 0
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	cS = int32(int64(cR) | int64(a1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(cS))
	goto R
al:
	m.StepsLeft = b - 1
	Fn3529(m, l0, o)
	a = m.M
	b = m.StepsLeft
	goto g
S:
	a6 = 0
	m.StepsLeft = b - 1
	cY = Fn3528(m, l0+36, int32(1)<<(uint(a6-base.I32_clz(P))%32))
	a = m.M
	b = m.StepsLeft
	if cY == a6 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = cZ
	goto T
P:
	if be&32 == 0 {
		goto a
	}
	bf = t
am:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if bg&16 == 0 {
		goto a
	}
	bh = q & -1048576
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c9 != 0 {
		goto a
	}
	bi = int32(1) << (uint(int32(uint32(q)>>3)) % 32)
	T = bh + int32(uint32(q)>>6)&16380 - 192
	da = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if bi&da != 0 {
		goto a
	}
	db = 0
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	dd = int32(int64(dc) | int64(bi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T))), uint32(dd))
	if bg&32 != 0 {
		bf = q
		goto am
	}
	goto a
N:
	if bn&32 == 0 {
		goto d
	}
	bo = X
an:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp&16 == 0 {
		goto d
	}
	bq = r & -1048576
	dj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dj != 0 {
		goto d
	}
	br = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	Y = bq + int32(uint32(r)>>6)&16380 - 192
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if br&dk != 0 {
		goto d
	}
	dl = 0
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	dn = int32(int64(dm) | int64(br))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y))), uint32(dn))
	if bp&32 != 0 {
		bo = r
		goto an
	}
	goto d
k:
	goto G
F:
	dq = 0
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	ds = int32(int64(dr) | int64(bu))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z))), uint32(ds))
	c = k
	goto l
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, d, P, e, aE, Q, x, aF, aG, y, aH, aI, aJ, R, aK, aL int32
	var z, aM, aN, S, aO, aP, aQ, aR, T, aS, A, aT, aU, f, o, aV int32
	var U, V, aW, W, aX, aY, X, aZ, Y, h, B, g, a0, Z, aa, a1 int32
	var C, ab, a2, l, p, a3, D, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var ac, bd, ad, ae, af, q, E, F, be, G, ag, ah, bf, r, n, s int32
	var ai, aj, bg, bh, ak, al, bi, bj, t, u, bk, am, bl, bm, bn, an int32
	var ao, ap, aq, H, I, bo, bp, ar, bq, v, br, as, bs, c, w, i int32
	var at, J, j, au, bt, bu, av, K, L, N, aw, bv, bw, bx, by, bz int32
	var ax, ay, k, bA, bB, az int32
	var aA, aB, aC, O int64
	aD = m.G0
	d = aD - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aA&-4294967296 == -498216206336 {
		goto m
	}
	az = 1
n:
	m.G0 = d + 32
	m.StepsLeft = b
	return az
m:
	P = 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + P
	e = base.I32_wrap_i64(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if aF != 25358736 {
		f = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = aG - 16
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aH != aI {
		f = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aJ&128 != 0 {
		f = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+968))
	if aK != 0 {
		f = e
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)+72))
	z = *(*int32)(unsafe.Add(a, uint32(aL+56)))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+872))
	if Q != aM {
		goto o
	}
	A = e
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+976))
	if aU == 0 {
		ay = A
		goto h
	}
	f = A
a:
	o = 1
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(aV)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 25454128)&base.B2i32(V != 25454104) != 0 {
		k = o
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aW&7 != 0 {
		k = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if W != aX {
		k = o
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(W)+984))
	if aY != 0 {
		k = o
		goto b
	}
	X = d + 20
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	h = int32(uint32(Y) >> 5)
	B = 0
	m.StepsLeft = b - 1
	g = Fn1181(m, l0, h, B, B)
	a = m.M
	b = m.StepsLeft
	if g == B {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = a0 - 16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(h) < uint32(aa) {
		goto q
	}
	ad = Z
r:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = h
	if uint32(Y) < 32 {
		goto i
	}
	ae = 1
	if uint32(h) <= uint32(ae) {
		goto s
	}
	af = h
t:
	q = 16
	E = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(X)))
	be = *(*int32)(unsafe.Add(a, uint32(F+24)))
	G = be + q
	aC = *(*int64)(unsafe.Add(a, uint32(G)))
	if aC&-4294967296 != -506806140928 {
		v = G
		goto d
	}
	ag = base.I32_wrap_i64(aC)
	if uint32(ag) < 15 {
		v = G
		goto d
	}
	ah = 16
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(F+ah))))
	if bf&ah == 0 {
		goto v
	}
	r = ag - 14
	n = *(*int32)(unsafe.Add(a, uint32(F+32)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = 48
	if ai&aj == aj {
		goto w
	}
	ak = 1023
	al = int32(uint32(ai)>>11) & ak
	if al != ak {
		I = al
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(bj+5))))
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if u == 0 {
		H = t
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = bk&15 - 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bl&8 != 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+am<<2)+44))
	an = bn
y:
	ao = int32(uint32(an) >> 8)
	if ao == 16777215 {
		H = t
		goto k
	}
	ap = ao + 1
	if uint32(t) < uint32(ap) {
		goto z
	}
	aq = t
A:
	H = aq
k:
	I = H
j:
	if uint32(I) <= uint32(r) {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ar = int32(uint32(bp)>>6) & 31
	if uint32(r) < uint32(ar) {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	v = bq + (r-ar)<<3
d:
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = br - 16
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	O = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(q+as))) = O
	if uint64(O) < 18446743571198377984 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if c == 0 {
		goto e
	}
	w = 1
	i = E + int32(uint32(bs)>>21)
	at = *(*int32)(unsafe.Add(a, uint32(c)+188))
	J = g | w
	if at != J {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(i) < uint32(j) {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+196))
	av = bu + j
	if uint32(av) < uint32(i) {
		goto f
	}
	K = i + w
	L = av
E:
	if uint32(i) < uint32(j) {
		goto F
	}
	N = j
G:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = N
	if uint32(K) < uint32(L) {
		goto H
	}
	aw = K
I:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aw - N
e:
	ax = E + 1
	if af != ax {
		q = q + 8
		E = ax
		goto u
	}
i:
	if g != 0 {
		ay = g
		goto h
	}
	k = 0
b:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	az = k
	goto n
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ay) | -498216206336
	k = 1
	goto b
o:
	aN = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if aN == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if S == 0 {
		f = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aO != S {
		f = e
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	Fn6986(m, d+24, e, aR|4)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aS != 0 {
		f = T
		goto a
	}
	A = T
	goto p
B:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a1 = m.G1
	C = h << 3
	ab = aa - h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int64)(unsafe.Add(a, uint32(a2+C)))
	if uint64(aB) < 18446743571198377984 {
		goto c
	}
	l = base.I32_wrap_i64(aB)
	p = l & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if a4 == 0 {
		goto c
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if a6 == 1 {
		goto K
	}
L:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ba, l, bc)
	a = m.M
	b = m.StepsLeft
c:
	ac = ab - 1
	if ac != 0 {
		C = C + 8
		ab = ac
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = bd - 16
	goto r
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if a8 != a9 {
		goto c
	}
	goto L
s:
	af = ae
	goto t
w:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg-12)))
	I = bh
	goto j
x:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u+am<<1)+36)))
	an = bm
	goto y
z:
	aq = ap
	goto A
C:
	v = n + r<<3 + 16
	goto d
f:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bv != 1 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if bw != 0 {
		goto g
	}
	if at != 0 {
		goto M
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = J
	by = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(by) < uint32(bz) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto e
D:
	au = i + w
	if uint32(au) < uint32(j) {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	K = au
	L = bt + j
	goto E
F:
	N = i
	goto G
H:
	aw = L
	goto I
N:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	bx = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto N
	}
	goto l
	goto l
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, ap, b, r, H, aq, ar, h, I, as, J, s, e, K, L, f int32
	var d, N, at, i, O, t, P, Q, u, R, S, v, g, w, au, av int32
	var x, j, T, aw, k, U, l, V, n, y, W, ax, ay, z, az, aA int32
	var X, Y, Z, aa, ab, A, ac, aB, aC, ad, o, aD, aE, aF, aG, aH int32
	var aI, aJ, ae, p, B, aK, aL, aM, af, C, D, E, ag, aN, aO, ah int32
	var ai, aj, aP, ak, aQ, aR, aS, aT, al, aU, aV, aW, aX, aY, F, aZ int32
	var a0, am, a1, a2, a3, a4 int32
	var a5, G, a6, a7, a8, a9, ba, bb, bc, an, ao, bd, be, bf int64
	q = 0
	ap = m.G0
	b = ap - 192
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	H = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aq
	a5 = *(*int64)(unsafe.Add(a, uint32(r+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 160
	h = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	I = *(*int32)(unsafe.Add(a, uint32(r+24)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 | J
	s = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	e = I >> (uint(J) % 32)
	G = base.I64_extend_i32_u(e) + base.I64_extend_i32_u(l1)
	if 500001 <= uint64(G) {
		goto g
	}
	L = base.I32_wrap_i64(G)
	f = L + 3
	if 6 <= uint64(G) {
		goto h
	}
	X = s
	Y = q
i:
	Z = l2 + 16
	aa = 3
	ab = X + Y<<(uint(aa)%32)
	A = ab
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	ac = A + 8
	if uint32(ac) < uint32(ab+f<<(uint(aa)%32)) {
		A = ac
		goto j
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + f
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = -506806140923
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(e) <= 3 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o+40)))
	ae = 0
	p = ae
	B = ae
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aK) <= uint32(B) {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(aM+p)))
	*(*int64)(unsafe.Add(a, uint32(aL+p))) = bb
	af = B + 1
	if e != af {
		p = p + 8
		B = af
		goto l
	}
b:
	if l1 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	an = *(*int64)(unsafe.Add(a, uint32(Z+l1<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 24
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+188)))
	if bd|-498216206336 == an {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aR-16))) = ao
	aS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aS+aT<<3))) = be
	m.StepsLeft = c - 1
	al = Fn5158(m, l0, b+40, ak)
	a = m.M
	c = m.StepsLeft
	if al != 0 {
		goto q
	}
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	F = al
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8637672
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s != am {
		goto s
	}
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	m.G0 = b + 192
	m.StepsLeft = c
	return F
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 118, K, 1)
	a = m.M
	c = m.StepsLeft
	F = K
	goto c
h:
	d = b + 72
	N = b + 96
	if f == 1 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 1
	if f == O {
		goto w
	}
	u = f + i
	if base.B2i32(uint32(u) < uint32(f))|base.B2i32(134217727 < uint32(u)) != 0 {
		v = 0
		goto d
	}
	R = 1
	S = 3
	v = int32(uint32(R<<(uint(0-base.I32_clz(u<<(uint(S)%32)-R))%32)) >> (uint(S) % 32))
d:
	g = v
e:
	if g == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != N {
		goto y
	}
	x = g
z:
	m.StepsLeft = c - 1
	j = Fn163(m, d, x)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto A
	}
B:
	z = base.B2i32(j != 0)
f:
	if z == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = aA
	Y = az
	goto i
y:
	m.StepsLeft = c - 1
	l = Fn163(m, d, g)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto D
	}
E:
	z = base.B2i32(l != 0)
	goto f
u:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at == N {
		x = 16
		goto z
	}
	goto v
w:
	if i == 0 {
		v = O
		goto d
	}
	if 134217727 < uint32(i) {
		g = 0
		goto e
	}
	t = 1
	P = i << (uint(t) % 32)
	Q = P << 3
	g = base.B2i32(7 < uint32(t<<(uint(0-base.I32_clz(Q-t))%32)-Q)) | P
	goto e
x:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&1 != 0 {
		goto F
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(au)
G:
	z = 0
	goto f
F:
	m.StepsLeft = c - 1
	Fn6732(m, w&-2)
	a = m.M
	c = m.StepsLeft
	goto G
A:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = 0
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = k + T
	if !(uint32(U) < uint32(T+aw<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(k+j))) = a6
	k = k + 8
	goto H
D:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = 0
	y = V
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = n + V
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(W) < uint32(y+ax<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, y)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		goto E
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(n+l))) = a7
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = n + 8
	y = ay
	goto I
C:
	F = 0
	goto c
k:
	if uint32(I) < 2 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aD == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = *(*int64)(unsafe.Add(a, uint32(o+40)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = a8
	if uint32(e) < 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aF) < 2 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9 = *(*int64)(unsafe.Add(a, uint32(o+48)))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = a9
	if e == 2 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aH) < 3 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int64)(unsafe.Add(a, uint32(o+56)))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ba
	goto b
m:
	C = e << 3
	D = Z
	E = e
	ag = l1
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aN) <= uint32(E) {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(aO+C))) = bc
	ah = 1
	ai = 8
	aj = ag - ah
	if aj != 0 {
		C = C + ai
		D = D + ai
		E = E + ah
		ag = aj
		goto J
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	goto p
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(aU-16))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bf | -498216206336
	goto r
s:
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	goto t
}
func Fn5426(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, as, at, au, j, av, G, aw, ax, g, A, h, H, B, I int32
	var k, ay, az, aA, J, aB, l, aC, e, aD, K, L, n, aE, o, aF int32
	var aG, aH, p, N, aI, aJ, aK, O, P, aL, Q, q, aM, aN, aO, R int32
	var S, T, f, r, i, C, D, U, V, W, s, X, Y, Z, aa, aP int32
	var ab, aQ, aR, aS, ac, aT, ad, t, aU, u, E, ae, af, v, ag, aV int32
	var aW, w, x, aX, aY, ah, ai, aj, ak, aZ, al, a0, a1, a2, a3, a4 int32
	var c, F, a5, am, a6, y, a7, a8, z, a9 int32
	var an, ao, ap, ba, bb, bc, bd, be, bf, aq, bg, bh, bi, bj int64
	_, _, _, _, _ = aA, aH, aK, aO, a3
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if at == 0 {
		goto a
	}
	au = m.G0
	j = au - 16
	m.G0 = j
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	G = Fn918(m, av, 1, j+8)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ao = 1000000000
	ap = base.I64_div_u_s(an, ao)
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	ba = an - ap*ao
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(ba)
h:
	m.G0 = j + 16
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ax == 0 {
		goto a
	}
	g = l0 + 204
	bb = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	bc = *(*int64)(unsafe.Add(a, uint32(d)))
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if uint64(bb+bc*1000000000) < uint64(bd) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	switch H {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = e + H<<4
	n = L - 16
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	be = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	N = L - 8
	bf = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bf
	if p != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(N))) = be
	O = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if O == 0 {
		goto p
	}
	P = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = P
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	Q = aL + P<<4
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if q != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if uint32(R) < 2 {
		goto b
	}
	S = 0
	T = S
	f = S
	r = 1
	i = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = T + 2
	if uint32(i) <= uint32(C) {
		goto c
	}
	if uint32(i) <= uint32(f) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	U = 4
	aq = *(*int64)(unsafe.Add(a, uint32(D+C<<(uint(U)%32))+8))
	bg = *(*int64)(unsafe.Add(a, uint32(D+f<<(uint(U)%32))+8))
	if uint64(bg) <= uint64(aq) {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(D+r<<4)+8))
	if uint64(aq) < uint64(bh) {
		s = C
		goto t
	}
c:
	if uint32(i) <= uint32(f) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = 4
	bi = *(*int64)(unsafe.Add(a, uint32(V+r<<(uint(W)%32))+8))
	bj = *(*int64)(unsafe.Add(a, uint32(V+f<<(uint(W)%32))+8))
	if uint64(bj) <= uint64(bi) {
		goto b
	}
	s = r
t:
	m.StepsLeft = b - 1
	Fn5427(m, g, f, s)
	a = m.M
	b = m.StepsLeft
	X = 1
	Y = s << (uint(X) % 32)
	Z = Y | X
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if uint32(Z) < uint32(aa) {
		T = Y
		f = s
		r = Z
		i = aa
		goto s
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aP + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if ab == aQ {
		goto u
	}
	ac = ab
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(aT+ac<<2))) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	t = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = t
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aU|base.B2i32(t == 0) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E != 4 {
		goto w
	}
	af = 4
	if u == af {
		v = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 4
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = u
	v = u
f:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = t
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aV
	if ad == ag {
		goto e
	}
	w = v
	x = v + t<<2 - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	ah = 4
	ai = w + ah
	aj = x - ah
	if uint32(ai) < uint32(aj) {
		w = ai
		x = aj
		goto y
	}
e:
	ak = 1
	m.StepsLeft = b - 1
	aZ = Fn11036(m, l0+152, ak, ak)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	if al != 0 {
		goto A
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if a0 != 0 {
		goto i
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G0
	z = a8 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
p:
	am = 0
	a6 = m.G0
	y = a6 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	m.StepsLeft = b - 1
	a7 = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = a7
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if h != 0 {
		goto D
	}
E:
	a4 = m.G0
	c = a4 - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8442316
	F = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, F, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn973(m, a5, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw+40))) = G
	goto h
j:
	J = 0
	aB = m.G0
	l = aB - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	m.StepsLeft = b - 1
	aC = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = B
	I = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = B
	if k == B {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto o
q:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto r
u:
	m.StepsLeft = b - 1
	aR = Fn3781(m, l0+140)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ac = aS
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = E
	goto x
w:
	if u != 4 {
		goto F
	}
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = E
	v = ae
	goto f
A:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	goto B
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn5689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, a4, a5, X, a6, Y, a7, a8, Z, a9, C, aa, ba, ab, ac int32
	var D, bb, E, bc, bd, be, bf, bg, bh, bi, v, F, d, bj, ad, bk int32
	var bl, G, bm, o, g, ae, bn, af, bo, ag, ah, ai, aj, bp, H, bq int32
	var I, br, ak, al, bs, w, bt, h, J, am, an, bu, f, ao, j, k int32
	var ap, aq, ar, bv, bw, as, K, bx, by, bz, at, au, av, aw, bA, ax int32
	var bB, bC, bD, x, bE, bF, bG, ay, az, l, bH, bI, aA, bJ, bK, L int32
	var bL, e, bM, bN, aB, bO, bP, bQ, N, aC, aD, bR, bS, aE, bT, aF int32
	var u, y, bU, O, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var p, aG, b7, b8, aH, P, q, r, aI, b9, aJ, z, aK, ca, Q, aL int32
	var cb, aM, aN, aO, cc, R, aP, cd, aQ, aR, ce, cf, cg, ch, ci, s int32
	var aS, cj, t, ck, i, aT, aU, S, aV, T, cl, aW, cm, U, cn, co int32
	var cp, cq, cr, V, aX, cs, ct, cu, cv, cw, aY, cx, aZ, a0, cy, cz int32
	var A int32
	var B, W, cA, cB, cC, n, a1, a2 int64
	_, _, _, _, _, _, _, _, _, _ = a7, bn, bI, co, ct, cu, cv, cw, cx, cy
	a3 = m.G0
	c = a3 - 224
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+56)))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+1028))
	if X != 0 {
		A = X
		goto d
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+151)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = B
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(a6)
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+163)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+159)) = 16777217
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+180)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(a8)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Z != 0 {
		goto q
	}
r:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = C
	aa = 8526403
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aa
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(C)
	ba = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+154)) = uint8(ba)
	ab = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+149)) = uint8(C)
	m.StepsLeft = b - 1
	ac = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto s
	}
	d = ac
t:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	ad = 1
	bk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[26])), base.Ui32(ad)))
	bl = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk + ad
	G = d + 20
	bm = m.G0
	o = bm - 32
	W = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = W
	cA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = cA
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = W
	cB = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = W
	cC = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cC
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = n
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+106)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+104)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 4294967296
	ae = 1
	bn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(ae)))
	af = 12
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0 + af
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bo
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 184
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ag + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ah != 0 {
		goto u
	}
v:
	H = 1
j:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+H<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bq
	I = 0
	m.StepsLeft = b - 1
	br = Fn6907(m, d, c+12, c+136)
	a = m.M
	b = m.StepsLeft
	if br == I {
		s = I
		goto b
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ak
	al = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	bs = 25515872
	w = c + 208
	bt = m.G0
	h = bt - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if am == al {
		goto w
	}
	f = am
x:
	switch f {
	case 0, 9, 10, 11:
		goto y
	case 1:
		goto z
	case 2, 3, 4:
		j = 0
		k = f
		goto a
	case 5, 6, 7:
		goto A
	default:
	case 13, 14, 15:
		goto B
	case 17, 18, 19:
		goto C
	case 21, 22, 23:
		goto D
	case 25, 26, 27:
		ao = f
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 224
	m.StepsLeft = b
	return A
q:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+48)))
	*(*uint8)(unsafe.Add(a, uint32(c)+150)) = uint8(a9)
	goto r
s:
	D = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = 108
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc+172)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+968))
	if bf != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, bb+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if F == 0 {
		A = D
		goto d
	}
	d = F
	goto t
l:
	goto H
f:
	F = 0
	goto l
g:
	if v != 0 {
		F = v
		goto l
	}
	if l0 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
E:
	m.StepsLeft = b - 1
	bi = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	v = bi
	goto g
G:
	m.StepsLeft = b - 1
	bh = Fn1064(m, D, E)
	a = m.M
	b = m.StepsLeft
	v = bh
	goto g
F:
	m.StepsLeft = b - 1
	bg = Fn1063(m, E, 1)
	a = m.M
	b = m.StepsLeft
	v = bg
	goto g
u:
	ai = 2
	aj = *(*int32)(unsafe.Add(a, uint32(ag)+568))
	if aj == 0 {
		H = ai
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+296))
	if bp != aj {
		H = ai
		goto j
	}
	goto v
b:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aS != 0 {
		goto I
	}
J:
	t = c + 12
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	if ck != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if i == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3108(m, i+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, i+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, i)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if aT != i+152 {
		goto K
	}
L:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU != i+12 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
m:
	S = *(*int32)(unsafe.Add(a, uint32(t)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if aV != 0 {
		goto O
	}
	U = S
P:
	if U != 52 {
		goto Q
	}
R:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+56)))
	if cn != 0 {
		goto S
	}
T:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if s != 0 {
		goto U
	}
	V = 0
V:
	aX = 1
	cs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(aX)))
	if cs != aX {
		A = V
		goto d
	}
	m.StepsLeft = b - 1
	ct = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cw = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aY != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	aZ = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Y
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(cz+40))) = aZ
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if l == 0 {
		goto aa
	}
	bH = 0
	bI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint32(l+24))) = base.I64_extend_i32_u(d)
	aA = 32
	a1 = -506806140916
	*(*int64)(unsafe.Add(a, uint32(l+aA))) = a1
	*(*int64)(unsafe.Add(a, uint32(l+48))) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(l+40))) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+209)) = bK
	L = c + 132
	bL = m.G0
	e = bL - aA
	m.G0 = e
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+968))
	if bN&-2 == 2 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if aB == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if N == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aC == 0 {
		aG = bH
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if N != aD {
		aG = aD
		goto n
	}
h:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+208)+2)))
	if bR == 0 {
		goto ab
	}
	p = 1
ac:
	m.G0 = e + 32
	if p == 0 {
		s = p
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(b8+56)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(aH)+1028)) = P
	if P == 0 {
		s = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if q == 0 {
		s = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = aH + 1028
	r = q + 128
	aI = c + 204
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if b9 != 1 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+256))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aK != 0 {
		goto ad
	}
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if aO != 0 {
		goto af
	}
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ce != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(ch) < uint32(ci) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 20)
	a = m.M
	b = m.StepsLeft
e:
	s = p
	goto b
a:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	if aq == ap {
		K = ap
		goto o
	}
	ar = 0
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bv == ar {
		K = ar
		goto o
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bw&128 != 0 {
		goto aj
	}
	as = 1
ak:
	K = as
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	at = Fn5881(m, l0, bs, bx, by, j, bz)
	a = m.M
	b = m.StepsLeft
	au = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	if at != 0 {
		goto al
	}
	ay = av
	az = au
	l = ak
am:
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	m.G0 = h + 16
	goto Z
A:
	j = 2
	k = f
	goto a
k:
	j = 16
	k = ao
	goto a
w:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if 16 < uint32(an) {
		ao = 25
		goto k
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[30]))))
	f = bu
	goto x
D:
	j = 12
	k = f
	goto a
C:
	j = 8
	k = f
	goto a
z:
	j = 7
	k = f
	goto a
B:
	j = 6
	k = f
	goto a
y:
	j = 4
	k = f
	goto a
aj:
	as = 2
	goto ak
al:
	aw = 1
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if bA != 0 {
		x = aw
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[27]))
	if ax == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if bB == 0 {
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bC&16 == 0 {
		x = aw
		goto i
	}
p:
	if J == 0 {
		goto an
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	x = bD & 1
i:
	m.StepsLeft = b - 1
	bE = Fn1633(m, l0, (k+K)&255, x, h+12, J)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = bG
	az = bF
	l = bE
	goto am
an:
	x = 0
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	s = I
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	m.StepsLeft = b - 1
	b7 = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = b7
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 24
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bS
	m.StepsLeft = b - 1
	aE = Fn6893(m, l0, L, e+28)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto ao
	}
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	p = aE
	goto ac
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = bT + 40
	a2 = *(*int64)(unsafe.Add(a, uint32(aF)))
	if uint64(a2) < 18446743571198377984 {
		goto c
	}
	u = base.I32_wrap_i64(a2)
	y = u & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if bU != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if bV == 0 {
		goto c
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(bW)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if bX == 1 {
		goto aq
	}
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, b2, u, b4)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(aF))) = -523986010112
	goto ap
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+172)))
	if bZ != b1 {
		goto c
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Q = ca
	aL = aK << 2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aJ-cb) <= 1048575 {
		goto e
	}
	aM = 4
	aN = aL - aM
	if aN != 0 {
		Q = Q + aM
		aL = aN
		goto at
	}
	goto ae
af:
	cc = *(*int32)(unsafe.Add(a, uint32(z)+80))
	R = cc
	aP = aO << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aJ-cd) <= 1048575 {
		goto e
	}
	aQ = 4
	aR = aP - aQ
	if aR != 0 {
		R = R + aQ
		aP = aR
		goto au
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	cf = Fn1535(m, r, q+156)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto as
	}
	goto ai
I:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn3111(m, c+12, aS, cj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	T = S
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cl = Fn3110(m, T)
	a = m.M
	b = m.StepsLeft
	aW = 52
	if uint32(cl+aW) < uint32(S+aV*52) {
		T = T + aW
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)+60))
	U = cm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	co = Fn3110(m, c+16)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	V = cp
	goto V
aw:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	A = V
	goto d
W:
	if uint32(aY) <= 2 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto X
ax:
	m.StepsLeft = b - 1
	cx = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto ay
Y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(a0) {
		goto az
	}
	m.StepsLeft = b - 1
	cy = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
aA:
	goto aw
az:
	if uint32(a0) < 11 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aP, b, aQ, j, B, aR, aS, Q, h, R, aT, S, aU, aV, aW int32
	var aX, aY, aZ, e, C, a0, T, a1, U, V, a2, a3, W, X, a4, a5 int32
	var l, g, a6, a7, Y, D, d, Z, p, a8, a9, aa, ba, bb, bc, bd int32
	var k, ab, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, bn, bo, r, ad int32
	var ae, af, E, bp, ag, bq, q, F, br, ah, bs, bt, ai, bu, aj, ak int32
	var bv, al, G, am, bw, bx, by, an, bz, i, bA, ao, ap, s, bB, H int32
	var n, I, bC, bD, aq, ar, bE, bF, bG, bH, bI, bJ, J, u, o, bK int32
	var bL, bM, v, as, at, au, av, aw, bN, K, bO, f, bP, ax, L, ay int32
	var bQ, w, az, aA, bR, aB, aC, aD, aE, aF, bS, bT, bU, aG, aH, aI int32
	var bV, x, bW, bX, aJ, t, bY, bZ, b0, y, b1, b2, aK, b3, b4, N int32
	var b5, b6, z, b7, b8, A, b9, ca, O, cb, cc int32
	var aL, aM, aN, aO int64
	P = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aT&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aU != 25437567 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+672))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aY {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if aZ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a0 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a1)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a2 != 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a3 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a5)>>(uint(X)%32))&W == a4 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	q = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	if F <= q {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = F
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = *(*int32)(unsafe.Add(a, uint32(bM)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	K = 0
	bO = m.G0
	f = bO - 16
	m.G0 = f
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP != 0 {
		w = 9
		goto n
	}
	ax = 1
	if uint32(o) <= uint32(ax) {
		goto H
	}
	L = o
I:
	ay = (0-L)&7 + L
	if 103 < uint32(ay) {
		w = 25
		goto n
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>3))+uint32(_consts[0]))))
	w = bQ
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bV = Fn6081(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bV
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+796))
	if bZ != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if t == 0 {
		z = K
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1-16))))
	if b2&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b4 = Fn6239(m, t, y, o, 0)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto o
	}
	z = K
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	A = z
	goto d
B:
	al = b + 28
	if uint32(q) < 97 {
		u = al
		o = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	G = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, q, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+796))
	if by != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	o = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	u = b + 28
	o = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs-16))))
	if bt&8 != 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aN&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aN)
	if ai == 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bu&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	p = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-16))))
	if a9&8 != 0 {
		k = p
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aL&-4294967296 == -515396075520 {
		k = p
		goto a
	}
	aa = base.I32_wrap_i64(aL)
	if aa == 0 {
		k = p
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aM&8 == 0) == 0 {
		goto V
	}
	if aM&16 == 0 {
		k = p
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ba != 0 {
		k = p
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bb != 0 {
		k = p
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bc != 0 {
		k = 1
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(bd != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be-16))))
	if bf&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 25489056 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bp
ad:
	bq = base.I32_div_u_s(bl-bm, ag)
	q = bq
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	an = 0
	bz = m.G0
	i = bz - 16
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bB {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = H + 1
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if bC != 0 {
		J = H
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bD == 4 {
		J = H
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bF, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+160))
	J = bJ - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = J
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398575
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = ax
	goto I
J:
	aA = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = 4
	m.StepsLeft = c - 1
	aC = Fn5881(m, l0, 25493792, bR, az, aB, aA)
	a = m.M
	c = m.StepsLeft
	aD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	if aC != 0 {
		goto ae
	}
	aG = aA
	aH = aE
	aI = aD
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	x = aG
	goto K
ae:
	aF = 0
	m.StepsLeft = c - 1
	bS = Fn1633(m, l0, (w+2)&255, aF, f+12, aF)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = bS
	aH = bU
	aI = bT
	goto af
L:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bX = Fn5318(m, x, l0, bW, K, o, 1)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto ag
	}
	aJ = 0
ah:
	t = aJ
	goto M
ag:
	aJ = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b6
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b5 = Fn6240(m, t, y, o, N)
	a = m.M
	c = m.StepsLeft
	if b5 == N {
		z = N
		goto f
	}
	goto o
P:
	aO = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aO&-4294967296 == -515396075520 {
		goto i
	}
	aK = base.I32_wrap_i64(aO)
	if aK == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+40))))
	if b3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aP, b, aQ, j, B, aR, aS, Q, h, R, aT, S, aU, aV, aW int32
	var aX, aY, aZ, e, C, a0, T, a1, U, V, a2, a3, W, X, a4, a5 int32
	var l, g, a6, a7, Y, D, d, Z, p, a8, a9, aa, ba, bb, bc, bd int32
	var k, ab, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, bn, bo, r, ad int32
	var ae, af, E, bp, ag, bq, q, F, br, ah, bs, bt, ai, bu, aj, ak int32
	var bv, al, G, am, bw, bx, by, an, bz, i, bA, ao, ap, s, bB, H int32
	var n, I, bC, bD, aq, ar, bE, bF, bG, bH, bI, bJ, J, u, o, bK int32
	var bL, bM, v, as, at, au, av, aw, bN, K, bO, f, bP, ax, L, ay int32
	var bQ, w, az, aA, bR, aB, aC, aD, aE, aF, bS, bT, bU, aG, aH, aI int32
	var bV, x, bW, bX, aJ, t, bY, bZ, b0, y, b1, b2, aK, b3, b4, N int32
	var b5, b6, z, b7, b8, A, b9, ca, O, cb, cc int32
	var aL, aM, aN, aO int64
	P = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aT&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aU != 25437567 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+672))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aY {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if aZ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a0 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a1)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a2 != 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a3 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a5)>>(uint(X)%32))&W == a4 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	q = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	if F <= q {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = F
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = *(*int32)(unsafe.Add(a, uint32(bM)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	K = 0
	bO = m.G0
	f = bO - 16
	m.G0 = f
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP != 0 {
		w = 9
		goto n
	}
	ax = 1
	if uint32(o) <= uint32(ax) {
		goto H
	}
	L = o
I:
	ay = (0-L)&7 + L
	if 103 < uint32(ay) {
		w = 25
		goto n
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>3))+uint32(_consts[0]))))
	w = bQ
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bV = Fn6082(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bV
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+796))
	if bZ != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if t == 0 {
		z = K
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1-16))))
	if b2&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b4 = Fn6239(m, t, y, o, 0)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto o
	}
	z = K
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	A = z
	goto d
B:
	al = b + 28
	if uint32(q) < 97 {
		u = al
		o = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	G = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, q, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+796))
	if by != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	o = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	u = b + 28
	o = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs-16))))
	if bt&8 != 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aN&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aN)
	if ai == 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bu&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	p = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-16))))
	if a9&8 != 0 {
		k = p
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aL&-4294967296 == -515396075520 {
		k = p
		goto a
	}
	aa = base.I32_wrap_i64(aL)
	if aa == 0 {
		k = p
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aM&8 == 0) == 0 {
		goto V
	}
	if aM&16 == 0 {
		k = p
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ba != 0 {
		k = p
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bb != 0 {
		k = p
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bc != 0 {
		k = 1
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(bd != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be-16))))
	if bf&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 25489056 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bp
ad:
	bq = base.I32_div_u_s(bl-bm, ag)
	q = bq
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	an = 0
	bz = m.G0
	i = bz - 16
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bB {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = H + 1
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if bC != 0 {
		J = H
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bD == 4 {
		J = H
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bF, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+160))
	J = bJ - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = J
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398564
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = ax
	goto I
J:
	aA = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = 4
	m.StepsLeft = c - 1
	aC = Fn5881(m, l0, 25493816, bR, az, aB, aA)
	a = m.M
	c = m.StepsLeft
	aD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	if aC != 0 {
		goto ae
	}
	aG = aA
	aH = aE
	aI = aD
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	x = aG
	goto K
ae:
	aF = 0
	m.StepsLeft = c - 1
	bS = Fn1633(m, l0, (w+2)&255, aF, f+12, aF)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = bS
	aH = bU
	aI = bT
	goto af
L:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bX = Fn5318(m, x, l0, bW, K, o, 1)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto ag
	}
	aJ = 0
ah:
	t = aJ
	goto M
ag:
	aJ = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b6
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b5 = Fn6240(m, t, y, o, N)
	a = m.M
	c = m.StepsLeft
	if b5 == N {
		z = N
		goto f
	}
	goto o
P:
	aO = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aO&-4294967296 == -515396075520 {
		goto i
	}
	aK = base.I32_wrap_i64(aO)
	if aK == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+40))))
	if b3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aQ, b, aR, j, B, aS, aT, Q, h, R, aU, S, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, T, a2, U, V, a3, a4, W, X, a5, a6 int32
	var l, g, a7, a8, Y, D, d, Z, o, a9, ba, aa, bb, bc, bd, be int32
	var k, ab, bf, bg, ac, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ad int32
	var ae, af, E, bq, ag, br, p, ah, bs, ai, bt, bu, aj, bv, ak, al int32
	var bw, am, F, an, bx, by, bz, ao, bA, i, bB, ap, aq, s, bC, G int32
	var n, H, bD, bE, ar, as, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, at, au, av, aw, ax, bO, J, bP, f, bQ, K, ay, L int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var N, b6, b7, z, b8, b9, A, ca, cb, O, cc, cd int32
	var aM, aN, aO, aP int64
	P = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aU&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(X)%32))&W == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	p = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 1073741824 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ah
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	at = 25494368
	if uint32(v) < uint32(at) {
		goto C
	}
	au = at
D:
	if uint32(v) < 25494080 {
		goto E
	}
	av = au
F:
	aw = base.I32_div_s(v-av, int32(24))
	if 14 < uint32(aw) {
		goto l
	}
	ax = int32(1) << (uint(aw) % 32)
	if ax&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	K = 1
	ay = q << (uint(K) % 32)
	if uint32(ay) <= uint32(K) {
		goto H
	}
	L = ay
I:
	az = (0-L)&7 + L
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6083(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6242(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	am = b + 28
	if uint32(p) < 49 {
		u = am
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if an == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	u = am
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = al
	goto e
T:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	aj = base.I32_wrap_i64(aO)
	if aj == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aj+40))))
	if bv&8 != 0 {
		ak = 602
		goto U
	}
h:
	ak = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	aa = base.I32_wrap_i64(aM)
	if aa == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bq
ad:
	br = base.I32_div_u_s(bm-bn, ag)
	p = br
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	ao = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+248))
	*(*int32)(unsafe.Add(a, uint32(ap)+248)) = ao
	if aq == ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(ar)
	as = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+as)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - ar
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	au = 25494080
	goto D
E:
	av = 25493792
	goto F
G:
	if ax&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398597
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = K
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493840, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 2)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b6 = Fn6243(m, t, y, q, N)
	a = m.M
	c = m.StepsLeft
	if b6 == N {
		z = N
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aQ, b, aR, j, B, aS, aT, Q, h, R, aU, S, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, T, a2, U, V, a3, a4, W, X, a5, a6 int32
	var l, g, a7, a8, Y, D, d, Z, o, a9, ba, aa, bb, bc, bd, be int32
	var k, ab, bf, bg, ac, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ad int32
	var ae, af, E, bq, ag, br, p, ah, bs, ai, bt, bu, aj, bv, ak, al int32
	var bw, am, F, an, bx, by, bz, ao, bA, i, bB, ap, aq, s, bC, G int32
	var n, H, bD, bE, ar, as, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, at, au, av, aw, ax, bO, J, bP, f, bQ, K, ay, L int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var N, b6, b7, z, b8, b9, A, ca, cb, O, cc, cd int32
	var aM, aN, aO, aP int64
	P = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aU&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(X)%32))&W == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	p = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 1073741824 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ah
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	at = 25494368
	if uint32(v) < uint32(at) {
		goto C
	}
	au = at
D:
	if uint32(v) < 25494080 {
		goto E
	}
	av = au
F:
	aw = base.I32_div_s(v-av, int32(24))
	if 14 < uint32(aw) {
		goto l
	}
	ax = int32(1) << (uint(aw) % 32)
	if ax&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	K = 1
	ay = q << (uint(K) % 32)
	if uint32(ay) <= uint32(K) {
		goto H
	}
	L = ay
I:
	az = (0-L)&7 + L
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6084(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6242(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	am = b + 28
	if uint32(p) < 49 {
		u = am
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if an == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	u = am
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = al
	goto e
T:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	aj = base.I32_wrap_i64(aO)
	if aj == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aj+40))))
	if bv&8 != 0 {
		ak = 602
		goto U
	}
h:
	ak = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	aa = base.I32_wrap_i64(aM)
	if aa == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bq
ad:
	br = base.I32_div_u_s(bm-bn, ag)
	p = br
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	ao = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+248))
	*(*int32)(unsafe.Add(a, uint32(ap)+248)) = ao
	if aq == ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(ar)
	as = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+as)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - ar
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	au = 25494080
	goto D
E:
	av = 25493792
	goto F
G:
	if ax&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398585
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = K
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493864, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 2)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b6 = Fn6243(m, t, y, q, N)
	a = m.M
	c = m.StepsLeft
	if b6 == N {
		z = N
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, bO, J, bP, f, bQ, ax, ay, K int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var L, b6, b7, z, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 536870912 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	ax = 1
	ay = q << 2
	if uint32(ay) <= uint32(ax) {
		goto H
	}
	K = ay
I:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6085(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6245(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	al = b + 28
	if uint32(p) < 25 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
W:
	if aa != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto Y
	}
	ad = ac
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	ae = ad
ab:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
ad:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
V:
	aa = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	af = 1
	goto ad
Y:
	ad = 25494080
	goto Z
aa:
	ae = 25493792
	goto ab
Q:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398675
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	K = ax
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493888, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 4)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	L = 0
	m.StepsLeft = c - 1
	b6 = Fn6246(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b6 == L {
		z = L
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, bO, J, bP, f, bQ, ax, ay, K int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var L, b6, b7, z, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 536870912 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	ax = 1
	ay = q << 2
	if uint32(ay) <= uint32(ax) {
		goto H
	}
	K = ay
I:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6086(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6245(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	al = b + 28
	if uint32(p) < 25 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
W:
	if aa != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto Y
	}
	ad = ac
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	ae = ad
ab:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
ad:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
V:
	aa = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	af = 1
	goto ad
Y:
	ad = 25494080
	goto Z
aa:
	ae = 25493792
	goto ab
Q:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398663
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	K = ax
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493912, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 4)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	L = 0
	m.StepsLeft = c - 1
	b6 = Fn6246(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b6 == L {
		z = L
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, bO, J, bP, f, bQ, ax, ay, K int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var L, b6, b7, z, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 536870912 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	ax = 1
	ay = q << 2
	if uint32(ay) <= uint32(ax) {
		goto H
	}
	K = ay
I:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6087(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6247(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	al = b + 28
	if uint32(p) < 25 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
W:
	if aa != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto Y
	}
	ad = ac
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	ae = ad
ab:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
ad:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
V:
	aa = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	af = 1
	goto ad
Y:
	ad = 25494080
	goto Z
aa:
	ae = 25493792
	goto ab
Q:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398686
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	K = ax
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493936, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 4)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	L = 0
	m.StepsLeft = c - 1
	b6 = Fn6248(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b6 == L {
		z = L
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, bO, J, bP, f, bQ, ax, ay, K int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var L, b6, b7, z, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 268435456 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	ax = 1
	ay = q << 3
	if uint32(ay) <= uint32(ax) {
		goto H
	}
	K = ay
I:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6088(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6249(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	al = b + 28
	if uint32(p) < 13 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
W:
	if aa != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto Y
	}
	ad = ac
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	ae = ad
ab:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
ad:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
V:
	aa = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	af = 1
	goto ad
Y:
	ad = 25494080
	goto Z
aa:
	ae = 25493792
	goto ab
Q:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398650
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	K = ax
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25493960, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 8)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	L = 0
	m.StepsLeft = c - 1
	b6 = Fn6250(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b6 == L {
		z = L
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aP, b, aQ, j, B, aR, aS, Q, h, R, aT, S, aU, aV, aW int32
	var aX, aY, aZ, e, C, a0, T, a1, U, V, a2, a3, W, X, a4, a5 int32
	var l, g, a6, a7, Y, D, d, Z, p, a8, a9, aa, ba, bb, bc, bd int32
	var k, ab, be, bf, ac, bg, bh, bi, bj, bk, bl, bm, bn, bo, r, ad int32
	var ae, af, E, bp, ag, bq, q, F, br, ah, bs, bt, ai, bu, aj, ak int32
	var bv, al, G, am, bw, bx, by, an, bz, i, bA, ao, ap, s, bB, H int32
	var n, I, bC, bD, aq, ar, bE, bF, bG, bH, bI, bJ, J, u, o, bK int32
	var bL, bM, v, as, at, au, av, aw, bN, K, bO, f, bP, ax, L, ay int32
	var bQ, w, az, aA, bR, aB, aC, aD, aE, aF, bS, bT, bU, aG, aH, aI int32
	var bV, x, bW, bX, aJ, t, bY, bZ, b0, y, b1, b2, aK, b3, b4, N int32
	var b5, b6, z, b7, b8, A, b9, ca, O, cb, cc int32
	var aL, aM, aN, aO int64
	P = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aT&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aU != 25437567 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+672))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aY {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if aZ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a0 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a1)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a2 != 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a3 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a5)>>(uint(X)%32))&W == a4 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	q = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	if F <= q {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = F
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = *(*int32)(unsafe.Add(a, uint32(bM)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto l
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	K = 0
	bO = m.G0
	f = bO - 16
	m.G0 = f
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP != 0 {
		w = 9
		goto n
	}
	ax = 1
	if uint32(o) <= uint32(ax) {
		goto H
	}
	L = o
I:
	ay = (0-L)&7 + L
	if 103 < uint32(ay) {
		w = 25
		goto n
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>3))+uint32(_consts[0]))))
	w = bQ
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bV = Fn6089(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bV
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+796))
	if bZ != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if t == 0 {
		z = K
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1-16))))
	if b2&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b4 = Fn6251(m, t, y, o, 0)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto o
	}
	z = K
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	A = z
	goto d
B:
	al = b + 28
	if uint32(q) < 97 {
		u = al
		o = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	G = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, q, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+796))
	if by != 0 {
		goto Q
	}
R:
	if am == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	o = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	u = b + 28
	o = ak
	goto e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs-16))))
	if bt&8 != 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aN&-4294967296 == -515396075520 {
		goto h
	}
	ai = base.I32_wrap_i64(aN)
	if ai == 0 {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bu&8 != 0 {
		aj = 602
		goto U
	}
h:
	aj = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	p = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-16))))
	if a9&8 != 0 {
		k = p
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aL&-4294967296 == -515396075520 {
		k = p
		goto a
	}
	aa = base.I32_wrap_i64(aL)
	if aa == 0 {
		k = p
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aM&8 == 0) == 0 {
		goto V
	}
	if aM&16 == 0 {
		k = p
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ba != 0 {
		k = p
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bb != 0 {
		k = p
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bc != 0 {
		k = 1
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(bd != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be-16))))
	if bf&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 25489056 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bp
ad:
	bq = base.I32_div_u_s(bl-bm, ag)
	q = bq
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	an = 0
	bz = m.G0
	i = bz - 16
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bB {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = H + 1
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if bC != 0 {
		J = H
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bD == 4 {
		J = H
		goto q
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bF, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+160))
	J = bJ - aq
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = J
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398483
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = ax
	goto I
J:
	aA = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = 4
	m.StepsLeft = c - 1
	aC = Fn5881(m, l0, 25493984, bR, az, aB, aA)
	a = m.M
	c = m.StepsLeft
	aD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	if aC != 0 {
		goto ae
	}
	aG = aA
	aH = aE
	aI = aD
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	x = aG
	goto K
ae:
	aF = 0
	m.StepsLeft = c - 1
	bS = Fn1633(m, l0, (w+2)&255, aF, f+12, aF)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = bS
	aH = bU
	aI = bT
	goto af
L:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bX = Fn5318(m, x, l0, bW, K, o, 1)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto ag
	}
	aJ = 0
ah:
	t = aJ
	goto M
ag:
	aJ = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b6
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b5 = Fn6252(m, t, y, o, N)
	a = m.M
	c = m.StepsLeft
	if b5 == N {
		z = N
		goto f
	}
	goto o
P:
	aO = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aO&-4294967296 == -515396075520 {
		goto i
	}
	aK = base.I32_wrap_i64(aO)
	if aK == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+40))))
	if b3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, J, bO, f, bP, ax, ay, K, az int32
	var bQ, w, aA, aB, bR, aC, aD, aE, aF, aG, bS, bT, bU, aH, aI, aJ int32
	var bV, x, bW, bX, aK, t, bY, bZ, b0, y, b1, b2, aL, b3, b4, L int32
	var b5, b6, z, b7, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 268435456 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto l
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto m
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398636
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
B:
	al = b + 28
	if uint32(p) < 13 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto H
	}
I:
	if am == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto g
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto g
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto L
	}
g:
	aj = 605
L:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto M
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
N:
	if aa != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto O
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto P
	}
	ad = ac
Q:
	if uint32(r) < 25494080 {
		goto R
	}
	ae = ad
S:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
U:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
M:
	aa = 1
	goto N
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
O:
	af = 1
	goto U
P:
	ad = 25494080
	goto Q
R:
	ae = 25493792
	goto S
H:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto o
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
o:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
n:
	m.G0 = i + 16
	goto I
J:
	A = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto m
	}
	J = 0
	bO = m.G0
	f = bO - 16
	m.G0 = f
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP != 0 {
		w = 9
		goto p
	}
	ax = 1
	ay = q << 3
	if uint32(ay) <= uint32(ax) {
		goto V
	}
	K = ay
W:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto p
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bQ
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto X
	}
	m.StepsLeft = c - 1
	bV = Fn6090(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bV
Y:
	if x != 0 {
		goto Z
	}
	t = 0
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+796))
	if bZ != 0 {
		goto ab
	}
ac:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if t == 0 {
		z = J
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1-16))))
	if b2&8 == 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	b4 = Fn6254(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto q
	}
	z = J
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	A = z
	goto d
V:
	K = ax
	goto W
X:
	aB = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25494008, bR, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto Y
ae:
	aG = 0
	m.StepsLeft = c - 1
	bS = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bS
	aI = bU
	aJ = bT
	goto af
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bX = Fn5318(m, x, l0, bW, J, q, 8)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto aa
ag:
	aK = x
	goto ah
ab:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto ac
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b6
	goto h
i:
	L = 0
	m.StepsLeft = c - 1
	b5 = Fn6255(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b5 == L {
		z = L
		goto h
	}
	goto q
ad:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aQ, b, aR, j, B, aS, aT, P, h, Q, aU, R, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, S, a2, T, U, a3, a4, V, W, a5, a6 int32
	var l, g, a7, a8, X, D, d, Y, o, a9, ba, Z, bb, bc, bd, be int32
	var k, aa, bf, bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ac int32
	var ad, ae, E, bq, af, br, p, ag, bs, ah, bt, bu, ai, bv, aj, ak int32
	var bw, al, F, am, bx, by, bz, an, bA, i, bB, ao, ap, s, bC, G int32
	var n, H, bD, bE, aq, ar, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, as, at, au, av, aw, J, bO, f, bP, ax, ay, K, az int32
	var bQ, w, aA, aB, bR, aC, aD, aE, aF, aG, bS, bT, bU, aH, aI, aJ int32
	var bV, x, bW, bX, aK, t, bY, bZ, b0, y, b1, b2, aL, b3, b4, L int32
	var b5, b6, z, b7, b8, b9, A, ca, cb, N, cc, cd int32
	var aM, aN, aO, aP int64
	O = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == O {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(P))&base.B2i32(uint32(P) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aU&48 != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	S = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(T)%32))&1 != 0 {
		l = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	V = 1
	W = T&131071 + V
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(W)%32))&V == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	N = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return N
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Y == 0 {
		goto z
	}
	p = Y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 268435456 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ag
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	N = A
	goto k
j:
	d = B
	goto l
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		d = g
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = 25494368
	if uint32(v) < uint32(as) {
		goto C
	}
	at = as
D:
	if uint32(v) < 25494080 {
		goto E
	}
	au = at
F:
	av = base.I32_div_s(v-au, int32(24))
	if 14 < uint32(av) {
		goto m
	}
	aw = int32(1) << (uint(av) % 32)
	if aw&27135 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398621
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
B:
	al = b + 28
	if uint32(p) < 13 {
		u = al
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto H
	}
I:
	if am == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	u = al
	q = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = ak
	goto e
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if aO&-4294967296 == -515396075520 {
		goto g
	}
	ai = base.I32_wrap_i64(aO)
	if ai == 0 {
		goto g
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+40))))
	if bv&8 != 0 {
		aj = 602
		goto L
	}
g:
	aj = 605
L:
	m.StepsLeft = c - 1
	Fn11038(m, l0, aj, 0, 1)
	a = m.M
	c = m.StepsLeft
	N = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	Z = base.I32_wrap_i64(aM)
	if Z == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto M
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	aa = k
N:
	if aa != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto O
	}
	ac = 25494368
	if uint32(r) < uint32(ac) {
		goto P
	}
	ad = ac
Q:
	if uint32(r) < 25494080 {
		goto R
	}
	ae = ad
S:
	E = base.I32_div_s(r-ae, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	af = bq
U:
	br = base.I32_div_u_s(bm-bn, af)
	p = br
	goto A
M:
	aa = 1
	goto N
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
O:
	af = 1
	goto U
P:
	ad = 25494080
	goto Q
R:
	ae = 25493792
	goto S
H:
	an = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	*(*int32)(unsafe.Add(a, uint32(ao)+248)) = an
	if ap == an {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto o
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(aq)
	ar = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+ar)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - aq
o:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
n:
	m.G0 = i + 16
	goto I
J:
	A = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	at = 25494080
	goto D
E:
	au = 25493792
	goto F
G:
	if aw&1536 == 0 {
		goto m
	}
	J = 0
	bO = m.G0
	f = bO - 16
	m.G0 = f
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP != 0 {
		w = 9
		goto p
	}
	ax = 1
	ay = q << 3
	if uint32(ay) <= uint32(ax) {
		goto V
	}
	K = ay
W:
	az = (0-K)&7 + K
	if 103 < uint32(az) {
		w = 25
		goto p
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bQ
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto X
	}
	m.StepsLeft = c - 1
	bV = Fn6091(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bV
Y:
	if x != 0 {
		goto Z
	}
	t = 0
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+796))
	if bZ != 0 {
		goto ab
	}
ac:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if t == 0 {
		z = J
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1-16))))
	if b2&8 == 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	b4 = Fn6254(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		goto q
	}
	z = J
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	A = z
	goto d
V:
	K = ax
	goto W
X:
	aB = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25494032, bR, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto Y
ae:
	aG = 0
	m.StepsLeft = c - 1
	bS = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bS
	aI = bU
	aJ = bT
	goto af
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bX = Fn5318(m, x, l0, bW, J, q, 8)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto aa
ag:
	aK = x
	goto ah
ab:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto ac
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b6
	goto h
i:
	L = 0
	m.StepsLeft = c - 1
	b5 = Fn6255(m, t, y, q, L)
	a = m.M
	c = m.StepsLeft
	if b5 == L {
		z = L
		goto h
	}
	goto q
ad:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aQ, b, aR, j, B, aS, aT, Q, h, R, aU, S, aV, aW, aX int32
	var aY, aZ, a0, e, C, a1, T, a2, U, V, a3, a4, W, X, a5, a6 int32
	var l, g, a7, a8, Y, D, d, Z, o, a9, ba, aa, bb, bc, bd, be int32
	var k, ab, bf, bg, ac, bh, bi, bj, bk, bl, bm, bn, bo, bp, r, ad int32
	var ae, af, E, bq, ag, br, p, ah, bs, ai, bt, bu, aj, bv, ak, al int32
	var bw, am, F, an, bx, by, bz, ao, bA, i, bB, ap, aq, s, bC, G int32
	var n, H, bD, bE, ar, as, bF, bG, bH, bI, bJ, bK, I, u, q, bL int32
	var bM, bN, v, at, au, av, aw, ax, bO, J, bP, f, bQ, K, ay, L int32
	var az, bR, w, aA, aB, bS, aC, aD, aE, aF, aG, bT, bU, bV, aH, aI int32
	var aJ, bW, x, bX, bY, aK, t, bZ, b0, b1, y, b2, b3, aL, b4, b5 int32
	var N, b6, b7, z, b8, b9, A, ca, cb, O, cc, cd int32
	var aM, aN, aO, aP int64
	P = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == P {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(25493792 <= uint32(Q))&base.B2i32(uint32(Q) < 25494656) != 0 {
		goto j
	}
	h = B
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aU&48 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aV != 25437567 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if a0 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto b
	}
	C = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 != 0 {
		l = e
		goto b
	}
	T = C - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(U)%32))&1 != 0 {
		l = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if a3 != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if a4 == 1 {
		l = e
		goto b
	}
	W = 1
	X = U&131071 + W
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(X)%32))&W == a5 {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	g = l
c:
	if g != 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	c = m.StepsLeft
	O = D
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 48
	m.StepsLeft = c
	return O
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto z
	}
	p = Z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	if uint32(p) < 1073741824 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	A = ah
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	O = A
	goto k
j:
	d = B
	goto m
s:
	g = h
	goto c
t:
	g = h
	goto c
u:
	g = h
	goto c
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
w:
	if g != h {
		h = g
		goto r
	}
	goto x
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(25493792 <= uint32(Y))&base.B2i32(uint32(Y) < 25494656) != 0 {
		d = g
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	at = 25494368
	if uint32(v) < uint32(at) {
		goto C
	}
	au = at
D:
	if uint32(v) < 25494080 {
		goto E
	}
	av = au
F:
	aw = base.I32_div_s(v-av, int32(24))
	if 14 < uint32(aw) {
		goto l
	}
	ax = int32(1) << (uint(aw) % 32)
	if ax&27135 == 0 {
		goto G
	}
	J = 0
	bP = m.G0
	f = bP - 16
	m.G0 = f
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bQ != 0 {
		w = 9
		goto n
	}
	K = 1
	ay = q << (uint(K) % 32)
	if uint32(ay) <= uint32(K) {
		goto H
	}
	L = ay
I:
	az = (0-L)&7 + L
	if 103 < uint32(az) {
		w = 25
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[0]))))
	w = bR
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bW = Fn6092(m, l0, w, 0)
	a = m.M
	c = m.StepsLeft
	x = bW
K:
	if x != 0 {
		goto L
	}
	t = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto N
	}
O:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if t == 0 {
		z = J
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 == 0 {
		goto P
	}
	m.StepsLeft = c - 1
	b5 = Fn6256(m, t, y, q, 0)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		goto o
	}
	z = J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	A = z
	goto d
B:
	am = b + 28
	if uint32(p) < 49 {
		u = am
		q = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	F = b + 44
	m.StepsLeft = c - 1
	Fn5282(m, b+8, l0, p<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+796))
	if bz != 0 {
		goto Q
	}
R:
	if an == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	u = am
	q = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	u = b + 28
	q = al
	goto e
T:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt-16))))
	if bu&8 != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if aO&-4294967296 == -515396075520 {
		goto h
	}
	aj = base.I32_wrap_i64(aO)
	if aj == 0 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aj+40))))
	if bv&8 != 0 {
		ak = 602
		goto U
	}
h:
	ak = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto k
z:
	o = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = o
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aM&-4294967296 == -515396075520 {
		k = o
		goto a
	}
	aa = base.I32_wrap_i64(aM)
	if aa == 0 {
		k = o
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(aN&8 == 0) == 0 {
		goto V
	}
	if aN&16 == 0 {
		k = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bb != 0 {
		k = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bc != 0 {
		k = o
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = base.B2i32(be != 0)
a:
	ab = k
W:
	if ab != 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bk == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto X
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto Y
	}
	ae = ad
Z:
	if uint32(r) < 25494080 {
		goto aa
	}
	af = ae
ab:
	E = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[31])))
	ag = bq
ad:
	br = base.I32_div_u_s(bm-bn, ag)
	p = br
	goto A
V:
	ab = 1
	goto W
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ag = 1
	goto ad
Y:
	ae = 25494080
	goto Z
aa:
	af = 25493792
	goto ab
Q:
	ao = 0
	bA = m.G0
	i = bA - 16
	m.G0 = i
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+248))
	*(*int32)(unsafe.Add(a, uint32(ap)+248)) = ao
	if aq == ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bC {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1304)))
	if bD != 0 {
		I = G
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bE == 4 {
		I = G
		goto q
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(ar)
	as = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bG, n, i+as)
	a = m.M
	c = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+1304)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(s)+160))
	I = bK - ar
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = I
p:
	m.G0 = i + 16
	goto R
S:
	A = 0
	goto d
C:
	au = 25494080
	goto D
E:
	av = 25493792
	goto F
G:
	if ax&1536 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8398608
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto d
H:
	L = K
	goto I
J:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = 4
	m.StepsLeft = c - 1
	aD = Fn5881(m, l0, 25494056, bS, aA, aC, aB)
	a = m.M
	c = m.StepsLeft
	aE = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	if aD != 0 {
		goto ae
	}
	aH = aB
	aI = aF
	aJ = aE
af:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	x = aH
	goto K
ae:
	aG = 0
	m.StepsLeft = c - 1
	bT = Fn1633(m, l0, (w+2)&255, aG, f+12, aG)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = bT
	aI = bV
	aJ = bU
	goto af
L:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	bY = Fn5318(m, x, l0, bX, J, q, 2)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto ag
	}
	aK = 0
ah:
	t = aK
	goto M
ag:
	aK = x
	goto ah
N:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto O
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b7
	goto f
i:
	N = 0
	m.StepsLeft = c - 1
	b6 = Fn6257(m, t, y, q, N)
	a = m.M
	c = m.StepsLeft
	if b6 == N {
		z = N
		goto f
	}
	goto o
P:
	aP = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aP&-4294967296 == -515396075520 {
		goto i
	}
	aL = base.I32_wrap_i64(aP)
	if aL == 0 {
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+40))))
	if b4&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616863
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6306(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var p, F, G, H, I, J, K, L, N int64
	var q, u, O, P, Q, R, v, S, b, aF, aG, T, d, aH, aI, U int32
	var aJ, aK, aL, aM, i, V, aN, aO, W, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, r, X, Y, Z, w, aY, aa, aZ, l, ab, x, y, ac, ad int32
	var z, e, ae, af, ag, ah, f, a0, a1, ai, a2, a3, a4, a5, j, aj int32
	var a6, a7, ak, a8, a9, ba, bb, bc, bd, be, bf, bg, s, al, am, an int32
	var A, bh, ao, bi, n, ap, aq, ar, g, bj, bk, as, bl, bm, bn, bo int32
	var k, at, bp, bq, au, br, bs, bt, bu, bv, bw, bx, by, bz, t, av int32
	var aw, ax, B, bA, ay, bB, o, az, C, D, aA, aB, E, h, aC, aD int32
	var aE int32
	if uint64(l1) < 18446743528248705024 {
		goto j
	}
	p = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(l1)))
k:
	q = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if base.B2i32(uint32(q) < 1023)|base.B2i32(1090 < uint32(q)) == 0 {
		goto l
	}
	b = 0
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF-16))))
	if aG&8 != 0 {
		goto n
	}
	if b&255*257 == b&65535 {
		goto o
	}
	if uint32(l3) < uint32(l2) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ar != 0 {
		o = ar
		goto e
	}
	g = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj-16))))
	if bk&8 != 0 {
		k = g
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if L&-4294967296 == -515396075520 {
		k = g
		goto a
	}
	as = base.I32_wrap_i64(L)
	if as == 0 {
		k = g
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(as+40)))
	if base.B2i32(N&8 == 0) == 0 {
		goto p
	}
	if N&16 == 0 {
		k = g
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bl != 0 {
		k = g
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bm != 0 {
		k = g
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bn != 0 {
		k = 1
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	k = base.B2i32(bo != 0)
a:
	at = k
q:
	if at != 0 {
		o = g
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp-16))))
	if bq&8 == 0 {
		o = g
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 25489056 {
		o = g
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bu == 0 {
		o = g
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)+8))))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto r
	}
	av = 25494368
	if uint32(t) < uint32(av) {
		goto s
	}
	aw = av
t:
	if uint32(t) < 25494080 {
		goto u
	}
	ax = aw
v:
	B = base.I32_div_s(t-ax, int32(24))
	if base.B2i32(14 < uint32(B))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(B)%32))&1 == 0) != 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[31])))
	ay = bA
x:
	bB = base.I32_div_u_s(bw-bx, ay)
	o = bB
e:
	if uint32(o) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	C = (l3 - l2) & 7
	if C != 0 {
		goto y
	}
	E = l2
z:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	h = az + E<<1
	aC = l3 - E
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(b)
	aD = 8
	*(*uint16)(unsafe.Add(a, uint32(h+aD))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+6))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+2))) = uint16(b)
	aE = aC - aD
	if aE != 0 {
		h = h + 16
		aC = aE
		goto A
	}
d:
	m.StepsLeft = c
	return
j:
	p = l1
	goto k
l:
	u = (q - 1023) & 65535
	O = 52
	if 1076 <= uint32(q) {
		goto B
	}
	F = int64(uint64(p) >> (uint(base.I64_extend_i32_u(O-u)) % 64))
C:
	P = base.I32_wrap_i64(F)
	Q = 1
	R = Q << (uint(u) % 32)
	if uint32(q) < 1039 {
		goto D
	}
	v = P
E:
	if p < 0 {
		goto F
	}
	S = v
G:
	b = S
	goto m
B:
	F = p << (uint(base.I64_extend_i32_u(u-O)) % 64)
	goto C
D:
	v = int32(int64(P&(R-Q)) + int64(R))
	goto E
F:
	S = 0 - v
	goto G
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if T != 0 {
		l = T
		goto f
	}
	d = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH-16))))
	if aI&8 != 0 {
		i = d
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if G&-4294967296 == -515396075520 {
		i = d
		goto b
	}
	U = base.I32_wrap_i64(G)
	if U == 0 {
		i = d
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(U+40)))
	if base.B2i32(H&8 == 0) == 0 {
		goto H
	}
	if H&16 == 0 {
		i = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aJ != 0 {
		i = d
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aK != 0 {
		i = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aL != 0 {
		i = 1
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	i = base.B2i32(aM != 0)
b:
	V = i
I:
	if V != 0 {
		l = d
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN-16))))
	if aO&8 == 0 {
		l = d
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 25489056 {
		l = d
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aS == 0 {
		l = d
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto J
	}
	X = 25494368
	if uint32(r) < uint32(X) {
		goto K
	}
	Y = X
L:
	if uint32(r) < 25494080 {
		goto M
	}
	Z = Y
N:
	w = base.I32_div_s(r-Z, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[31])))
	aa = aY
P:
	aZ = base.I32_div_u_s(aU-aV, aa)
	l = aZ
f:
	if uint32(l) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	x = (l3 - l2) & 7
	if x != 0 {
		goto Q
	}
	z = l2
R:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	e = ab + z<<1
	ae = l3 - z
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(b)
	af = 8
	*(*uint16)(unsafe.Add(a, uint32(e+af))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(b)
	ag = ae - af
	if ag != 0 {
		e = e + 16
		ae = ag
		goto S
	}
	goto d
H:
	V = 1
	goto I
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aa = 1
	goto P
K:
	Y = 25494080
	goto L
M:
	Z = 25493792
	goto N
Q:
	y = ab + l2<<1
	ac = x
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(b)
	ad = ac - 1
	if ad != 0 {
		y = y + 2
		ac = ad
		goto T
	}
	z = l2 + x
	goto R
o:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah != 0 {
		n = ah
		goto g
	}
	f = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0-16))))
	if a1&8 != 0 {
		j = f
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if I&-4294967296 == -515396075520 {
		j = f
		goto c
	}
	ai = base.I32_wrap_i64(I)
	if ai == 0 {
		j = f
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(J&8 == 0) == 0 {
		goto U
	}
	if J&16 == 0 {
		j = f
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a2 != 0 {
		j = f
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a3 != 0 {
		j = f
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if a4 != 0 {
		j = 1
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	j = base.B2i32(a5 != 0)
c:
	aj = j
V:
	if aj != 0 {
		n = f
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-16))))
	if a7&8 == 0 {
		n = f
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 25489056 {
		n = f
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bb == 0 {
		n = f
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto W
	}
	al = 25494368
	if uint32(s) < uint32(al) {
		goto X
	}
	am = al
Y:
	if uint32(s) < 25494080 {
		goto Z
	}
	an = am
aa:
	A = base.I32_div_s(s-an, int32(24))
	if base.B2i32(14 < uint32(A))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(A)%32))&1 == 0) != 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[31])))
	ao = bh
ac:
	bi = base.I32_div_u_s(bd-be, ao)
	n = bi
g:
	if uint32(n) < uint32(l3) {
		goto i
	}
	ap = (l3 - l2) << 1
	if ap == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if K&-4294967296 != -523986010112 {
		goto ad
	}
	aq = 0
ae:
	base.MemoryFill(m, l2<<1+aq, b, ap)
	m.StepsLeft = c
	return
U:
	aj = 1
	goto V
ab:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ao = 1
	goto ac
X:
	am = 25494080
	goto Y
Z:
	an = 25493792
	goto aa
ad:
	aq = base.I32_wrap_i64(K)
	goto ae
p:
	at = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ay = 1
	goto x
s:
	aw = 25494080
	goto t
u:
	ax = 25493792
	goto v
y:
	D = az + l2<<1
	aA = C
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(b)
	aB = aA - 1
	if aB != 0 {
		D = D + 2
		aA = aB
		goto af
	}
	E = l2 + C
	goto z
}
func Fn6307(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var p, F, G, H, I, J, K, L, N int64
	var q, u, O, P, Q, R, v, S, b, aF, aG, T, d, aH, aI, U int32
	var aJ, aK, aL, aM, i, V, aN, aO, W, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, r, X, Y, Z, w, aY, aa, aZ, l, ab, x, y, ac, ad int32
	var z, e, ae, af, ag, ah, f, a0, a1, ai, a2, a3, a4, a5, j, aj int32
	var a6, a7, ak, a8, a9, ba, bb, bc, bd, be, bf, bg, s, al, am, an int32
	var A, bh, ao, bi, n, ap, aq, ar, g, bj, bk, as, bl, bm, bn, bo int32
	var k, at, bp, bq, au, br, bs, bt, bu, bv, bw, bx, by, bz, t, av int32
	var aw, ax, B, bA, ay, bB, o, az, C, D, aA, aB, E, h, aC, aD int32
	var aE int32
	if uint64(l1) < 18446743528248705024 {
		goto j
	}
	p = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(l1)))
k:
	q = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if base.B2i32(uint32(q) < 1023)|base.B2i32(1106 < uint32(q)) == 0 {
		goto l
	}
	b = 0
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF-16))))
	if aG&8 != 0 {
		goto n
	}
	if b&255*16843009 == b {
		goto o
	}
	if uint32(l3) < uint32(l2) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ar != 0 {
		o = ar
		goto e
	}
	g = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj-16))))
	if bk&8 != 0 {
		k = g
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if L&-4294967296 == -515396075520 {
		k = g
		goto a
	}
	as = base.I32_wrap_i64(L)
	if as == 0 {
		k = g
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(as+40)))
	if base.B2i32(N&8 == 0) == 0 {
		goto p
	}
	if N&16 == 0 {
		k = g
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bl != 0 {
		k = g
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bm != 0 {
		k = g
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bn != 0 {
		k = 1
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	k = base.B2i32(bo != 0)
a:
	at = k
q:
	if at != 0 {
		o = g
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp-16))))
	if bq&8 == 0 {
		o = g
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 25489056 {
		o = g
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bu == 0 {
		o = g
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)+8))))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto r
	}
	av = 25494368
	if uint32(t) < uint32(av) {
		goto s
	}
	aw = av
t:
	if uint32(t) < 25494080 {
		goto u
	}
	ax = aw
v:
	B = base.I32_div_s(t-ax, int32(24))
	if base.B2i32(14 < uint32(B))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(B)%32))&1 == 0) != 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[31])))
	ay = bA
x:
	bB = base.I32_div_u_s(bw-bx, ay)
	o = bB
e:
	if uint32(o) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	C = (l3 - l2) & 7
	if C != 0 {
		goto y
	}
	E = l2
z:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	h = az + E<<2
	aC = l3 - E
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h+28))) = b
	*(*int32)(unsafe.Add(a, uint32(h+24))) = b
	*(*int32)(unsafe.Add(a, uint32(h+20))) = b
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(h+aD))) = b
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	aE = aC - aD
	if aE != 0 {
		h = h + 32
		aC = aE
		goto A
	}
d:
	m.StepsLeft = c
	return
j:
	p = l1
	goto k
l:
	u = (q - 1023) & 65535
	O = 52
	if 1076 <= uint32(q) {
		goto B
	}
	F = int64(uint64(p) >> (uint(base.I64_extend_i32_u(O-u)) % 64))
C:
	P = base.I32_wrap_i64(F)
	Q = 1
	R = Q << (uint(u) % 32)
	if uint32(q) < 1055 {
		goto D
	}
	v = P
E:
	if p < 0 {
		goto F
	}
	S = v
G:
	b = S
	goto m
B:
	F = p << (uint(base.I64_extend_i32_u(u-O)) % 64)
	goto C
D:
	v = int32(int64(P&(R-Q)) + int64(R))
	goto E
F:
	S = 0 - v
	goto G
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if T != 0 {
		l = T
		goto f
	}
	d = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH-16))))
	if aI&8 != 0 {
		i = d
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if G&-4294967296 == -515396075520 {
		i = d
		goto b
	}
	U = base.I32_wrap_i64(G)
	if U == 0 {
		i = d
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(U+40)))
	if base.B2i32(H&8 == 0) == 0 {
		goto H
	}
	if H&16 == 0 {
		i = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aJ != 0 {
		i = d
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aK != 0 {
		i = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aL != 0 {
		i = 1
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	i = base.B2i32(aM != 0)
b:
	V = i
I:
	if V != 0 {
		l = d
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN-16))))
	if aO&8 == 0 {
		l = d
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 25489056 {
		l = d
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aS == 0 {
		l = d
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto J
	}
	X = 25494368
	if uint32(r) < uint32(X) {
		goto K
	}
	Y = X
L:
	if uint32(r) < 25494080 {
		goto M
	}
	Z = Y
N:
	w = base.I32_div_s(r-Z, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[31])))
	aa = aY
P:
	aZ = base.I32_div_u_s(aU-aV, aa)
	l = aZ
f:
	if uint32(l) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	x = (l3 - l2) & 7
	if x != 0 {
		goto Q
	}
	z = l2
R:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	e = ab + z<<2
	ae = l3 - z
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e+28))) = b
	*(*int32)(unsafe.Add(a, uint32(e+24))) = b
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b
	*(*int32)(unsafe.Add(a, uint32(e+16))) = b
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	af = 8
	*(*int32)(unsafe.Add(a, uint32(e+af))) = b
	*(*int32)(unsafe.Add(a, uint32(e+4))) = b
	ag = ae - af
	if ag != 0 {
		e = e + 32
		ae = ag
		goto S
	}
	goto d
H:
	V = 1
	goto I
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aa = 1
	goto P
K:
	Y = 25494080
	goto L
M:
	Z = 25493792
	goto N
Q:
	y = ab + l2<<2
	ac = x
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ad = ac - 1
	if ad != 0 {
		y = y + 4
		ac = ad
		goto T
	}
	z = l2 + x
	goto R
o:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah != 0 {
		n = ah
		goto g
	}
	f = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0-16))))
	if a1&8 != 0 {
		j = f
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if I&-4294967296 == -515396075520 {
		j = f
		goto c
	}
	ai = base.I32_wrap_i64(I)
	if ai == 0 {
		j = f
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(J&8 == 0) == 0 {
		goto U
	}
	if J&16 == 0 {
		j = f
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a2 != 0 {
		j = f
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a3 != 0 {
		j = f
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if a4 != 0 {
		j = 1
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	j = base.B2i32(a5 != 0)
c:
	aj = j
V:
	if aj != 0 {
		n = f
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-16))))
	if a7&8 == 0 {
		n = f
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 25489056 {
		n = f
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bb == 0 {
		n = f
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto W
	}
	al = 25494368
	if uint32(s) < uint32(al) {
		goto X
	}
	am = al
Y:
	if uint32(s) < 25494080 {
		goto Z
	}
	an = am
aa:
	A = base.I32_div_s(s-an, int32(24))
	if base.B2i32(14 < uint32(A))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(A)%32))&1 == 0) != 0 {
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[31])))
	ao = bh
ac:
	bi = base.I32_div_u_s(bd-be, ao)
	n = bi
g:
	if uint32(n) < uint32(l3) {
		goto i
	}
	ap = (l3 - l2) << 2
	if ap == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if K&-4294967296 != -523986010112 {
		goto ad
	}
	aq = 0
ae:
	base.MemoryFill(m, l2<<2+aq, b, ap)
	m.StepsLeft = c
	return
U:
	aj = 1
	goto V
ab:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ao = 1
	goto ac
X:
	am = 25494080
	goto Y
Z:
	an = 25493792
	goto aa
ad:
	aq = base.I32_wrap_i64(K)
	goto ae
p:
	at = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ay = 1
	goto x
s:
	aw = 25494080
	goto t
u:
	ax = 25493792
	goto v
y:
	D = az + l2<<2
	aA = C
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b
	aB = aA - 1
	if aB != 0 {
		D = D + 4
		aA = aB
		goto af
	}
	E = l2 + C
	goto z
}
func Fn6948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, Y, c, e, aX, B, l, I, aY, n, o, aZ, J, C, a0, a1 int32
	var D, E, Z, a2, aa, a3, a4, a5, ab, a6, K, a7, d, L, a8, a9 int32
	var N, ba, p, ac, bb, ad, ae, g, q, bc, bd, af, be, bf, bg, ag int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, F, r, ah, br, ai, aj int32
	var h, s, bs, bt, ak, bu, bv, bw, al, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, am, G, t, an, bG, ao, ap, i, u, bH, bI, aq, bJ, bK int32
	var bL, ar, bM, bN, bO, bP, bQ, bR, bS, bT, as, bU, at, au, v, av int32
	var bV, aw, ax, j, w, bW, bX, ay, bY, bZ, b0, az, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, aA, aB, aC, O, aD, ca, aE, H, P, aF, Q int32
	var R, aG, aH, S, aI, aJ, aK, T, aL, U, V, W, cb, aM, aN, X int32
	var cc, aO, aP, aQ, cd, aR, ce, f, x, y, cf, cg, aS, ch, ci, cj int32
	var aT, ck, cl, cm, cn, co, cp, cq, cr, z, cs, aU, A, k, ct int32
	var aV int64
	aW = m.G0
	Y = 32
	c = aW - Y
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 0 {
		goto h
	}
	B = 0
i:
	l = e + B<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	I = l + B<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	if e == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aY) {
		J = e
		C = l
		goto f
	}
	n = B<<2 + e + 8
	o = e + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(n) {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aZ) < 2 {
		n = n + 8
		o = o + 4
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	J = o
	C = n
f:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	if C != I {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn3843(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	B = int32(1) << (uint(Y-aX) % 32)
	goto i
j:
	J = 0
	C = l
	goto f
m:
	a1 = m.G1
	D = J
	E = C
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	if Z == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8452998)
	a = m.M
	b = m.StepsLeft
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ab)
	if a5 == ab {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = a6
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if K == a7 {
		f = K
		x = E
		goto s
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d = base.I32_wrap_i64(aV)
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = base.I32_wrap_i64(int64(uint64(aV) >> 32))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ba&1 == L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if p != 0 {
		goto u
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	q = g & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if bc == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g-8)))
	af = bd & -4
x:
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if bf == 0 {
		goto a
	}
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bg)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if bh == 1 {
		goto y
	}
z:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bm, g, bo)
	a = m.M
	b = m.StepsLeft
a:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp + 1
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9 - aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aC = 32 - aB
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = -2
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = ca * -480352335
	if uint32(aE) <= uint32(aA) {
		goto B
	}
	H = aE & aD
C:
	P = int32(uint32(H) >> (uint(aB) % 32))
	aF = 2
	Q = O + P<<(uint(aF)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(R) < uint32(aF) {
		goto D
	}
	aH = -1
	S = 1
	aI = Q
	aJ = P
	aK = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK | T
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = (S + aJ) & int32(int64(aH<<(uint(aC)%32))^int64(aH))
	V = aL + U<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(T) < uint32(W) {
		S = S + T
		aI = V
		aJ = U
		aK = W
		goto E
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aM = V
	aN = W
	X = aL + int32(1)<<(uint(32-cb)%32)<<2 + U<<3
F:
	if aN == 1 {
		goto G
	}
	aP = H
H:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aP
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(X))) = a9
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aQ)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd + aQ
	aR = d
I:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ce
	x = aR
s:
	if f == 0 {
		z = x
		goto b
	}
	y = f & -1048576
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if cf == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f-8)))
	aS = cg & -4
K:
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch)+8))))
	if ci == 0 {
		z = x
		goto b
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(cj)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		z = x
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if ck == 1 {
		goto L
	}
g:
	co = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, co, f, cq)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cr
b:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = cs + 4
	k = z + 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	if uint32(aU) <= uint32(k) {
		goto N
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(ct) < 2 {
		A = A + 4
		k = k + 8
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k != aU {
		D = A
		E = k
		goto o
	}
	goto n
t:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if v != 0 {
		goto O
	}
P:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto c
	}
	w = j & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if bW == 0 {
		goto Q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j-8)))
	ay = bX & -4
R:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)+8))))
	if bZ == 0 {
		goto c
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(b0)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+32))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if b1 == 1 {
		goto S
	}
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, b6, j, b8)
	a = m.M
	b = m.StepsLeft
c:
	goto A
q:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bq&1 != 0 {
		goto U
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = am
	if t != 0 {
		goto V
	}
W:
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
		goto d
	}
	u = i & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if bH == 0 {
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aq = bI & -4
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)+8))))
	if bK == 0 {
		goto d
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bL)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if bM == 1 {
		goto Z
	}
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bR, i, bT)
	a = m.M
	b = m.StepsLeft
d:
	as = G
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU - at
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(at)
	aR = as
	goto I
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aa)
	K = aa
	goto r
u:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ac != 0 {
		goto ac
	}
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ad != 16 {
		goto ae
	}
af:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if ae != 16 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto v
ac:
	m.StepsLeft = b - 1
	bb = Fn3870(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto ah
w:
	af = q + 32
	goto x
y:
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk+172)))
	if bj != bl {
		goto a
	}
	goto z
U:
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	if r != 0 {
		goto ai
	}
aj:
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	if h == 0 {
		goto e
	}
	s = h & -1048576
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if bs == 0 {
		goto ak
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ak = bt & -4
al:
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	if bv == 0 {
		goto e
	}
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bw)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if bx == 1 {
		goto am
	}
an:
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bC, h, bE)
	a = m.M
	b = m.StepsLeft
e:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF + 1
	as = F
	goto ab
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ah != 0 {
		goto ao
	}
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ai != 16 {
		goto aq
	}
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj != 16 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto aj
ao:
	m.StepsLeft = b - 1
	br = Fn3870(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto at
ak:
	ak = s + 32
	goto al
am:
	by = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+68))
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA+172)))
	if bz != bB {
		goto e
	}
	goto an
V:
	an = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if an != 0 {
		goto au
	}
av:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ao != 16 {
		goto aw
	}
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap != 16 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto W
au:
	m.StepsLeft = b - 1
	bG = Fn3870(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto az
X:
	aq = u + 32
	goto Y
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+172)))
	if bO != bQ {
		goto d
	}
	goto aa
O:
	av = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if av != 0 {
		goto aA
	}
aB:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aw != 16 {
		goto aC
	}
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax != 16 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto P
aA:
	m.StepsLeft = b - 1
	bV = Fn3870(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto aF
Q:
	ay = w + 32
	goto R
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+172)))
	if b3 != b5 {
		goto c
	}
	goto T
B:
	H = aD
	goto C
D:
	if O != 0 {
		goto aG
	}
	aG = 0
aH:
	aM = Q
	aN = R
	X = O + aG<<2 + P<<3
	goto F
aG:
	aG = int32(1) << (uint(aC) % 32)
	goto aH
G:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc - aO
	aP = H | aO
	goto H
J:
	aS = y + 32
	goto K
L:
	cl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cn = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if cm != cn {
		z = x
		goto b
	}
	goto g
	goto g
}
func Fn7233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, d, aK, Y, Z, aL, aM, aa, aN, e, ab, ac, E, g, aO, ad int32
	var ae, af, aP, c, aQ, i, ag, F, G, H, aR, aS, aT, k, h, aU int32
	var aV, ah, ai, aW, f, I, aj, ak, al, aX, am, an, aY, ao, j, J int32
	var K, ap, aZ, aq, p, a0, ar, q, as, l, r, a1, a2, L, s, N int32
	var a3, t, a4, at, a5, u, a6, v, a7, au, w, av, O, P, a8, a9 int32
	var Q, x, R, ba, y, bb, S, z, bc, bd, be, bf, T, bg, aw, bh int32
	var bi, A, bj, U, bk, bl, ax, ay, bm, bn, V, bo, B, bp, W, bq int32
	var br int32
	var C, az, aA, bs, X, aB, aC, aD, n, aE, aF, aG int64
	var aH, bt, D, aI, o float64
	_, _ = aZ, a5
	aJ = m.G0
	d = aJ - 32
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	Z = 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + Z
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aM == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	ad = 25518652
	ae = 8434425
	af = d + 24
	aP = m.G0
	c = aP - 48
	m.G0 = c
	switch aO {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	m.G0 = d + 32
	m.StepsLeft = b
	return W
l:
	aa = 0
	aN = m.G0
	e = aN - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	ab = e + 96
	m.StepsLeft = b - 1
	Fn1068(m, ab, e+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	ac = e + 48
	m.StepsLeft = b - 1
	Fn1068(m, ac, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8424837
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 144
	W = aa
	goto b
o:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = 16
	ai = aV - ah
	aW = m.G0
	f = aW - 32
	m.G0 = f
	n = *(*int64)(unsafe.Add(a, uint32(g)+88))
	I = int32(uint32(base.I32_wrap_i64(n))>>1)&255 - 100
	if uint32(ah) < uint32(I) {
		goto d
	}
	aj = int32(1) << (uint(I) % 32)
	if aj&94176 != 0 {
		goto e
	}
	if aj&36864 != 0 {
		goto f
	}
	if I != 0 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(n)>>9)))+15)))
	al = 2
	if uint32(ak-al) < uint32(al) {
		goto e
	}
	switch ak {
	case 0:
		goto p
	case 1:
		goto f
	default:
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if k != 0 {
		goto r
	}
s:
	W = 0
	goto b
a:
	m.G0 = c + 48
	goto q
t:
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_trunc_sat_f64_u(o) & 4294967295
	k = 1
	goto a
n:
	m.StepsLeft = b - 1
	i = Fn5385(m, l0, E)
	a = m.M
	b = m.StepsLeft
	ag = 32
	F = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + ag
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	if i == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 2 < uint32(H) {
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aR&8 != 0 {
		goto g
	}
	if H == 0 {
		X = 0
		goto h
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if H != 2 {
		X = aA
		goto h
	}
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	X = bs<<32 | aA
h:
	*(*int64)(unsafe.Add(a, uint32(af))) = X
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	k = 1
	goto a
m:
	C = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(C) <= 18446743536838639615 {
		goto v
	}
	m.StepsLeft = b - 1
	aQ = Fn1672(m, l0, E, c+32)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto w
	}
	bt = *(*float64)(unsafe.Add(a, uint32(c)+32))
	D = bt
x:
	az = base.I64_reinterpret_f64(D)
	if az == int64(-9223372036854775807-1) {
		o = float64(0)
		goto i
	}
	if 9218868437227405311 < uint64(az&9223372036854775807) {
		goto j
	}
	aI = float64(0)
	if base.F64_eq(D, aI) != 0 {
		o = aI
		goto i
	}
	o = base.F64_add(base.F64_trunc(D), float64(0))
i:
	if base.F64_lt(o, float64(0)) != 0 {
		goto j
	}
	if base.F64_gt(o, float64(4.294967295e+09)) == 0 {
		goto t
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, c)
	a = m.M
	b = m.StepsLeft
w:
	k = 0
	goto a
v:
	if uint64(C) < 18446743528248705024 {
		goto y
	}
	aH = base.F64_convert_i32_s(base.I32_wrap_i64(C))
z:
	D = aH
	goto x
y:
	aH = base.F64_reinterpret_i64(C)
	goto z
u:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	k = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, c+16)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	k = 0
	goto a
r:
	aB = 4294967295
	aC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if uint64(aB) <= uint64(aC) {
		goto A
	}
	aD = aC
B:
	h = base.I32_wrap_i64(aD)
	aU = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if uint32(h) < uint32(aU) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8434425
	*(*int32)(unsafe.Add(a, uint32(d))) = 25518652
	m.StepsLeft = b - 1
	Fn11038(m, l0, 378, d, 1)
	a = m.M
	b = m.StepsLeft
	goto s
A:
	aD = aB
	goto B
C:
	W = V
	goto b
D:
	bo = m.G0
	B = bo - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	m.StepsLeft = b - 1
	bp = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto C
e:
	aG = n & 510
	if base.B2i32(aG != 232)&base.B2i32(aG != 210) == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if uint32(ay) <= uint32(h) {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	m.StepsLeft = b - 1
	bn = Fn7433(m, l0, bm+h<<2, f+8, ai)
	a = m.M
	b = m.StepsLeft
	V = bn
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aX
	am = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(h) < uint32(am) {
		goto F
	}
	bi = m.G0
	A = bi - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	m.StepsLeft = b - 1
	bj = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bj
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if U != 0 {
		goto G
	}
H:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	V = U
	goto c
F:
	an = f + 24
	aY = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ao = aY + h<<3
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+96))
	ap = 1
	aZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(K)+280)), base.Ui32(ap)))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+276))))
	p = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = p
	q = int32(uint32(p) >> (uint(ap) % 32))
	as = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(a0+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a1 = base.B2i32(uint32(j) < uint32(r))
	if a1 == 0 {
		goto K
	}
L:
	if uint32(j) < uint32(r) {
		goto M
	}
	L = ar
N:
	if uint32(j) < uint32(r) {
		goto O
	}
	s = q + 1
P:
	N = int32(uint32(L-s)>>1) + s
	if uint32(N) < uint32(p) {
		ar = L
		q = N
		as = s
		goto J
	}
	a3 = m.G0
	t = a3 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = N
	m.StepsLeft = b - 1
	a4 = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = a4
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	U = 1
	goto k
Q:
	at = 1
	a5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+280)), base.Ui32(at)))
	u = *(*int32)(unsafe.Add(a, uint32(l)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = j - a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	au = u
	w = int32(uint32(u) >> (uint(at) % 32))
	av = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = a7 + w*28
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	a8 = base.B2i32(uint32(v) < uint32(P))
	if a8 == 0 {
		goto S
	}
T:
	if uint32(v) < uint32(P) {
		goto U
	}
	Q = au
V:
	if uint32(v) < uint32(P) {
		goto W
	}
	x = w + 1
X:
	R = int32(uint32(Q-x)>>1) + x
	if uint32(R) < uint32(u) {
		au = Q
		w = R
		av = x
		goto R
	}
	ba = m.G0
	y = ba - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	m.StepsLeft = b - 1
	bb = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bb
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(j) < uint32(r+a2) {
		goto Q
	}
	goto L
M:
	L = q
	goto N
O:
	s = as
	goto P
Y:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+792))
	*(*int32)(unsafe.Add(a, uint32(z)+792)) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = z
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	bf = Fn7166(m, J, l0, be, an)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	if S != 0 {
		goto Z
	}
	aw = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aw
	if T != 0 {
		goto ab
	}
ac:
	U = bf
	goto k
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(v) < uint32(a9) {
		goto Y
	}
	goto T
U:
	Q = w
	goto V
W:
	x = av
	goto X
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aw = bg
	goto aa
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(T)+792))
	*(*int32)(unsafe.Add(a, uint32(T)+792)) = bh - 1
	goto ac
G:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(f)+24)))
	if aE == 0 {
		goto ad
	}
	aF = aE | -498216206336
ae:
	*(*int64)(unsafe.Add(a, uint32(ai))) = aF
	goto H
ad:
	aF = -532575944704
	goto ae
E:
	ax = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 402, ax, 3)
	a = m.M
	b = m.StepsLeft
	V = ax
	goto c
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, bY, b, u, bZ, b0, b1, b2, b3, b4, b5, b6, b7, R, S, b8 int32
	var j, b9, ca, v, cb, T, aQ, cc, U, cd, V, aR, ce, W, aS, aT int32
	var cf, cg, X, ch, ci, cj, d, Y, Z, ck, aU, aV, cl, cm, aW, cn int32
	var co, cp, cq, cr, cs, ct, D, aX, cu, cv, cw, E, cx, w, aY, aa int32
	var cy, h, aZ, F, s, cz, cA, cB, a0, cC, a1, a2, a3, a4, cD, a5 int32
	var cE, cF, cG, ab, a6, a7, cH, cI, cJ, ac, ad, cK, k, cL, cM, x int32
	var cN, ae, a8, cO, af, cP, ag, a9, cQ, ah, ba, bb, cR, cS, ai, cT int32
	var cU, cV, e, aj, ak, cW, bc, bd, cX, cY, be, cZ, c0, c1, c2, c3 int32
	var c4, c5, G, bf, c6, c7, c8, c9, da, db, bg, bh, dc, H, dd, l int32
	var al, bi, bj, de, i, bk, q, r, bl, bm, bn, df, dg, bo, am, dh int32
	var di, dj, bp, bq, br, bs, dk, bt, dl, dm, dn, I, do, dp, dq, bu int32
	var bv, bw, dr, ds, an, bx, dt, n, du, by, bz, A, dv, ao, t, ap int32
	var dw, dx, bA, bB, dy, dz, dA, dB, dC, dD, aq, bC, dE, dF, ar, as int32
	var dG, o, dH, dI, y, dJ, at, bD, dK, au, dL, av, bE, dM, aw, bF int32
	var bG, dN, dO, ax, dP, dQ, dR, f, ay, az, dS, bH, bI, dT, dU, bJ int32
	var dV, dW, dX, dY, dZ, d0, d1, J, bK, d2, d3, d4, d5, bL, bM, bN int32
	var d6, d7, aA, d8, d9, ea, bO, eb, ec, aB, aC, ed, p, ee, ef, z int32
	var eg, aD, bP, eh, aE, ei, aF, bQ, ej, aG, bR, bS, ek, el, aH, em int32
	var en, eo, g, aI, aJ, ep, bT, bU, eq, er, bV, es, et, eu, ev, ew int32
	var ex, ey, K, bW, ez, eA, eB, eC, bX, eD, B, eE, eF, eG, eH, eI int32
	var eJ, eK, aK, eL, L, eM, eN, aL, eO, eP, eQ, eR int32
	var N, eS, aM, eT, O, eU, aN, eV, P, eW, aO, eX, eY, Q, eZ, aP int64
	var e0 int64
	C = 0
	bY = m.G0
	b = bY - 112
	m.G0 = b
	u = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+56)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+580))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	b5 = Fn7342(m, b4, l1, l0+52, b+88, b+76)
	a = m.M
	c = m.StepsLeft
	if b5 == C {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	E = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cx != 1 {
		goto v
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY | -498216206336
	m.StepsLeft = c - 1
	ea = Fn1963(m, l1, l2, b+56)
	a = m.M
	c = m.StepsLeft
	if ea == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+20))))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8502805
	if eC != 0 {
		goto x
	}
	bX = 8637602
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	eD = m.G0
	B = eD - 16
	m.G0 = B
	eE = *(*int32)(unsafe.Add(a, _consts[32]))
	if eE == 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, _consts[33]))
	if eF == 0 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, _consts[34]))
	if eG == 0 {
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[35]))
	if eH == 0 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, _consts[36]))
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eI)))))
	if eJ < 3 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if eK == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	m.StepsLeft = c - 1
	aK = Fn5133(m, 8451560, b)
	a = m.M
	c = m.StepsLeft
	if aK == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	eL = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, eL, 3, 8452465, B)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aK)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = B + 16
	L = 1
d:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	aL = L
k:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	m.G0 = b + 112
	m.StepsLeft = c
	return aL
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if b6 < 2 {
		aL = C
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1 + 52
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	R = b + 104
	S = 0
	b8 = m.G0
	j = b8 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1 + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b9
	m.StepsLeft = c - 1
	ca = Fn6741(m, l1, R)
	a = m.M
	c = m.StepsLeft
	if ca == S {
		X = S
		goto l
	}
	v = l1 + 1128
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if v == cb {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cc
	U = l1 + 1104
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if U == cd {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if v == ce {
		goto E
	}
F:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = aT
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if cf == aT {
		X = 1
		goto l
	}
	m.StepsLeft = c - 1
	cg = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	X = cg
l:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	m.G0 = j + 16
	if X != 0 {
		goto G
	}
	aX = C
H:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	aL = aX
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = T + 3816
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = v
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	V = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = V + 3936
	aR = *(*int32)(unsafe.Add(a, uint32(V)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+3940)) = U
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = W + 3816
	aS = *(*int32)(unsafe.Add(a, uint32(W)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = v
	*(*int32)(unsafe.Add(a, uint32(W)+3820)) = v
	goto F
G:
	cj = m.G0
	d = cj - 96
	m.G0 = d
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if base.I32_wrap_i64(N)&Y != 0 {
		D = Y
		goto e
	}
	if base.B2i32(N&8 == 0) == 0 {
		goto I
	}
	aU = 32
	eS = *(*int64)(unsafe.Add(a, uint32(Z+aU)))
	aV = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eS
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	aM = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l1 + 56
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cm
	eT = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = eT
	m.StepsLeft = c - 1
	cn = Fn5157(m, l1, d+aU, 8637704, d+40, d+16, aW)
	a = m.M
	c = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	D = cn
e:
	m.G0 = d + 96
	aX = D
	goto H
I:
	if N&16 != 0 {
		D = Y
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(Z+16))) = N&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ck = Fn1950(m, l1, l2, R, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	D = ck
	goto e
v:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aa = b + 96
	cy = m.G0
	h = cy - 16
	m.G0 = h
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aZ == aY {
		goto J
	}
	F = aZ
K:
	switch F - 2 {
	case 0:
		s = w
		goto c
	default:
	case 3:
		goto L
	case 7:
		goto M
	case 11:
		goto N
	case 15:
		goto O
	case 19:
		goto P
	case 23:
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH
	if ab == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	da = *(*int32)(unsafe.Add(a, uint32(c9+56)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = db
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	dc = 25520392
	H = b + 96
	dd = m.G0
	l = dd - 16
	m.G0 = l
	al = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bi == bh {
		goto T
	}
	i = bi
U:
	switch i {
	case 0, 9, 10, 11:
		goto V
	case 1:
		goto W
	case 2, 3, 4:
		q = 0
		r = i
		goto a
	case 5, 6, 7:
		goto X
	default:
	case 13, 14, 15:
		goto Y
	case 17, 18, 19:
		goto Z
	case 21, 22, 23:
		goto aa
	case 25, 26, 27:
		bk = i
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+56)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB+s<<2)+876))
	if a0 != 0 {
		goto ab
	}
	m.StepsLeft = c - 1
	a1 = Fn5434(m, l1, F)
	a = m.M
	c = m.StepsLeft
	a2 = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a1
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a3
	if a1 == 0 {
		goto ac
	}
	a4 = h + 12
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = 0
	m.StepsLeft = c - 1
	cE = Fn1633(m, l1, F, base.B2i32(cD != a5), a4, a5)
	a = m.M
	c = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = cE
	a6 = cG
	a7 = cF
ae:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	m.G0 = h + 16
	goto R
L:
	s = 1
	goto c
Q:
	s = 6
	goto c
P:
	s = 5
	goto c
O:
	s = 4
	goto c
N:
	s = 3
	goto c
M:
	s = 2
	goto c
J:
	F = 2
	goto K
ac:
	ab = 0
	a6 = a3
	a7 = a2
	goto ae
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1 + 20
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cC
	a4 = h + 12
	goto ad
f:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	L = aA
	goto d
S:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if cI < 2 {
		aA = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	ac = b + 104
	ad = 0
	cK = m.G0
	k = cK - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1 + 12
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cL
	m.StepsLeft = c - 1
	cM = Fn6741(m, l1, ac)
	a = m.M
	c = m.StepsLeft
	if cM == ad {
		ai = ad
		goto n
	}
	x = l1 + 1128
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if x == cN {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cO
	af = l1 + 1104
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if af == cP {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if x == cQ {
		goto aj
	}
ak:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = bb
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if cR == bb {
		ai = 1
		goto n
	}
	m.StepsLeft = c - 1
	cS = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	ai = cS
n:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	m.G0 = k + 16
	if ai != 0 {
		goto al
	}
	bf = w
am:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	aA = bf
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = ae + 3816
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = x
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = ag + 3936
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+3940)) = af
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = ah + 3816
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = x
	goto ak
al:
	cV = m.G0
	e = cV - 96
	m.G0 = e
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	if base.I32_wrap_i64(O)&aj != 0 {
		G = aj
		goto g
	}
	if base.B2i32(O&8 == 0) == 0 {
		goto an
	}
	bc = 32
	eU = *(*int64)(unsafe.Add(a, uint32(ak+bc)))
	bd = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eU
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	aN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l1 + 56
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cY
	eV = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eV
	m.StepsLeft = c - 1
	cZ = Fn5157(m, l1, e+bc, 8637704, e+40, e+16, be)
	a = m.M
	c = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	G = cZ
g:
	m.G0 = e + 96
	bf = G
	goto am
an:
	if O&16 != 0 {
		G = aj
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(ak+16))) = O&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cW = Fn1950(m, l1, l2, ac, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	G = cW
	goto g
ao:
	if bw != 0 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+796))
	if ds != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= dE {
		goto ar
	}
	bL = bC
	bM = w
	bN = u
as:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bL
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	aA = bM
	goto f
a:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[37]))
	if bm == bl {
		am = bl
		goto o
	}
	bn = 0
	df = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if df == bn {
		am = bn
		goto o
	}
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if dg&128 != 0 {
		goto at
	}
	bo = 1
au:
	am = bo
o:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	di = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = c - 1
	bp = Fn5881(m, l1, dc, dh, di, q, dj)
	a = m.M
	c = m.StepsLeft
	bq = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bp
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br
	if bp != 0 {
		goto av
	}
	bu = br
	bv = bq
	bw = bg
aw:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	m.G0 = l + 16
	goto ao
X:
	q = 2
	r = i
	goto a
m:
	q = 16
	r = bk
	goto a
T:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if 16 < uint32(bj) {
		bk = 25
		goto m
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[30]))))
	i = de
	goto U
aa:
	q = 12
	r = i
	goto a
Z:
	q = 8
	r = i
	goto a
W:
	q = 7
	r = i
	goto a
Y:
	q = 6
	r = i
	goto a
V:
	q = 4
	r = i
	goto a
at:
	bo = 2
	goto au
av:
	bs = 1
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if dk != 0 {
		I = bs
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	if bt == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if dl == 0 {
		goto p
	}
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if dm&16 == 0 {
		I = bs
		goto h
	}
p:
	if al == 0 {
		goto ax
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+4))
	I = dn & 1
h:
	m.StepsLeft = c - 1
	do = Fn1633(m, l1, (r+am)&255, I, l+12, al)
	a = m.M
	c = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = dq
	bv = dp
	bw = do
	goto aw
ax:
	I = 0
	goto h
ap:
	an = b + 92
	bx = 0
	dt = m.G0
	n = dt - 16
	m.G0 = n
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	by = *(*int32)(unsafe.Add(a, uint32(du)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+248))
	*(*int32)(unsafe.Add(a, uint32(by)+248)) = bx
	if bz == bx {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	dv = *(*int32)(unsafe.Add(a, uint32(A)+1100))
	if 1 < dv {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)+160))
	*(*int32)(unsafe.Add(a, uint32(A)+160)) = ao + 1
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+84))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1304)))
	if dw != 0 {
		aq = ao
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if dx == 4 {
		aq = ao
		goto r
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+1304)) = uint8(bA)
	bB = 12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t + bB
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bz
	dy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(t)+88))
	m.StepsLeft = c - 1
	Fn5501(m, dz, t, n+bB)
	a = m.M
	c = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+1304)) = uint8(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(A)+160))
	aq = dD - bA
r:
	*(*int32)(unsafe.Add(a, uint32(A)+160)) = aq
q:
	m.G0 = n + 16
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dF
	ar = b + 104
	as = 0
	dG = m.G0
	o = dG - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1 + 12
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dH
	m.StepsLeft = c - 1
	dI = Fn6741(m, l1, ar)
	a = m.M
	c = m.StepsLeft
	if dI == as {
		ax = as
		goto s
	}
	y = l1 + 1128
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if y == dJ {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dK
	au = l1 + 1104
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if au == dL {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if y == dM {
		goto aC
	}
aD:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = bG
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if dN == bG {
		ax = 1
		goto s
	}
	m.StepsLeft = c - 1
	dO = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	ax = dO
s:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	m.G0 = o + 16
	if ax != 0 {
		goto aE
	}
	bK = w
aF:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = d5
	bM = bK
	bN = d4
	goto as
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = at + 3816
	bD = *(*int32)(unsafe.Add(a, uint32(at)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = bD
	*(*int32)(unsafe.Add(a, uint32(bD))) = y
	*(*int32)(unsafe.Add(a, uint32(at)+3820)) = y
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	av = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = av + 3936
	bE = *(*int32)(unsafe.Add(a, uint32(av)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+3940)) = au
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = aw + 3816
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+3820)) = y
	goto aD
aE:
	dR = m.G0
	f = dR - 96
	m.G0 = f
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(az+16)))
	if base.I32_wrap_i64(P)&ay != 0 {
		J = ay
		goto i
	}
	if base.B2i32(P&8 == 0) == 0 {
		goto aG
	}
	bH = 32
	eW = *(*int64)(unsafe.Add(a, uint32(az+bH)))
	bI = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eW
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dT
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bI
	aO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aO
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l1 + 56
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dU
	eX = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = eX
	m.StepsLeft = c - 1
	dV = Fn5157(m, l1, f+bH, 8637704, f+40, f+16, bJ)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dX = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	J = dV
i:
	m.G0 = f + 96
	bK = J
	goto aF
aG:
	if P&16 != 0 {
		J = ay
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(az+16))) = P&4294967278 | -541165879280
	m.StepsLeft = c - 1
	dS = Fn1950(m, l1, l2, ar, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	J = dS
	goto i
w:
	bO = 0
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if eb < 2 {
		L = bO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ec
	aB = b + 104
	aC = 0
	ed = m.G0
	p = ed - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1 + 12
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ee
	m.StepsLeft = c - 1
	ef = Fn6741(m, l1, aB)
	a = m.M
	c = m.StepsLeft
	if ef == aC {
		aH = aC
		goto t
	}
	z = l1 + 1128
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if z == eg {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = eh
	aE = l1 + 1104
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if aE == ei {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if z == ej {
		goto aL
	}
aM:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = bS
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if ek == bS {
		aH = 1
		goto t
	}
	m.StepsLeft = c - 1
	el = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	aH = el
t:
	em = *(*int32)(unsafe.Add(a, uint32(p)+4))
	en = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	m.G0 = p + 16
	if aH != 0 {
		goto aN
	}
	bW = bO
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	L = bW
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = aD + 3816
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP))) = z
	*(*int32)(unsafe.Add(a, uint32(aD)+3820)) = z
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = aF + 3936
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+3940)) = aE
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = aG + 3816
	bR = *(*int32)(unsafe.Add(a, uint32(aG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	*(*int32)(unsafe.Add(a, uint32(aG)+3820)) = z
	goto aM
aN:
	eo = m.G0
	g = eo - 96
	m.G0 = g
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	if base.I32_wrap_i64(Q)&aI != 0 {
		K = aI
		goto j
	}
	if base.B2i32(Q&8 == 0) == 0 {
		goto aP
	}
	bT = 32
	eZ = *(*int64)(unsafe.Add(a, uint32(aJ+bT)))
	bU = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bU
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eZ
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eq
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	aP = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 24
	er = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = g + 60
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = aP
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l1 + 56
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = er
	e0 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = e0
	m.StepsLeft = c - 1
	es = Fn5157(m, l1, g+bT, 8637704, g+40, g+16, bV)
	a = m.M
	c = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(g)+60))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	K = es
j:
	m.G0 = g + 96
	bW = K
	goto aO
aP:
	if Q&16 != 0 {
		K = aI
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aJ+16))) = Q&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ep = Fn1950(m, l1, l2, aB, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	K = ep
	goto j
x:
	bX = 8601904
	goto y
}
func Fn7567(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var S, a4, P, ap, aq, ar, ab, as, a5, T, a6, a7, at, a8, a9, X int32
	var au, ac, ba, bb, bc, bd, av, be, bf, bg, bh, bi, ag, aw, Y, ad int32
	var ah, bj, bk, bl, ax, ay, ae, bm, U, az, aA, aB, Z, Q, R, V int32
	var L, g, x, aC, aa, ai, aj, aD, aE, ak, af, bn, aF, al, am, bo int32
	var aG, an, h, W, aH, aI, b, c, d, aJ, aK, aL, ao, i, y, z int32
	var A, j, B, k, aM, aN, bp, aO int32
	var f, N, O, K, C, D, E, F, G, H, I, J, aP, aQ, aR, aS int64
	var l, n, o, p, q, r, s, t, u, v, w, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3 int64
	_ = bh
	S = 0
	f = 0
	a4 = m.G0
	P = a4 - 288
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+20)) = 549755813888
	ap = P + 28
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ap
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = P + aq
	*(*int32)(unsafe.Add(a, uint32(P)+284)) = l1
	ar = 12
	ab = P + ar
	as = P + 284
	a5 = m.G0
	T = a5 - aq
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = S
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = e - 1
	X = Fn10785(m, a7, a8, a9, T+ar)
	a = m.M
	e = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if au == 15 {
		goto g
	}
	ag = au
h:
	if ag == 7 {
		goto i
	}
	aw = 5
j:
	if 0 < ag {
		ae = aw
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(ad) < uint32(X) {
		goto k
	}
	ay = X
l:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ay
m:
	ae = 0
d:
	m.G0 = T + 16
	if ae&1 != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if U != 0 {
		goto o
	}
	aM = S
	aN = S
	aT = f
	aU = f
	aV = f
	aW = f
	aX = f
	aY = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	a3 = f
p:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(bp)
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = aT
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
q:
	aO = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if ap != aO {
		goto r
	}
s:
	m.G0 = P + 288
	m.StepsLeft = e
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ba) < uint32(X) {
		goto t
	}
	av = ac
u:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = e - 1
	bh = Fn10785(m, bf, bg, X, T+12)
	a = m.M
	e = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ag = bi
	goto h
t:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = e - 1
	bc = Fn2271(m, ac, X-bb)
	a = m.M
	e = m.StepsLeft
	if bc == 0 {
		ae = 3
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	av = bd
	goto u
i:
	aw = 3
	goto j
k:
	ah = X - ad
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(bj-ad) < uint32(ah) {
		goto v
	}
	ax = ad
w:
	ay = ax + ah
	goto l
v:
	m.StepsLeft = e - 1
	bk = Fn2271(m, Y, ah)
	a = m.M
	e = m.StepsLeft
	if bk == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ax = bl
	goto w
n:
	base.MemoryFill(m, l0, int32(0), int32(96))
	bm = ae & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(bm)
	goto q
o:
	az = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aA = 2
	aB = az + aA
	Z = 0
	Q = S
	R = S
	V = aA
	L = S
	g = S
	x = S
	N = f
	O = f
	K = f
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
	I = f
	J = f
x:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aC = 1
	aa = Z + aC
	ai = Z << (uint(aC) % 32)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(az+ai))))
	if aj != 39 {
		goto y
	}
	if uint32(U) <= uint32(aa) {
		an = aa
		goto e
	}
	al = aa
	am = ai + aB
z:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bo == 39 {
		an = al
		goto e
	}
	aG = al + 1
	if U != aG {
		al = aG
		am = am + 2
		goto z
	}
	an = U
e:
	i = an + 1
	y = Q
	z = R
	A = V
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
a:
	if uint32(i) < uint32(U) {
		Z = i
		Q = y
		R = z
		V = A
		L = j
		g = B
		x = k
		N = l
		O = n
		K = o
		C = p
		D = q
		E = r
		F = s
		G = t
		H = u
		I = v
		J = w
		goto x
	}
	aM = j
	aN = k
	aT = l
	aU = n
	aV = o
	aW = p
	aX = q
	aY = r
	aZ = s
	a0 = t
	a1 = u
	a2 = v
	a3 = w
	goto p
c:
	aH = aj - 66
	switch aH {
	case 0, 3, 5, 13, 20, 33, 52, 56:
		goto A
	default:
		b = Q
		c = R
		d = V
	case 6, 9, 34, 38, 41, 43, 49, 55:
		goto B
	case 10, 11:
		goto C
	case 17:
		goto D
	case 19, 48:
		goto E
	}
b:
	switch aH {
	case 0:
		goto F
	default:
		i = h
		y = b
		z = c
		A = d
		j = L
		B = g
		k = x
		l = N
		n = O
		o = K
		p = C
		q = D
		r = E
		s = F
		t = G
		u = H
		v = I
		w = J
		goto a
	case 3, 33:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 9:
		goto J
	case 10, 11:
		goto K
	case 13:
		goto L
	case 17:
		aJ = b
		aK = c
		aL = d
		ao = g
		goto f
	case 19, 48, 55:
		goto M
	case 20, 52:
		goto N
	case 34:
		goto O
	case 38:
		goto P
	case 41:
		goto Q
	case 43:
		goto R
	case 49:
		goto S
	case 56:
		goto T
	}
U:
	h = af + Z
	W = af
	goto c
y:
	aD = 1
	if uint32(U) <= uint32(aa) {
		h = aa
		W = aD
		goto c
	}
	aE = U - Z
	ak = aB + ai
	af = aD
V:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if bn != aj {
		goto U
	}
	aF = af + 1
	if aE != aF {
		ak = ak + 2
		af = aF
		goto V
	}
	h = U
	W = aE
	goto c
N:
	if c != 0 {
		goto W
	}
	aS = 4294967301
X:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = aS
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
L:
	if c != 0 {
		goto Y
	}
	aR = 4294967299
Z:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = aR
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
T:
	if c != 0 {
		goto aa
	}
	aQ = 4294967296
ab:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = aQ
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
f:
	i = h
	y = aJ
	z = aK
	A = aL
	j = L
	B = ao
	k = ao&255 | 256
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
D:
	aJ = Q
	aK = R
	aL = V
	ao = W
	goto f
ac:
	if W != 4 {
		goto ad
	}
	aI = 0
ae:
	b = Q
	c = aI
	d = V
	goto b
C:
	switch W - 1 {
	case 0:
		b = Q
		c = R
		d = 0
		goto b
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
	}
	b = Q
	c = R
	d = 4
	goto b
E:
	b = 0
	c = R
	d = V
	goto b
B:
	b = base.B2i32(W == 2)
	c = R
	d = V
	goto b
A:
	if 4 <= uint32(W) {
		goto ac
	}
	b = Q
	c = 1
	d = V
	goto b
ah:
	b = Q
	c = R
	d = 2
	goto b
ag:
	b = Q
	c = R
	d = 3
	goto b
af:
	b = Q
	c = R
	d = 1
	goto b
ad:
	aI = 2
	goto ae
S:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = base.I64_extend_i32_u(b) | 4294967296
	goto a
R:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = base.I64_extend_i32_u(b) | 4294967296
	w = J
	goto a
Q:
	i = h
	y = b
	z = c
	A = d
	j = 256
	B = g
	k = x
	l = 4294967299
	n = base.I64_extend_i32_u(b) | 4294967296
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
I:
	i = h
	y = b
	z = c
	A = d
	j = 256
	B = g
	k = x
	l = 4294967298
	n = base.I64_extend_i32_u(b) | 4294967296
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
P:
	i = h
	y = b
	z = c
	A = d
	j = 257
	B = g
	k = x
	l = 4294967297
	n = base.I64_extend_i32_u(b) | 4294967296
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
J:
	aP = 4294967296
	i = h
	y = b
	z = c
	A = d
	j = 257
	B = g
	k = x
	l = aP
	n = base.I64_extend_i32_u(b) | aP
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
F:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = G
	u = base.I64_extend_i32_u(c) | 4294967296
	v = I
	w = J
	goto a
O:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = F
	t = base.I64_extend_i32_u(b) | 4294967296
	u = H
	v = I
	w = J
	goto a
K:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = E
	s = base.I64_extend_i32_u(d) | 4294967296
	t = G
	u = H
	v = I
	w = J
	goto a
M:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = D
	r = base.I64_extend_i32_u(b) | 4294967296
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
H:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = C
	q = base.I64_extend_i32_u(c) | 4294967296
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
G:
	i = h
	y = b
	z = c
	A = d
	j = L
	B = g
	k = x
	l = N
	n = O
	o = K
	p = base.I64_extend_i32_u(c) | 4294967296
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	goto a
aa:
	aQ = 4294967297
	goto ab
Y:
	aR = 4294967298
	goto Z
W:
	aS = 4294967300
	goto X
r:
	m.StepsLeft = e - 1
	Fn1062(m, aO)
	a = m.M
	e = m.StepsLeft
	goto s
}
func Fn7587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, q, bh, bi, r, bj, bk, S, bl, d, bm, bn, s, i, bo int32
	var e, T, bp, U, V, W, j, X, t, u, Y, Z, aa, ab, bq, br int32
	var ac, ad, ae, af, v, w, x, ag, bs, bt, ah, ai, y, aj, bu, ak int32
	var bv, bw, bx, by, bz, al, bA, bB, bC, bD, am, bE, bF, an, ao, z int32
	var A, B, ap, bG, bH, bI, bJ, bK, aq, C, k, bL, f, ar, bM, as int32
	var at, au, l, av, D, E, aw, ax, ay, az, bN, bO, aA, aB, aC, aD int32
	var F, G, H, aE, bP, bQ, aF, aG, I, aH, aI, J, bR, bS, bT, bU int32
	var aJ, bV, bW, aK, aL, n, bX, bY, aM, aN, aO, aP, bZ, b0, b1, K int32
	var o, b2, g, aQ, b3, aR, aS, aT, p, aU, L, N, aV, aW, aX, aY int32
	var b4, b5, aZ, a0, a1, a2, O, P, Q, a3, b6, b7, a4, a5, R, a6 int32
	var a7, b8, b9, a8, ca, cb, a9, cc, cd, ce, ba, h int32
	var bb, cf, cg, bc, ch, ci, cj, ck, cl, cm, cn, co, cp, bd, cq, be int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, bf, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI int64
	bg = m.G0
	b = bg - 32
	m.G0 = b
	q = b + 8
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bh)
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	cf = int64(*(*uint16)(unsafe.Add(a, uint32(q))))
	if cf|(bb^6581877) == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bl)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	d = bi + 7312
	m.StepsLeft = c - 1
	bm = Fn7723(m, d, l0)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto m
	}
	h = 0
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return h
d:
	h = 0
	goto c
a:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(ce)
	cI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cI
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(ba)
	h = ba
	goto c
b:
	a9 = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	if cc == 0 {
		h = a9
		goto c
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(cd)
	h = a9
	goto c
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[40])))
	s = d + bn
	i = b + 16
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bo == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = -2
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	bc = *(*int64)(unsafe.Add(a, uint32(i)))
	U = -1640531527
	V = 5
	W = (bp ^ base.I32_rotl((base.I32_rotl(base.I32_wrap_i64(bc)*U, V)^base.I32_wrap_i64(int64(uint64(bc)>>32)))*U, V)) * -480352335
	if uint32(W) <= 1 {
		goto p
	}
	j = W & T
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = int32(uint32(j) >> (uint(X) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(e+t<<2)))
	if u == 0 {
		goto e
	}
	Y = 32 - X
	if e != 0 {
		goto r
	}
	Z = 0
s:
	aa = e + Z<<2
	if j == u&-2 {
		goto t
	}
u:
	ac = -1
	ad = int32(int64(ac<<(uint(Y)%32)) ^ int64(ac))
	ae = ad & (t + 1)
	af = *(*int32)(unsafe.Add(a, uint32(e+ae<<2)))
	if af == 0 {
		goto e
	}
	v = 2
	w = af
	x = ae
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == w&-2 {
		goto w
	}
x:
	ah = (v + x) & ad
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah<<2)))
	if ai != 0 {
		v = v + 1
		w = ai
		x = ah
		goto v
	}
e:
	y = 0
f:
	aj = base.B2i32(1 < uint32(y))
y:
	if aj != 0 {
		goto a
	}
	if r != 0 {
		goto z
	}
A:
	if S != 0 {
		goto B
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bB != 0 {
		goto C
	}
	am = 0
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bE)
	bF = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bF)
	an = am
	ao = am
D:
	z = an
	A = ao
	B = 0
E:
	ap = b + 8
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(z)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bG)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bH)
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(A)
	co = int64(*(*uint16)(unsafe.Add(a, uint32(ap))))
	cp = *(*int64)(unsafe.Add(a, uint32(b)))
	if co|(cp^6581877) == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bJ)
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	m.StepsLeft = c - 1
	bK = Fn7723(m, d, l0)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto d
	}
	if l1 != 0 {
		goto F
	}
	aq = 104
G:
	C = d + aq
	k = b + 16
	bL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bL == 0 {
		goto H
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = -2
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	be = *(*int64)(unsafe.Add(a, uint32(k)))
	as = -1640531527
	at = 5
	au = (bM ^ base.I32_rotl((base.I32_rotl(base.I32_wrap_i64(be)*as, at)^base.I32_wrap_i64(int64(uint64(be)>>32)))*as, at)) * -480352335
	if uint32(au) <= 1 {
		goto I
	}
	l = au & ar
J:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = int32(uint32(l) >> (uint(av) % 32))
	E = *(*int32)(unsafe.Add(a, uint32(f+D<<2)))
	if E == 0 {
		goto g
	}
	aw = 32 - av
	if f != 0 {
		goto K
	}
	ax = 0
L:
	ay = f + ax<<2
	if l == E&-2 {
		goto M
	}
N:
	aA = -1
	aB = int32(int64(aA<<(uint(aw)%32)) ^ int64(aA))
	aC = aB & (D + 1)
	aD = *(*int32)(unsafe.Add(a, uint32(f+aC<<2)))
	if aD == 0 {
		goto g
	}
	F = 2
	G = aD
	H = aC
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == G&-2 {
		goto P
	}
Q:
	aF = (F + H) & aB
	aG = *(*int32)(unsafe.Add(a, uint32(f+aF<<2)))
	if aG != 0 {
		F = F + 1
		G = aG
		H = aF
		goto O
	}
g:
	I = 0
h:
	aH = base.B2i32(1 < uint32(I))
R:
	if aH != 0 {
		goto a
	}
	aI = B & 255
	if r != 0 {
		goto S
	}
T:
	if aI != 0 {
		goto U
	}
	aJ = 0
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bV)
	bW = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bW)
	aK = aJ
	aL = aJ
V:
	n = b + 8
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aK)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bX)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bY)
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = aM
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aL)
	cx = int64(*(*uint16)(unsafe.Add(a, uint32(n))))
	cy = *(*int64)(unsafe.Add(a, uint32(b)))
	if cx|(cy^6581877) == 0 {
		goto b
	}
	aN = 3
	aO = b + 16 | aN
	aP = b | aN
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bZ)
	cz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	m.StepsLeft = c - 1
	b0 = Fn7723(m, d, l0)
	a = m.M
	c = m.StepsLeft
	if b0 == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[40])))
	K = d + b1
	o = b + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if b2 == 0 {
		goto X
	}
	g = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aQ = -2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	bf = *(*int64)(unsafe.Add(a, uint32(o)))
	aR = -1640531527
	aS = 5
	aT = (b3 ^ base.I32_rotl((base.I32_rotl(base.I32_wrap_i64(bf)*aR, aS)^base.I32_wrap_i64(int64(uint64(bf)>>32)))*aR, aS)) * -480352335
	if uint32(aT) <= 1 {
		goto Y
	}
	p = aT & aQ
Z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = int32(uint32(p) >> (uint(aU) % 32))
	N = *(*int32)(unsafe.Add(a, uint32(g+L<<2)))
	if N == 0 {
		goto i
	}
	aV = 32 - aU
	if g != 0 {
		goto aa
	}
	aW = 0
ab:
	aX = g + aW<<2
	if p == N&-2 {
		goto ac
	}
ad:
	aZ = -1
	a0 = int32(int64(aZ<<(uint(aV)%32)) ^ int64(aZ))
	a1 = a0 & (L + 1)
	a2 = *(*int32)(unsafe.Add(a, uint32(g+a1<<2)))
	if a2 == 0 {
		goto i
	}
	O = 2
	P = a2
	Q = a1
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == P&-2 {
		goto af
	}
ag:
	a4 = (O + Q) & a0
	a5 = *(*int32)(unsafe.Add(a, uint32(g+a4<<2)))
	if a5 != 0 {
		O = O + 1
		P = a5
		Q = a4
		goto ae
	}
i:
	R = 0
j:
	a6 = base.B2i32(1 < uint32(R))
ah:
	if a6 != 0 {
		goto a
	}
	if r != 0 {
		goto ai
	}
k:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+3)) = a8
	*(*int32)(unsafe.Add(a, uint32(aP))) = a8
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cb)
	cG = int64(*(*uint16)(unsafe.Add(a, uint32(n))))
	cH = *(*int64)(unsafe.Add(a, uint32(b)))
	if cG|(cH^6581877) != 0 {
		goto W
	}
	goto b
m:
	if uint32(l1) < 9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590694
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = 0
	goto y
p:
	j = T
	goto q
r:
	Z = int32(1) << (uint(Y) % 32)
	goto s
t:
	ab = aa + t*10
	ch = *(*int64)(unsafe.Add(a, uint32(ab)))
	ci = *(*int64)(unsafe.Add(a, uint32(i)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+8)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ch^ci|base.I64_extend_i32_u(bq^br)&65535 == 0 {
		y = u
		goto f
	}
	goto u
w:
	ag = aa + x*10
	cj = *(*int64)(unsafe.Add(a, uint32(ag)))
	ck = *(*int64)(unsafe.Add(a, uint32(i)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if cj^ck|base.I64_extend_i32_u(bs^bt)&65535 == 0 {
		y = w
		goto f
	}
	goto x
z:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	if S != 0 {
		goto l
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(b)+23)) = uint16(ak)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bv != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = 0
l:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cm = *(*int64)(unsafe.Add(a, uint32(b)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.I64_extend_i32_u(bw^bx)&65535|(cm^cn) == 0 {
		goto a
	}
	goto A
B:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(by)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bz)
	al = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+3))
	z = al
	A = al
	B = bA
	goto E
C:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bD)
	an = bj
	ao = bk
	goto D
F:
	aq = 80
	goto G
H:
	aH = 0
	goto R
I:
	l = ar
	goto J
K:
	ax = int32(1) << (uint(aw) % 32)
	goto L
M:
	az = ay + D*10
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	cs = *(*int64)(unsafe.Add(a, uint32(k)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(az)+8)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if cr^cs|base.I64_extend_i32_u(bN^bO)&65535 == 0 {
		I = E
		goto h
	}
	goto N
P:
	aE = ay + H*10
	ct = *(*int64)(unsafe.Add(a, uint32(aE)))
	cu = *(*int64)(unsafe.Add(a, uint32(k)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+8)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ct^cu|base.I64_extend_i32_u(bP^bQ)&65535 == 0 {
		I = G
		goto h
	}
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(J)
	if aI == J {
		goto aj
	}
ak:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cv = *(*int64)(unsafe.Add(a, uint32(b)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.I64_extend_i32_u(bR^bS)&65535|(cv^cw) == 0 {
		goto a
	}
	goto T
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = 0
	goto ak
U:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bT)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bU)
	aK = z
	aL = A
	goto V
X:
	a6 = 0
	goto ah
Y:
	p = aQ
	goto Z
aa:
	aW = int32(1) << (uint(aV) % 32)
	goto ab
ac:
	aY = aX + L*10
	cA = *(*int64)(unsafe.Add(a, uint32(aY)))
	cB = *(*int64)(unsafe.Add(a, uint32(o)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+8)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if cA^cB|base.I64_extend_i32_u(b4^b5)&65535 == 0 {
		R = N
		goto j
	}
	goto ad
af:
	a3 = aX + Q*10
	cC = *(*int64)(unsafe.Add(a, uint32(a3)))
	cD = *(*int64)(unsafe.Add(a, uint32(o)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+8)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if cC^cD|base.I64_extend_i32_u(b6^b7)&65535 == 0 {
		R = P
		goto j
	}
	goto ag
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+3)) = a7
	*(*int32)(unsafe.Add(a, uint32(aO))) = a7
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cE = *(*int64)(unsafe.Add(a, uint32(b)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.I64_extend_i32_u(b8^b9)&65535|(cE^cF) == 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, ar, B, as, j, q, at, au, O, av, g, k, P, Q, aw int32
	var ax, ay, az, d, C, aA, aB, R, l, f, r, s, S, aC, T, aD int32
	var aE, aF, aG, aH, aI, aJ, t, D, aK, h, n, aL, U, u, V, v int32
	var E, F, aM, W, X, aN, aO, aP, Y, aQ, aR, G, aS, Z, aa, aT int32
	var i, w, H, ab, x, o, ac, I, J, ad, ae, af, K, L, ag, ah int32
	var y, aU, ai, N, aj, aV, z, aW, aX, ak, al, aY, aZ, am, a0, an int32
	var a1, A, a2, e, a3, a4, ao, a5, a6, a7, a8, ap int32
	var a9, p, ba, bb int64
	aq = m.G0
	c = aq - 80
	m.G0 = c
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if a9<<32 != -523986010112 {
		goto j
	}
	ap = 1
k:
	m.G0 = c + 80
	m.StepsLeft = b
	return ap
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B | 4
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 56
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	m.StepsLeft = b - 1
	at = Fn6585(m, B, l1, j)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto l
	}
	ao = j
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	ap = ao
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	O = c + 32
	m.StepsLeft = b - 1
	av = Fn6586(m, B, O, c+23)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		e = j
		goto b
	}
	g = l3 + 52
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if k != 0 {
		e = k
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if p&-4294967296 != -489626271744 {
		goto o
	}
	C = base.I32_wrap_i64(p)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aA&16 == 0 {
		goto p
	}
	l = C
q:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 <= r {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+160))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = aZ + am
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = a0 - am
	e = 0
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	ao = e
	goto m
s:
	an = 0
	a1 = m.G0
	A = a1 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	m.StepsLeft = b - 1
	a2 = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = a2
	base.Wasm_trap_unreachable()
	for {
	}
o:
	P = 0
	if 18446743528248705024 <= uint64(p) {
		goto t
	}
	Q = P
u:
	switch Q {
	case 0, 2:
		d = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8493787
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 69, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6587(m, c+40)
	a = m.M
	b = m.StepsLeft
	e = P
	goto b
x:
	d = 8477382
	goto a
y:
	d = 8534366
	goto a
z:
	aw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto a
A:
	d = 8411591
	goto a
C:
	d = 8479425
	goto a
B:
	d = 8493787
	goto a
v:
	d = 8480040
	goto a
w:
	d = 8529440
	goto a
t:
	Q = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto u
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	R = Fn5955(m, C, aB)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		e = k
		goto b
	}
	l = R
	goto q
r:
	s = r << 1
	m.StepsLeft = b - 1
	S = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto D
	}
	h = r
	n = S
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U&64 != 0 {
		goto F
	}
	u = aL
G:
	if U&1024 == 0 {
		goto H
	}
	if u != 0 {
		goto I
	}
	v = 1
J:
	if uint32(h) <= 15 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn316(m, v, h, n, h)
	a = m.M
	b = m.StepsLeft
c:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if X == aN {
		goto L
	}
	Y = X
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ+Y<<2))) = n
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	G = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = G
	if G == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aS+G<<2-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if aa == aT {
		goto N
	}
	ai = aa
O:
	N = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = N
	if N != 0 {
		goto P
	}
	aj = 0
	aV = m.G0
	z = aV - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+112))
	T = 0
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+968))
	if aG != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, aC+832)
	a = m.M
	b = m.StepsLeft
	switch T {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if D == 0 {
		e = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aK
	n = D
	goto E
g:
	goto T
d:
	D = 0
	goto g
e:
	if t != 0 {
		D = t
		goto g
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
Q:
	m.StepsLeft = b - 1
	aJ = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto e
S:
	m.StepsLeft = b - 1
	aI = Fn1064(m, T, s)
	a = m.M
	b = m.StepsLeft
	t = aI
	goto e
R:
	m.StepsLeft = b - 1
	aH = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	t = aH
	goto e
F:
	u = l + 8
	goto G
H:
	V = h << 1
	if V == 0 {
		goto c
	}
	base.MemoryCopy(m, n, u, V)
	goto c
I:
	v = u
	goto J
K:
	if h == 0 {
		goto c
	}
	E = v
	F = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aM)
	W = E + 1
	if uint32(W) < uint32(v+h) {
		E = W
		F = F + 2
		goto U
	}
	goto c
P:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = aX + N<<3
	if Z != 0 {
		goto V
	}
	al = 2
W:
	*(*int32)(unsafe.Add(a, uint32(ak-4))) = al
	*(*int32)(unsafe.Add(a, uint32(ak-8))) = r
	m.StepsLeft = b - 1
	aY = Fn6586(m, c+40, O, c+23)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto n
	}
	e = k
	goto b
X:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto b
L:
	m.StepsLeft = b - 1
	aO = Fn7479(m, l3+4)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Y = aP
	goto M
N:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == l3+64 {
		x = 16
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		x = 1
		goto h
	}
	if 134217727 < uint32(w) {
		goto Y
	}
	H = 1
	ab = w << 4
	x = w<<(uint(H)%32) | base.B2i32(7 < uint32(H<<(uint(0-base.I32_clz(ab-H))%32)-ab))
h:
	m.StepsLeft = b - 1
	o = Fn1061(m, x<<3)
	a = m.M
	b = m.StepsLeft
	if l3+64 == i {
		goto Z
	}
	if o == 0 {
		goto aa
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	y = 1
f:
	if y == 0 {
		e = k
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	ai = aU
	goto O
Y:
	y = 0
	goto f
Z:
	if o == 0 {
		goto ad
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac == 0 {
		goto i
	}
	I = o
	J = i
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ba
	ad = 8
	ae = J + ad
	if uint32(ae) < uint32(i+ac<<3) {
		I = I + ad
		J = ae
		goto ae
	}
	goto i
ad:
	y = 0
	goto f
aa:
	y = 0
	goto f
ab:
	K = o
	L = i
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bb
	ag = 8
	ah = L + ag
	if uint32(ah) < uint32(i+af<<3) {
		K = K + ag
		L = ah
		goto af
	}
	goto ac
V:
	al = Z
	goto W
}
func Fn7762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cF, c, cG, cH, cI, a1, cJ, a2, a3, a4, cK, cL, cM, a5, a6, l int32
	var h, i, a7, a8, ah, a9, ba, bb, bc, bd, cN, be, bf, cO, bg, cP int32
	var ai, aj, d, cQ, cR, cS, bh, cT, u, v, ak, bi, al, cU, w, am int32
	var x, an, cV, y, bj, cW, bk, cX, ao, z, bl, A, B, bm, bn, ap int32
	var cY, C, bo, cZ, bp, c0, aq, ar, c1, D, E, bq, br, bs, c2, bt int32
	var as, at, n, c3, bu, au, c4, bv, bw, bx, F, j, by, bz, av, bA int32
	var bB, bC, bD, bE, c5, bF, bG, c6, bH, c7, aw, ax, c8, c9, da, bI int32
	var db, G, H, ay, bJ, az, dc, I, aA, J, aB, dd, K, bK, de, bL int32
	var df, aC, L, bM, N, O, bN, bO, aD, dg, P, bP, dh, bQ, di, aE int32
	var aF, dj, Q, R, bR, bS, bT, dk, bU, aG, aH, o, dl, bV, aI, dm int32
	var bW, bX, S, dn, bY, do, p, dp, e, dq, bZ, q, b0, b1, b2, dr int32
	var b3, b4, T, r, b5, s, U, ds, aJ, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, f, b6, k, b7, dD, dE, b8, aK, aL, aM, b9, dF, dG int32
	var dH, dI, dJ, dK, dL, ca, dM, cb, dN, V, W, aN, cc, aO, dO, X int32
	var aP, Y, aQ, dP, Z, cd, dQ, ce, dR, aR, aa, cf, ab, ac, cg, ch int32
	var aS, dS, ad, ci, dT, cj, dU, aT, aU, dV, ae, af, ck, cl, cm, dW int32
	var cn, aV, aW, t, dX, co, aX, dY, cp, cq, aY, dZ, cr, d0, g, d1 int32
	var d2, cs, aZ, d3, d4, ct, d5, ag, d6 int32
	var d7, cu, cv, cw, cx, cy, d8, d9, ea, eb, ec, ed, ee, ef, cz, cA int64
	var eg, eh, cB, cC, cD, a0, cE, ei, ej, ek, el int64
	cF = m.G0
	c = cF - 208
	m.G0 = c
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int64)(unsafe.Add(a, uint32(cG-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(d7)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cH
	m.StepsLeft = b - 1
	cI = Fn10925(m, l0, c+204, 7, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		aZ = 0
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cu = *(*int64)(unsafe.Add(a, uint32(a1+32)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | a2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	a4 = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cJ
	cv = *(*int64)(unsafe.Add(a, uint32(a1+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cM
	cw = -489626271744
	if cv&-4294967296 == -523986010112 {
		goto x
	}
	cx = cv&4294967295 | cw
y:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cx
	a5 = base.I32_wrap_i64(cu)
	cy = cu & -4294967296
	if cy == -523986010112 {
		goto z
	}
	a6 = a5 & 3
A:
	switch a6 - 1 {
	case 0:
		goto B
	case 1:
		l = 8492390
		h = a2
		goto q
	case 2:
		goto C
	default:
	}
	l = 8408969
	h = 5
q:
	i = 0
	if uint32(h) <= 2 {
		goto D
	}
	if uint32(h) < 1073741823 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cN + be
	bf = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bf)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cO - be
	aj = bf
E:
	if aj == 0 {
		g = i
		goto a
	}
	d = c + 40
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[8])))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+1740))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bh == cT {
		goto F
	}
	bu = bh
G:
	au = bu + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	if au == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = 4
	bw = c4 + au<<(uint(bv)%32)
	*(*int32)(unsafe.Add(a, uint32(bw-8))) = cS
	*(*int64)(unsafe.Add(a, uint32(bw-16))) = base.I64_extend_i32_u(aj) | -489626271744
	bx = base.B2i32(a5&bv == 0) | base.B2i32(cy == -523986010112)
	if bx != 0 {
		goto H
	}
	F = 8468080
I:
	if bx != 0 {
		goto J
	}
	j = 4
K:
	if uint32(j) <= 2 {
		goto L
	}
	if uint32(j) < 1073741823 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c5 + bF
	bG = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bG)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c6 - bF
	ax = bG
M:
	if ax == 0 {
		g = i
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+1308))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	db = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bI == db {
		goto N
	}
	bV = bI
O:
	aI = bV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aI
	if aI == 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = dm + aI<<4
	*(*int32)(unsafe.Add(a, uint32(bW-8))) = da
	*(*int64)(unsafe.Add(a, uint32(bW-16))) = base.I64_extend_i32_u(ax) | -489626271744
	bX = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cz = *(*int64)(unsafe.Add(a, uint32(bX+24)))
	if cz&-4294967296 != -523986010112 {
		goto P
	}
	S = 0
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[8])))
	do = *(*int32)(unsafe.Add(a, uint32(bY)+316))
	if S == do {
		goto R
	}
	if S == 0 {
		g = i
		goto a
	}
	ca = bY
	cE = base.I64_extend_i32_u(S) | -489626271744
S:
	dM = *(*int32)(unsafe.Add(a, uint32(ca)+1304))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cb == dN {
		goto T
	}
	co = cb
U:
	aX = co + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	if aX == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cp = dY + aX<<4
	cq = 8
	*(*int32)(unsafe.Add(a, uint32(cp-cq))) = dM
	*(*int64)(unsafe.Add(a, uint32(cp-16))) = cE
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
	dZ = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	cr = Fn5438(m, l0, d, c+cq)
	a = m.M
	b = m.StepsLeft
	if cr == aY {
		g = aY
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d0-16))) = base.I64_extend_i32_u(cr) | -498216206336
	g = 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cs == a4 {
		aZ = g
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	aZ = g
p:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	m.G0 = c + 208
	m.StepsLeft = b
	return aZ
i:
	ct = 0
	d5 = m.G0
	ag = d5 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	m.StepsLeft = b - 1
	d6 = Fn10873(m, 8584077, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = d6
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cx = cw
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8601185
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l = 8401855
	h = 6
	goto q
z:
	a6 = 2
	goto A
j:
	aj = ai
	goto E
b:
	m.StepsLeft = b - 1
	cP = Fn5977(m, l0, l, h, i)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto j
V:
	bg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[43])))
	if bg != 0 {
		ai = bg
		goto j
	}
	goto b
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h == 0 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[44])))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h == 1 {
		goto W
	}
	if base.I32_extend8_s(ah) < 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[45]))))
	if a9 == 255 {
		goto b
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if ba < 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[45]))))
	if bb == 255 {
		goto b
	}
	bc = a8 + a9<<8 + bb<<2
X:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == 0 {
		goto b
	}
	ai = bd
	goto j
W:
	bc = a8 + ah<<2 + 16384
	goto X
F:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == c+64 {
		goto Y
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto Z
	}
	if uint32(v) <= 67108863 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al&1 != 0 {
		goto ab
	}
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+74)) = uint8(cU)
	n = 0
f:
	if n == 0 {
		g = i
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = c3
	goto G
k:
	am = w << 4
	m.StepsLeft = b - 1
	x = Fn1061(m, am)
	a = m.M
	b = m.StepsLeft
	if c+64 == u {
		goto ac
	}
	if x == 0 {
		goto ad
	}
	aq = u
	ar = x
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c1 == 0 {
		goto af
	}
	D = ar
	E = aq
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = eb
	bq = 16
	br = E + bq
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(br) < uint32(bs+c2<<4) {
		D = D + bq
		E = br
		goto ag
	}
	bt = bs
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	as = ar
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	at = 1
s:
	n = at
	goto f
Y:
	w = 16
	goto k
Z:
	w = 1
	goto k
aa:
	ak = 1
	bi = v << 5
	w = v<<(uint(ak)%32) | base.B2i32(15 < uint32(ak<<(uint(0-base.I32_clz(bi-ak))%32)-bi))
	goto k
ab:
	m.StepsLeft = b - 1
	Fn6732(m, al&-2)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto f
ac:
	if x == 0 {
		goto ai
	}
	ao = u
	z = x
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl == 0 {
		as = z
		goto r
	}
	A = z
	B = ao
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(A))) = d9
	bm = 16
	bn = B + bm
	if uint32(bn) < uint32(ao+bl<<4) {
		A = A + bm
		B = bn
		goto ak
	}
	as = z
	goto r
ai:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an&1 == 0 {
		goto al
	}
	y = 0
	bj = an & -2
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	m.StepsLeft = b - 1
	bk = Fn5610(m, cW, y, am, y, bj)
	a = m.M
	b = m.StepsLeft
	if bk == y {
		at = y
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = cX
	z = bk
	goto aj
al:
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+73)) = uint8(cV)
	n = 0
	goto f
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&1 == 0 {
		goto am
	}
	C = 0
	bo = ap & -2
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	m.StepsLeft = b - 1
	bp = Fn5610(m, cZ, C, am, C, bo)
	a = m.M
	b = m.StepsLeft
	if bp == C {
		at = C
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = c0
	ar = bp
	goto ae
am:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(cY)
	n = 0
	goto f
af:
	bt = aq
	goto ah
H:
	F = 8431056
	goto I
J:
	j = 6
	goto K
l:
	ax = aw
	goto M
c:
	m.StepsLeft = b - 1
	c7 = Fn5977(m, l0, F, j, 0)
	a = m.M
	b = m.StepsLeft
	aw = c7
	goto l
an:
	bH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	if bH != 0 {
		aw = bH
		goto l
	}
	goto c
L:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto an
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if j == 1 {
		goto ao
	}
	if base.I32_extend8_s(av) < 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[45]))))
	if bA == 255 {
		goto c
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if bB < 0 {
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[45]))))
	if bC == 255 {
		goto c
	}
	bD = bz + bA<<8 + bC<<2
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == 0 {
		goto c
	}
	aw = bE
	goto l
ao:
	bD = bz + av<<2 + 16384
	goto ap
N:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == c+64 {
		goto aq
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto ar
	}
	if uint32(H) <= 67108863 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&1 != 0 {
		goto at
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+74)) = uint8(dc)
	o = 0
g:
	if o == 0 {
		g = i
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bV = dl
	goto O
m:
	aA = I << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if c+64 == G {
		goto au
	}
	if J == 0 {
		goto av
	}
	aE = G
	aF = J
aw:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj == 0 {
		goto ax
	}
	Q = aF
	R = aE
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ef
	bR = 16
	bS = R + bR
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bS) < uint32(bT+dk<<4) {
		Q = Q + bR
		R = bS
		goto ay
	}
	bU = bT
az:
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	aG = aF
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = 1
u:
	o = aH
	goto g
aq:
	I = 16
	goto m
ar:
	I = 1
	goto m
as:
	ay = 1
	bJ = H << 5
	I = H<<(uint(ay)%32) | base.B2i32(15 < uint32(ay<<(uint(0-base.I32_clz(bJ-ay))%32)-bJ))
	goto m
at:
	m.StepsLeft = b - 1
	Fn6732(m, az&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto g
au:
	if J == 0 {
		goto aA
	}
	aC = G
	L = J
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM == 0 {
		aG = L
		goto t
	}
	N = L
	O = aC
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ed
	bN = 16
	bO = O + bN
	if uint32(bO) < uint32(aC+bM<<4) {
		N = N + bN
		O = bO
		goto aC
	}
	aG = L
	goto t
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&1 == 0 {
		goto aD
	}
	K = 0
	bK = aB & -2
	de = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	m.StepsLeft = b - 1
	bL = Fn5610(m, de, K, aA, K, bK)
	a = m.M
	b = m.StepsLeft
	if bL == K {
		aH = K
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = df
	L = bL
	goto aB
aD:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+73)) = uint8(dd)
	o = 0
	goto g
av:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&1 == 0 {
		goto aE
	}
	P = 0
	bP = aD & -2
	dh = *(*int32)(unsafe.Add(a, uint32(bP)+112))
	m.StepsLeft = b - 1
	bQ = Fn5610(m, dh, P, aA, P, bP)
	a = m.M
	b = m.StepsLeft
	if bQ == P {
		aH = P
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = di
	aF = bQ
	goto aw
aE:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+73)) = uint8(dg)
	o = 0
	goto g
ax:
	bU = aE
	goto az
P:
	S = base.I32_wrap_i64(cz)
	goto Q
R:
	cA = *(*int64)(unsafe.Add(a, uint32(bX+16)))
	if cA&-4294967296 != -523986010112 {
		goto aF
	}
	p = 0
aG:
	dp = m.G0
	e = dp - 80
	m.G0 = e
	dq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if bZ&64 != 0 {
		goto aH
	}
	q = dq
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bZ&1024 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b0
	if q != 0 {
		goto aK
	}
	b2 = 2
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = b2
	eh = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eh
	m.StepsLeft = b - 1
	Fn7590(m, e+52, e+24)
	a = m.M
	b = m.StepsLeft
aM:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if dr == 0 {
		goto aN
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+60)))
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(b3)
	cB = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cB
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cB
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(b3)
	m.StepsLeft = b - 1
	b4 = Fn7591(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 80
	if b4 == 0 {
		g = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cC = base.I64_extend_i32_u(b4) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	r = 1
	b5 = T + 24
	cD = *(*int64)(unsafe.Add(a, uint32(b5)))
	if uint64(cD) < 18446743571198377984 {
		goto e
	}
	s = base.I32_wrap_i64(cD)
	U = s & -1048576
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	if ds != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+32))
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	if dt == 0 {
		goto e
	}
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(du)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto e
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if dv == 1 {
		goto aO
	}
aP:
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dA, s, dC)
	a = m.M
	b = m.StepsLeft
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = a0
	if uint64(a0) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a0)&-1048576)))
	if f == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if b6 != T {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(r) < uint32(k) {
		goto aQ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+196))
	b8 = dE + k
	if uint32(b8) < uint32(r) {
		goto n
	}
	aK = 2
	aL = b8
aR:
	if uint32(r) < uint32(k) {
		goto aS
	}
	aM = k
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aM
	if uint32(aK) < uint32(aL) {
		goto aU
	}
	b9 = aK
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = b9 - aM
aW:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[8])))
	ca = dL
	cE = cC
	goto S
aF:
	p = base.I32_wrap_i64(cA)
	goto aG
aH:
	q = p + 8
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b0
	if q != 0 {
		goto aX
	}
	b1 = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = b1
	eg = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eg
	m.StepsLeft = b - 1
	Fn5128(m, e+52, e+32)
	a = m.M
	b = m.StepsLeft
	goto aM
aX:
	b1 = q
	goto aY
aK:
	b2 = q
	goto aL
aN:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy+172)))
	if dx != dz {
		goto e
	}
	goto aP
aZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aW
n:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dF != 1 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T&-1048576)))
	if dG != 0 {
		goto d
	}
	if b6 != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = T
	dI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dI) < uint32(dJ) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aQ:
	b7 = 2
	if uint32(b7) < uint32(k) {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aK = b7
	aL = dD + k
	goto aR
aS:
	aM = r
	goto aT
aU:
	b9 = aL
	goto aV
a0:
	m.StepsLeft = b - 1
	dH = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		goto aZ
	}
	goto a1
T:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V == c+64 {
		goto a2
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
		goto a3
	}
	if uint32(W) <= 67108863 {
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&1 != 0 {
		goto a5
	}
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+74)) = uint8(dO)
	t = 0
h:
	if t == 0 {
		g = 0
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	co = dX
	goto U
o:
	aP = X << 4
	m.StepsLeft = b - 1
	Y = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	if c+64 == V {
		goto a6
	}
	if Y == 0 {
		goto a7
	}
	aT = V
	aU = Y
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dV == 0 {
		goto a9
	}
	ae = aU
	af = aT
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = el
	ck = 16
	cl = af + ck
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cl) < uint32(cm+dW<<4) {
		ae = ae + ck
		af = cl
		goto ba
	}
	cn = cm
bb:
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	aV = aU
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	aW = 1
w:
	t = aW
	goto h
a2:
	X = 16
	goto o
a3:
	X = 1
	goto o
a4:
	aN = 1
	cc = W << 5
	X = W<<(uint(aN)%32) | base.B2i32(15 < uint32(aN<<(uint(0-base.I32_clz(cc-aN))%32)-cc))
	goto o
a5:
	m.StepsLeft = b - 1
	Fn6732(m, aO&-2)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto h
a6:
	if Y == 0 {
		goto bc
	}
	aR = V
	aa = Y
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf == 0 {
		aV = aa
		goto v
	}
	ab = aa
	ac = aR
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = ej
	cg = 16
	ch = ac + cg
	if uint32(ch) < uint32(aR+cf<<4) {
		ab = ab + cg
		ac = ch
		goto be
	}
	aV = aa
	goto v
bc:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&1 == 0 {
		goto bf
	}
	Z = 0
	cd = aQ & -2
	dQ = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	m.StepsLeft = b - 1
	ce = Fn5610(m, dQ, Z, aP, Z, cd)
	a = m.M
	b = m.StepsLeft
	if ce == Z {
		aW = Z
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = dR
	aa = ce
	goto bd
bf:
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+73)) = uint8(dP)
	t = 0
	goto h
a7:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&1 == 0 {
		goto bg
	}
	ad = 0
	ci = aS & -2
	dT = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	m.StepsLeft = b - 1
	cj = Fn5610(m, dT, ad, aP, ad, ci)
	a = m.M
	b = m.StepsLeft
	if cj == ad {
		aW = ad
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = dU
	aU = cj
	goto a8
bg:
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(dS)
	t = 0
	goto h
a9:
	cn = aT
	goto bb
}
func Fn8248(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, bh, as, at, bi, bj, bk, bl, bm, W, au, av, bn, X, E int32
	var aw, ax, bo, bp, bq, br, bs, bt, ay, bu, bv, bw, bx, by, bz, bA int32
	var bB, Y, Z, aa, ab, ac, bC, n, F, r, bD, az, bE, aA, ad, aB int32
	var aC, e, aD, bF, f, G, s, t, ae, bG, af, bH, y, bI, ag, aE int32
	var bJ, bK, bL, aF, aG, aH, aI, ah, aJ, aK, bM, bN, aL, aM, bO, bP int32
	var bQ, bR, bS, aN, bT, o, p, H, I, J, K, L, N, bU, bV, aO int32
	var ai, d, aP, k, u, z, aj, O, bW, A, aQ, ak, bX, l, B, aR int32
	var P, aS, aT, aU, C, al, Q, aV, aW, am, aX, v, aY, w, bY, an int32
	var R, S, aZ, T, ao, a0, a1, a2, a3, q, x, a4, bZ, a5, a6, D int32
	var b0, b1, b2, b3, a7, U, ap, V, a8, a9, g, ba, b4, b5, aq, ar int32
	var b6, b7, bb int32
	var bc, b8, bd, be, bf, h, bg, i int64
	j = m.G0
	b = j + -64
	m.G0 = b
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh == 0 {
		goto s
	}
	as = j + -56
	m.StepsLeft = c - 1
	Fn8317(m, as, l1)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if at == 0 {
		goto t
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = at
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto b
u:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aM
	goto b
v:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ay
	goto b
w:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ax
	goto b
t:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bl)
	bm = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = W + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(au) <= uint32(av) {
		goto x
	}
y:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 796
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	aw = j + -56
	m.StepsLeft = c - 1
	Fn8318(m, aw, l1)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax != 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn8319(m, aw, l1, 1)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay != 0 {
		goto v
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = n + 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(r) < uint32(F) {
		o = r
		p = n
		H = Y
		I = Z
		J = aa
		K = ab
		L = ac
		N = F
		goto g
	}
	if uint32(r) <= uint32(n) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = bD + n<<1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bE != 91 {
		o = r
		p = n
		H = Y
		I = Z
		J = aa
		K = ab
		L = ac
		N = F
		goto g
	}
	aA = r
	ad = az + 2
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = aA - 1
	if aB != n {
		goto B
	}
C:
	e = j + -56
	aD = 0
	bF = m.G0
	f = bF - 16
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = G + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) <= uint32(t) {
		goto D
	}
E:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3345779523584
h:
	m.G0 = f + 16
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM != 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = bT
	p = aN
	H = bS
	I = bR
	J = bQ
	K = bP
	L = bO
	N = aN + 1
g:
	if uint32(o) < uint32(N) {
		aq = o
		ar = p
		goto k
	}
	if uint32(o) <= uint32(p) {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU+p<<1))))
	if bV != 91 {
		aq = o
		ar = p
		goto k
	}
	aO = j + -56
	ai = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aP+1) <= uint32(d) {
		goto F
	}
	bg = h
G:
	g = 0
	i = bg
a:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(aO))) = i
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ba != 0 {
		goto H
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = b4
	ar = b5
k:
	if aq != ar {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bb
	goto b
x:
	if uint32(av) <= uint32(W) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bn+W<<1))))
	if X == 32 {
		E = as
		goto i
	}
	if X == 84 {
		E = j + -55
		goto i
	}
	if X != 116 {
		E = j + -53
		goto i
	}
	E = j + -54
i:
	if E-(j+-56) != 3 {
		goto z
	}
	goto y
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if aC == 61 {
		o = r
		p = n
		H = Y
		I = Z
		J = aa
		K = ab
		L = ac
		N = F
		goto g
	}
	if aC != 93 {
		aA = aB
		ad = ad + 2
		goto A
	}
	goto C
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	af = G + 2
	if uint32(t) < uint32(af) {
		y = s
		goto l
	}
	if uint32(t) <= uint32(s) {
		goto e
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae+s<<1))))
	if bH != 33 {
		y = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	y = af
l:
	if uint32(t) < uint32(y+1) {
		goto m
	}
	if uint32(t) <= uint32(y) {
		goto e
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ae+y<<1))))
	switch bI - 43 {
	case 0:
		ag = f
		goto n
	default:
	case 2:
		goto K
	}
	ag = f + 2
n:
	if ag-f == 2 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn8251(m, f, l1)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aE != 0 {
		aL = aE
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = bJ
	aH = bK
	bd = 0
	aI = bL
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = ah + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aJ) <= uint32(aK) {
		goto M
	}
N:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(e))) = be
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 3350074490880
	goto h
D:
	if uint32(t) <= uint32(G) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(ae+G<<1))))
	if bG == 91 {
		goto J
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	goto h
m:
	m.StepsLeft = c - 1
	Fn8252(m, f, l1)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aF != 0 {
		aL = aF
		goto o
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(f)))
	aG = aD
	aH = aD
	bd = b8
	aI = 0
	goto L
K:
	ag = f + 1
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	goto h
M:
	if uint32(aK) <= uint32(ah) {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM+ah<<1))))
	if bN == 93 {
		goto O
	}
	goto N
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = aP
	z = ai
	aj = ai
	O = ai
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(u) < uint32(d) {
		goto Q
	}
	goto c
R:
	bg = base.I64_extend_i32_u(a9) | base.I64_extend_i32_u(a8)<<32
	goto G
p:
	goto R
j:
	if uint32(q+2) <= uint32(d) {
		u = x
		z = U
		aj = ap
		O = V
		goto P
	}
	a8 = U
	a9 = V
	goto p
S:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(k+u<<1))))
	if bW != 91 {
		a8 = z
		a9 = O
		goto p
	}
	if uint32(d) <= uint32(u) {
		goto T
	}
	A = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aQ = 0
	ak = u + 2
	if uint32(d) < uint32(ak) {
		l = A
		B = aQ
		goto q
	}
	if uint32(d) <= uint32(A) {
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(k+A<<1))))
	if bX != 33 {
		l = A
		B = aQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	l = ak
	B = 1
q:
	aR = 790
	P = l + 1
	if uint32(d) < uint32(P) {
		g = aR
		i = h
		goto a
	}
	if uint32(d) <= uint32(l) {
		goto c
	}
	aS = l << 1
	aT = k + aS
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if base.B2i32(aU != 95)&base.B2i32(25 < uint32((aU-97)&65535)) != 0 {
		g = aR
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	if uint32(d) < uint32(l+2) {
		v = P
		goto r
	}
	C = P
	al = aS + (k + 2)
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) <= uint32(C) {
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	aV = 65535
	aW = 0
	if base.B2i32(base.B2i32(uint32((Q-97)&aV) < 26)|base.B2i32(uint32((Q-48)&aV) < 10)|base.B2i32(Q == 95) == aW)&base.B2i32(Q != 45) == aW {
		goto V
	}
	v = C
r:
	aY = 794
	w = v + 1
	if uint32(d) < uint32(w) {
		g = aY
		i = h
		goto a
	}
	if uint32(d) <= uint32(v) {
		goto c
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(k+v<<1))))
	if bY != 61 {
		g = aY
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	an = 791
	if uint32(d) <= uint32(w) {
		g = an
		i = h
		goto a
	}
	R = v - l
	S = w
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = d - S
	T = 0
	ao = k + S<<1
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	a1 = 65535
	if base.B2i32(10 <= uint32((a0-48)&a1))&base.B2i32(25 < uint32((a0&-33-65)&a1)) != 0 {
		goto Y
	}
	a2 = T + 1
	if aZ != a2 {
		T = a2
		ao = ao + 2
		goto X
	}
	a3 = aZ
	q = d
Z:
	if a3 == 0 {
		g = an
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	x = q + 1
	if uint32(d) < uint32(x) {
		goto aa
	}
	if uint32(d) <= uint32(q) {
		goto c
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k+q<<1))))
	if a4 != 45 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	if uint32(x) < uint32(d) {
		S = x
		goto W
	}
	g = an
	i = h
	goto a
T:
	g = 792
	i = h
	goto a
V:
	am = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	aX = 2
	if uint32(C+aX) <= uint32(d) {
		C = am
		al = al + aX
		goto U
	}
	v = am
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	bZ = base.B2i32(R == -1)
	a5 = d - l
	if base.B2i32(bZ == 0)&base.B2i32(uint32(a5) < uint32(R)) != 0 {
		goto S
	}
	if R == -1 {
		goto ad
	}
	a6 = R
ae:
	if a6 != 4 {
		goto d
	}
	if k != 0 {
		goto af
	}
	D = 2
ag:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if b0 != 117 {
		goto d
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if b1 != 45 {
		goto d
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if b2 != 99 {
		goto d
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if b3 != 97 {
		goto d
	}
	if z == 0 {
		goto ah
	}
	a7 = 0
	if (B|aj)&1 == a7 {
		U = z
		ap = a7
		V = O
		goto j
	}
ai:
	g = 795
	i = h
	goto a
Y:
	a3 = T
	q = S + T
	goto Z
aa:
	g = 793
	i = h
	goto a
ab:
	if a4 == 93 {
		goto ac
	}
	g = 793
	i = h
	goto a
d:
	if B == 0 {
		U = z
		ap = aj
		V = O
		goto j
	}
	goto ai
ad:
	a6 = a5
	goto ae
af:
	D = aT
	goto ag
ah:
	U = q - w
	ap = B
	V = w
	goto j
H:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ba
	goto b
I:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 783
	goto b
}
func Fn8261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, cf, e, cg, s, v, U, g, ch, aO, ci, aP, aQ, cj, n, V int32
	var ao, ap, aR, ck, aS, aT, aU, cl, aV, aW, aq, cm, w, ar, aX, aY int32
	var cn, aZ, a0, a1, co, a2, a3, a4, o, a5, cp, cq, cr, W, as, X int32
	var a6, cs, Y, a7, f, a8, ct, h, Z, x, y, at, cu, au, cv, G int32
	var cw, av, a9, cx, cy, cz, ba, bb, bc, bd, aw, be, bf, cA, cB, bg int32
	var bh, cC, cD, cE, cF, bi, cG, cH, ax, bj, H, I, bk, bl, bm, bn int32
	var bo, cI, cJ, bp, ay, c, bq, p, z, J, az, aa, cK, K, br, aA int32
	var cL, q, L, bs, ab, bt, bu, A, ac, bv, bw, aB, B, bx, C, cM int32
	var aC, ad, ae, by, N, bz, bA, bB, bC, t, D, bD, cN, bE, bF, O int32
	var cO, cP, cQ, cR, bG, af, aD, ag, bH, bI, i, bJ, cS, cT, P, ah int32
	var aE, cU, bK, bL, bM, bN, r, aF, bO, aG, bP, aH, bQ, aI, bR, aJ int32
	var bS, aK, bT, aL, bU, cV, aM, cW, bV, ai, bW, bX, l, cX, d, bY int32
	var cY, E, Q, F, bZ, cZ, aj, b0, b1, c0, b2, c1, R, S, ak, c2 int32
	var c3, b3, al, b4, c4, b5, b6, b7 int32
	var b8, b9, c5, ca, cb, cc, j, cd, k, c6, T, am, u, ce, c7, c8 int64
	var c9, aN int64
	an = 0
	b8 = 0
	cf = m.G0
	e = cf - 112
	m.G0 = e
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cg == an {
		goto E
	}
	s = e + 8
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = v + 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(U) {
		goto i
	}
	if uint32(g) <= uint32(v) {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = ch + v
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ci != 45 {
		goto i
	}
	aP = g - v
	if uint32(aP) <= uint32(g) {
		goto F
	}
	aQ = 0
G:
	if aQ == 1 {
		goto j
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if cj != 45 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	n = v + 4
	V = U
H:
	ao = 767
	if uint32(g) < uint32(n) {
		o = ao
		goto b
	}
	if uint32(g) <= uint32(V) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = ap + V
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = ck - 48
	if 9 < uint32(aS&255) {
		o = ao
		goto b
	}
	aT = g - V
	if uint32(aT) <= uint32(g) {
		goto I
	}
	aU = 0
J:
	if aU == 1 {
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	aV = cl - 48
	if 9 < uint32(aV&255) {
		o = ao
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	aW = aV + aS*10
	if 12 <= uint32((aW-1)&255) {
		o = 773
		goto b
	}
	aq = n + 1
	if uint32(g) < uint32(aq) {
		w = n
		goto q
	}
	if uint32(g) <= uint32(n) {
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n+ap))))
	if cm != 45 {
		w = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	w = aq
q:
	ar = 768
	aX = w + 2
	if uint32(g) < uint32(aX) {
		o = ar
		goto b
	}
	if uint32(g) <= uint32(w) {
		goto e
	}
	aY = w + ap
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = cn - 48
	if 9 < uint32(aZ&255) {
		o = ar
		goto b
	}
	a0 = g - w
	if uint32(a0) <= uint32(g) {
		goto K
	}
	a1 = 0
L:
	if a1 == 1 {
		goto e
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aY+1))))
	a2 = co - 48
	if 9 < uint32(a2&255) {
		o = ar
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	a3 = a2 + aZ*10
	if 31 <= uint32((a3-1)&255) {
		o = 774
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	a4 = 255
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aW & a4
	*(*int32)(unsafe.Add(a, uint32(s))) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a3 & a4
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		aM = a5
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(X) < uint32(as) {
		goto l
	}
	if uint32(X) <= uint32(W) {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a6+W))))
	if cs != 91 {
		goto l
	}
	Y = as
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != Y {
		goto P
	}
Q:
	f = e + 8
	a8 = 0
	ct = m.G0
	h = ct - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = Z + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) <= uint32(y) {
		goto R
	}
S:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(f))) = b9
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3345779523584
m:
	m.G0 = h + 16
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bh != 0 {
		aM = bh
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = bi + 1
	H = cG
	I = bi
	bk = cD
	bl = cE
	bm = cC
	bn = cF
	bo = cH
T:
	if uint32(H) < uint32(bj) {
		P = H
		ah = I
		T = b8
		goto r
	}
	if uint32(H) <= uint32(I) {
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+I))))
	if cJ != 91 {
		P = H
		ah = I
		T = b8
		goto r
	}
	bp = e + 8
	ay = 0
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bq+1) <= uint32(c) {
		goto V
	}
	cd = j
W:
	i = 0
	k = cd
a:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(bp))) = k
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bJ != 0 {
		aM = bJ
		goto k
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = cS
	ah = cT
	T = c6
r:
	if P != ah {
		goto X
	}
	am = int64(uint64(T) >> 32)
	if am == 0 {
		goto s
	}
	aE = base.I32_wrap_i64(T)
	if uint32(P) < uint32(aE) {
		goto t
	}
	cU = base.B2i32(am == 4294967295)
	bK = base.I32_wrap_i64(am)
	bL = P - aE
	if base.B2i32(cU == 0)&base.B2i32(uint32(bL) < uint32(bK)) != 0 {
		goto t
	}
	if am == 4294967295 {
		goto Y
	}
	bM = bK
Z:
	if bM != 7 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bN != 0 {
		goto aa
	}
	r = 1
ab:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((aF-65)&255) < 26 {
		goto ac
	}
	bO = aF
ad:
	if bO&255 != 105 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((aG-65)&255) < 26 {
		goto ae
	}
	bP = aG
af:
	if bP&255 != 115 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32((aH-65)&255) < 26 {
		goto ag
	}
	bQ = aH
ah:
	if bQ&255 != 111 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if uint32((aI-65)&255) < 26 {
		goto ai
	}
	bR = aI
aj:
	if bR&255 != 56 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if uint32((aJ-65)&255) < 26 {
		goto ak
	}
	bS = aJ
al:
	if bS&255 != 54 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if uint32((aK-65)&255) < 26 {
		goto am
	}
	bT = aK
an:
	if bT&255 != 48 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if uint32((aL-65)&255) < 26 {
		goto ao
	}
	bU = aL
ap:
	if bU&255 == 49 {
		goto s
	}
c:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 801
g:
	m.G0 = e + 112
	m.StepsLeft = b
	return
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	goto M
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = U
	V = v
	goto H
F:
	aQ = aP
	goto G
e:
	goto j
I:
	aU = aT
	goto J
K:
	a1 = a0
	goto L
u:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bX
	l = e + 8
	cX = m.G0
	d = cX - 208
	m.G0 = d
	m.StepsLeft = b - 1
	Fn8274(m, d+24, l1, bX)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if bY != 0 {
		goto aq
	}
	base.MemoryCopy(m, d+124, d+24, int32(84))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+116))
	ce = *(*int64)(unsafe.Add(a, uint32(d)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(F) < uint32(Q) {
		R = E
		S = F
		ak = Q
		goto n
	}
	if uint32(F) <= uint32(E) {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+E))))
	if cZ != 91 {
		R = E
		S = F
		ak = Q
		goto n
	}
	aj = Q
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != F {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn8275(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if b1 != 0 {
		goto av
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = c8
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c0
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = b2
	S = c1
	ak = b2 + 1
n:
	if uint32(S) < uint32(ak) {
		aN = ce
		goto v
	}
	if uint32(S) <= uint32(R) {
		goto aw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+R))))
	if c3 != 91 {
		aN = ce
		goto v
	}
	m.StepsLeft = b - 1
	Fn8276(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if b3 != 0 {
		goto ax
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aN = c9
v:
	base.MemoryCopy(m, l, d+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = cY
	*(*int64)(unsafe.Add(a, uint32(l)+84)) = aN
o:
	m.G0 = d + 208
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if b4 != 0 {
		b5 = b4
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al != c4 {
		b5 = 783
		goto w
	}
	base.MemoryCopy(m, l0, l, int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto g
k:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = aM
	ai = cW
	bW = l1 + 8
	goto u
l:
	ax = 0
	bj = as
	H = X
	I = W
	bk = ax
	bl = ax
	bm = an
	bn = an
	bo = ax
	goto T
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+a6))))
	if a7 == 61 {
		goto l
	}
	if a7 != 93 {
		Y = Y + 1
		goto O
	}
	goto Q
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	au = Z + 2
	if uint32(y) < uint32(au) {
		G = x
		goto x
	}
	if uint32(y) <= uint32(x) {
		goto h
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(x+at))))
	if cv != 33 {
		G = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	G = au
x:
	if uint32(y) < uint32(G+1) {
		goto y
	}
	if uint32(y) <= uint32(G) {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G+at))))
	switch cw - 43 {
	case 0:
		av = h
		goto z
	default:
	case 2:
		goto az
	}
	av = h + 2
z:
	if av-h == 2 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn8249(m, h, l1)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 != 0 {
		bg = a9
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = cx
	bc = cy
	ca = 0
	bd = cz
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = aw + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(be) <= uint32(bf) {
		goto aB
	}
aC:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(f))) = cb
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3350074490880
	goto m
R:
	if uint32(y) <= uint32(Z) {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(at+Z))))
	if cu == 91 {
		goto ay
	}
	goto S
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(f))) = cc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bg
	goto m
y:
	m.StepsLeft = b - 1
	Fn8250(m, h, l1)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba != 0 {
		bg = ba
		goto A
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(h)))
	bb = a8
	bc = a8
	ca = c5
	bd = 0
	goto aA
az:
	av = h + 1
	goto z
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	goto m
aB:
	if uint32(bf) <= uint32(aw) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+aw))))
	if cB == 93 {
		goto aD
	}
	goto aC
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
V:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = bq
	J = ay
	az = ay
	aa = ay
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(c) {
		goto aF
	}
	goto d
aG:
	cd = base.I64_extend_i32_u(bI) | base.I64_extend_i32_u(bH)<<32
	goto W
B:
	goto aG
p:
	if uint32(t+2) <= uint32(c) {
		z = D
		J = af
		az = aD
		aa = ag
		goto aE
	}
	bH = af
	bI = ag
	goto B
aH:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(z+p))))
	if cK != 91 {
		bH = J
		bI = aa
		goto B
	}
	if uint32(c) <= uint32(z) {
		goto aI
	}
	K = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	br = 0
	aA = z + 2
	if uint32(c) < uint32(aA) {
		q = K
		L = br
		goto C
	}
	if uint32(c) <= uint32(K) {
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(K+p))))
	if cL != 33 {
		q = K
		L = br
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	q = aA
	L = 1
C:
	bs = 790
	ab = q + 1
	if uint32(c) < uint32(ab) {
		i = bs
		k = j
		goto a
	}
	if uint32(c) <= uint32(q) {
		goto d
	}
	bt = q + p
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if base.B2i32(bu != 95)&base.B2i32(25 < uint32((bu-97)&255)) != 0 {
		i = bs
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	if uint32(c) < uint32(q+2) {
		B = ab
		goto D
	}
	A = ab
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(A) {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A+p))))
	bv = 255
	bw = 0
	if base.B2i32(base.B2i32(uint32((ac-97)&bv) < 26)|base.B2i32(uint32((ac-48)&bv) < 10)|base.B2i32(ac == 95) == bw)&base.B2i32(ac != 45) == bw {
		goto aK
	}
	B = A
D:
	bx = 794
	C = B + 1
	if uint32(c) < uint32(C) {
		i = bx
		k = j
		goto a
	}
	if uint32(c) <= uint32(B) {
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(B+p))))
	if cM != 61 {
		i = bx
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	aC = 791
	if uint32(c) <= uint32(C) {
		i = aC
		k = j
		goto a
	}
	ad = B - q
	ae = C
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c - ae
	N = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(N+(ae+p)))))
	bA = 255
	if base.B2i32(10 <= uint32((bz-48)&bA))&base.B2i32(25 < uint32((bz&-33-65)&bA)) != 0 {
		goto aN
	}
	bB = N + 1
	if by != bB {
		N = bB
		goto aM
	}
	bC = by
	t = c
aO:
	if bC == 0 {
		i = aC
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	D = t + 1
	if uint32(c) < uint32(D) {
		goto aP
	}
	if uint32(c) <= uint32(t) {
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+p))))
	if bD != 45 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	if uint32(D) < uint32(c) {
		ae = D
		goto aL
	}
	i = aC
	k = j
	goto a
aI:
	i = 792
	k = j
	goto a
aK:
	aB = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	if uint32(A+2) <= uint32(c) {
		A = aB
		goto aJ
	}
	B = aB
	goto D
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	cN = base.B2i32(ad == -1)
	bE = c - q
	if base.B2i32(cN == 0)&base.B2i32(uint32(bE) < uint32(ad)) != 0 {
		goto aH
	}
	if ad == -1 {
		goto aS
	}
	bF = ad
aT:
	if bF != 4 {
		goto f
	}
	if p != 0 {
		goto aU
	}
	O = 1
aV:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cO != 117 {
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if cP != 45 {
		goto f
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if cQ != 99 {
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	if cR != 97 {
		goto f
	}
	if J == 0 {
		goto aW
	}
	bG = 0
	if (L|az)&1 == bG {
		af = J
		aD = bG
		ag = aa
		goto p
	}
aX:
	i = 795
	k = j
	goto a
aN:
	bC = N
	t = ae + N
	goto aO
aP:
	i = 793
	k = j
	goto a
aQ:
	if bD == 93 {
		goto aR
	}
	i = 793
	k = j
	goto a
f:
	if L == 0 {
		af = J
		aD = az
		ag = aa
		goto p
	}
	goto aX
aS:
	bF = bE
	goto aT
aU:
	O = bt
	goto aV
aW:
	af = t - C
	aD = L
	ag = C
	goto p
X:
	bV = 783
	ai = ah
	bW = l1 + 8
	goto u
s:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+49)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = T
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bn
	goto g
Y:
	bM = bL
	goto Z
aa:
	r = bN + aE
	goto ab
ac:
	bO = aF + 32
	goto ad
ae:
	bP = aG + 32
	goto af
ag:
	bQ = aH + 32
	goto ah
ai:
	bR = aI + 32
	goto aj
ak:
	bS = aJ + 32
	goto al
am:
	bT = aK + 32
	goto an
ao:
	bU = aL + 32
	goto ap
aw:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = bY
	goto o
ax:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = b3
	goto o
av:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = b1
	goto o
at:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bZ))))
	if b0 == 61 {
		R = E
		S = F
		ak = Q
		goto n
	}
	if b0 != 93 {
		aj = aj + 1
		goto as
	}
	goto au
w:
	if uint32(ai) < uint32(al) {
		goto aY
	}
	b6 = ai
aZ:
	*(*int32)(unsafe.Add(a, uint32(bW))) = b6
	base.MemoryFill(m, l0, int32(0), int32(96))
	if uint32(al) < uint32(ai) {
		goto a0
	}
	b7 = b5
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b7
	goto g
aY:
	b6 = al
	goto aZ
a0:
	b7 = bV
	goto a1
}
func Fn8262(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, b3, e, b4, aK, l, b5, D, aL, b6, E, am, s, b7, b8, t int32
	var an, aM, b9, aN, ca, aO, aP, aQ, cb, aR, aS, T, aT, cc, cd, ce int32
	var U, ao, V, aU, cf, W, aV, f, aW, cg, g, X, u, v, ap, ch int32
	var aq, ci, F, cj, ar, aX, ck, cl, cm, aY, aZ, a0, a1, as, a2, a3 int32
	var cn, co, a4, a5, cp, cq, cr, cs, a6, ct, cu, at, a7, G, H, a8 int32
	var a9, ba, bb, bc, cv, cw, bd, au, c, be, n, w, I, av, Y, cx int32
	var J, bf, aw, cy, o, K, bg, Z, bh, bi, x, aa, bj, bk, ax, y int32
	var bl, z, cz, ay, ab, ac, bm, L, bn, bo, bp, bq, q, A, br, cA int32
	var bs, bt, N, cB, cC, cD, cE, bu, ad, az, ae, bv, bw, h, bx, cF int32
	var cG, O, af, aA, cH, by, bz, bA, bB, p, aB, bC, aC, bD, aD, bE int32
	var aE, bF, aF, bG, aG, bH, aH, bI, cI, aI, cJ, bJ, ag, bK, bL, k int32
	var cK, d, bM, cL, B, P, C, bN, cM, ah, bO, bP, cN, bQ, cO, Q int32
	var R, ai, cP, cQ, bR, aj, bS, cR, bT, bU, bV int32
	var bW, bX, cS, bY, bZ, b0, i, b1, j, cT, S, ak, r, b2, cU, cV int64
	var cW, aJ int64
	al = 0
	bW = 0
	b3 = m.G0
	e = b3 - 112
	m.G0 = e
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b4 == al {
		goto D
	}
	aK = 8
	l = e + aK
	b5 = m.G0
	D = b5 - 16
	m.G0 = D
	m.StepsLeft = b - 1
	Fn8316(m, D+aK, l1)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aL != 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = E + 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) < uint32(am) {
		t = E
		goto n
	}
	if uint32(s) <= uint32(E) {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+E))))
	if b8 != 45 {
		t = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	t = am
n:
	an = 767
	aM = t + 2
	if uint32(s) < uint32(aM) {
		T = an
		goto g
	}
	if uint32(s) <= uint32(t) {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = b9 + t
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = ca - 48
	if 9 < uint32(aO&255) {
		T = an
		goto g
	}
	aP = s - t
	if uint32(aP) <= uint32(s) {
		goto G
	}
	aQ = 0
H:
	if aQ == 1 {
		goto o
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	aR = cb - 48
	if 9 < uint32(aR&255) {
		T = an
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	aS = aR + aO*10
	if uint32((aS-1)&255) < 12 {
		goto I
	}
	T = 773
g:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
p:
	m.G0 = D + 16
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT != 0 {
		aI = aT
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(V) < uint32(ao) {
		goto i
	}
	if uint32(V) <= uint32(U) {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aU+U))))
	if cf != 91 {
		goto i
	}
	W = ao
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != W {
		goto L
	}
M:
	f = e + 8
	aW = 0
	cg = m.G0
	g = cg - 16
	m.G0 = g
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = X + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(u) <= uint32(v) {
		goto N
	}
O:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(f))) = bX
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3345779523584
j:
	m.G0 = g + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a5 != 0 {
		aI = a5
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = a6 + 1
	G = ct
	H = a6
	a8 = cq
	a9 = cr
	ba = cp
	bb = cs
	bc = cu
P:
	if uint32(G) < uint32(a7) {
		O = G
		af = H
		S = bW
		goto q
	}
	if uint32(G) <= uint32(H) {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+H))))
	if cw != 91 {
		O = G
		af = H
		S = bW
		goto q
	}
	bd = e + 8
	au = 0
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(be+1) <= uint32(c) {
		goto R
	}
	b1 = i
S:
	h = 0
	j = b1
a:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(bd))) = j
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bx != 0 {
		aI = bx
		goto h
	}
	cT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = cF
	af = cG
	S = cT
q:
	if O != af {
		goto T
	}
	ak = int64(uint64(S) >> 32)
	if ak == 0 {
		goto r
	}
	aA = base.I32_wrap_i64(S)
	if uint32(O) < uint32(aA) {
		goto s
	}
	cH = base.B2i32(ak == 4294967295)
	by = base.I32_wrap_i64(ak)
	bz = O - aA
	if base.B2i32(cH == 0)&base.B2i32(uint32(bz) < uint32(by)) != 0 {
		goto s
	}
	if ak == 4294967295 {
		goto U
	}
	bA = by
V:
	if bA != 7 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB != 0 {
		goto W
	}
	p = 1
X:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((aB-65)&255) < 26 {
		goto Y
	}
	bC = aB
Z:
	if bC&255 != 105 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32((aC-65)&255) < 26 {
		goto aa
	}
	bD = aC
ab:
	if bD&255 != 115 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if uint32((aD-65)&255) < 26 {
		goto ac
	}
	bE = aD
ad:
	if bE&255 != 111 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if uint32((aE-65)&255) < 26 {
		goto ae
	}
	bF = aE
af:
	if bF&255 != 56 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if uint32((aF-65)&255) < 26 {
		goto ag
	}
	bG = aF
ah:
	if bG&255 != 54 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if uint32((aG-65)&255) < 26 {
		goto ai
	}
	bH = aG
aj:
	if bH&255 != 48 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if uint32((aH-65)&255) < 26 {
		goto ak
	}
	bI = aH
al:
	if bI&255 == 49 {
		goto r
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 802
e:
	m.G0 = e + 112
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto e
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aL
	goto p
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aS & 255
	goto p
G:
	aQ = aP
	goto H
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bL
	k = e + 8
	cK = m.G0
	d = cK - 208
	m.G0 = d
	m.StepsLeft = b - 1
	Fn8274(m, d+24, l1, bL)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if bM != 0 {
		goto am
	}
	base.MemoryCopy(m, d+124, d+24, int32(84))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+116))
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+108))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(C) < uint32(P) {
		Q = B
		R = C
		ai = P
		goto k
	}
	if uint32(C) <= uint32(B) {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bN+B))))
	if cM != 91 {
		Q = B
		R = C
		ai = P
		goto k
	}
	ah = P
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != C {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn8275(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bP != 0 {
		goto ar
	}
	cU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = cV
	cN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = cN
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = bQ
	R = cO
	ai = bQ + 1
k:
	if uint32(R) < uint32(ai) {
		aJ = b2
		goto u
	}
	if uint32(R) <= uint32(Q) {
		goto as
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+Q))))
	if cQ != 91 {
		aJ = b2
		goto u
	}
	m.StepsLeft = b - 1
	Fn8276(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bR != 0 {
		goto at
	}
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aJ = cW
u:
	base.MemoryCopy(m, k, d+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+84)) = aJ
l:
	m.G0 = d + 208
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bS != 0 {
		bT = bS
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != cR {
		bT = 783
		goto v
	}
	base.MemoryCopy(m, l0, k, int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto e
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = aI
	ag = cJ
	bK = l1 + 8
	goto t
i:
	at = 0
	a7 = ao
	G = V
	H = U
	a8 = at
	a9 = at
	ba = al
	bb = al
	bc = at
	goto P
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W+aU))))
	if aV == 61 {
		goto i
	}
	if aV != 93 {
		W = W + 1
		goto K
	}
	goto M
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	aq = X + 2
	if uint32(v) < uint32(aq) {
		F = u
		goto w
	}
	if uint32(v) <= uint32(u) {
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(u+ap))))
	if ci != 33 {
		F = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	F = aq
w:
	if uint32(v) < uint32(F+1) {
		goto x
	}
	if uint32(v) <= uint32(F) {
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(F+ap))))
	switch cj - 43 {
	case 0:
		ar = g
		goto y
	default:
	case 2:
		goto av
	}
	ar = g + 2
y:
	if ar-g == 2 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn8249(m, g, l1)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aX != 0 {
		a4 = aX
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = ck
	a0 = cl
	bY = 0
	a1 = cm
aw:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = as + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a2) <= uint32(a3) {
		goto ax
	}
ay:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(f))) = bZ
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3350074490880
	goto j
N:
	if uint32(v) <= uint32(X) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ap+X))))
	if ch == 91 {
		goto au
	}
	goto O
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(f))) = b0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a4
	goto j
x:
	m.StepsLeft = b - 1
	Fn8250(m, g, l1)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY != 0 {
		a4 = aY
		goto z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	aZ = aW
	a0 = aW
	bY = cS
	a1 = 0
	goto aw
av:
	ar = g + 1
	goto y
az:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	goto j
ax:
	if uint32(a3) <= uint32(as) {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+as))))
	if co == 93 {
		goto az
	}
	goto ay
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = be
	I = au
	av = au
	Y = au
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < uint32(c) {
		goto aB
	}
	goto c
aC:
	b1 = base.I64_extend_i32_u(bw) | base.I64_extend_i32_u(bv)<<32
	goto S
A:
	goto aC
m:
	if uint32(q+2) <= uint32(c) {
		w = A
		I = ad
		av = az
		Y = ae
		goto aA
	}
	bv = ad
	bw = ae
	goto A
aD:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(w+n))))
	if cx != 91 {
		bv = I
		bw = Y
		goto A
	}
	if uint32(c) <= uint32(w) {
		goto aE
	}
	J = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	bf = 0
	aw = w + 2
	if uint32(c) < uint32(aw) {
		o = J
		K = bf
		goto B
	}
	if uint32(c) <= uint32(J) {
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	if cy != 33 {
		o = J
		K = bf
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	o = aw
	K = 1
B:
	bg = 790
	Z = o + 1
	if uint32(c) < uint32(Z) {
		h = bg
		j = i
		goto a
	}
	if uint32(c) <= uint32(o) {
		goto c
	}
	bh = o + n
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if base.B2i32(bi != 95)&base.B2i32(25 < uint32((bi-97)&255)) != 0 {
		h = bg
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	if uint32(c) < uint32(o+2) {
		y = Z
		goto C
	}
	x = Z
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(x) {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x+n))))
	bj = 255
	bk = 0
	if base.B2i32(base.B2i32(uint32((aa-97)&bj) < 26)|base.B2i32(uint32((aa-48)&bj) < 10)|base.B2i32(aa == 95) == bk)&base.B2i32(aa != 45) == bk {
		goto aG
	}
	y = x
C:
	bl = 794
	z = y + 1
	if uint32(c) < uint32(z) {
		h = bl
		j = i
		goto a
	}
	if uint32(c) <= uint32(y) {
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if cz != 61 {
		h = bl
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	ay = 791
	if uint32(c) <= uint32(z) {
		h = ay
		j = i
		goto a
	}
	ab = y - o
	ac = z
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = c - ac
	L = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(L+(ac+n)))))
	bo = 255
	if base.B2i32(10 <= uint32((bn-48)&bo))&base.B2i32(25 < uint32((bn&-33-65)&bo)) != 0 {
		goto aJ
	}
	bp = L + 1
	if bm != bp {
		L = bp
		goto aI
	}
	bq = bm
	q = c
aK:
	if bq == 0 {
		h = ay
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	A = q + 1
	if uint32(c) < uint32(A) {
		goto aL
	}
	if uint32(c) <= uint32(q) {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q+n))))
	if br != 45 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	if uint32(A) < uint32(c) {
		ac = A
		goto aH
	}
	h = ay
	j = i
	goto a
aE:
	h = 792
	j = i
	goto a
aG:
	ax = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	if uint32(x+2) <= uint32(c) {
		x = ax
		goto aF
	}
	y = ax
	goto C
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	cA = base.B2i32(ab == -1)
	bs = c - o
	if base.B2i32(cA == 0)&base.B2i32(uint32(bs) < uint32(ab)) != 0 {
		goto aD
	}
	if ab == -1 {
		goto aO
	}
	bt = ab
aP:
	if bt != 4 {
		goto d
	}
	if n != 0 {
		goto aQ
	}
	N = 1
aR:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cB != 117 {
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if cC != 45 {
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if cD != 99 {
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	if cE != 97 {
		goto d
	}
	if I == 0 {
		goto aS
	}
	bu = 0
	if (K|av)&1 == bu {
		ad = I
		az = bu
		ae = Y
		goto m
	}
aT:
	h = 795
	j = i
	goto a
aJ:
	bq = L
	q = ac + L
	goto aK
aL:
	h = 793
	j = i
	goto a
aM:
	if br == 93 {
		goto aN
	}
	h = 793
	j = i
	goto a
d:
	if K == 0 {
		ad = I
		az = av
		ae = Y
		goto m
	}
	goto aT
aO:
	bt = bs
	goto aP
aQ:
	N = bh
	goto aR
aS:
	ad = q - z
	az = K
	ae = z
	goto m
T:
	bJ = 783
	ag = af
	bK = l1 + 8
	goto t
r:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+49)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = S
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bb
	goto e
U:
	bA = bz
	goto V
W:
	p = bB + aA
	goto X
Y:
	bC = aB + 32
	goto Z
aa:
	bD = aC + 32
	goto ab
ac:
	bE = aD + 32
	goto ad
ae:
	bF = aE + 32
	goto af
ag:
	bG = aF + 32
	goto ah
ai:
	bH = aG + 32
	goto aj
ak:
	bI = aH + 32
	goto al
as:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = bM
	goto l
at:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = bR
	goto l
ar:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = bP
	goto l
ap:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bN))))
	if bO == 61 {
		Q = B
		R = C
		ai = P
		goto k
	}
	if bO != 93 {
		ah = ah + 1
		goto ao
	}
	goto aq
v:
	if uint32(ag) < uint32(aj) {
		goto aU
	}
	bU = ag
aV:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bU
	base.MemoryFill(m, l0, int32(0), int32(96))
	if uint32(aj) < uint32(ag) {
		goto aW
	}
	bV = bT
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bV
	goto e
aU:
	bU = aj
	goto aV
aW:
	bV = bJ
	goto aX
}
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var w, x, y, z, A, aq, ar, as, B, f, C, D, at, au, av, E int32
	var g, F, aw, ax, ay, az, G, h, H, I, J, K, aA, aB, aC, L int32
	var i, N, O, aD, aE, aF, j, P, aG, aH, aI, aJ, Q, k, R, S int32
	var T, U, aK, aL, aM, V, l, W, X, aN, aO, aP, c, Y, aQ, aR int32
	var aS, n, Z, aT, aU, aV, aW, aa, o, d, p, ab, ac, ad, aX, aY int32
	var aZ, ae, a0, af, ag, a1, a2, a3, a4, ah, q, r, e, s, t, u int32
	var ai, v, aj, ak, al, a5, a6, a7, am, an, a8, ao, ap int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = base.I32_div_s(w, int32(10))
	y = x + 48
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aq == 1 {
		*(*uint8)(unsafe.Add(a, uint32(z+A))) = uint8(y)
	} else {
		ar = y & 255
		*(*uint16)(unsafe.Add(a, uint32(A+z<<1))) = uint16(ar)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 1
	f = as + B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	C = w - x*10 + 48
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if at == B {
		*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(C)
	} else {
		au = C & 255
		*(*uint16)(unsafe.Add(a, uint32(D+f<<1))) = uint16(au)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 1
	g = av + E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aw == E {
		ax = 58
		*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(ax)
	} else {
		ay = 58
		*(*uint16)(unsafe.Add(a, uint32(F+g<<1))) = uint16(ay)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 1
	h = az + G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = base.I32_div_s(H, int32(10))
	J = I + 48
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aA == G {
		*(*uint8)(unsafe.Add(a, uint32(h+K))) = uint8(J)
	} else {
		aB = J & 255
		*(*uint16)(unsafe.Add(a, uint32(K+h<<1))) = uint16(aB)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = 1
	i = aC + L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	N = H - I*10 + 48
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aD == L {
		*(*uint8)(unsafe.Add(a, uint32(i+O))) = uint8(N)
	} else {
		aE = N & 255
		*(*uint16)(unsafe.Add(a, uint32(O+i<<1))) = uint16(aE)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if l2&255 == 254 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aG == 1 {
			aH = 58
			*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(aH)
		} else {
			aI = 58
			*(*uint16)(unsafe.Add(a, uint32(P+j<<1))) = uint16(aI)
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Q = 1
		k = aJ + Q
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
		R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		S = base.I32_div_s(R, int32(10))
		T = S + 48
		U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aK == Q {
			*(*uint8)(unsafe.Add(a, uint32(k+U))) = uint8(T)
		} else {
			aL = T & 255
			*(*uint16)(unsafe.Add(a, uint32(U+k<<1))) = uint16(aL)
		}
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		V = 1
		l = aM + V
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
		W = R - S*10 + 48
		X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aN == V {
			*(*uint8)(unsafe.Add(a, uint32(l+X))) = uint8(W)
		} else {
			aO = W & 255
			*(*uint16)(unsafe.Add(a, uint32(X+l<<1))) = uint16(aO)
		}
		aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = aP + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		Y = l2 & 255
		if Y == 0 {
		} else {
			aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			n = aQ + (aR*1000 + aS*1000000)
			if Y == 255 {
				if n == 0 {
				} else {
					Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					aT = *(*int32)(unsafe.Add(a, uint32(l0)+104))
					if aT == 1 {
						aU = 46
						*(*uint8)(unsafe.Add(a, uint32(Z+c))) = uint8(aU)
					} else {
						aV = 46
						*(*uint16)(unsafe.Add(a, uint32(Z+c<<1))) = uint16(aV)
					}
					aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					aa = aW + 1
					*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
					o = n
					d = 100000000
					p = aa
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ab = base.I32_div_s(o, d)
						ac = ab + 48
						ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
						if aX == 1 {
							*(*uint8)(unsafe.Add(a, uint32(p+ad))) = uint8(ac)
						} else {
							aY = ac & 255
							*(*uint16)(unsafe.Add(a, uint32(ad+p<<1))) = uint16(aY)
						}
						aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						ae = aZ + 1
						*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae
						a0 = base.I32_div_s(d, int32(10))
						af = o - d*ab
						if af != 0 {
							o = af
							d = a0
							p = ae
							continue
						}
						break
						break
					}
				}
			} else {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				a1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
				if a1 == 1 {
					a2 = 46
					*(*uint8)(unsafe.Add(a, uint32(c+ag))) = uint8(a2)
				} else {
					a3 = 46
					*(*uint16)(unsafe.Add(a, uint32(ag+c<<1))) = uint16(a3)
				}
				a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				ah = a4 + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
				r = n
				s = 100000000
				u = ah
				v = 0
				q = r
				e = s
				t = u
				ai = v
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					aj = base.I32_div_s(q, e)
					ak = aj + 48
					al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					a5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
					if a5 == 1 {
						*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(ak)
					} else {
						a6 = ak & 255
						*(*uint16)(unsafe.Add(a, uint32(al+t<<1))) = uint16(a6)
					}
					a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					am = 1
					an = a7 + am
					*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
					a8 = base.I32_div_s(e, int32(10))
					ao = ai + am
					ap = 255
					if uint32(ao&ap) < uint32(l2&ap) {
						r = q - e*aj
						s = a8
						u = an
						v = ao
						q = r
						e = s
						t = u
						ai = v
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn8545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aF, c, aG, K, A, aH, d, aI, L, h, i, N, aJ, aK, O int32
	var P, Q, R, aL, S, e, n, f, p, T, g, U, B, V, C, W int32
	var X, j, aM, Y, aN, q, D, Z, aa, ab, ac, aO, aP, ad, aQ, r int32
	var ae, aR, af, aS, ag, E, F, s, G, ah, t, ai, aj, aT, ak, u int32
	var v, w, aU, aV, al, am, aW, an, ao, ap, aq, ar, o, as, H, k int32
	var at, aX, au, I, aY, x, J, av, aw, ax, ay, aZ, a0, az, a1, l int32
	var aA, aB, a2, aC, y, a3, aD, a4, a5, aE int32
	_, _, _, _ = aL, aT, aV, aW
	z = 0
	aF = m.G0
	c = aF - 16
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z < aG {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	A = base.I32_extend16_s(K)
	if K&17 != 0 {
		d = 0
		goto f
	}
	if A&2 != 0 {
		d = l1 + 6
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = aH
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(L)
	if A < L {
		goto k
	}
	h = A >> 5
l:
	i = l0 + 4
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if N&1 != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = base.I32_extend16_s(N)
	if O < 0 {
		goto n
	}
	P = O >> 5
o:
	Q = P
p:
	R = 0
	m.StepsLeft = b - 1
	aL = Fn8759(m, i, 0, Q, c+8, R, 1)
	a = m.M
	b = m.StepsLeft
	if h <= R {
		goto q
	}
	S = l0 + 10
	e = 0
	n = z
	f = z
	p = -1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	g = f + T
	U = f << (uint(T) % 32)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+U))))
	if B == 39 {
		goto s
	}
	if n|base.B2i32(B != 123) != 0 {
		u = g
		v = B
		w = n
		goto b
	}
	if e <= 0 {
		goto t
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	j = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = -1
	m.StepsLeft = b - 1
	aN = Fn8754(m, i, Y, Y, 1, j, j)
	a = m.M
	b = m.StepsLeft
	if aN == j {
		r = j
		goto d
	}
	if X < 0 {
		goto u
	}
	q = X >> 5
v:
	if q <= 0 {
		r = j
		goto d
	}
	D = q + (e ^ -1)
	Z = q - 1
	if uint32(D) < uint32(Z) {
		goto w
	}
	aa = Z
x:
	ab = 0
	if ab <= D {
		goto y
	}
	ac = ab
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if aP&2 != 0 {
		goto A
	}
	ad = aO
B:
	aQ = e + 256
	*(*uint16)(unsafe.Add(a, uint32(ac<<1+ad))) = uint16(aQ)
	r = j
d:
	ae = f + 2
	if h <= ae {
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<1))))
	af = aR - 48
	if 9 < uint32(af&65535) {
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d+ae<<1))))
	if aS == 125 {
		t = af
		ai = f
		goto C
	}
g:
	if h <= g {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<1))))
	if 8 < uint32((ag-49)&65535) {
		goto h
	}
	E = d + 4 + U
	F = ag - 48
	s = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == h-2 {
		goto e
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32((G-48)&65535) <= 9 {
		goto E
	}
	if G != 125 {
		goto e
	}
	t = F
	ai = s
C:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(t)
	aj = 0
	m.StepsLeft = b - 1
	aT = Fn8749(m, i, c+10, aj, 1)
	a = m.M
	b = m.StepsLeft
	if p < t {
		goto F
	}
	ak = p
G:
	o = r
	as = aj
	H = ai + 3
	k = ak
H:
	if H < h {
		e = o
		n = as
		f = H
		p = k
		goto r
	}
	if o <= 0 {
		l = k
		goto c
	}
	at = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = -1
	I = 0
	m.StepsLeft = b - 1
	aY = Fn8754(m, i, au, au, 1, I, I)
	a = m.M
	b = m.StepsLeft
	if aY == I {
		l = k
		goto c
	}
	if at < 0 {
		goto I
	}
	x = at >> 5
J:
	if x <= 0 {
		l = k
		goto c
	}
	J = x + (o ^ -1)
	av = x - 1
	if uint32(J) < uint32(av) {
		goto K
	}
	aw = av
L:
	ax = 0
	if ax <= J {
		goto M
	}
	ay = ax
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if a0&2 != 0 {
		goto O
	}
	az = aZ
P:
	a1 = o + 256
	*(*uint16)(unsafe.Add(a, uint32(ay<<1+az))) = uint16(a1)
	l = k
c:
	if l < l3 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	h = aI
	goto l
m:
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aJ)
	Q = 0
	goto p
n:
	P = aK
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
S:
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = -1
	y = 0
	m.StepsLeft = b - 1
	a3 = Fn8754(m, i, aC, aC, 1, y, y)
	a = m.M
	b = m.StepsLeft
	if aB < y {
		goto T
	}
	aD = aB >> 5
U:
	if base.B2i32(a3 == y)|base.B2i32(aD <= 0) != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if a5&2 != 0 {
		goto V
	}
	aE = a4
W:
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aA)
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
q:
	l = -1
	goto c
i:
	o = aq
	as = ar
	H = ap
	k = p
	goto H
b:
	if e == 0 {
		goto X
	}
Y:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(v)
	al = 0
	am = 1
	m.StepsLeft = b - 1
	aW = Fn8749(m, i, c+14, al, am)
	a = m.M
	b = m.StepsLeft
	an = e + am
	if an != 65279 {
		goto Z
	}
	ao = al
aa:
	ap = u
	aq = ao
	ar = w
	goto i
ab:
	u = f + 2
	v = C
	w = 1
	goto b
s:
	if h <= g {
		C = 39
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<1))))
	if V != 39 {
		C = V
		goto j
	}
	u = f + 2
	v = 39
	w = n
	goto b
j:
	W = 0
	if n != 0 {
		ap = g
		aq = e
		ar = W
		goto i
	}
	switch C - 123 {
	case 0, 2:
		goto ab
	default:
		u = g
		v = 39
		w = W
		goto b
	}
t:
	r = e
	goto d
u:
	q = aM
	goto v
w:
	aa = D
	goto x
y:
	ac = aa
	goto z
A:
	ad = S
	goto B
E:
	ah = F*10 + G - 48
	if uint32(ah) <= 255 {
		E = E + 2
		F = ah
		s = s + 1
		goto D
	}
	goto e
F:
	ak = t
	goto G
X:
	aU = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aU)
	m.StepsLeft = b - 1
	aV = Fn8749(m, i, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	ao = an
	goto aa
I:
	x = aX
	goto J
K:
	aw = J
	goto L
M:
	ay = aw
	goto N
O:
	az = S
	goto P
Q:
	aA = l + 1
	if l2 <= aA {
		goto S
	}
	goto R
T:
	aD = a2
	goto U
V:
	aE = l0 + 10
	goto W
}
func Fn9001(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bH, c, at, bI, au, h, bJ, bK, bL, bM, q, av, aw, ax, x int32
	var ay, y, az, z, aA, A, aB, B, aC, C, aD, D, aE, E, aF, F int32
	var aG, G, aH, H, aI, I, aJ, aK, bN, bO, bP, d, aL, J, K, bQ int32
	var bR, aM, L, N, aN, aO, e, r, O, P, i, bS, aP, aQ, Q, aR int32
	var R, S, T, aS, s, U, V, aT, aU, aV, f, W, aW, aX, aY, aZ int32
	var a0, X, Y, a1, a2, j, a3, Z, aa, ab, bT, a4, a5, a6, a7, ac int32
	var ad, a8, a9, t, ae, ba, bb, k, u, bc, bd, l, be, bf, bg, bh int32
	var bi, v, af, bj, bU, bV, bW, bX, bk, bl, bY, bZ, b0, ag, ah, ai int32
	var aj, ak, bm, al, bn, am, bo, an, bp, bq, b1, br, bs, bt, bu, bv int32
	var w, ao, bw, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, bx int32
	var by, bz, ce, cf, ap, cg, ch, ci, bA, cj, bB, ck, cl, n int32
	var aq, bC, g, o, ar, bD, cm, bE, bF, p, bG float64
	as = 0
	bH = m.G0
	c = bH - 16
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as < at {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bI&16 == 0 {
		goto i
	}
j:
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	if av < 2 {
		goto e
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if ax < aw {
		goto k
	}
	x = ax
l:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	if ay < x {
		goto m
	}
	y = ay
n:
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0)+103)))
	if az < y {
		goto o
	}
	z = az
p:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	if aA < z {
		goto q
	}
	A = aA
r:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if aB < A {
		goto s
	}
	B = aB
t:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l0)+106)))
	if aC < B {
		goto u
	}
	C = aC
v:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	if aD < C {
		goto w
	}
	D = aD
x:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(l0)+108)))
	if aE < D {
		goto y
	}
	E = aE
z:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	if aF < E {
		goto A
	}
	F = aF
B:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if aG < F {
		goto C
	}
	G = aG
D:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if aH < G {
		goto E
	}
	H = aH
F:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if aI < H {
		goto G
	}
	I = aI
H:
	aJ = 0
	if aJ < I {
		goto I
	}
	aK = aJ
J:
	if uint32(av) < uint32(aK) {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bk = bN
K:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l0)+121)))
	if bl <= 1 {
		goto L
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+109)))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l0)+110)))
	if ah < ag {
		goto M
	}
	ai = ah
N:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+111)))
	if aj < ai {
		goto O
	}
	ak = aj
P:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l0)+112)))
	if bm < ak {
		goto Q
	}
	al = bm
R:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(l0)+113)))
	if bn < al {
		goto S
	}
	am = bn
T:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(l0)+114)))
	if bo < am {
		goto U
	}
	an = bo
V:
	bp = 0
	if bp < an {
		goto W
	}
	bq = bp
X:
	if uint32(bl) < uint32(bq) {
		br = aj
		bs = ah
		bt = ag
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = base.F64_convert_i32_s(b1)
Y:
	o = base.F64_mul(base.F64_add(base.F64_convert_i32_s(bk), float64(-2.440588e+06)), float64(8.64e+07))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+115)))
	if b8 <= 1 {
		goto Z
	}
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bG = base.F64_sub(base.F64_sub(base.F64_add(o, g), base.F64_convert_i32_s(ca)), base.F64_convert_i32_s(cb))
ab:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = bG
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	au = at
	h = as
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+100))))
	if 2 <= bJ {
		goto ad
	}
	q = au
ae:
	if q <= 0 {
		goto af
	}
ag:
	if 0 < q {
		goto a
	}
	goto j
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+184))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, l0, h, l1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = bM
	goto ae
af:
	if uint32(h) < 23 {
		au = q
		h = h + 1
		goto ac
	}
	goto ag
e:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+188))
	m.StepsLeft = b - 1
	d = m.T0[bP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J == -1 {
		goto ah
	}
	K = l0 + 100
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if bR <= bQ {
		goto ai
	}
	a0 = J
	X = aL
	Y = d + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = d + X*384
	a2 = 0
	j = a0
	a3 = 24
	Z = Y
	aa = a2
	ab = a2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = base.B2i32(31 < j)
	a4 = bT << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+(a1+aa<<5))))
	if a5 == -1 {
		goto al
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+K))))
	if a6 == 0 {
		goto am
	}
	ac = 0
	ad = a4 + Z
	a8 = a6
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = base.I32_extend8_s(a8)
	if a9 < ac {
		goto ao
	}
	t = a9
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = base.B2i32(ae == -1)
	if ae == -1 {
		k = t
		u = ba
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ae+K))))
	if bb != 0 {
		ac = t
		ad = ad + 4
		a8 = bb
		goto an
	}
	k = t
	u = ba
c:
	if 31 < j {
		goto aq
	}
	bc = j
ar:
	bd = u & base.B2i32(ab < k)
	if bd != 0 {
		goto as
	}
	l = a3
at:
	if bd != 0 {
		goto au
	}
	be = ab
av:
	bf = aa + 1
	bg = *(*int32)(unsafe.Add(a, uint32(a1+bf<<5)))
	if bg != -1 {
		j = bg
		a3 = l
		Z = Z + 32
		aa = bf
		ab = be
		goto ak
	}
	bh = X + 1
	bi = *(*int32)(unsafe.Add(a, uint32(d+bh*384)))
	if bi == -1 {
		v = l
		goto d
	}
	if l == 24 {
		a0 = bi
		X = bh
		Y = Y + 384
		goto aj
	}
	v = l
d:
	af = v
aw:
	if af == 24 {
		goto ax
	}
	bj = af
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+176))
	m.StepsLeft = b - 1
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, l0, bj, l1)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bX {
		goto a
	}
	bk = bW
	goto K
k:
	x = aw
	goto l
m:
	y = x
	goto n
o:
	z = y
	goto p
q:
	A = z
	goto r
s:
	B = A
	goto t
u:
	C = B
	goto v
w:
	D = C
	goto x
y:
	E = D
	goto z
A:
	F = E
	goto B
C:
	G = F
	goto D
E:
	H = G
	goto F
G:
	I = H
	goto H
I:
	aK = I
	goto J
ah:
	af = 24
	goto aw
ai:
	aM = J
	L = d + 4
	N = aL
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = d + N*384
	aO = 0
	e = aM
	r = 24
	O = L
	P = aO
	i = aO
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = base.B2i32(31 < e)
	aP = bS << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+(aN+P<<5))))
	if aQ == -1 {
		goto aB
	}
	Q = 0
	aR = aQ
	R = aP + O
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(aR+K))))
	if S == 0 {
		f = r
		W = i
		goto g
	}
	if S < Q {
		goto aD
	}
	T = S
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if aS != -1 {
		Q = T
		aR = aS
		R = R + 4
		goto aC
	}
	s = T
aF:
	if s <= i {
		f = r
		W = i
		goto g
	}
	U = e & 31
	if U == 5 {
		goto aG
	}
	V = U
aH:
	if 31 < e {
		goto aI
	}
	aT = e
aJ:
	if V != U {
		goto aK
	}
	aU = s
aL:
	if 31 < e {
		goto aM
	}
	aV = s
aN:
	f = aT
	W = aV
g:
	aW = P + 1
	aX = *(*int32)(unsafe.Add(a, uint32(aN+aW<<5)))
	if aX != -1 {
		e = aX
		r = f
		O = O + 32
		P = aW
		i = W
		goto aA
	}
	aY = N + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d+aY*384)))
	if aZ == -1 {
		v = f
		goto d
	}
	if f == 24 {
		aM = aZ
		L = L + 384
		N = aY
		goto az
	}
	v = f
	goto d
aB:
	s = 0
	goto aF
aD:
	T = Q
	goto aE
aG:
	V = r
	goto aH
aI:
	aT = V
	goto aJ
aK:
	aU = i
	goto aL
aM:
	aV = aU
	goto aN
al:
	k = 0
	u = 1
	goto c
am:
	a7 = 0
	k = a7
	u = a7
	goto c
ao:
	t = ac
	goto ap
aq:
	bc = j & 31
	goto ar
as:
	l = bc
	goto at
au:
	be = k
	goto av
ax:
	bj = 5
	goto ay
f:
	bu = base.I32_extend8_s(bs)
	bv = base.I32_extend8_s(bt)
	if bv < bu {
		goto aO
	}
	w = bv
aP:
	ao = base.I32_extend8_s(br)
	if ao < w {
		goto aQ
	}
	bw = ao
aR:
	if bw == 0 {
		aq = float64(0)
		goto h
	}
	if w <= ao {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = base.F64_add(base.F64_convert_i32_s(b3), base.F64_convert_i32_u((0-b4&1)&12))
h:
	bC = float64(60)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aq, bC), base.F64_convert_i32_s(b5)), bC), base.F64_convert_i32_s(b6)), float64(1000)), base.F64_convert_i32_s(b7))
	goto Y
L:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	br = b0
	bs = bZ
	bt = bY
	goto f
M:
	ai = ag
	goto N
O:
	ak = ai
	goto P
Q:
	al = ak
	goto R
S:
	am = al
	goto T
U:
	an = am
	goto V
W:
	bq = an
	goto X
aO:
	w = bu
	goto aP
aQ:
	bw = w
	goto aR
aS:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = base.F64_convert_i32_s(b2)
	goto h
aT:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cc&16 != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	bx = Fn9002(m, l0, o, g, l1)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ar = base.F64_sub(base.F64_add(o, g), base.F64_convert_i32_s(bx))
	bz = 0
	ce = *(*int32)(unsafe.Add(a, uint32(by)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, by, ar, bz, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	bD = float64(0)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz < ap {
		n = ap
		p = bD
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cg+ch == bx {
		goto aW
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ci&16 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	cj = Fn8981(m, l0, ar, c, l1)
	a = m.M
	b = m.StepsLeft
	cm = *(*float64)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bB <= 0 {
		goto aY
	}
	bE = float64(0)
aZ:
	if cj != 0 {
		goto a0
	}
	bF = float64(0)
a1:
	n = bB
	p = bF
b:
	if 0 < n {
		goto a
	}
	bG = p
	goto ab
Z:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+116)))
	if b9 < 2 {
		goto aT
	}
	goto aa
a2:
	m.StepsLeft = b - 1
	ck = Fn9002(m, l0, o, g, l1)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = cl
	p = base.F64_sub(base.F64_add(o, g), base.F64_convert_i32_s(ck))
	goto b
aU:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if cd&7 != 2 {
		goto a2
	}
	goto aV
aW:
	n = ap
	p = ar
	goto b
aX:
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	n = bA
	p = bD
	goto b
aY:
	bE = cm
	goto aZ
a0:
	bF = bE
	goto a1
}
func Fn9162(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cA, cB, W, ba, cC, cD, X, bb, cE, cF, Y, bc, cG, E, Z, bM int32
	var bN, cH, aa, bd, cI, cJ, ab, be, cK, cL, ac, bf, cM, cN, ad, bg int32
	var cO, cP, ae, bh, cQ, cR, af, bi, cS, cT, ag, bj, cU, bk, bO, bP int32
	var aw, ah, ax, ai, cV, cW, aj, bl, cX, cY, ak, bm, cZ, c0, al, bn int32
	var c1, c2, am, bo, c3, c4, an, bp, c5, bq, bQ, bR, ay, ao, az, c6 int32
	var ap, br, c7, c8, aq, bs, c9, ar int32
	var bt, bS, da, bT, bu, bU, aA, bV, bv, d, db, aB, aC, dc, dd, de float64
	var df, F, dg, aD, aE, dh, di, dj, dk, G, bW, bX, bY, O, dl, dm float64
	var dn, do, aF, x, y, o, bw, p, bZ, b0, dp, dq, b1, b2, bx, aG float64
	var b3, b4, b5, by, bz, dr, bA, bB, bC, b6, aH, bD, b7, b8, b9, P float64
	var ds, aI, aJ, dt, du, dv, dw, H, ca, Q, dx, aK, aL, dy, dz, dA float64
	var dB, u, cb, z, R, dC, aM, aN, dD, dE, dF, dG, I, dH, aO, aP float64
	var dI, dJ, dK, dL, J, cc, cd, ce, cf, cg, S, dM, aQ, aR, dN, dO float64
	var dP, dQ, K, h, dR, aS, aT, dS, dT, dU, dV, A, v, dW, aU, aV float64
	var dX, dY, dZ, d0, i, d1, d2, d3, as, d4, bE, j, e, q, r, ch float64
	var f, ci, T, cj, ck, at, cl, bF, cm, cn, c, d5, co, cp, U, k float64
	var d6, aW, aX, d7, d8, d9, ea, B, eb, ec, ed, ee, aY, ef, aZ, a0 float64
	var eg, eh, ei, ej, C, ek, a1, a2, el, em, en, eo, D, w, ep, a3 float64
	var a4, eq, er, es, et, l, eu, ev, ew, au, ex, bG, n, ey, a5, a6 float64
	var ez, eA, eB, eC, L, eD, a7, a8, eE, eF, eG, eH, N, s, t, cq float64
	var g, cr, V, cs, ct, av, cu, bH, cv, cw, a9 float64
	var cx, cy, bI, bJ, cz, bK, bL int64
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cA == 0 {
		goto A
	}
B:
	m.StepsLeft = a
	return
A:
	bt = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	bS = *(*float64)(unsafe.Add(b, uint32(l0)+16))
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(bS)&9223372036854775807) {
		goto C
	}
	by = bS
	bz = bt
D:
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(bz)&9223372036854775807) {
		goto E
	}
	bB = bz
	bN = 1
F:
	bC = base.F64_add(bB, float64(-2.4478915e+06))
	b6 = base.F64_add(base.F64_mul(bC, float64(0.22997150421858628)), float64(5.556284436750021))
	aH = float64(6.283185307179586)
	bD = base.F64_sub(b6, base.F64_mul(base.F64_floor(base.F64_div(b6, aH)), aH))
	b7 = base.F64_add(base.F64_add(bD, base.F64_mul(bC, float64(-0.001944368345221015))), float64(-0.6342598060246725))
	b8 = base.F64_sub(b7, base.F64_mul(base.F64_floor(base.F64_div(b7, aH)), aH))
	b9 = base.F64_sub(bD, by)
	P = base.F64_sub(base.F64_add(b9, b9), b8)
	cH = m.G0
	aa = cH - 16
	m.G0 = aa
	bd = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(P))>>32)) & 2147483647
	if uint32(bd) <= 1072243195 {
		goto G
	}
	if 2146435072 <= uint32(bd) {
		goto H
	}
	m.StepsLeft = a - 1
	cI = Fn1572(m, P, aa)
	b = m.M
	a = m.StepsLeft
	aI = *(*float64)(unsafe.Add(b, uint32(aa)+8))
	aJ = *(*float64)(unsafe.Add(b, uint32(aa)))
	switch cI&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	m.StepsLeft = a - 1
	dt = Fn1573(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	H = dt
c:
	m.G0 = aa + 16
	ca = base.F64_mul(H, float64(0.022233749341155764))
	Q = *(*float64)(unsafe.Add(b, uint32(l0)+24))
	cJ = m.G0
	ab = cJ - 16
	m.G0 = ab
	be = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(Q))>>32)) & 2147483647
	if uint32(be) <= 1072243195 {
		goto L
	}
	if 2146435072 <= uint32(be) {
		goto M
	}
	m.StepsLeft = a - 1
	cK = Fn1572(m, Q, ab)
	b = m.M
	a = m.StepsLeft
	aK = *(*float64)(unsafe.Add(b, uint32(ab)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(ab)))
	switch cK&3 - 1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	m.StepsLeft = a - 1
	dy = Fn1573(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	u = dy
d:
	m.G0 = ab + 16
	cb = base.F64_mul(u, float64(0.003242821750205464))
	z = base.F64_add(b8, base.F64_add(base.F64_sub(ca, cb), base.F64_mul(u, float64(-0.00645771823237902))))
	R = base.F64_add(z, z)
	cL = m.G0
	ac = cL - 16
	m.G0 = ac
	bf = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(R))>>32)) & 2147483647
	if uint32(bf) <= 1072243195 {
		goto Q
	}
	if 2146435072 <= uint32(bf) {
		goto R
	}
	m.StepsLeft = a - 1
	cM = Fn1572(m, R, ac)
	b = m.M
	a = m.StepsLeft
	aM = *(*float64)(unsafe.Add(b, uint32(ac)+8))
	aN = *(*float64)(unsafe.Add(b, uint32(ac)))
	switch cM&3 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	m.StepsLeft = a - 1
	dD = Fn1573(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	I = dD
e:
	m.G0 = ac + 16
	cN = m.G0
	ad = cN - 16
	m.G0 = ad
	bg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if uint32(bg) <= 1072243195 {
		goto V
	}
	if 2146435072 <= uint32(bg) {
		goto W
	}
	m.StepsLeft = a - 1
	cO = Fn1572(m, z, ad)
	b = m.M
	a = m.StepsLeft
	aO = *(*float64)(unsafe.Add(b, uint32(ad)+8))
	aP = *(*float64)(unsafe.Add(b, uint32(ad)))
	switch cO&3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	m.StepsLeft = a - 1
	dI = Fn1573(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	J = dI
f:
	m.G0 = ad + 16
	cc = base.F64_add(base.F64_mul(I, float64(0.0037350045992678655)), base.F64_sub(base.F64_add(base.F64_add(bD, ca), base.F64_mul(J, float64(0.10975677534091541))), cb))
	cd = base.F64_add(base.F64_mul(bC, float64(-0.0009242199067718253)), float64(5.559050068029439))
	ce = float64(6.283185307179586)
	cf = base.F64_add(base.F64_sub(cd, base.F64_mul(base.F64_floor(base.F64_div(cd, ce)), ce)), base.F64_mul(u, float64(-0.0027925268031909274)))
	cg = base.F64_sub(cc, by)
	S = base.F64_add(cg, cg)
	cP = m.G0
	ae = cP - 16
	m.G0 = ae
	bh = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(S))>>32)) & 2147483647
	if uint32(bh) <= 1072243195 {
		goto aa
	}
	if 2146435072 <= uint32(bh) {
		goto ab
	}
	m.StepsLeft = a - 1
	cQ = Fn1572(m, S, ae)
	b = m.M
	a = m.StepsLeft
	aQ = *(*float64)(unsafe.Add(b, uint32(ae)+8))
	aR = *(*float64)(unsafe.Add(b, uint32(ae)))
	switch cQ&3 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	m.StepsLeft = a - 1
	dN = Fn1573(m, aR, aQ, 1)
	b = m.M
	a = m.StepsLeft
	K = dN
g:
	m.G0 = ae + 16
	h = base.F64_sub(base.F64_add(cc, base.F64_mul(K, float64(0.011489502465878671))), cf)
	cR = m.G0
	af = cR - 16
	m.G0 = af
	bi = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(bi) <= 1072243195 {
		goto af
	}
	if 2146435072 <= uint32(bi) {
		goto ag
	}
	m.StepsLeft = a - 1
	cS = Fn1572(m, h, af)
	b = m.M
	a = m.StepsLeft
	aS = *(*float64)(unsafe.Add(b, uint32(af)+8))
	aT = *(*float64)(unsafe.Add(b, uint32(af)))
	switch cS&3 - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	m.StepsLeft = a - 1
	dS = Fn1573(m, aT, aS, 1)
	b = m.M
	a = m.StepsLeft
	A = dS
h:
	m.G0 = af + 16
	v = base.F64_mul(A, float64(0.9959703679307047))
	cT = m.G0
	ag = cT - 16
	m.G0 = ag
	bj = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(bj) <= 1072243195 {
		goto ak
	}
	if 2146435072 <= uint32(bj) {
		i = base.F64_sub(h, h)
		goto i
	}
	m.StepsLeft = a - 1
	cU = Fn1572(m, h, ag)
	b = m.M
	a = m.StepsLeft
	aU = *(*float64)(unsafe.Add(b, uint32(ag)+8))
	aV = *(*float64)(unsafe.Add(b, uint32(ag)))
	switch cU&3 - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
	}
	m.StepsLeft = a - 1
	dX = Fn1571(m, aV, aU)
	b = m.M
	a = m.StepsLeft
	i = dX
i:
	m.G0 = ag + 16
	if base.F64_eq(i, i)&base.F64_eq(v, v) == 0 {
		goto ao
	}
	cy = base.I64_reinterpret_f64(i)
	bk = base.I32_wrap_i64(int64(uint64(cy) >> 32))
	bO = base.I32_wrap_i64(cy)
	if bk-1072693248|bO == 0 {
		goto ap
	}
	bP = int32(uint32(bk)>>30) & 2
	bI = base.I64_reinterpret_f64(v)
	aw = bP | base.I32_wrap_i64(int64(uint64(bI)>>63))
	ah = base.I32_wrap_i64(int64(uint64(bI)>>32)) & 2147483647
	if ah|base.I32_wrap_i64(bI) == 0 {
		goto aq
	}
	ax = bk & 2147483647
	if ax|bO == 0 {
		goto ar
	}
	if ax == 2146435072 {
		goto as
	}
	if base.B2i32(ah != 2146435072)&base.B2i32(uint32(ah) <= uint32(ax+67108864)) == 0 {
		goto at
	}
	if bP != 0 {
		goto au
	}
av:
	m.StepsLeft = a - 1
	d3 = Fn9129(m, base.F64_abs(base.F64_div(v, i)))
	b = m.M
	a = m.StepsLeft
	as = d3
aw:
	switch aw - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
		bE = as
	}
w:
	j = bE
a:
	e = base.F64_add(cf, j)
	*(*float64)(unsafe.Add(b, uint32(l0)+32)) = e
	q = base.F64_mul(A, float64(0.08968292035820834))
	bJ = base.I64_reinterpret_f64(q)
	ai = base.I32_wrap_i64(int64(uint64(bJ)>>32)) & 2147483647
	if 1072693248 <= uint32(ai) {
		goto aA
	}
	if uint32(ai) <= 1071644671 {
		goto aB
	}
	ch = float64(1)
	f = base.F64_mul(base.F64_sub(ch, base.F64_abs(q)), float64(0.5))
	ci = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), ch))
	T = base.F64_sqrt(f)
	if 1072640819 <= uint32(ai) {
		goto aC
	}
	ck = float64(0.7853981633974483)
	at = base.F64_reinterpret_i64(base.I64_reinterpret_f64(T) & -4294967296)
	cl = base.F64_div(base.F64_sub(f, base.F64_mul(at, at)), base.F64_add(T, at))
	bF = base.F64_add(base.F64_sub(base.F64_sub(ck, base.F64_add(at, at)), base.F64_sub(base.F64_mul(base.F64_add(T, T), ci), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(cl, cl)))), ck)
aD:
	if bJ < 0 {
		goto aE
	}
	cm = bF
aF:
	cn = cm
aG:
	c = cn
s:
	if bN == 0 {
		goto aH
	}
	cp = bB
aI:
	cV = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+56)) = uint8(cV)
	U = base.F64_div(base.F64_add(cp, float64(-2.451545e+06)), float64(36525))
	k = base.F64_mul(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(U, float64(-0.013004166666666666)), float64(23.439292)), base.F64_mul(U, base.F64_mul(U, float64(-1.6666666666666665e-07)))), base.F64_mul(U, base.F64_mul(U, base.F64_mul(U, float64(5.027777777777778e-07))))), float64(0.017453292519943295))
	cW = m.G0
	aj = cW - 16
	m.G0 = aj
	bl = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(bl) <= 1072243195 {
		goto aJ
	}
	if 2146435072 <= uint32(bl) {
		goto aK
	}
	m.StepsLeft = a - 1
	cX = Fn1572(m, k, aj)
	b = m.M
	a = m.StepsLeft
	aW = *(*float64)(unsafe.Add(b, uint32(aj)+8))
	aX = *(*float64)(unsafe.Add(b, uint32(aj)))
	switch cX&3 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	m.StepsLeft = a - 1
	d7 = Fn1573(m, aX, aW, 1)
	b = m.M
	a = m.StepsLeft
	B = d7
j:
	m.G0 = aj + 16
	cY = m.G0
	ak = cY - 16
	m.G0 = ak
	bm = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(bm) <= 1072243195 {
		goto aO
	}
	if 2146435072 <= uint32(bm) {
		goto aP
	}
	m.StepsLeft = a - 1
	cZ = Fn1572(m, c, ak)
	b = m.M
	a = m.StepsLeft
	ec = *(*float64)(unsafe.Add(b, uint32(ak)))
	ed = *(*float64)(unsafe.Add(b, uint32(ak)+8))
	m.StepsLeft = a - 1
	ee = Fn1582(m, ec, ed, cZ&1)
	b = m.M
	a = m.StepsLeft
	aY = ee
t:
	m.G0 = ak + 16
	c0 = m.G0
	al = c0 - 16
	m.G0 = al
	bn = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(bn) <= 1072243195 {
		goto aQ
	}
	if 2146435072 <= uint32(bn) {
		C = base.F64_sub(k, k)
		goto k
	}
	m.StepsLeft = a - 1
	c1 = Fn1572(m, k, al)
	b = m.M
	a = m.StepsLeft
	aZ = *(*float64)(unsafe.Add(b, uint32(al)+8))
	a0 = *(*float64)(unsafe.Add(b, uint32(al)))
	switch c1&3 - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	}
	m.StepsLeft = a - 1
	eg = Fn1571(m, a0, aZ)
	b = m.M
	a = m.StepsLeft
	C = eg
k:
	m.G0 = al + 16
	c2 = m.G0
	am = c2 - 16
	m.G0 = am
	bo = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(bo) <= 1072243195 {
		goto aU
	}
	if 2146435072 <= uint32(bo) {
		goto aV
	}
	m.StepsLeft = a - 1
	c3 = Fn1572(m, e, am)
	b = m.M
	a = m.StepsLeft
	a1 = *(*float64)(unsafe.Add(b, uint32(am)+8))
	a2 = *(*float64)(unsafe.Add(b, uint32(am)))
	switch c3&3 - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	default:
	}
	m.StepsLeft = a - 1
	el = Fn1573(m, a2, a1, 1)
	b = m.M
	a = m.StepsLeft
	D = el
l:
	m.G0 = am + 16
	w = base.F64_sub(base.F64_mul(C, D), base.F64_mul(aY, B))
	c4 = m.G0
	an = c4 - 16
	m.G0 = an
	bp = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(bp) <= 1072243195 {
		goto aZ
	}
	if 2146435072 <= uint32(bp) {
		l = base.F64_sub(e, e)
		goto m
	}
	m.StepsLeft = a - 1
	c5 = Fn1572(m, e, an)
	b = m.M
	a = m.StepsLeft
	a3 = *(*float64)(unsafe.Add(b, uint32(an)+8))
	a4 = *(*float64)(unsafe.Add(b, uint32(an)))
	switch c5&3 - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
	}
	m.StepsLeft = a - 1
	eq = Fn1571(m, a4, a3)
	b = m.M
	a = m.StepsLeft
	l = eq
m:
	m.G0 = an + 16
	if base.F64_eq(l, l)&base.F64_eq(w, w) == 0 {
		goto a3
	}
	cz = base.I64_reinterpret_f64(l)
	bq = base.I32_wrap_i64(int64(uint64(cz) >> 32))
	bQ = base.I32_wrap_i64(cz)
	if bq-1072693248|bQ == 0 {
		goto a4
	}
	bR = int32(uint32(bq)>>30) & 2
	bK = base.I64_reinterpret_f64(w)
	ay = bR | base.I32_wrap_i64(int64(uint64(bK)>>63))
	ao = base.I32_wrap_i64(int64(uint64(bK)>>32)) & 2147483647
	if ao|base.I32_wrap_i64(bK) == 0 {
		goto a5
	}
	az = bq & 2147483647
	if az|bQ == 0 {
		goto a6
	}
	if az == 2146435072 {
		goto a7
	}
	if base.B2i32(ao != 2146435072)&base.B2i32(uint32(ao) <= uint32(az+67108864)) == 0 {
		goto a8
	}
	if bR != 0 {
		goto a9
	}
ba:
	m.StepsLeft = a - 1
	ew = Fn9129(m, base.F64_abs(base.F64_div(w, l)))
	b = m.M
	a = m.StepsLeft
	au = ew
bb:
	switch ay - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
		bG = au
	}
x:
	n = bG
b:
	*(*float64)(unsafe.Add(b, uint32(l0)+40)) = n
	c6 = m.G0
	ap = c6 - 16
	m.G0 = ap
	br = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(br) <= 1072243195 {
		goto bf
	}
	if 2146435072 <= uint32(br) {
		goto bg
	}
	m.StepsLeft = a - 1
	c7 = Fn1572(m, c, ap)
	b = m.M
	a = m.StepsLeft
	a5 = *(*float64)(unsafe.Add(b, uint32(ap)+8))
	a6 = *(*float64)(unsafe.Add(b, uint32(ap)))
	switch c7&3 - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	m.StepsLeft = a - 1
	ez = Fn1573(m, a6, a5, 1)
	b = m.M
	a = m.StepsLeft
	L = ez
n:
	m.G0 = ap + 16
	c8 = m.G0
	aq = c8 - 16
	m.G0 = aq
	bs = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(bs) <= 1072243195 {
		goto bk
	}
	if 2146435072 <= uint32(bs) {
		N = base.F64_sub(c, c)
		goto o
	}
	m.StepsLeft = a - 1
	c9 = Fn1572(m, c, aq)
	b = m.M
	a = m.StepsLeft
	a7 = *(*float64)(unsafe.Add(b, uint32(aq)+8))
	a8 = *(*float64)(unsafe.Add(b, uint32(aq)))
	switch c9&3 - 1 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	default:
	}
	m.StepsLeft = a - 1
	eE = Fn1571(m, a8, a7)
	b = m.M
	a = m.StepsLeft
	N = eE
o:
	m.G0 = aq + 16
	s = base.F64_add(base.F64_mul(C, L), base.F64_mul(D, base.F64_mul(B, N)))
	bL = base.I64_reinterpret_f64(s)
	ar = base.I32_wrap_i64(int64(uint64(bL)>>32)) & 2147483647
	if 1072693248 <= uint32(ar) {
		goto bo
	}
	if uint32(ar) <= 1071644671 {
		goto bp
	}
	cq = float64(1)
	g = base.F64_mul(base.F64_sub(cq, base.F64_abs(s)), float64(0.5))
	cr = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), cq))
	V = base.F64_sqrt(g)
	if 1072640819 <= uint32(ar) {
		goto bq
	}
	ct = float64(0.7853981633974483)
	av = base.F64_reinterpret_i64(base.I64_reinterpret_f64(V) & -4294967296)
	cu = base.F64_div(base.F64_sub(g, base.F64_mul(av, av)), base.F64_add(V, av))
	bH = base.F64_add(base.F64_sub(base.F64_sub(ct, base.F64_add(av, av)), base.F64_sub(base.F64_mul(base.F64_add(V, V), cr), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(cu, cu)))), ct)
br:
	if bL < 0 {
		goto bs
	}
	cv = bH
bt:
	cw = cv
bu:
	a9 = cw
u:
	*(*float64)(unsafe.Add(b, uint32(l0)+48)) = a9
	goto B
C:
	if 9218868437227405313 <= uint64(base.I64_reinterpret_f64(bt)&9223372036854775807) {
		goto bv
	}
	bu = bt
bw:
	bU = base.F64_mul(base.F64_add(bu, float64(-2.4478915e+06)), float64(0.017202791632524146))
	aA = float64(6.283185307179586)
	bV = base.F64_add(base.F64_add(base.F64_sub(bU, base.F64_mul(base.F64_floor(base.F64_div(bU, aA)), aA)), float64(4.87650757829735)), float64(-4.935239984568769))
	bv = base.F64_sub(bV, base.F64_mul(base.F64_floor(base.F64_div(bV, aA)), aA))
	*(*float64)(unsafe.Add(b, uint32(l0)+24)) = bv
	d = bv
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = m.G0
	W = cB - 16
	m.G0 = W
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(ba) <= 1072243195 {
		goto by
	}
	if 2146435072 <= uint32(ba) {
		F = base.F64_sub(d, d)
		goto p
	}
	m.StepsLeft = a - 1
	cC = Fn1572(m, d, W)
	b = m.M
	a = m.StepsLeft
	aB = *(*float64)(unsafe.Add(b, uint32(W)+8))
	aC = *(*float64)(unsafe.Add(b, uint32(W)))
	switch cC&3 - 1 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
	}
	m.StepsLeft = a - 1
	dc = Fn1571(m, aC, aB)
	b = m.M
	a = m.StepsLeft
	F = dc
p:
	m.G0 = W + 16
	cD = m.G0
	X = cD - 16
	m.G0 = X
	bb = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(bb) <= 1072243195 {
		goto bC
	}
	if 2146435072 <= uint32(bb) {
		goto bD
	}
	m.StepsLeft = a - 1
	cE = Fn1572(m, d, X)
	b = m.M
	a = m.StepsLeft
	aD = *(*float64)(unsafe.Add(b, uint32(X)+8))
	aE = *(*float64)(unsafe.Add(b, uint32(X)))
	switch cE&3 - 1 {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	default:
	}
	m.StepsLeft = a - 1
	dh = Fn1573(m, aE, aD, 1)
	b = m.M
	a = m.StepsLeft
	G = dh
q:
	m.G0 = X + 16
	bW = float64(0.016713)
	bX = base.F64_sub(base.F64_sub(d, base.F64_mul(G, bW)), bv)
	bY = base.F64_sub(d, base.F64_div(bX, base.F64_sub(float64(1), base.F64_mul(F, bW))))
	if base.F64_gt(base.F64_abs(bX), float64(1e-05)) != 0 {
		d = bY
		goto bx
	}
	O = base.F64_mul(bY, float64(0.5))
	cF = m.G0
	Y = cF - 16
	m.G0 = Y
	bc = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(O))>>32)) & 2147483647
	if uint32(bc) <= 1072243195 {
		goto bH
	}
	if 2146435072 <= uint32(bc) {
		goto bI
	}
	m.StepsLeft = a - 1
	cG = Fn1572(m, O, Y)
	b = m.M
	a = m.StepsLeft
	dm = *(*float64)(unsafe.Add(b, uint32(Y)))
	dn = *(*float64)(unsafe.Add(b, uint32(Y)+8))
	m.StepsLeft = a - 1
	do = Fn1582(m, dm, dn, cG&1)
	b = m.M
	a = m.StepsLeft
	aF = do
v:
	m.G0 = Y + 16
	x = base.F64_mul(aF, float64(1.016855026112798))
	cx = base.I64_reinterpret_f64(x)
	E = base.I32_wrap_i64(int64(uint64(cx)>>32)) & 2147483647
	if 1141899264 <= uint32(E) {
		goto bJ
	}
	if uint32(E) <= 1071382527 {
		goto bK
	}
	y = base.F64_abs(x)
	if uint32(E) <= 1072889855 {
		goto bL
	}
	if uint32(E) <= 1073971199 {
		goto bM
	}
	o = base.F64_div(float64(-1), y)
	Z = 3
r:
	bw = base.F64_mul(o, o)
	p = base.F64_mul(bw, bw)
	bZ = base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	b0 = base.F64_mul(bw, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(E) <= 1071382527 {
		goto bN
	}
	bM = Z << 3
	dp = *(*float64)(unsafe.Add(b, uint32(bM)+uint32(_consts[46])))
	dq = *(*float64)(unsafe.Add(b, uint32(bM)+uint32(_consts[47])))
	b1 = base.F64_sub(dp, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(bZ, b0)), dq), o))
	if cx < 0 {
		goto bO
	}
	b2 = b1
bP:
	bx = b2
y:
	aG = bx
z:
	b3 = base.F64_add(base.F64_add(aG, aG), float64(4.935239984568769))
	b4 = float64(6.283185307179586)
	b5 = base.F64_sub(b3, base.F64_mul(base.F64_floor(base.F64_div(b3, b4)), b4))
	*(*float64)(unsafe.Add(b, uint32(l0)+16)) = b5
	by = b5
	bz = bu
	goto D
bv:
	da = *(*float64)(unsafe.Add(b, uint32(l0)))
	bT = base.F64_div(base.F64_add(da, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(b, uint32(l0)+8)) = bT
	bu = bT
	goto bw
by:
	if uint32(ba) < 1044816030 {
		F = float64(1)
		goto p
	}
	m.StepsLeft = a - 1
	db = Fn1571(m, d, float64(0))
	b = m.M
	a = m.StepsLeft
	F = db
	goto p
bB:
	m.StepsLeft = a - 1
	df = Fn1573(m, aC, aB, 1)
	b = m.M
	a = m.StepsLeft
	F = df
	goto p
bA:
	m.StepsLeft = a - 1
	de = Fn1571(m, aC, aB)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(de)
	goto p
bz:
	m.StepsLeft = a - 1
	dd = Fn1573(m, aC, aB, 1)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(dd)
	goto p
bC:
	if uint32(bb) < 1045430272 {
		G = d
		goto q
	}
	m.StepsLeft = a - 1
	dg = Fn1573(m, d, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	G = dg
	goto q
bD:
	G = base.F64_sub(d, d)
	goto q
bG:
	m.StepsLeft = a - 1
	dk = Fn1571(m, aE, aD)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dk)
	goto q
bF:
	m.StepsLeft = a - 1
	dj = Fn1573(m, aE, aD, 1)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dj)
	goto q
bE:
	m.StepsLeft = a - 1
	di = Fn1571(m, aE, aD)
	b = m.M
	a = m.StepsLeft
	G = di
	goto q
bH:
	if uint32(bc) < 1044381696 {
		aF = O
		goto v
	}
	m.StepsLeft = a - 1
	dl = Fn1582(m, O, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	aF = dl
	goto v
bI:
	aF = base.F64_sub(O, O)
	goto v
bJ:
	if base.F64_ne(x, x) != 0 {
		bx = x
		goto y
	}
	aG = base.F64_copysign(float64(1.5707963267948966), x)
	goto z
bK:
	if 1044381696 <= uint32(E) {
		o = x
		Z = -1
		goto r
	}
	bx = x
	goto y
bL:
	if !(uint32(E) <= 1072037887) {
		o = base.F64_div(base.F64_add(y, float64(-1)), base.F64_add(y, float64(1)))
		Z = 1
		goto r
	}
	o = base.F64_div(base.F64_add(base.F64_add(y, y), float64(-1)), base.F64_add(y, float64(2)))
	Z = 0
	goto r
bM:
	o = base.F64_div(base.F64_add(y, float64(-1.5)), base.F64_add(base.F64_mul(y, float64(1.5)), float64(1)))
	Z = 2
	goto r
bN:
	aG = base.F64_sub(o, base.F64_mul(o, base.F64_add(bZ, b0)))
	goto z
bO:
	b2 = base.F64_neg(b1)
	goto bP
E:
	dr = *(*float64)(unsafe.Add(b, uint32(l0)))
	bA = base.F64_div(base.F64_add(dr, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(b, uint32(l0)+8)) = bA
	bB = bA
	bN = base.B2i32(uint64(base.I64_reinterpret_f64(bA)&9223372036854775807) < 9218868437227405313)
	goto F
G:
	if uint32(bd) < 1045430272 {
		H = P
		goto c
	}
	m.StepsLeft = a - 1
	ds = Fn1573(m, P, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	H = ds
	goto c
H:
	H = base.F64_sub(P, P)
	goto c
K:
	m.StepsLeft = a - 1
	dw = Fn1571(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dw)
	goto c
J:
	m.StepsLeft = a - 1
	dv = Fn1573(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dv)
	goto c
I:
	m.StepsLeft = a - 1
	du = Fn1571(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	H = du
	goto c
L:
	if uint32(be) < 1045430272 {
		u = Q
		goto d
	}
	m.StepsLeft = a - 1
	dx = Fn1573(m, Q, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	u = dx
	goto d
M:
	u = base.F64_sub(Q, Q)
	goto d
P:
	m.StepsLeft = a - 1
	dB = Fn1571(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(dB)
	goto d
O:
	m.StepsLeft = a - 1
	dA = Fn1573(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(dA)
	goto d
N:
	m.StepsLeft = a - 1
	dz = Fn1571(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	u = dz
	goto d
Q:
	if uint32(bf) < 1045430272 {
		I = R
		goto e
	}
	m.StepsLeft = a - 1
	dC = Fn1573(m, R, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	I = dC
	goto e
R:
	I = base.F64_sub(R, R)
	goto e
U:
	m.StepsLeft = a - 1
	dG = Fn1571(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dG)
	goto e
T:
	m.StepsLeft = a - 1
	dF = Fn1573(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dF)
	goto e
S:
	m.StepsLeft = a - 1
	dE = Fn1571(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	I = dE
	goto e
V:
	if uint32(bg) < 1045430272 {
		J = z
		goto f
	}
	m.StepsLeft = a - 1
	dH = Fn1573(m, z, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	J = dH
	goto f
W:
	J = base.F64_sub(z, z)
	goto f
Z:
	m.StepsLeft = a - 1
	dL = Fn1571(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	J = base.F64_neg(dL)
	goto f
Y:
	m.StepsLeft = a - 1
	dK = Fn1573(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	J = base.F64_neg(dK)
	goto f
X:
	m.StepsLeft = a - 1
	dJ = Fn1571(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	J = dJ
	goto f
aa:
	if uint32(bh) < 1045430272 {
		K = S
		goto g
	}
	m.StepsLeft = a - 1
	dM = Fn1573(m, S, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	K = dM
	goto g
ab:
	K = base.F64_sub(S, S)
	goto g
ae:
	m.StepsLeft = a - 1
	dQ = Fn1571(m, aR, aQ)
	b = m.M
	a = m.StepsLeft
	K = base.F64_neg(dQ)
	goto g
ad:
	m.StepsLeft = a - 1
	dP = Fn1573(m, aR, aQ, 1)
	b = m.M
	a = m.StepsLeft
	K = base.F64_neg(dP)
	goto g
ac:
	m.StepsLeft = a - 1
	dO = Fn1571(m, aR, aQ)
	b = m.M
	a = m.StepsLeft
	K = dO
	goto g
af:
	if uint32(bi) < 1045430272 {
		A = h
		goto h
	}
	m.StepsLeft = a - 1
	dR = Fn1573(m, h, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	A = dR
	goto h
ag:
	A = base.F64_sub(h, h)
	goto h
aj:
	m.StepsLeft = a - 1
	dV = Fn1571(m, aT, aS)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(dV)
	goto h
ai:
	m.StepsLeft = a - 1
	dU = Fn1573(m, aT, aS, 1)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(dU)
	goto h
ah:
	m.StepsLeft = a - 1
	dT = Fn1571(m, aT, aS)
	b = m.M
	a = m.StepsLeft
	A = dT
	goto h
ak:
	if uint32(bj) < 1044816030 {
		i = float64(1)
		goto i
	}
	m.StepsLeft = a - 1
	dW = Fn1571(m, h, float64(0))
	b = m.M
	a = m.StepsLeft
	i = dW
	goto i
an:
	m.StepsLeft = a - 1
	d0 = Fn1573(m, aV, aU, 1)
	b = m.M
	a = m.StepsLeft
	i = d0
	goto i
am:
	m.StepsLeft = a - 1
	dZ = Fn1571(m, aV, aU)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(dZ)
	goto i
al:
	m.StepsLeft = a - 1
	dY = Fn1573(m, aV, aU, 1)
	b = m.M
	a = m.StepsLeft
	i = base.F64_neg(dY)
	goto i
ao:
	j = base.F64_add(v, i)
	goto a
ap:
	m.StepsLeft = a - 1
	d1 = Fn9129(m, v)
	b = m.M
	a = m.StepsLeft
	j = d1
	goto a
aq:
	switch aw - 2 {
	case 0:
		goto bQ
	case 1:
	default:
		bE = v
		goto w
	}
	j = float64(-3.141592653589793)
	goto a
bQ:
	j = float64(3.141592653589793)
	goto a
ar:
	j = base.F64_copysign(float64(1.5707963267948966), v)
	goto a
bR:
	d4 = *(*float64)(unsafe.Add(b, uint32(aw<<3)+uint32(_consts[48])))
	bE = d4
	goto w
as:
	if ah != 2146435072 {
		goto bR
	}
	d2 = *(*float64)(unsafe.Add(b, uint32(aw<<3)+uint32(_consts[49])))
	j = d2
	goto a
at:
	j = base.F64_copysign(float64(1.5707963267948966), v)
	goto a
au:
	if uint32(ah+67108864) < uint32(ax) {
		as = float64(0)
		goto aw
	}
	goto av
az:
	j = base.F64_add(base.F64_add(as, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ay:
	j = base.F64_sub(float64(3.141592653589793), base.F64_add(as, float64(-1.2246467991473532e-16)))
	goto a
ax:
	j = base.F64_neg(as)
	goto a
aA:
	if base.I32_wrap_i64(bJ)|(ai-1072693248) != 0 {
		c = base.F64_div(float64(0), base.F64_sub(q, q))
		goto s
	}
	c = base.F64_add(base.F64_mul(q, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto s
aB:
	if uint32(ai+-1048576) < 1044381696 {
		cn = q
		goto aG
	}
	r = base.F64_mul(q, q)
	c = base.F64_add(base.F64_mul(q, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), q)
	goto s
aC:
	cj = base.F64_add(base.F64_mul(T, ci), T)
	bF = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(cj, cj), float64(-6.123233995736766e-17)))
	goto aD
aE:
	cm = base.F64_neg(bF)
	goto aF
aH:
	d5 = *(*float64)(unsafe.Add(b, uint32(l0)))
	co = base.F64_div(base.F64_add(d5, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(b, uint32(l0)+8)) = co
	cp = co
	goto aI
aJ:
	if uint32(bl) < 1045430272 {
		B = k
		goto j
	}
	m.StepsLeft = a - 1
	d6 = Fn1573(m, k, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	B = d6
	goto j
aK:
	B = base.F64_sub(k, k)
	goto j
aN:
	m.StepsLeft = a - 1
	ea = Fn1571(m, aX, aW)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(ea)
	goto j
aM:
	m.StepsLeft = a - 1
	d9 = Fn1573(m, aX, aW, 1)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(d9)
	goto j
aL:
	m.StepsLeft = a - 1
	d8 = Fn1571(m, aX, aW)
	b = m.M
	a = m.StepsLeft
	B = d8
	goto j
aO:
	if uint32(bm) < 1044381696 {
		aY = c
		goto t
	}
	m.StepsLeft = a - 1
	eb = Fn1582(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	aY = eb
	goto t
aP:
	aY = base.F64_sub(c, c)
	goto t
aQ:
	if uint32(bn) < 1044816030 {
		C = float64(1)
		goto k
	}
	m.StepsLeft = a - 1
	ef = Fn1571(m, k, float64(0))
	b = m.M
	a = m.StepsLeft
	C = ef
	goto k
aT:
	m.StepsLeft = a - 1
	ej = Fn1573(m, a0, aZ, 1)
	b = m.M
	a = m.StepsLeft
	C = ej
	goto k
aS:
	m.StepsLeft = a - 1
	ei = Fn1571(m, a0, aZ)
	b = m.M
	a = m.StepsLeft
	C = base.F64_neg(ei)
	goto k
aR:
	m.StepsLeft = a - 1
	eh = Fn1573(m, a0, aZ, 1)
	b = m.M
	a = m.StepsLeft
	C = base.F64_neg(eh)
	goto k
aU:
	if uint32(bo) < 1045430272 {
		D = e
		goto l
	}
	m.StepsLeft = a - 1
	ek = Fn1573(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	D = ek
	goto l
aV:
	D = base.F64_sub(e, e)
	goto l
aY:
	m.StepsLeft = a - 1
	eo = Fn1571(m, a2, a1)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(eo)
	goto l
aX:
	m.StepsLeft = a - 1
	en = Fn1573(m, a2, a1, 1)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(en)
	goto l
aW:
	m.StepsLeft = a - 1
	em = Fn1571(m, a2, a1)
	b = m.M
	a = m.StepsLeft
	D = em
	goto l
aZ:
	if uint32(bp) < 1044816030 {
		l = float64(1)
		goto m
	}
	m.StepsLeft = a - 1
	ep = Fn1571(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	l = ep
	goto m
a2:
	m.StepsLeft = a - 1
	et = Fn1573(m, a4, a3, 1)
	b = m.M
	a = m.StepsLeft
	l = et
	goto m
a1:
	m.StepsLeft = a - 1
	es = Fn1571(m, a4, a3)
	b = m.M
	a = m.StepsLeft
	l = base.F64_neg(es)
	goto m
a0:
	m.StepsLeft = a - 1
	er = Fn1573(m, a4, a3, 1)
	b = m.M
	a = m.StepsLeft
	l = base.F64_neg(er)
	goto m
a3:
	n = base.F64_add(w, l)
	goto b
a4:
	m.StepsLeft = a - 1
	eu = Fn9129(m, w)
	b = m.M
	a = m.StepsLeft
	n = eu
	goto b
a5:
	switch ay - 2 {
	case 0:
		goto bS
	case 1:
	default:
		bG = w
		goto x
	}
	n = float64(-3.141592653589793)
	goto b
bS:
	n = float64(3.141592653589793)
	goto b
a6:
	n = base.F64_copysign(float64(1.5707963267948966), w)
	goto b
bT:
	ex = *(*float64)(unsafe.Add(b, uint32(ay<<3)+uint32(_consts[48])))
	bG = ex
	goto x
a7:
	if ao != 2146435072 {
		goto bT
	}
	ev = *(*float64)(unsafe.Add(b, uint32(ay<<3)+uint32(_consts[49])))
	n = ev
	goto b
a8:
	n = base.F64_copysign(float64(1.5707963267948966), w)
	goto b
a9:
	if uint32(ao+67108864) < uint32(az) {
		au = float64(0)
		goto bb
	}
	goto ba
be:
	n = base.F64_add(base.F64_add(au, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
bd:
	n = base.F64_sub(float64(3.141592653589793), base.F64_add(au, float64(-1.2246467991473532e-16)))
	goto b
bc:
	n = base.F64_neg(au)
	goto b
bf:
	if uint32(br) < 1045430272 {
		L = c
		goto n
	}
	m.StepsLeft = a - 1
	ey = Fn1573(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	L = ey
	goto n
bg:
	L = base.F64_sub(c, c)
	goto n
bj:
	m.StepsLeft = a - 1
	eC = Fn1571(m, a6, a5)
	b = m.M
	a = m.StepsLeft
	L = base.F64_neg(eC)
	goto n
bi:
	m.StepsLeft = a - 1
	eB = Fn1573(m, a6, a5, 1)
	b = m.M
	a = m.StepsLeft
	L = base.F64_neg(eB)
	goto n
bh:
	m.StepsLeft = a - 1
	eA = Fn1571(m, a6, a5)
	b = m.M
	a = m.StepsLeft
	L = eA
	goto n
bk:
	if uint32(bs) < 1044816030 {
		N = float64(1)
		goto o
	}
	m.StepsLeft = a - 1
	eD = Fn1571(m, c, float64(0))
	b = m.M
	a = m.StepsLeft
	N = eD
	goto o
bn:
	m.StepsLeft = a - 1
	eH = Fn1573(m, a8, a7, 1)
	b = m.M
	a = m.StepsLeft
	N = eH
	goto o
bm:
	m.StepsLeft = a - 1
	eG = Fn1571(m, a8, a7)
	b = m.M
	a = m.StepsLeft
	N = base.F64_neg(eG)
	goto o
bl:
	m.StepsLeft = a - 1
	eF = Fn1573(m, a8, a7, 1)
	b = m.M
	a = m.StepsLeft
	N = base.F64_neg(eF)
	goto o
bo:
	if base.I32_wrap_i64(bL)|(ar-1072693248) != 0 {
		a9 = base.F64_div(float64(0), base.F64_sub(s, s))
		goto u
	}
	a9 = base.F64_add(base.F64_mul(s, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto u
bp:
	if uint32(ar+-1048576) < 1044381696 {
		cw = s
		goto bu
	}
	t = base.F64_mul(s, s)
	a9 = base.F64_add(base.F64_mul(s, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), s)
	goto u
bq:
	cs = base.F64_add(base.F64_mul(V, cr), V)
	bH = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(cs, cs), float64(-6.123233995736766e-17)))
	goto br
bs:
	cv = base.F64_neg(bH)
	goto bt
}
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a1, c, a2, a3, ap, aq, f, ar, h, as, y, a4, a5, o, a6 int32
	var z, a7, a8, i, e, at, A, au, a9, av, ba, bb, aw, B, ax, C int32
	var D, E, p, ay, F, G, az, bc, H, aA, I, J, K, q, aB, L int32
	var N, bd, aC, be, bf, aD, O, g, aE, j, aF, P, bg, bh, r, bi int32
	var Q, bj, bk, k, d, aG, R, aH, bl, aI, bm, bn, aJ, aK, S, aL int32
	var T, U, V, s, aM, W, X, Y, aN, Z, aa, ab, t, aO, ac, ad int32
	var ae, aP, af, ag, ah, u, aQ, ai, aj, v, ak, bo, aR, al, bp, aS int32
	var bq, br, l, bs, bt, w, am, aT, bu, bv, bw, n, aU, aV, bx, by int32
	var bz, aW, bA, aX, bB, aY, bC, x, aZ, bD, an, a0 int32
	_ = bx
	ao = 0
	a1 = m.G0
	c = a1 - 128
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32, int32))(m, c+100, l2, l4)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ao < ap {
		goto n
	}
o:
	m.G0 = c + 128
	m.StepsLeft = b
	return
n:
	aq = ap
	f = ao
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ar != 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	z = *(*int32)(unsafe.Add(a, uint32(a6+f<<2)))
	if 0 <= z {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = o
	e = a8 + z&2147483647
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if at != 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+f<<2)))
	aw = bb
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aw
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if base.B2i32(B == 0)|base.B2i32(B != ax) != 0 {
		F = B
		G = ax
		goto d
	}
	C = e + 1
	D = 25871910
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if p == 0 {
		F = p
		G = E
		goto d
	}
	ay = 1
	if p == E {
		C = C + ay
		D = D + ay
		goto u
	}
	F = p
	G = E
d:
	az = F - G
	if az == 0 {
		goto v
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(H == 0)|base.B2i32(H != aA) != 0 {
		L = H
		N = aA
		goto e
	}
	I = e + 1
	J = 25871925
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if q == 0 {
		L = q
		N = K
		goto e
	}
	aB = 1
	if q == K {
		I = I + aB
		J = J + aB
		goto w
	}
	L = q
	N = K
e:
	if L-N != 0 {
		an = aq
		goto x
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bd)
	aC = 2232
y:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, c+76, l2, l4)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aD {
		goto z
	}
A:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	an = bD
x:
	a0 = f + 1
	if a0 < an {
		aq = an
		f = a0
		goto p
	}
	goto o
q:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ar+f<<1))))
	if !(y < as) {
		a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		e = a5 + y - as
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	e = a4 + y
	goto a
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = o
	e = a7 + z
	goto a
s:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(at+f<<1))))
	au = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if au <= A {
		goto B
	}
	av = A
C:
	aw = av | 1610612736
	goto t
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	av = a9 + (A - au)
	goto C
v:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bc)
	aC = 2040
	goto y
z:
	O = aD
	g = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aE != 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(bi+g<<2)))
	if 0 <= Q {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k = r
	d = bk + Q&2147483647
b:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aG != 0 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+g<<2)))
	aJ = bn
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aJ
	aK = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(S == aK)|base.B2i32(S != aL) != 0 {
		W = S
		X = aL
		goto f
	}
	T = d + 1
	U = 25871939
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if s == 0 {
		W = s
		X = V
		goto f
	}
	aM = 1
	if s == V {
		T = T + aM
		U = U + aM
		goto I
	}
	W = s
	X = V
f:
	if W-X == 0 {
		v = aK
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(Y == 0)|base.B2i32(Y != aN) != 0 {
		ac = Y
		ad = aN
		goto h
	}
	Z = d + 1
	aa = 25871953
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if t == 0 {
		ac = t
		ad = ab
		goto h
	}
	aO = 1
	if t == ab {
		Z = Z + aO
		aa = aa + aO
		goto J
	}
	ac = t
	ad = ab
h:
	if ac-ad == 0 {
		v = 1
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(ae == 0)|base.B2i32(ae != aP) != 0 {
		ai = ae
		aj = aP
		goto i
	}
	af = d + 1
	ag = 25871970
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if u == 0 {
		ai = u
		aj = ah
		goto i
	}
	aQ = 1
	if u == ah {
		af = af + aQ
		ag = ag + aQ
		goto K
	}
	ai = u
	aj = ah
i:
	if ai-aj != 0 {
		x = O
		goto j
	}
	v = 2
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bo {
		al = ak + 1860
		goto k
	}
	aR = ak + v<<6
	if az == 0 {
		al = aR + 2040
		goto k
	}
	al = aR + 2232
k:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	if 31 < uint32(bp) {
		x = O
		goto j
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aS
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	m.StepsLeft = b - 1
	l = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+124, l4)
	a = m.M
	b = m.StepsLeft
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if l == aS {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if -1 <= w {
		goto M
	}
N:
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aV = 0
	m.StepsLeft = b - 1
	bx = Fn8750(m, ak+aC+v<<6, c+12, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if by&4 == aV {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = bB - 4
	if aY == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
c:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	x = bC
j:
	aZ = g + 1
	if aZ < x {
		O = x
		g = aZ
		goto D
	}
	goto A
E:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aE+g<<1))))
	if !(P < aF) {
		bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		d = bh + P - aF
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	d = bg + P
	goto b
F:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = r
	d = bj + Q
	goto b
G:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aG+g<<1))))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aH <= R {
		goto O
	}
	aI = R
P:
	aJ = aI | 1610612736
	goto H
O:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aI = bl + (R - aH)
	goto P
L:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bt)
	goto l
m:
	if n <= 1023 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	aU = 65512
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n + 1
	goto l
M:
	if w == -1 {
		goto S
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l+w<<1))))
	if bv == 0 {
		n = w
		goto m
	}
	goto N
S:
	am = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = am + 2
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(am+l))))
	if bu != 0 {
		am = aT
		goto T
	}
	n = (aT - 2) >> 1
	goto m
Q:
	aU = n<<5 | 8
	goto R
}
func Fn10081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, b, ab, ac, ad, ae, w, af, x, ag, y, ah, h, z, ai, e int32
	var aj, d, ak, A, al, i, am, n, B, an, ao, ap, r, aq, ar, as int32
	var at, au, av, aw, C, ax, D, ay, E, F, G, j, H, I, J, az int32
	var aA, aB, aC, aD, aE, aF, K, o, g, L, N, k, aG, p, s, aH int32
	var O, aI, P, aJ, aK, aL, aM, Q, aN, q, t, aO, aP, R, aQ, aR int32
	var aS, S, aT, aU, aV, f, aW, aX, T, U, aY, V, aZ, W, X int32
	var l, Y, u, Z, v int64
	_, _ = aV, aW
	aa = m.G0
	b = aa - 448
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ac == 0 {
		goto l
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(h)
	z = 8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+328)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(h)
	ai = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+386)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	e = b + 312
	aj = m.G0
	d = aj - 112
	m.G0 = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ak == 1 {
		goto m
	}
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 36
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 3
	Z = *(*int64)(unsafe.Add(a, uint32(b+z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	m.StepsLeft = c - 1
	Fn9893(m, d+24, d+8, l4)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < am {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = int32(*(*int8)(unsafe.Add(a, uint32(n)+8)))
	if B < 0 {
		goto o
	}
	r = B
p:
	if r&48 != 0 {
		goto q
	}
	if r&64 != 0 {
		goto r
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if au == 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	Fn9523(m, e, d+24)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, e)
	a = m.M
	c = m.StepsLeft
c:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if aw == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = d + 112
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn9548(m, ax+752, b+24, l4)
	a = m.M
	c = m.StepsLeft
	if l3 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25872948
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = F
	if E < F {
		goto u
	}
	G = E >> 5
v:
	m.StepsLeft = c - 1
	j = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 25857492
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	m.StepsLeft = c - 1
	I = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	if I == H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 8
g:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+440)) = uint8(J)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	m.StepsLeft = c - 1
	az = Fn9495(m, b+24, b+416, J)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25872948
	o = l3
x:
	g = *(*int32)(unsafe.Add(a, uint32(b)+404))
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if base.B2i32(g == L)|base.B2i32(L < N) != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k == 0 {
		goto y
	}
	if k&3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 1
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = c - 1
	m.T0[aK].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 25837912
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aS != 0 {
		goto B
	}
	S = b + 32
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aU = *(*int32)(unsafe.Add(a, uint32(b+416)+4))
	m.StepsLeft = c - 1
	aV = Fn8749(m, aU, aQ<<1+S, 0, aT)
	a = m.M
	c = m.StepsLeft
	f = b + 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 25887292
	m.StepsLeft = c - 1
	aW = Fn9506(m, b+376)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = 25882208
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+344)))
	if aX == 1 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879664
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+148)))
	if aY == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if V == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
j:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aZ != 1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W != 25542640 {
		goto F
	}
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if X == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 448
	m.StepsLeft = c
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ad&4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = ae - 4
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	y = ag - 4
	if y == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
d:
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if A != 25542640 {
		goto H
	}
I:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(al)
	goto n
H:
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	goto I
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ao = an | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	r = ap
	goto p
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ar = aq | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ar)
	goto c
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	at = as | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	goto c
s:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av == 1 {
		goto c
	}
	goto t
u:
	G = ay
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 7
	goto g
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+432))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.StepsLeft = c - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32, int32))(m, b+392, aA, aB, aC)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aF = Fn9495(m, b+24, b+416, 0)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25872948
	K = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if K == 0 {
		goto a
	}
	o = K
	goto x
e:
	t = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if t != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	if q != 0 {
		goto L
	}
	R = -1
M:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	goto a
y:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = c - 1
	m.T0[aM].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	Q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if Q < aN {
		goto a
	}
	q = Q
	goto e
k:
	if g == 0 {
		goto a
	}
	goto A
i:
	if N <= 0 {
		q = g
		goto e
	}
	goto k
N:
	p = aG + 12
	s = 2
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s+1 < k {
		goto P
	}
	O = 0
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(p-4)))
	if aI < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 1
	goto k
z:
	if k < 3 {
		q = g
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	goto N
P:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aH
	goto Q
R:
	P = s + 4
	if k <= P {
		goto i
	}
	p = p + 16
	s = P
	goto O
J:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = c - 1
	m.T0[aP].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	R = 0
	goto M
B:
	S = aR
	goto C
D:
	T = *(*int32)(unsafe.Add(a, uint32(f)+336))
	if T != 25542640 {
		goto S
	}
T:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+344)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = U
	goto E
S:
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto T
F:
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto G
}
func Fn10179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bs, d, ad, ae, af, ag, ah, ai, bt, i, aj, bu, bv, bw, bx int32
	var by, ak, al, L, N, c, bz, am, bA, bB, bC, bD, an, ao, O, bE int32
	var s, t, bF, bG, k, P, ap, Q, aq, R, u, bH, bI, l, S, ar int32
	var T, as, at, f, bJ, au, v, bK, av, U, aw, w, ax, ay, bL, bM int32
	var az, e, bN, aA, x, bO, aB, V, aC, y, aD, aE, bP, bQ, aF, z int32
	var bR, aG, W, aH, A, aI, aJ, bS, bT, bU, bV, bW, bX, X, B, bY int32
	var aK, bZ, n, o, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, h, ca int32
	var cb, cc, aL, cd, aM, ce, aN, aO, g, p, C, D, cf, aP, cg, aQ int32
	var ch, aR, ci, aS, aT, cj, ck, aU, cl, aV, cm, aW, cn, co, aX, cp int32
	var aY, cq, aZ, Y, a0, cr, q, a1, cs, ct, E, j, cu, a2, a3, a4 int32
	var cv, cw, a5, cx, a6, cy, a7, cz, a8, cA, cB, a9, ba, F, cC, bb int32
	var Z, bc, G, bd, be, cD, cE, bf, H, cF, bg, aa, bh, I, bi, bj int32
	var cG, cH, cI, cJ, bk, cK, bl, cL, bm, bn, J, cM, bo, ab, bp, K int32
	var bq, br, cN, cO int32
	var r int64
	_, _, _ = bF, bH, cv
	ac = 0
	bs = m.G0
	d = bs - 160
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = b - 1
	ad = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if ad != 0 {
		goto u
	}
	ae = ac
v:
	m.StepsLeft = b - 1
	Fn8478(m, l0+8, ad+ae+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if af != 0 {
		goto w
	}
	ah = ag
x:
	ai = 4
	m.StepsLeft = b - 1
	Fn8478(m, l0+44, af+ah+ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 256
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 6294967296
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(bt)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = i
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25896136
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+132)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25543456
	aj = l0 + 132
	m.StepsLeft = b - 1
	Fn8478(m, aj, l2+ai)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+262)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(l0)+260)) = uint16(i)
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < bv {
		goto c
	}
	if 4 <= uint32(l1) {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[55])))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch bx {
	case 0:
		L = 8637602
		goto e
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ae = 648
	goto v
w:
	ah = 648
	goto x
c:
	m.G0 = d + 160
	m.StepsLeft = b
	return l0
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
e:
	N = 0
	m.StepsLeft = b - 1
	c = Fn8848(m, N, 8497344, L, N, l3)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N < bz {
		goto d
	}
	if c == 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	an = bB
	ao = bD
C:
	O = 0
	bE = m.G0
	s = bE - 48
	m.G0 = s
	m.StepsLeft = b - 1
	t = Fn8485(m, s+12, an, O, O, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bF = Fn8486(m, l0+4, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bG != 2 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if k == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = 0
	if base.B2i32(P == ap)|base.B2i32(P == 25542640) == ap {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = 0
	if base.B2i32(Q == aq)|base.B2i32(Q == 25542640) == aq {
		goto F
	}
G:
	if k == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
f:
	R = 0
	m.StepsLeft = b - 1
	u = Fn8485(m, s+12, ao, R, R, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bH = Fn8486(m, l0+40, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = 25543456
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bI != 2 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if l == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = 0
	if base.B2i32(S == ar)|base.B2i32(S == 25542640) == ar {
		goto H
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = 0
	if base.B2i32(T == as)|base.B2i32(T == 25542640) == as {
		goto J
	}
K:
	if l == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = s + 48
	at = 0
	m.StepsLeft = b - 1
	f = Fn8850(m, c, 8446119, at, l3)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if at < bJ {
		goto L
	}
M:
	az = 0
	m.StepsLeft = b - 1
	e = Fn8850(m, f, bw, az, l3)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az < bN {
		goto N
	}
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25837860
	if e == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if bW-1 <= bV {
		goto r
	}
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = X
	B = d + 156
	if l3 == X {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bY {
		goto s
	}
	if e == 0 {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aK == bZ-1 {
		goto R
	}
	n = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = n
	o = *(*int32)(unsafe.Add(a, uint32(e)+88))
	switch int32(uint32(o) >> 28) {
	case 0, 6:
		goto S
	case 1, 7, 14:
		goto T
	case 2, 4, 5:
		goto U
	case 3:
		goto V
	case 8, 9:
		goto W
	default:
	}
s:
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	ca = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ca {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = h
	aO = 16
	g = d + aO
	p = *(*int32)(unsafe.Add(a, uint32(d)+156))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if C&aO == 0 {
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	E = base.I32_extend16_s(ct)
	if E < 0 {
		goto Z
	}
	j = E >> 5
aa:
	if j != 0 {
		goto ab
	}
	a5 = E
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if a5&4 == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a6 = cx - 4
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cy - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a8 = cz - 4
	if a8 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
b:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if cA < cB-1 {
		goto O
	}
r:
	a9 = 0
	m.StepsLeft = b - 1
	Fn10175(m, l0, d+88, a9, d+16, l3)
	a = m.M
	b = m.StepsLeft
	if e == a9 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ba != 0 {
		goto ad
	}
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = 0
	if base.B2i32(Z == bc)|base.B2i32(Z == 25542640) == bc {
		goto af
	}
ag:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = 0
	if base.B2i32(G == 25542640)|base.B2i32(G == bd)|base.B2i32(G == e+20) == bd {
		goto ah
	}
ai:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = be
	cD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(cD != 19700503) != 0 {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if cE != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
i:
	if f == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bf != 0 {
		goto aj
	}
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = 0
	if base.B2i32(aa == bh)|base.B2i32(aa == 25542640) == bh {
		goto al
	}
am:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = 0
	if base.B2i32(I == 25542640)|base.B2i32(I == bi)|base.B2i32(I == f+20) == bi {
		goto an
	}
ao:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	cG = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(cG != 19700503) != 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if cH != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25837860
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if cI&4 == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bk = cJ - 4
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cK - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bm = cL - 4
	if bm == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
d:
	if c == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn != 0 {
		goto ap
	}
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = 0
	if base.B2i32(ab == bp)|base.B2i32(ab == 25542640) == bp {
		goto ar
	}
as:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = 0
	if base.B2i32(K == 25542640)|base.B2i32(K == bq)|base.B2i32(K == c+20) == bq {
		goto at
	}
au:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	cN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(cN != 19700503) != 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cO != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
k:
	goto c
z:
	L = l0 + 147
	goto e
A:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ak = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ak != 0 {
		goto av
	}
	al = 8637602
aw:
	L = al
	goto e
av:
	al = ak
	goto aw
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	am = 0
	an = am
	ao = am
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if c == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au != 0 {
		goto ax
	}
ay:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = 0
	if base.B2i32(U == aw)|base.B2i32(U == 25542640) == aw {
		goto az
	}
aA:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = 0
	if base.B2i32(w == 25542640)|base.B2i32(w == ax)|base.B2i32(w == c+20) == ax {
		goto aB
	}
aC:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(bL != 19700503) != 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bM != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
l:
	goto M
ax:
	v = au
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bK - 1
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if av != 0 {
		v = av
		goto aD
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto aC
N:
	if f == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 0 {
		goto aE
	}
aF:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = 0
	if base.B2i32(V == aC)|base.B2i32(V == 25542640) == aC {
		goto aG
	}
aH:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = 0
	if base.B2i32(y == 25542640)|base.B2i32(y == aD)|base.B2i32(y == f+20) == aD {
		goto aI
	}
aJ:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aE
	bP = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(bP != 19700503) != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if bQ != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
m:
	if c == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aF != 0 {
		goto aK
	}
aL:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = 0
	if base.B2i32(W == aH)|base.B2i32(W == 25542640) == aH {
		goto aM
	}
aN:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = 0
	if base.B2i32(A == 25542640)|base.B2i32(A == aI)|base.B2i32(A == c+20) == aI {
		goto aO
	}
aP:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	bS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(bS != 19700503) != 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bT != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
n:
	goto c
aE:
	x = aA
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bO - 1
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aB != 0 {
		x = aB
		goto aQ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	z = aF
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bR - 1
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aG != 0 {
		z = aG
		goto aR
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto aP
P:
	h = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	h = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	h = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto s
V:
	m.StepsLeft = b - 1
	b9 = Fn8843(m, e, o, n, B, l3)
	a = m.M
	b = m.StepsLeft
	h = b9
	goto a
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	b7 = Fn8894(m, b6+20, o, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn8843(m, e, b7, n, B, l3)
	a = m.M
	b = m.StepsLeft
	h = b8
	goto a
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	b3 = Fn8892(m, b2+20, o, n, X)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	b5 = Fn8843(m, e, b3, b4, B, l3)
	a = m.M
	b = m.StepsLeft
	h = b5
	goto a
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	b1 = Fn8876(m, b0+20, o, B)
	a = m.M
	b = m.StepsLeft
	h = b1
	goto a
X:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if cb&4 == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = cc - 4
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cd - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = ce - 4
	if aN == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto b
Y:
	D = *(*int32)(unsafe.Add(a, uint32(d+152)))
	if D == 0 {
		goto aS
	}
	aS = -1
	aT = base.B2i32(p == aS)
	if aT&0|base.B2i32(p < aS) == 0 {
		goto aT
	}
aU:
	if C&4 == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = ck - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cl - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = cm - 4
	if aW == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
o:
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto h
aS:
	if C&4 == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = ch - 4
	if aR == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
p:
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ci)
	goto h
t:
	if C&4 == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = cq - 4
	if aZ == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
q:
	if p == -1 {
		goto aV
	}
	q = p
aW:
	if q <= 1023 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	a1 = 65512
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q + 1
	goto h
aT:
	if aT|0 != 0 {
		goto t
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(D+p<<1))))
	if cj == 0 {
		goto t
	}
	goto aU
aV:
	Y = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = Y + 2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(D+Y))))
	if cr != 0 {
		Y = a0
		goto aZ
	}
	q = (a0 - 2) >> 1
	goto aW
aX:
	a1 = q<<5 | 8
	goto aY
Z:
	j = cs
	goto aa
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if E&2 != 0 {
		goto a0
	}
	a2 = cu
a1:
	a3 = 0
	if a3 < j {
		goto a2
	}
	a4 = a3
a3:
	m.StepsLeft = b - 1
	cv = Fn8749(m, d+88, a2, j>>31&j, a4)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	a5 = cw
	goto ac
a0:
	a2 = d + 22
	goto a1
a2:
	a4 = j
	goto a3
ad:
	F = ba
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cC - 1
	bb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bb != 0 {
		F = bb
		goto a4
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	H = bf
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = cF - 1
	bg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bg != 0 {
		H = bg
		goto a5
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	J = bn
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)+64))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = cM - 1
	bo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bo != 0 {
		J = bo
		goto a6
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto au
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, aE, n, L, aF, w, N, aG, O, x, P, aH, Q, y, R int64
	var S, T, U, V, W, X, z, Y, Z, aa, ab, ac, ad, h, ae, A int64
	var B, aI int64
	var aJ, e, aK, o, d, aL, af, aM, p, aN, C, ag, ah, aO, D, ai int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, q, E int32
	var i, a2, F, g, aj, ak, al, am, an, ao, ap, G, aq, r, s, ar int32
	var a3, a4, a5, a6, as, a7, a8, a9, ba, j, bb, at, bc, bd, k, be int32
	var au, H, I, bf, av, bg, bh, bi, c, t, bj, aw, bk, u, bl, J int32
	var ax, ay, bm, K, az, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, aA, bC, aB, bD, aC, bE, bF, bG, aD int32
	var bH, bI, bJ float64
	_, _, _ = a6, ba, bz
	l = 0
	aJ = m.G0
	e = aJ - 160
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		goto c
	}
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+132)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 25882208
	d = e + 96
	if d != l1 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	aZ = Fn9533(m, d)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto k
	}
	as = 0
	m.StepsLeft = b - 1
	Fn9521(m, d, as, 4, as, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn9533(m, d)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn11024(m, l0+128, l4, 25895896)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bb {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	m.StepsLeft = b - 1
	k = m.T0[bd].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = be - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	if au == 0 {
		goto m
	}
n:
	if k == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = A
	m.StepsLeft = b - 1
	c = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto p
	}
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
	if c != l1 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn9337(m, e, c)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, e, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 25837860
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if bA&4 == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aA = bB - 4
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bC - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aC = bD - 4
	if aC == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
d:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+152)))
	if bG != 1 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aD == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 160
	m.StepsLeft = b
	return l2
i:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aL == 1 {
		goto s
	}
t:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aN == 1 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aE
f:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aV)
	bH = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bH
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aY
	goto j
s:
	af = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if af != 25542640 {
		goto v
	}
w:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aM)
	goto t
v:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto w
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != 0 {
		goto x
	}
	D = p
	ai = o
y:
	if D == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, ai, aP, D)
	goto f
x:
	ag = 1
	m.StepsLeft = b - 1
	ah = Fn1063(m, ag, C)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aO
	ai = ah
	goto y
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = a0 + a1
	E = f + q
	i = E - 1
	if i < 0 {
		h = l
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a2 == 1 {
		goto z
	}
	y = base.I64_extend_i32_u(i)
	if i != 0 {
		goto A
	}
	ab = l
	ac = y
B:
	ar = base.I32_wrap_i64(ac) - q
	if uint32(ar) <= 15 {
		goto C
	}
	ad = 0
D:
	h = ab*10 + ad
b:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a3&1 != 0 {
		goto E
	}
	ae = h
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+60))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, ae, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	F = base.I32_wrap_i64(n)
	if i != 0 {
		goto G
	}
	P = l
	ap = i
H:
	G = ap - q
	if base.B2i32(G < 0)|base.B2i32(f <= G) != 0 {
		goto I
	}
	aH = int64(*(*int8)(unsafe.Add(a, uint32(G+F))))
	Q = aH
J:
	h = Q + P*10
	goto b
G:
	g = f - 2
	aj = E & -2
	L = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = g + 1
	if ak < 0 {
		w = 0
		goto g
	}
	if f <= ak {
		w = 0
		goto g
	}
	aF = int64(*(*int8)(unsafe.Add(a, uint32(g+F+1))))
	w = aF
g:
	N = 10
	al = 0
	if base.B2i32(g < al)|base.B2i32(f <= g) == al {
		goto L
	}
	O = 0
M:
	am = 2
	an = g - am
	x = O + (w+L*N)*N
	ao = aj - am
	if ao != 0 {
		g = an
		aj = ao
		L = x
		goto K
	}
	if E&1 == 0 {
		h = x
		goto b
	}
	P = x
	ap = an + q + 1
	goto H
L:
	aG = int64(*(*int8)(unsafe.Add(a, uint32(g+F))))
	O = aG
	goto M
I:
	Q = 0
	goto J
A:
	R = 1
	S = y + R
	aq = 2
	r = f - aq
	s = f<<(uint(aq)%32) - 8
	T = 0
	U = y
	V = S & 4294967294
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+1) <= 15 {
		goto O
	}
	W = 0
P:
	if uint32(r) <= 15 {
		goto Q
	}
	X = 0
R:
	z = (T*10+W)*10 + X
	Y = 2
	Z = U - Y
	aa = V - Y
	if base.B2i32(aa == 0) == 0 {
		r = r - 2
		s = s - 8
		T = z
		U = Z
		V = aa
		goto N
	}
	if S&R == 0 {
		h = z
		goto b
	}
	ab = z
	ac = Z
	goto B
O:
	W = int64(uint64(n)>>(uint(base.I64_extend_i32_u(s+4))%64)) & 15
	goto P
Q:
	X = int64(uint64(n)>>(uint(base.I64_extend_i32_u(s))%64)) & 15
	goto R
C:
	ad = int64(uint64(n)>>(uint(base.I64_extend_i32_u(ar<<2))%64)) & 15
	goto D
E:
	ae = 0 - h
	goto F
l:
	m.StepsLeft = b - 1
	bI = Fn9525(m, l1)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, bI, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto S
	}
	I = j
T:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if H != 0 {
		goto U
	}
	av = 4
V:
	bg = *(*int32)(unsafe.Add(a, uint32(bf+av)))
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	goto n
S:
	I = H
	goto T
U:
	av = 12
	goto V
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
p:
	if 0 < bh {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
q:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if bj == 1 {
		goto W
	}
X:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bl == 1 {
		goto Y
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aI
h:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bt)
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bJ
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bw
	goto r
W:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aw != 25542640 {
		goto Z
	}
aa:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bk)
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto aa
Y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != 0 {
		goto ab
	}
	K = u
	az = t
ac:
	if K == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, az, bn, K)
	goto h
ab:
	ax = 1
	m.StepsLeft = b - 1
	ay = Fn1063(m, ax, J)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = bm
	az = ay
	goto ac
}
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aK, l, T, U, V, W, X, Y, u, v, n, aL, aM, o, w int32
	var e, p, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, Z, c, a4, f, x, aa, y, ab, a5, g, z, ac, A int32
	var ad, a6, a7, ae, a8, af, a9, ag, ba, h, B, ah, C, ai, bb, bc int32
	var aj, bd, ak, be, al, d, bf, q, bg, bh, am, bi, r, an, bj, D int32
	var E, bk, i, F, ao, G, ap, bl, bm, bn, aq, bo, s, ar, bp, H int32
	var I, bq, j, J, as, K, at, br, bs, au, bt, t, av, bu, L, N int32
	var bv, k, O, aw, P, ax, bw, ay, bx, az, by, bz, aA, bA, aB, bB int32
	var aC, bC, bD, bE, aD, bF, aE, bG, aF, bH, bI, Q, bJ, bK, aG, aH int32
	var bL, bM, aI, bN, bO, bP, aJ int32
	var R int64
	var bQ float64
	_, _, _, _, _ = aL, aP, aS, aV, aY
	S = 0
	aK = m.G0
	l = aK - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = b - 1
	T = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if T != 0 {
		goto m
	}
	U = S
n:
	m.StepsLeft = b - 1
	Fn8478(m, l0+8, T+U+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if V != 0 {
		goto o
	}
	X = W
p:
	Y = 4
	m.StepsLeft = b - 1
	Fn8478(m, l0+44, V+X+Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 1099511627776
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = R
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(u)
	v = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903172
	n = 0
	m.StepsLeft = b - 1
	aL = Fn8749(m, l0+92, 25903344, n, 13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 25543456
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = v
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	m.StepsLeft = b - 1
	Fn8478(m, l0+288, l1+Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = R
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < aM {
		goto a
	}
	o = l0 + 284
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	e = 1
	p = l + 12
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, w, e, p)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, p)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+108))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 2, e, p)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+108))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, e, p)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aZ <= w {
		goto q
	}
r:
	m.StepsLeft = b - 1
	a2 = Fn10403(m, o, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a3 {
		goto s
	}
t:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if by&4 == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aA = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aC = bB - 4
	if aC == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
b:
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if bD&4 == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aD = bE - 4
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bF - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aF = bG - 4
	if aF == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
c:
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = 0
	m.StepsLeft = b - 1
	Fn10463(m, l0, o, l2)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bI {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Q == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+208))
	m.StepsLeft = b - 1
	aG = m.T0[bK].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(aG)
	if aG != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 4503599627370496
	aJ = -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = aJ
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return l0
m:
	U = 648
	goto n
o:
	X = 648
	goto p
q:
	m.StepsLeft = b - 1
	a0 = Fn10589(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn8961(m, a0, o, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a1
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
s:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == Z {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10398(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 25543456
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+532)))
	if a4 != 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = 0
	if base.B2i32(x == aa)|base.B2i32(x == 25542640) == aa {
		goto x
	}
y:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = 0
	if base.B2i32(y == ab)|base.B2i32(y == 25542640) == ab {
		goto z
	}
A:
	if f == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 25543456
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	if a5 != 2 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if g == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = 0
	if base.B2i32(z == ac)|base.B2i32(z == 25542640) == ac {
		goto B
	}
C:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = 0
	if base.B2i32(A == ad)|base.B2i32(A == 25542640) == ad {
		goto D
	}
E:
	if g == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25837860
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+356)))
	if a6&4 == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	ae = a7 - 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	ag = a9 - 4
	if ag == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 25543456
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	if ba != 2 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = 0
	if base.B2i32(B == ah)|base.B2i32(B == 25542640) == ah {
		goto F
	}
G:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = 0
	if base.B2i32(C == ai)|base.B2i32(C == 25542640) == ai {
		goto H
	}
I:
	if h == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if bb&4 == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+180))
	aj = bc - 4
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bd - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+180))
	al = be - 4
	if al == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
h:
	if c == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b - 1
	d = Fn1061(m, 564)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto w
	}
	bf = m.G0
	q = bf - 16
	m.G0 = q
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = 25543456
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+168)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25901288
	am = d + 316
	bi = m.G0
	r = bi - 32
	m.G0 = r
	an = *(*int32)(unsafe.Add(a, _consts[56]))
	if an == 0 {
		goto J
	}
	D = an
K:
	if am == D {
		goto L
	}
	E = d + 320
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bk != 2 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if i == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = 0
	if base.B2i32(F == ao)|base.B2i32(F == 25542640) == ao {
		goto M
	}
N:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = 0
	if base.B2i32(G == ap)|base.B2i32(G == 25542640) == ap {
		goto O
	}
P:
	if i == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
i:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bl)
	m.StepsLeft = b - 1
	Fn8478(m, E, D+4)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = r + 32
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+496)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = 25543456
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+356)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = 25837860
	aq = d + 492
	bo = m.G0
	s = bo - 32
	m.G0 = s
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	if ar == 0 {
		goto Q
	}
	H = ar
R:
	if aq == H {
		goto S
	}
	I = d + 496
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bq != 2 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if j == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = 0
	if base.B2i32(J == as)|base.B2i32(J == 25542640) == as {
		goto T
	}
U:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = 0
	if base.B2i32(K == at)|base.B2i32(K == 25542640) == at {
		goto V
	}
W:
	if j == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
j:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(br)
	m.StepsLeft = b - 1
	Fn8478(m, I, H+4)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = s + 32
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+532)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = 25543456
	au = d + 528
	bt = m.G0
	t = bt - 32
	m.G0 = t
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	if av == 0 {
		goto X
	}
	L = av
Y:
	if au == L {
		goto Z
	}
	N = d + 532
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bv != 2 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if k == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = 0
	if base.B2i32(O == aw)|base.B2i32(O == 25542640) == aw {
		goto aa
	}
ab:
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = 0
	if base.B2i32(P == ax)|base.B2i32(P == 25542640) == ax {
		goto ac
	}
ad:
	if k == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
k:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bw)
	m.StepsLeft = b - 1
	Fn8478(m, N, L+4)
	a = m.M
	b = m.StepsLeft
Z:
	m.G0 = t + 32
	ay = *(*int32)(unsafe.Add(a, _consts[56]))
	if ay != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	m.StepsLeft = b - 1
	bx = Fn8475(m, q+12)
	a = m.M
	b = m.StepsLeft
	az = bx
af:
	m.StepsLeft = b - 1
	Fn10401(m, d, az, 0, l2, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = d
	goto t
x:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	m.StepsLeft = b - 1
	bj = Fn8475(m, r+28)
	a = m.M
	b = m.StepsLeft
	D = bj
	goto K
M:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	m.StepsLeft = b - 1
	bp = Fn8475(m, s+28)
	a = m.M
	b = m.StepsLeft
	H = bp
	goto R
T:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	m.StepsLeft = b - 1
	bu = Fn8475(m, t+28)
	a = m.M
	b = m.StepsLeft
	L = bu
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	az = ay
	goto af
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+212))
	m.StepsLeft = b - 1
	bQ = m.T0[bM].(func(*base.Module, int32) float64)(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+328)) = bQ
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+216))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = bP
	goto v
}
func Fn10560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, b, ad, f, ae, af, ag, ah, ai, aj, y, d, z, i, o, ak int32
	var A, B, al, am, u, C, an, j, D, ao, ap, p, k, aq, E, F int32
	var G, ar, as, H, at, I, au, J, av, K, q, L, h, N, O, P int32
	var aw, ax, ay, az, aA, aB, aC, Q, r, g, R, S, l, aD, v, s int32
	var aE, T, aF, U, aG, aH, aI, aJ, V, aK, t, w, aL, aM, W, e int32
	var aN, aO, X, Y, aP, Z, aQ, aa, ab int32
	var n, x int64
	_, _ = ar, aN
	ac = m.G0
	b = ac - 464
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad <= 0 {
		goto l
	}
m:
	m.G0 = b + 464
	m.StepsLeft = c
	return l2
l:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(f)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+388)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+400)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(f)
	ae = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+458)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 248
	m.StepsLeft = c - 1
	Fn9336(m, l1, b+384, l4)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < af {
		goto a
	}
	m.StepsLeft = c - 1
	Fn9548(m, l0+80, b+96, l4)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if aj != 0 {
		goto n
	}
	y = b + 104
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah<<1 + y
	d = b + 32
	z = 8
	i = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	o = *(*int32)(unsafe.Add(a, uint32(b+z)))
	if o == 0 {
		goto p
	}
	A = -1
	B = base.B2i32(i == A)
	if B&1|base.B2i32(i < A) == 0 {
		goto q
	}
r:
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if p < 0 {
		goto s
	}
	k = p >> 5
t:
	if k != 0 {
		goto u
	}
	H = p
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if H&4 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = at - 4
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	J = au - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = av - 4
	if K == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
b:
	if l3 == 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872948
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if L <= q {
		goto w
	}
x:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(P)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	m.StepsLeft = c - 1
	aw = Fn9495(m, b+96, b+32, P)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872948
	r = l3
y:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(g == R)|base.B2i32(R < S) != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l == 0 {
		goto z
	}
	if l&3 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
B:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = c - 1
	m.T0[aH].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
a:
	e = b + 96
	*(*int32)(unsafe.Add(a, uint32(e))) = 25887292
	m.StepsLeft = c - 1
	aN = Fn9506(m, b+448)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 25882208
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+344)))
	if aO == 1 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879664
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aP == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if Z == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aQ != 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa != 25542640 {
		goto E
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ab == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
i:
	goto m
n:
	y = ai
	goto o
p:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ak)
	goto e
c:
	if j <= 1023 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	D = 65512
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 0
	goto e
I:
	if i != -1 {
		j = i
		goto c
	}
	u = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = u + 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(o+u))))
	if an != 0 {
		u = C
		goto J
	}
	j = (C - 2) >> 1
	goto c
q:
	if B|1 != 0 {
		goto I
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(o+i<<1))))
	if al == 0 {
		j = i
		goto c
	}
	goto r
G:
	D = j<<5 | 8
	goto H
s:
	k = ap
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p&2 != 0 {
		goto K
	}
	E = aq
L:
	F = 0
	if F < k {
		goto M
	}
	G = F
N:
	m.StepsLeft = c - 1
	ar = Fn8749(m, l2, E, k>>31&k, G)
	a = m.M
	c = m.StepsLeft
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = as
	goto v
K:
	E = b + 38
	goto L
M:
	G = k
	goto N
w:
	m.StepsLeft = c - 1
	h = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857492
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	m.StepsLeft = c - 1
	O = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	if O == N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	goto x
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	goto j
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = c - 1
	m.T0[aB].(func(*base.Module, int32, int32, int32, int32))(m, b+8, ax, ay, az)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aC = Fn9495(m, b+96, b+32, 0)
	a = m.M
	c = m.StepsLeft
	if aC != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872948
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q == 0 {
		goto a
	}
	r = Q
	goto y
d:
	w = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if w != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	if t != 0 {
		goto R
	}
	W = -1
S:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	goto a
z:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = c - 1
	m.T0[aJ].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	V = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V < aK {
		goto a
	}
	t = V
	goto d
k:
	if g == 0 {
		goto a
	}
	goto B
g:
	if S <= 0 {
		t = g
		goto d
	}
	goto k
T:
	v = 2
	s = aD + 12
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v+1 < l {
		goto V
	}
	T = 0
W:
	aF = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if aF < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto k
A:
	if l < 3 {
		t = g
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	goto T
V:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	T = aE
	goto W
X:
	U = v + 4
	if l <= U {
		goto g
	}
	v = U
	s = s + 16
	goto U
P:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = c - 1
	m.T0[aM].(func(*base.Module, int32))(m, w)
	a = m.M
	c = m.StepsLeft
	goto Q
R:
	W = 0
	goto S
C:
	X = *(*int32)(unsafe.Add(a, uint32(e)+336))
	if X != 25542640 {
		goto Y
	}
Z:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+344)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = Y
	goto D
Y:
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
	goto Z
E:
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto F
}
func Fn10855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, bA, q, r, Q, R, S, s, T, U, V, W, X, t, d int32
	var bB, Y, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af int32
	var bJ, ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, u int32
	var an, ao, ap, l, n, aq, v, g, ar, as, w, at, au, av, x, aw int32
	var ax, bR, y, ay, az, aA, aB, z, A, aC, h, aD, aE, bS, aF, bT int32
	var aG, bU, aH, bV, B, aI, aJ, aK, j, C, aL, bW, aM, aN, aO, aP int32
	var aQ, c, aR, aS, aT, bX, aU, bY, aV, bZ, aW, b0, aX, b1, aY, b2 int32
	var aZ, b3, a0, b4, a1, b5, a2, b6, a3, b7, a4, b8, a5, b9, a6, ca int32
	var a7, cb, a8, a9, cc, o, D, ba, bb, p, E, k, F, G, bc, bd int32
	var H, be, bf, bg, I, bh, bi, cd, J, bj, bk, bl, bm, K, L, bn int32
	var i, bo, bp, ce, bq, cf, br, cg, bs, ch, N, bt, bu, bv, O, P int32
	var bw, ci, cj, bx, by, bz int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	if l2 == 1 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bz = 1
h:
	m.StepsLeft = b
	return bz
f:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bA
	if 65520 < uint32(q) {
		goto i
	}
	r = q
j:
	Q = r + f
	R = Q << 16
	if 65520 < uint32(Q) {
		goto k
	}
	S = R
l:
	m.StepsLeft = b
	return S | r
i:
	r = q - 65521
	goto j
k:
	S = R + 983040
	goto l
g:
	if 16 <= uint32(l2) {
		goto m
	}
	if l2 == 0 {
		j = e
		C = f
		goto b
	}
	ar = l2 & 3
	if ar == 0 {
		goto n
	}
	as = l2
	w = l1
	at = e
	au = f
	av = ar
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	aw = w + x
	ax = as - x
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = at + bR
	ay = y + au
	az = av - x
	if az != 0 {
		as = ax
		w = aw
		at = y
		au = ay
		av = az
		goto o
	}
	aA = ax
	aB = aw
	z = y
	A = ay
p:
	if uint32(l2) < 4 {
		j = z
		C = A
		goto b
	}
	aC = aA
	h = aB
	aD = z
	aE = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aF = aD + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aG = aF + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aH = aG + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	B = aH + bV
	aI = B + (aH + (aG + (aF + aE)))
	aJ = 4
	aK = aC - aJ
	if aK != 0 {
		aC = aK
		h = h + aJ
		aD = B
		aE = aI
		goto q
	}
	j = B
	C = aI
b:
	aL = 65521
	bW = base.I32_rem_u_s(C, aL)
	if 65520 < uint32(j) {
		goto r
	}
	aM = j
s:
	m.StepsLeft = b
	return bW<<16 | aM
c:
	bz = by<<16 | bx
	goto h
a:
	bw = 65521
	ci = base.I32_rem_u_s(P, bw)
	cj = base.I32_rem_u_s(O, bw)
	bx = cj
	by = ci
	goto c
d:
	bc = k & 3
	if bc == 0 {
		goto t
	}
	bd = k
	H = E
	be = F
	bf = G
	bg = bc
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bh = H + I
	bi = bd - I
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = be + cd
	bj = J + bf
	bk = bg - I
	if bk != 0 {
		bd = bi
		H = bh
		be = J
		bf = bj
		bg = bk
		goto u
	}
	bl = bi
	bm = bh
	K = J
	L = bj
v:
	if uint32(k) < 4 {
		O = K
		P = L
		goto a
	}
	bn = bl
	i = bm
	bo = K
	bp = L
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bq = bo + ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	br = bq + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bs + ch
	bt = N + (bs + (br + (bq + bp)))
	bu = 4
	bv = bn - bu
	if bv != 0 {
		bn = bv
		i = i + bu
		bo = N
		bp = bt
		goto w
	}
	O = N
	P = bt
	goto a
e:
	c = aN
	aR = aO
	aS = aP
	aT = aQ
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aU = aS + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aV = aU + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aW = aV + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aX = aW + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aY = aX + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aZ = aY + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	a0 = aZ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	a1 = a0 + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	a2 = a1 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	a3 = a2 + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	a4 = a3 + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	a5 = a4 + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a6 = a5 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	a8 = a7 + cb
	a9 = 15
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+a9))))
	o = a8 + cc
	D = aU + aT + aV + aW + aX + aY + aZ + a0 + a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + o
	ba = 16
	bb = c + ba
	p = aR - ba
	if uint32(a9) < uint32(p) {
		c = bb
		aR = p
		aS = o
		aT = D
		goto x
	}
	if p == 0 {
		O = o
		P = D
		goto a
	}
	E = bb
	k = p
	F = o
	G = D
	goto d
m:
	if uint32(l2) < 5552 {
		aN = l1
		aO = l2
		aP = e
		aQ = f
		goto e
	}
	s = l1
	T = l2
	U = e
	V = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = U
	X = V
	t = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Y = W + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	Z = Y + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = am + bQ
	an = Y + X + Z + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + u
	ao = t + 16
	if ao != 5552 {
		W = u
		X = an
		t = ao
		goto z
	}
	ap = 65521
	l = base.I32_rem_u_s(an, ap)
	n = base.I32_rem_u_s(u, ap)
	aq = 5552
	v = s + aq
	g = T - aq
	if 5551 < uint32(g) {
		s = v
		T = g
		U = n
		V = l
		goto y
	}
	if g == 0 {
		bx = n
		by = l
		goto c
	}
	if 15 < uint32(g) {
		aN = v
		aO = g
		aP = n
		aQ = l
		goto e
	}
	E = v
	k = g
	F = n
	G = l
	goto d
n:
	aA = l2
	aB = l1
	z = e
	A = f
	goto p
r:
	aM = j - aL
	goto s
t:
	bl = k
	bm = E
	K = F
	L = G
	goto v
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, ad, p, ae, q, r, l, O, y, z, af, P, Q, ag int64
	var aO, A, ah, s, ai, aj, R, g, B, ak, al, t, aP, S, T, aQ int32
	var u, v, C, U, am, h, D, aR, an, i, ao, n, V, ap, aq, ar int32
	var E, W, c, F, j, X, aS, as, Y, at, au, Z, av, aw, ax, w int32
	var ay, az, G, aA, H, aa, I, e, aB, J, aT, aC, f, K, aD, aE int32
	var x, ab, d, L, k, ac, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, o float64
	N = 0
	aO = 1
	*(*uint8)(unsafe.Add(b, uint32(l7))) = uint8(aO)
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ah != 48 {
		u = A
		v = ah
		goto j
	}
	if l3 == 0 {
		goto q
	}
	R = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = R + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if l1 == g {
		goto k
	}
	B = R + 2
	if l1 == B {
		t = g
		goto g
	}
	ak = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if l3 != ak {
		goto s
	}
	al = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	if 55 < uint32(al) {
		t = g
		goto g
	}
	if 9 < uint32(al-48) {
		t = g
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = B
	t = B
g:
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	S = t
	T = aP
t:
	if T&255 == 48 {
		R = S
		goto r
	}
	u = S
	v = T
j:
	if v&248 != 48 {
		E = u
		r = N
		goto l
	}
	if l3 != 0 {
		goto u
	}
	n = u + 1
	V = v
	ae = N
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = base.I64_extend_i32_u(V)&255 + ae<<3 - 48
	ap = base.I32_wrap_i64(q >> 53)
	if ap != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	if l1 == n {
		l = q
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ar = n + 1
	if aq&248 == 48 {
		n = ar
		V = aq
		ae = q
		goto v
	}
	E = ar - 1
	r = q
l:
	if l4 != 0 {
		l = r
		goto e
	}
	if l5 == 0 {
		o = l6
		goto a
	}
	if l1 == E {
		l = r
		goto e
	}
	W = E
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*int8)(unsafe.Add(b, uint32(W))))
	if 128 <= c {
		goto y
	}
	if 33 <= uint32(c) {
		j = 0
		goto b
	}
	j = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(c)) % 64)))
b:
	if j&1 == 0 {
		o = l6
		goto a
	}
	X = W + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = X
	if l1 != X {
		W = X
		goto x
	}
	l = r
e:
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(l7))) = uint8(aS)
	aK = base.B2i32(l == 0)
	Q = l
z:
	if l2 != 0 {
		goto A
	}
	ag = Q
B:
	m.StepsLeft = a
	return base.F64_convert_i64_s(ag)
k:
	aQ = 0
	*(*uint8)(unsafe.Add(b, uint32(l7))) = uint8(aQ)
	if l2 != 0 {
		goto C
	}
	aL = float64(0)
D:
	m.StepsLeft = a
	return aL
q:
	s = A + 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	if l1 == s {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aj = s + 1
	if ai == 48 {
		s = aj
		goto E
	}
	u = aj - 1
	v = ai
	goto j
s:
	S = g
	T = ak
	goto t
C:
	aL = math.Float64frombits(uint64(0x8000000000000000))
	goto D
a:
	m.StepsLeft = a
	return o
m:
	au = 1
	if 2 <= Y {
		goto F
	}
	w = au
G:
	y = O >> (uint(base.I64_extend_i32_u(w)) % 64)
	ay = -1
	az = base.I32_wrap_i64(O) & int32(int64(ay<<(uint(w)%32))^int64(ay))
	G = as
	aA = at
	H = w
	aa = 1
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == 0 {
		goto I
	}
	e = G + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	aB = aA & 255
	if base.B2i32(l1 == e)|base.B2i32(uint32(aB) < 48) == 0 {
		goto J
	}
	if base.B2i32(l1 == e)|base.B2i32(47 < uint32(aB)) != 0 {
		x = e
		goto h
	}
	f = e
d:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(55 < uint32(K))|base.B2i32(9 < uint32(base.I32_extend8_s(K)-48)) != 0 {
		x = f
		goto h
	}
	aD = 2147483644
	if aD <= H {
		goto K
	}
	aE = H
L:
	G = f
	aA = K
	H = aE + 3
	aa = aa & base.B2i32(K == 48)
	goto H
w:
	as = n - 1
	Y = ap
	at = V
	O = q
	goto m
u:
	C = u
	U = v
	ad = N
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = base.I64_extend_i32_u(U)&255 + ad<<3 - 48
	am = base.I32_wrap_i64(p >> 53)
	if am != 0 {
		as = C
		Y = am
		at = U
		O = p
		goto m
	}
	h = C + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	if l1 == h {
		l = p
		goto e
	}
	D = C + 2
	if l1 == D {
		i = h
		goto f
	}
	aR = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if l3 != aR {
		i = h
		goto f
	}
	an = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	if 55 < uint32(an) {
		i = h
		goto f
	}
	if 9 < uint32(an-48) {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = D
	i = D
f:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ao&248 == 48 {
		C = i
		U = ao
		ad = p
		goto M
	}
	E = i
	r = p
	goto l
y:
	F = 1
	if c <= 8191 {
		goto N
	}
	switch c + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		j = F
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto n
	default:
	}
	if base.B2i32(c == 12288)|base.B2i32(c == 65279) != 0 {
		j = F
		goto b
	}
n:
	j = 0
	goto b
N:
	if base.B2i32(c == 160)|base.B2i32(c == 5760) != 0 {
		j = F
		goto b
	}
	if c != 6158 {
		goto n
	}
	j = F
	goto b
F:
	Z = Y
	av = au
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 1
	ax = av + aw
	if 3 < uint32(Z) {
		Z = int32(uint32(Z) >> (uint(aw) % 32))
		av = ax
		goto O
	}
	w = ax
	goto G
P:
	if l4 != 0 {
		goto i
	}
	if l5 != 0 {
		goto Q
	}
	if l1 != x {
		o = l6
		goto a
	}
i:
	aF = 1
	aG = aF << (uint(w-aF) % 32)
	if aG < az {
		goto R
	}
	if aG != az {
		z = y
		goto o
	}
	z = y + base.I64_extend_i32_u(base.I32_wrap_i64(y)|(aa^-1))&1
o:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(l7))) = uint8(aH)
	af = int64(uint64(z) >> 53)
	P = z >> (uint(af&1) % 64)
	aI = base.B2i32(P == 0)
	aJ = H + base.I32_wrap_i64(af)&1
	if base.B2i32(aJ == aH)|aI != 0 {
		aK = aI
		Q = P
		goto z
	}
	m.StepsLeft = a - 1
	aM = Fn957(m, base.F64_convert_i64_s(P), aJ)
	b = m.M
	a = m.StepsLeft
	if l2 != 0 {
		goto S
	}
	aN = aM
T:
	o = aN
	goto a
h:
	goto P
I:
	I = G + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = I
	if l1 != I {
		f = I
		goto d
	}
	x = I
	goto h
J:
	J = G + 2
	if J == l1 {
		f = e
		goto d
	}
	aT = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if aT != l3 {
		f = e
		goto d
	}
	aC = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	if base.B2i32(55 < uint32(aC))|base.B2i32(9 < uint32(aC-48)) != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	f = J
	goto d
K:
	aE = aD
	goto L
Q:
	if l1 == x {
		goto i
	}
	ab = x
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(ab))))
	if 128 <= d {
		goto V
	}
	if 33 <= uint32(d) {
		k = 0
		goto c
	}
	k = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(d)) % 64)))
c:
	if k&1 == 0 {
		o = l6
		goto a
	}
	ac = ab + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = ac
	if l1 != ac {
		ab = ac
		goto U
	}
	goto i
V:
	L = 1
	if d <= 8191 {
		goto W
	}
	switch d + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		k = L
		goto c
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto p
	default:
	}
	if base.B2i32(d == 12288)|base.B2i32(d == 65279) != 0 {
		k = L
		goto c
	}
p:
	k = 0
	goto c
W:
	if base.B2i32(d == 160)|base.B2i32(d == 5760) != 0 {
		k = L
		goto c
	}
	if d != 6158 {
		goto p
	}
	k = L
	goto c
R:
	z = y + 1
	goto o
S:
	aN = base.F64_neg(aM)
	goto T
A:
	if aK != 0 {
		o = math.Float64frombits(uint64(0x8000000000000000))
		goto a
	}
	ag = 0 - Q
	goto B
}
