//go:build !arm64 && !amd64

package p101

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p100"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aR, d, af, ag, ah, r, s, aS, A, aT, aU, N, O, aV, aW int32
	var ai, t, aX, k, l, aj, ak, P, aY, aZ, n, a0, a1, a2, al, a3 int32
	var a4, a5, am, u, a6, h, a7, a8, a9, ba, bb, bc, v, an, ao, B int32
	var bd, be, j, bf, Q, bg, C, bh, c, f, D, ap, bi, bj, bk, aq int32
	var E, F, bl, bm, bn, G, bo, bp, bq, o, br, bs, bt, bu, ar, as int32
	var bv, bw, bx, at, by, bz, e, R, H, bA, au, bB, av, bC, bD, bE int32
	var bF, S, bG, bH, bI, bJ, aw, ax, ay, T, bK, bL, az, bM, bN, bO int32
	var bP, U, aA, bQ, I, bR, bS, V, w, bT, bU, p, bV, bW, bX, bY int32
	var bZ, b0, W, J, aB, b1, b2, X, x, b3, b4, q, b5, b6, b7, b8 int32
	var b9, Y, ca, cb, cc, cd, aC, ce, cf, Z, aa, ab, cg, aD, ch, ci int32
	var cj, aE, i, g, ck, cl, cm, cn, co, aF, aG, cp, aH, aI, cq, K int32
	var cr, aJ, cs, aK, ct, cu, ac, aL, aM, aN, cv, cw, cx, cy int32
	var ad, y, aO, cz, cA, cB, cC, cD, cE, cF, L, z, cG, aP, aQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, aY, a6, bs, bT, bU, bV, bW, bX, b3, b4, b5, b6, b7, cr, cE
	ae = 0
	ad = 0
	aR = m.G0
	d = aR - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ad
	af = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	ag = l0
	ah = af
	r = ae
	y = ad
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah) <= uint32(ag) {
		goto c
	}
	s = d + 48
	aS = m.G0
	A = aS - 16
	m.G0 = A
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(aU) <= uint32(aT) {
		O = 0
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn33(m, s, A+8)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		O = N
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(A)+8))
	cz = int64(uint64(aO) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(cz)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = base.I32_wrap_i64(aO) & 7
	O = N
d:
	m.G0 = A + 16
	if O == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch aV - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	h = d + 48
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch a7 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 5:
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bc
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	an = v
m:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ao) < uint32(an) {
		goto n
	}
o:
	B = r
	L = y
b:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	be = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ag = be
	ah = bd
	r = B
	y = L
	goto e
p:
	j = d + 36
	bf = *(*int32)(unsafe.Add(a, uint32(d)+64))
	Q = d - -64
	bg = int32(*(*int8)(unsafe.Add(a, uint32(d)+75)))
	if bg < 0 {
		goto q
	}
	C = Q
r:
	bh = m.G0
	c = bh - 144
	m.G0 = c
	f = base.I32_wrap_i64(y)
	if f != 0 {
		goto s
	}
t:
	ap = 8393617
	m.StepsLeft = b - 1
	bi = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, j, ap, bi)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = c + 144
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	i = d + 24
	g = d + 12
	ck = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aE <= ck {
		goto v
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn618(m, g, cm, cn)
	a = m.M
	b = m.StepsLeft
w:
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aF < 0 {
		goto x
	}
	aG = aF
y:
	if aG != 0 {
		goto z
	}
A:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if ct < 0 {
		goto B
	}
C:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aL == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aP = base.I64_extend_i32_u(aL) | base.I64_extend_i32_u(ac)<<32
E:
	aQ = aP
F:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN != 0 {
		goto G
	}
H:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if cv < 0 {
		goto I
	}
J:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(Q)+11)))
	if cx < 0 {
		goto K
	}
L:
	m.G0 = d + 80
	m.StepsLeft = b
	return aQ
c:
	goto p
h:
	a5 = m.G0
	am = 16
	u = a5 - am
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	a6 = Fn33(m, d+48, u+8)
	a = m.M
	b = m.StepsLeft
	cD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + am
	B = base.I32_wrap_i64(cD)
	L = y
	goto b
g:
	k = d + 36
	l = d + 48
	m.StepsLeft = b - 1
	cB = Fn28(m, l)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	P = base.I32_wrap_i64(cB)
	if uint32(aj) < uint32(ak+P) {
		goto M
	}
	m.StepsLeft = b - 1
	Fn609(m, k, ak, P)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + P
N:
	n = d - -64
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(n)+11)))
	if a0 < 0 {
		goto O
	}
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a2
	cC = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cC
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if a3 < 0 {
		goto Q
	}
R:
	B = r
	L = y
	goto b
f:
	aW = m.G0
	ai = 16
	t = aW - ai
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b - 1
	aX = Fn33(m, d+48, t+8)
	a = m.M
	b = m.StepsLeft
	cA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + ai
	B = r
	L = cA
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	m.StepsLeft = b - 1
	aY = Fn40(m, k, 8637602)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto P
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto R
l:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	v = bb + 4
	goto a
k:
	m.StepsLeft = b - 1
	cF = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	v = ba + base.I32_wrap_i64(cF)
	goto a
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	v = a9 + 8
	goto a
i:
	m.StepsLeft = b - 1
	cE = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	an = a8
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	goto o
q:
	C = bf
	goto r
S:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = D + 12
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bk
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c + 132
	E = c + 124
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	bl = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	G = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+792))
	*(*int32)(unsafe.Add(a, uint32(G)+792)) = bo + 1
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bq == 0 {
		goto T
	}
U:
	e = c + 60
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+15)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = 16777217
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	au = bA | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(au)
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+37)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4294967297
	if bB != 0 {
		goto V
	}
	av = H
W:
	bC = au&249 | av
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+118)))
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bE == 1 {
		goto X
	}
Y:
	S = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if S != 0 {
		goto Z
	}
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+117)))
	if bI&1 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8573009
	if C != 0 {
		goto ad
	}
	aw = 8637602
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ax)
	if C != 0 {
		goto af
	}
	ay = ax
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T + 52
	bK = *(*int32)(unsafe.Add(a, uint32(T)+52))
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	az = c + 40
	m.StepsLeft = b - 1
	bM = Fn6451(m, bL, e, c+48, az)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto ah
	}
ai:
	U = c + 16
	aA = 8637602
	m.StepsLeft = b - 1
	bQ = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, U, aA, bQ)
	a = m.M
	b = m.StepsLeft
	I = c + 4
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn84(m, I, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.G0
	V = bS - 16
	m.G0 = V
	m.StepsLeft = b - 1
	w = Fn40(m, j, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bT = Fn612(m, w, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bU = Fn612(m, w, 8582551)
	a = m.M
	b = m.StepsLeft
	p = V + 4
	m.StepsLeft = b - 1
	Fn85(m, p, 8415160, U, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, w, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bV = Fn610(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, p, 8455847, I, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, w, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bW = Fn610(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bX = Fn612(m, w, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + 16
	bY = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if bY < 0 {
		goto aj
	}
ak:
	Y = U
al:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(Y)+11)))
	if ca < 0 {
		goto am
	}
an:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	aC = c + 48
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if ce == 1 {
		goto ao
	}
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ab
	if ab != 0 {
		goto aq
	}
	aD = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(Z)+84)) = aD
	if aa != 0 {
		goto as
	}
at:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	goto u
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != 0 {
		goto S
	}
	goto t
T:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	br = 0
	bs = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o)+1260)), base.Ui32(int32(8))))
	bt = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+1276)), uint32(bt))
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	m.StepsLeft = b - 1
	ar = Fn1044(m, bu)
	a = m.M
	b = m.StepsLeft
	if ar == br {
		goto au
	}
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(by+40))) = ar
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
av:
	goto U
aw:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bz+40))) = at
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
au:
	as = *(*int32)(unsafe.Add(a, uint32(o)+1268))
	if base.B2i32(as == 2)|base.B2i32(uint32(as-4) < 4294967293) == 0 {
		goto ay
	}
az:
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	m.StepsLeft = b - 1
	at = Fn1046(m, bx)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn7353(m, o)
	a = m.M
	b = m.StepsLeft
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+1268)) = 2
	bv = *(*int32)(unsafe.Add(a, uint32(o)+1264))
	m.StepsLeft = b - 1
	bw = Fn1033(m, bv)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto ax
	}
	goto az
V:
	av = 2
	goto W
X:
	bF = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bF)
	goto Y
Z:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+48)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+66)))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bH)
	goto aa
ab:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bJ)
	goto ac
ad:
	aw = C
	goto ae
af:
	ay = r
	goto ag
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	W = c + 16
	m.StepsLeft = b - 1
	Fn90(m, b0, az, W)
	a = m.M
	b = m.StepsLeft
	J = c + 4
	aB = 8637602
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, J, aB, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.G0
	X = b2 - 16
	m.G0 = X
	m.StepsLeft = b - 1
	x = Fn40(m, j, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn612(m, x, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b4 = Fn612(m, x, 8582551)
	a = m.M
	b = m.StepsLeft
	q = X + 4
	m.StepsLeft = b - 1
	Fn85(m, q, 8415160, W, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, x, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b5 = Fn610(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, q, 8455847, J, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, x, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b6 = Fn610(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn612(m, x, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(J)+11)))
	if b8 < 0 {
		goto aB
	}
aC:
	Y = W
	goto al
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6738(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+1100))
	if base.B2i32(1 < bP) == 0 {
		goto aA
	}
	goto ai
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto ak
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto aC
am:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aD = cg
	goto ar
as:
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+792))
	*(*int32)(unsafe.Add(a, uint32(aa)+792)) = ch - 1
	goto at
v:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cl
	cG = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cG
	goto w
x:
	aG = co
	goto y
z:
	m.StepsLeft = b - 1
	Fn34(m, i, 1, 2)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aH < 0 {
		goto aD
	}
	aI = aH
aE:
	m.StepsLeft = b - 1
	Fn35(m, i, base.I64_extend_i32_u(aI))
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	K = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	cr = base.B2i32(K < 0)
	if K < 0 {
		goto aF
	}
	aJ = g
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K < 0 {
		goto aH
	}
	aK = K
aI:
	m.StepsLeft = b - 1
	Fn46(m, i, aJ, aK)
	a = m.M
	b = m.StepsLeft
	goto A
aD:
	aI = cp
	goto aE
aF:
	aJ = cq
	goto aG
aH:
	aK = cs
	goto aI
B:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	if ac == 0 {
		aP = 0
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	aQ = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto H
I:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto L
}
func Fn151(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, j, g, aT, T, U, aU, u, aV, A, aW, B, V, W, C, f int32
	var aX, X, Y, D, Z, aY, aa, aZ, E, F, ab, h, a0, ac, ad, ae int32
	var G, af, a1, ag, k, a2, ah, ai, a3, H, v, a4, aj, ak, n, a5 int32
	var al, am, an, ao, o, a6, a7, a8, ap, a9, I, aq, ba, bb, ar, as int32
	var i, at, l, bc, au, av, bd, J, w, be, aw, ax, p, bf, ay, az int32
	var aA, aB, q, bg, e, aC, bh, aD, K, aE, x, r, bi, bj, bk, bl int32
	var aF, aG, bm, L, d, s, bn, c, bo, bp, bq, N, br, bs, aH, aI int32
	var aJ, t, bt, bu, bv, O, aK, P, Q, aL, aM, y, bw, bx, by, bz int32
	var aN, bA, bB, aO, R, bC, aP, bD, bE, bF, bG, bH, bI, bJ, z, S int32
	var bK, bL, bM, bN, bO, aQ, bP, bQ int32
	var bR, aR, bS, bT, bU int64
	_, _ = aV, ba
	aS = m.G0
	j = aS - 16
	m.G0 = j
	g = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if T < 0 {
		goto c
	}
	U = T
d:
	if uint32(g) <= uint32(U) {
		goto e
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return
c:
	U = aT
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	aV = base.B2i32(u < 0)
	if u < 0 {
		goto f
	}
	A = u
g:
	if uint32(g) <= uint32(A) {
		goto h
	}
	C = -1
i:
	f = j + 4
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if X < 0 {
		goto j
	}
	Y = X
k:
	if C == -1 {
		goto l
	}
	D = C
m:
	Z = D - g
	aY = m.G0
	aa = aY - 16
	m.G0 = aa
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if E < 0 {
		goto n
	}
	F = E
o:
	if uint32(g) <= uint32(F) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = aU
	goto g
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < 0 {
		goto q
	}
	B = l1
r:
	m.StepsLeft = b - 1
	V = Fn1010(m, B+g, 47, A-g)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto s
	}
	W = -1
t:
	C = W
	goto i
q:
	B = aW
	goto r
s:
	W = V - B
	goto t
j:
	Y = aX
	goto k
l:
	D = Y
	goto m
u:
	ag = 8582254
	m.StepsLeft = b - 1
	k = Fn1018(m, ag)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if ah < 0 {
		goto v
	}
	ai = ah
w:
	if k == ai {
		goto x
	}
	ao = 1
y:
	if ao == 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(j)+15)))
	if ar < 0 {
		goto A
	}
	as = ar
B:
	if as == 0 {
		goto a
	}
	i = j + 4
	at = 8582255
	m.StepsLeft = b - 1
	l = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if au < 0 {
		goto C
	}
	av = au
D:
	if l == av {
		goto E
	}
	aB = 1
F:
	if aB == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = m.G0
	e = bg - 48
	m.G0 = e
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = i
	aD = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	if uint32(aC) < uint32(bh) {
		goto G
	}
	L = e + 32
	d = *(*int32)(unsafe.Add(a, uint32(L)+8))
	s = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bn = m.G0
	c = bn - 16
	m.G0 = c
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = base.I32_div_s(bo-bp, int32(12))
	N = bq + 1
	if 357913942 <= uint32(N) {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = base.I32_div_s(br-bs, int32(12))
	aI = aH << 1
	if uint32(N) < uint32(aI) {
		goto I
	}
	aJ = N
J:
	if 178956970 <= uint32(aH) {
		goto K
	}
	t = aJ
L:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = base.I32_div_s(bt-bu, int32(12))
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	if t != 0 {
		goto M
	}
	Q = 0
N:
	aL = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + t*aL
	aM = Q + bv*aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	if 0 <= bw {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fn618(m, y, by, bz)
	a = m.M
	b = m.StepsLeft
P:
	aN = 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + aN
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bB - aO
	bC = base.I32_div_s(R, int32(-12))
	aP = bA + bC*aN
	if R != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bF
	bU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bU
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = bJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != bI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bH
U:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bO
	m.G0 = e + 48
a:
	aQ = j + 4
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+11)))
	if bP < 0 {
		goto V
	}
W:
	g = D + 1
	goto b
X:
	m.G0 = aa + 16
	goto u
Y:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = aZ
	goto o
p:
	ab = F - g
	if uint32(ab) < uint32(Z) {
		goto Z
	}
	h = Z
aa:
	if 2147483639 <= uint32(h) {
		goto Y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= 10 {
		goto ab
	}
	ac = 2147483640
	ad = h & ac
	m.StepsLeft = b - 1
	ae = Fn909(m, ad+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad - ac
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	G = ae
ac:
	if h != 0 {
		goto ad
	}
ae:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+h))) = uint8(a1)
	goto X
Z:
	h = ab
	goto aa
ab:
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(h)
	G = f
	goto ac
ad:
	if E < 0 {
		goto af
	}
	af = l1
ag:
	base.MemoryCopy(m, G, af+g, h)
	goto ae
af:
	af = a0
	goto ag
v:
	ai = a2
	goto w
x:
	if k != -1 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if H < 0 {
		goto ak
	}
	aj = f
al:
	ak = -1
	if v == ak {
		goto am
	}
	n = v
an:
	a5 = base.B2i32(uint32(k) < uint32(n))
	if uint32(k) < uint32(n) {
		goto ao
	}
	al = n
ap:
	m.StepsLeft = b - 1
	am = Fn1011(m, aj, ag, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto aq
	}
	an = a5 - base.B2i32(uint32(n) < uint32(k))
ar:
	ao = an
	goto y
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if H < 0 {
		goto as
	}
	v = H
at:
	if 0 <= uint32(v) {
		goto aj
	}
	goto ai
as:
	v = a3
	goto at
ak:
	aj = a4
	goto al
am:
	n = ak
	goto an
ao:
	al = k
	goto ap
aq:
	an = am
	goto ar
z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6 == a7 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = a8 - 12
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = a9
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == I {
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
		goto a
	}
	aq = I - 12
	m.StepsLeft = b - 1
	ba = Fn610(m, aq)
	a = m.M
	b = m.StepsLeft
	I = aq
	goto au
A:
	as = bb
	goto B
C:
	av = bc
	goto D
E:
	if l != -1 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if J < 0 {
		goto ay
	}
	aw = i
az:
	ax = -1
	if w == ax {
		goto aA
	}
	p = w
aB:
	bf = base.B2i32(uint32(l) < uint32(p))
	if uint32(l) < uint32(p) {
		goto aC
	}
	ay = p
aD:
	m.StepsLeft = b - 1
	az = Fn1011(m, aw, at, ay)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto aE
	}
	aA = bf - base.B2i32(uint32(p) < uint32(l))
aF:
	aB = aA
	goto F
av:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if J < 0 {
		goto aG
	}
	w = J
aH:
	if 0 <= uint32(w) {
		goto ax
	}
	goto aw
aG:
	w = bd
	goto aH
ay:
	aw = be
	goto az
aA:
	p = ax
	goto aB
aC:
	ay = l
	goto aD
aE:
	aA = az
	goto aF
G:
	K = e + 16
	aE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(r)+11)))
	if 0 <= bi {
		goto aI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn618(m, x, bk, bl)
	a = m.M
	b = m.StepsLeft
aJ:
	aF = 12
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = x + aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + aF
	goto U
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bj
	bR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bR
	goto aJ
H:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aJ = aI
	goto J
K:
	t = 357913941
	goto L
M:
	if 357913942 <= uint32(t) {
		goto aK
	}
	O = t * 12
	aK = 0
	m.StepsLeft = b - 1
	P = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	if P|base.B2i32(O == aK) == aK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	goto N
aK:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn10870(m, O)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bx
	bS = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bS
	goto P
Q:
	base.MemoryCopy(m, aP, aO, R)
	goto R
T:
	S = z - 12
	bK = int32(*(*int8)(unsafe.Add(a, uint32(S)+11)))
	if bK < 0 {
		goto aM
	}
aN:
	z = S
	goto S
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto aN
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto W
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var l, r, s, aM, aN, aO, b, c, d, o, p, B, C, D, E, t int32
	var u, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, f, g, n, q, W, X, Y, Z, v, w, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, h, i, aq, ar, as int32
	var at, au, x, y, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, j, k, z, aL, A int32
	if 8 <= uint32(l3) {
		goto j
	}
	b = l0
	c = l1
	d = l2
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p != o {
		t = p
		u = o
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B != C {
		t = C
		u = B
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if D == E {
		goto l
	}
	t = E
	u = D
d:
	n = base.B2i32(uint32(u) < uint32(t))
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != q {
		v = p
		w = q
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if W != X {
		v = X
		w = W
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y == Z {
		goto m
	}
	v = Z
	w = Y
f:
	aq = base.B2i32(uint32(w) < uint32(v))
n:
	if aq != n {
		A = b
		goto g
	}
o:
	if q != o {
		x = q
		y = o
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ar != as {
		x = ar
		y = as
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if at == au {
		goto p
	}
	x = at
	y = au
h:
	z = base.B2i32(uint32(x) < uint32(y))
i:
	if z^n != 0 {
		goto q
	}
	aL = c
r:
	A = aL
g:
	m.StepsLeft = e
	return A
j:
	l = int32(uint32(l3) >> 3)
	r = l * 44
	s = l * 77
	m.StepsLeft = e - 1
	aM = Fn225(m, l0, l0+r, l0+s, l)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	aN = Fn225(m, l1, l1+r, l1+s, l)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	aO = Fn225(m, l2, l2+r, l2+s, l)
	a = m.M
	e = m.StepsLeft
	b = aM
	c = aN
	d = aO
	goto k
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if F != G {
		f = G
		g = F
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H != I {
		f = I
		g = H
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if J != K {
		f = K
		g = J
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if L != N {
		f = N
		g = L
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if O != P {
		f = P
		g = O
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != R {
		f = R
		g = Q
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if S != T {
		f = T
		g = S
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if U == V {
		n = 0
		goto e
	}
	f = V
	g = U
b:
	n = base.B2i32(uint32(g) < uint32(f))
	goto e
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aa != ab {
		h = aa
		i = ab
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac != ad {
		h = ac
		i = ad
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ae != af {
		h = ae
		i = af
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ag != ah {
		h = ag
		i = ah
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ai != aj {
		h = ai
		i = aj
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ak != al {
		h = ak
		i = al
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if am != an {
		h = am
		i = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ao != ap {
		h = ao
		i = ap
		goto a
	}
	if n == 0 {
		goto o
	}
	A = b
	goto g
a:
	aq = base.B2i32(uint32(h) < uint32(i))
	goto n
p:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if av != aw {
		j = av
		k = aw
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax != ay {
		j = ax
		k = ay
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if az != aA {
		j = az
		k = aA
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aB != aC {
		j = aB
		k = aC
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aD != aE {
		j = aD
		k = aE
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aF != aG {
		j = aF
		k = aG
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aH != aI {
		j = aH
		k = aI
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aJ == aK {
		z = 0
		goto i
	}
	j = aJ
	k = aK
c:
	z = base.B2i32(uint32(j) < uint32(k))
	goto i
q:
	aL = d
	goto r
}
func Fn229(m *base.Module, l0 int32, l1 int32) {
	k := m.StepsLeft
	a := m.M
	var j, h, D, p, E, q, F, r, s, ah, ai, aj, t, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, d, e, l, n int32
	var o, u, v, w, x, y, z, A, ak, b, i, W, X, Y, B, C int32
	var Z, aa, ab, ac, ad, ae, af, ag, f, g, al, c int32
	var am, an int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = l1 - 11
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != j {
		r = j
		s = D
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1-10))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if p != E {
		r = E
		s = p
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1-9))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if q == F {
		goto h
	}
	r = F
	s = q
e:
	if uint32(r) <= uint32(s) {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	l = aj
	n = ai
	o = ah
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = am
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+7)) = ak
	if l0 == h {
		goto j
	}
	b = h
k:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	i = b - 11
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != W {
		B = j
		C = W
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b-10))))
	if X != l&255 {
		B = l
		C = X
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b-9))))
	if n == Y {
		goto l
	}
	B = n
	C = Y
f:
	if uint32(C) < uint32(B&255) {
		goto g
	}
	c = b
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
d:
	m.StepsLeft = k
	return
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1-8))))
	if G != t {
		d = t
		e = G
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1-7))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if H != I {
		d = I
		e = H
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1-6))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J != K {
		d = K
		e = J
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1-5))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if L != N {
		d = N
		e = L
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1-4))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if O != P {
		d = P
		e = O
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1-3))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != R {
		d = R
		e = Q
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1-2))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S != T {
		d = T
		e = S
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1-1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if U == V {
		goto d
	}
	d = V
	e = U
b:
	if uint32(d) <= uint32(e) {
		goto d
	}
	l = p
	n = q
	o = t
	goto i
j:
	c = h
	goto c
m:
	c = i
	goto c
g:
	al = *(*int32)(unsafe.Add(a, uint32(i)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+7)) = al
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	if l0 != i {
		b = i
		goto k
	}
	goto m
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if o != Z {
		f = o
		g = Z
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-7))))
	if x != aa {
		f = x
		g = aa
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b-6))))
	if w != ab {
		f = w
		g = ab
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b-5))))
	if v != ac {
		f = v
		g = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if u != ad {
		f = u
		g = ad
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b-3))))
	if A != ae {
		f = A
		g = ae
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if z != af {
		f = z
		g = af
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if y != ag {
		f = y
		g = ag
		goto a
	}
	c = b
	goto c
a:
	if uint32(g) < uint32(f&255) {
		goto g
	}
	c = b
	goto c
}
func Fn259(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, R, ah, h, bb, S, T, bc, ai, bd, A, be, bf, r int32
	var aj, bg, U, bh, ak, bi, B, bj, bk, s, bl, al, am, an, t, bm int32
	var V, ao, ap, bn, aq, bo, u, W, e, k, v, C, D, ar, X, l int32
	var as, at, au, av, aw, ax, ay, E, az, F, bp, bq, Y, aA, aB, aC int32
	var br, bs, bt, bu, aD, i, aE, bv, Z, aF, bw, bx, aa, aG, aH, by int32
	var w, ab, f, n, x, G, H, aI, ac, o, aJ, aK, aL, aM, aN, aO int32
	var aP, I, aQ, J, bz, bA, K, L, aR, aS, bB, aT, aU, aV, ad, aW int32
	var aX, aY, bC, y, ae, g, p, z, N, O, aZ, af, q, a0, a1, a2 int32
	var a3, a4, a5, a6, P, a7, Q, bD, bE, ag, a8, a9, ba, bF int32
	var bG int64
	_, _, _, _, _ = bb, bm, bv, bx, bG
	d = l0 + 120
	j = l0 + 196
	c = l0 + 116
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = base.B2i32(10 < uint32(h))
	if 10 < uint32(h) {
		goto x
	}
	S = h
y:
	if S == 0 {
		goto z
	}
	if 10 < uint32(h) {
		goto A
	}
	aj = c
B:
	bg = *(*int32)(unsafe.Add(a, uint32(S<<3+aj-4)))
	if bg&1073741312 == 55296 {
		goto n
	}
	aD = ah
	i = h
	aE = R
C:
	bv = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto D
	}
	Z = c
E:
	if 10 < uint32(i) {
		goto F
	}
	aF = i
G:
	if aF != 0 {
		goto H
	}
I:
	bx = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto J
	}
	aa = j
K:
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 10 < uint32(i) {
		goto L
	}
	aH = 10
M:
	if aG == aH {
		goto N
	}
	K = aG
	L = Z
	aR = aa
O:
	if K == 0 {
		goto o
	}
	aS = K << 3
	if aS == 0 {
		goto o
	}
	base.MemoryCopy(m, L+8, L, aS)
o:
	*(*int32)(unsafe.Add(a, uint32(aR))) = K + 1
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	m.StepsLeft = b - 1
	bG = Fn260(m, l0)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b
	return
p:
	if 10 < uint32(h) {
		goto P
	}
	ad = j
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 10 < uint32(h) {
		goto R
	}
	aX = 10
S:
	if aW != aX {
		goto T
	}
	bC = m.G0
	y = bC - 16
	m.G0 = y
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(g) {
		goto U
	}
	p = g
V:
	if p == -1 {
		goto q
	}
	if p != 0 {
		goto W
	}
	z = 0
X:
	if z == -1 {
		goto q
	}
	N = z + 1
	if uint32(N) < uint32(p) {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = 10
	if uint32(g) <= uint32(aZ) {
		goto Z
	}
	af = g
aa:
	if 10 <= uint32(z) {
		goto ab
	}
	if 11 <= uint32(g) {
		goto ac
	}
h:
	m.G0 = y + 16
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = d
	a8 = bD
	a9 = bE
ad:
	ba = a9 + a8<<3
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ba))) = aV
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF + 1
	if aU != 0 {
		goto w
	}
	goto g
ae:
	bB = base.B2i32(r&1073741312 == 55296)
	if r&1073741312 == 55296 {
		goto af
	}
	aT = 0
ag:
	aU = bB
	aV = aT | A
	goto p
x:
	S = ah
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if T == bc {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+int32(uint32(A)>>5)&6))))
	r = *(*int32)(unsafe.Add(a, uint32(bd+(A&63+bf)<<2)))
	if r&1073741568 != 55552 {
		goto ae
	}
	aU = 1
	aV = A | -16777216
	goto p
A:
	aj = R
	goto B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U != bh {
		goto ah
	}
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bt
	i = bs
	aE = bu
	goto C
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(B)>>5)&6))))
	s = *(*int32)(unsafe.Add(a, uint32(bi+(B&63+bk)<<2)))
	if s&1073741568 == 55552 {
		goto aj
	}
	bl = base.B2i32(s&1073741312 == 55296)
	if s&1073741312 == 55296 {
		goto ak
	}
	al = 0
al:
	am = bl
	an = al | B
am:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = base.B2i32(10 < uint32(t))
	if 10 < uint32(t) {
		goto an
	}
	V = j
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 10 < uint32(t) {
		goto ap
	}
	ap = 10
aq:
	if ao != ap {
		goto ar
	}
	bo = m.G0
	u = bo - 16
	m.G0 = u
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(e) {
		goto as
	}
	k = e
at:
	if k == -1 {
		goto r
	}
	if k != 0 {
		goto au
	}
	v = 0
av:
	if v == -1 {
		goto r
	}
	C = v + 1
	if uint32(C) < uint32(k) {
		goto aw
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 10
	if uint32(e) <= uint32(ar) {
		goto ax
	}
	X = e
ay:
	if 10 <= uint32(v) {
		goto az
	}
	if 11 <= uint32(e) {
		goto aA
	}
i:
	m.G0 = u + 16
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = d
	aA = bp
	aB = bq
aB:
	aC = aB + aA<<3
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aC))) = an
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = br + 1
	if am != 0 {
		goto n
	}
	goto ai
aj:
	am = 1
	an = B | -16777216
	goto am
ak:
	al = s << 24
	goto al
an:
	V = d
	goto ao
ap:
	ap = t
	goto aq
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(t) {
		goto aC
	}
	aq = c
aD:
	Y = V
	aA = ao
	aB = aq
	goto aB
aC:
	aq = bn
	goto aD
a:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	goto i
s:
	az = e << 3
	if az == 0 {
		F = E
		goto a
	}
	base.MemoryCopy(m, E, c, az)
	F = E
	goto a
aA:
	ax = W << 3
	if ax != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W
	ay = X << 3
	if base.B2i32(536870911 < uint32(e))|base.B2i32(2147483645 <= uint32(ay)) == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, u+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	k = W
	goto at
au:
	v = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(k)) % 32))
	goto av
ax:
	X = ar
	goto ay
az:
	if e == C {
		goto i
	}
	if 536870910 < uint32(v) {
		goto j
	}
	l = C << 3
	if 2147483644 < uint32(l) {
		goto j
	}
	if uint32(e) < 11 {
		goto aH
	}
	if 536870911 < uint32(e) {
		goto j
	}
	if uint32(X<<3) < 2147483645 {
		goto aI
	}
j:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn193(m, 4, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	aw = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		E = aw
		goto s
	}
	goto b
aI:
	if l == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	av = Fn1064(m, D, l)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto b
	}
	F = av
	goto a
aH:
	if l == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	as = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto b
	}
	E = as
	goto s
aK:
	at = 0
	m.StepsLeft = b - 1
	au = Fn10868(m, 4, at)
	a = m.M
	b = m.StepsLeft
	if au == at {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	F = au
	goto a
aE:
	base.MemoryCopy(m, c, D, ax)
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
D:
	Z = aE
	goto E
F:
	aF = aD
	goto G
H:
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bw&1073741312 != 55296 {
		goto g
	}
	goto I
J:
	aa = d
	goto K
L:
	aH = i
	goto M
N:
	by = m.G0
	w = by - 16
	m.G0 = w
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(f) {
		goto aL
	}
	n = f
aM:
	if n == -1 {
		goto t
	}
	if n != 0 {
		goto aN
	}
	x = 0
aO:
	if x == -1 {
		goto t
	}
	G = x + 1
	if uint32(G) < uint32(n) {
		goto aP
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = 10
	if uint32(f) <= uint32(aI) {
		goto aQ
	}
	ac = f
aR:
	if 10 <= uint32(x) {
		goto aS
	}
	if 11 <= uint32(f) {
		goto aT
	}
k:
	m.G0 = w + 16
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bA
	L = bz
	aR = d
	goto O
c:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto k
u:
	aQ = f << 3
	if aQ == 0 {
		J = I
		goto c
	}
	base.MemoryCopy(m, I, c, aQ)
	J = I
	goto c
aT:
	aO = ab << 3
	if aO != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ab
	aP = ac << 3
	if base.B2i32(536870911 < uint32(f))|base.B2i32(2147483645 <= uint32(aP)) == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, w+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	n = ab
	goto aM
aN:
	x = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(n)) % 32))
	goto aO
aQ:
	ac = aI
	goto aR
aS:
	if f == G {
		goto k
	}
	if 536870910 < uint32(x) {
		goto l
	}
	o = G << 3
	if 2147483644 < uint32(o) {
		goto l
	}
	if uint32(f) < 11 {
		goto aX
	}
	if 536870911 < uint32(f) {
		goto l
	}
	if uint32(ac<<3) < 2147483645 {
		goto aY
	}
l:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn193(m, 4, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	aN = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		I = aN
		goto u
	}
	goto d
aY:
	if o == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	aM = Fn1064(m, H, o)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto d
	}
	J = aM
	goto c
aX:
	if o == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	aJ = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto d
	}
	I = aJ
	goto u
a0:
	aK = 0
	m.StepsLeft = b - 1
	aL = Fn10868(m, 4, aK)
	a = m.M
	b = m.StepsLeft
	if aL == aK {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	J = aL
	goto c
aU:
	base.MemoryCopy(m, c, H, aO)
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto k
af:
	aT = r << 24
	goto ag
P:
	ad = d
	goto Q
R:
	aX = h
	goto S
T:
	if 10 < uint32(h) {
		goto a1
	}
	aY = c
a2:
	ag = ad
	a8 = aW
	a9 = aY
	goto ad
a1:
	aY = R
	goto a2
e:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	goto h
v:
	a7 = g << 3
	if a7 == 0 {
		Q = P
		goto e
	}
	base.MemoryCopy(m, P, c, a7)
	Q = P
	goto e
ac:
	a5 = ae << 3
	if a5 != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ae
	a6 = af << 3
	if base.B2i32(536870911 < uint32(g))|base.B2i32(2147483645 <= uint32(a6)) == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, y+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	p = ae
	goto V
W:
	z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(p)) % 32))
	goto X
Z:
	af = aZ
	goto aa
ab:
	if g == N {
		goto h
	}
	if 536870910 < uint32(z) {
		goto m
	}
	q = N << 3
	if 2147483644 < uint32(q) {
		goto m
	}
	if uint32(g) < 11 {
		goto a6
	}
	if 536870911 < uint32(g) {
		goto m
	}
	if uint32(af<<3) < 2147483645 {
		goto a7
	}
m:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn193(m, 4, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	a4 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		P = a4
		goto v
	}
	goto f
a7:
	if q == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	a3 = Fn1064(m, O, q)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto f
	}
	Q = a3
	goto e
a6:
	if q == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	a0 = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto f
	}
	P = a0
	goto v
a9:
	a1 = 0
	m.StepsLeft = b - 1
	a2 = Fn10868(m, 4, a1)
	a = m.M
	b = m.StepsLeft
	if a2 == a1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	Q = a2
	goto e
a3:
	base.MemoryCopy(m, c, O, a5)
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn415(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, K, d, aI, L, N, O, P, aJ, Q, aK, i, aL, R, o int32
	var u, v, aM, aN, aO, w, S, T, aP, U, V, e, aQ, W, X, Y int32
	var Z, aR, aa, aS, j, aT, ab, p, x, y, aU, aV, aW, z, ac, ad int32
	var aX, ae, af, f, aY, ag, ah, ai, aj, aZ, ak, a0, k, a1, al, q int32
	var A, B, a2, a3, a4, C, am, an, a5, ao, ap, g, a6, aq, ar, as int32
	var at, a7, au, a8, l, a9, av, r, D, E, ba, bb, bc, F, aw, ax int32
	var bd, c, ay, az, h, be, aA, aB, aC, aD, bf, aE, bg, n, bh, aF int32
	var s, G, H, bi, bj, bk, I, aG, aH, bl int32
	_, _, _, _, _ = aI, aQ, aY, a6, be
	t = -16711683
	switch l1 - 832 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		c = t
		goto a
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	switch l1 - 3955 {
	case 0:
		goto k
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		c = t
		goto a
	case 2:
		goto l
	case 14:
		goto m
	default:
	}
	switch l1 - 65438 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		c = t
	}
a:
	ay = 4
	az = l0 + ay
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = base.B2i32(2 < uint32(h))
	if 2 < uint32(h) {
		goto p
	}
	aA = 8
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	if 2 < uint32(h) {
		goto r
	}
	aC = 2
s:
	if aB != aC {
		goto t
	}
	bg = m.G0
	n = bg - 16
	m.G0 = n
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(aF) {
		goto u
	}
	s = aF
v:
	if s == -1 {
		goto b
	}
	if s != 0 {
		goto w
	}
	G = 0
x:
	if G == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn493(m, n+8, l0, G+1)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != -2147483647 {
		goto y
	}
	m.G0 = n + 16
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = az
	aG = bj
	aH = bk
z:
	*(*int32)(unsafe.Add(a, uint32(aH+aG<<2))) = c
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
	m.StepsLeft = b
	return
o:
	c = 134230170
	goto a
n:
	c = 134230169
	goto a
m:
	ao = 4
	ap = l0 + ao
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = base.B2i32(2 < uint32(g))
	if 2 < uint32(g) {
		goto A
	}
	aq = 8
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if 2 < uint32(g) {
		goto C
	}
	as = 2
D:
	if ar != as {
		goto E
	}
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(av) {
		goto F
	}
	r = av
G:
	if r == -1 {
		goto c
	}
	if r != 0 {
		goto H
	}
	D = 0
I:
	if D == -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn493(m, l+8, l0, D+1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E != -2147483647 {
		goto J
	}
	m.G0 = l + 16
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ap
	aw = bb
	ax = bc
K:
	*(*int32)(unsafe.Add(a, uint32(ax+aw<<2))) = -2130702479
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	c = -2113925248
	goto a
l:
	ae = 4
	af = l0 + ae
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = base.B2i32(2 < uint32(f))
	if 2 < uint32(f) {
		goto L
	}
	ag = 8
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if 2 < uint32(f) {
		goto N
	}
	ai = 2
O:
	if ah != ai {
		goto P
	}
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(al) {
		goto Q
	}
	q = al
R:
	if q == -1 {
		goto d
	}
	if q != 0 {
		goto S
	}
	A = 0
T:
	if A == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn493(m, k+8, l0, A+1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B != -2147483647 {
		goto U
	}
	m.G0 = k + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = af
	am = a3
	an = a4
V:
	*(*int32)(unsafe.Add(a, uint32(an+am<<2))) = -2130702479
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a5 + 1
	c = -2080370828
	goto a
k:
	U = 4
	V = l0 + U
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = base.B2i32(2 < uint32(e))
	if 2 < uint32(e) {
		goto W
	}
	W = 8
X:
	X = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	if 2 < uint32(e) {
		goto Y
	}
	Y = 2
Z:
	if X != Y {
		goto aa
	}
	aS = m.G0
	j = aS - 16
	m.G0 = j
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(ab) {
		goto ab
	}
	p = ab
ac:
	if p == -1 {
		goto e
	}
	if p != 0 {
		goto ad
	}
	x = 0
ae:
	if x == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn493(m, j+8, l0, x+1)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if y != -2147483647 {
		goto af
	}
	m.G0 = j + 16
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = V
	ac = aV
	ad = aW
ag:
	*(*int32)(unsafe.Add(a, uint32(ad+ac<<2))) = -2130702479
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
	c = -2113925262
	goto a
j:
	J = 4
	K = l0 + J
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = base.B2i32(2 < uint32(d))
	if 2 < uint32(d) {
		goto ah
	}
	L = 8
ai:
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if 2 < uint32(d) {
		goto aj
	}
	O = 2
ak:
	if N != O {
		goto al
	}
	aK = m.G0
	i = aK - 16
	m.G0 = i
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(R) {
		goto am
	}
	o = R
an:
	if o == -1 {
		goto f
	}
	if o != 0 {
		goto ao
	}
	u = 0
ap:
	if u == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn493(m, i+8, l0, u+1)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v != -2147483647 {
		goto aq
	}
	m.G0 = i + 16
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = K
	S = aN
	T = aO
ar:
	*(*int32)(unsafe.Add(a, uint32(T+S<<2))) = -436206840
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	c = -436206847
	goto a
i:
	c = -436206829
	goto a
h:
	c = -436206847
	goto a
g:
	c = -436206848
	goto a
ah:
	L = J
	goto ai
aj:
	O = d
	goto ak
al:
	if 2 < uint32(d) {
		goto as
	}
	P = l0 + 8
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(d) {
		goto au
	}
	Q = l0
av:
	w = P
	S = N
	T = Q
	goto ar
as:
	P = K
	goto at
au:
	Q = aJ
	goto av
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn193(m, v, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	o = aL
	goto an
ao:
	u = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(o)) % 32))
	goto ap
aq:
	if v != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	W = U
	goto X
Y:
	Y = e
	goto Z
aa:
	if 2 < uint32(e) {
		goto ax
	}
	Z = l0 + 8
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(e) {
		goto az
	}
	aa = l0
aA:
	z = Z
	ac = X
	ad = aa
	goto ag
ax:
	Z = V
	goto ay
az:
	aa = aR
	goto aA
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn193(m, y, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	p = aT
	goto ac
ad:
	x = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(p)) % 32))
	goto ae
af:
	if y != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ag = ae
	goto M
N:
	ai = f
	goto O
P:
	if 2 < uint32(f) {
		goto aC
	}
	aj = l0 + 8
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(f) {
		goto aE
	}
	ak = l0
aF:
	C = aj
	am = ah
	an = ak
	goto V
aC:
	aj = af
	goto aD
aE:
	ak = aZ
	goto aF
aG:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn193(m, B, a2)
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
Q:
	q = a1
	goto R
S:
	A = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(q)) % 32))
	goto T
U:
	if B != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aq = ao
	goto B
C:
	as = g
	goto D
E:
	if 2 < uint32(g) {
		goto aH
	}
	at = l0 + 8
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(g) {
		goto aJ
	}
	au = l0
aK:
	F = at
	aw = ar
	ax = au
	goto K
aH:
	at = ap
	goto aI
aJ:
	au = a7
	goto aK
aL:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn193(m, E, ba)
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
F:
	r = a9
	goto G
H:
	D = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(r)) % 32))
	goto I
J:
	if E != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aA = ay
	goto q
r:
	aC = h
	goto s
t:
	if 2 < uint32(h) {
		goto aM
	}
	aD = l0 + 8
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(h) {
		goto aO
	}
	aE = l0
aP:
	I = aD
	aG = aB
	aH = aE
	goto z
aM:
	aD = az
	goto aN
aO:
	aE = bf
	goto aP
aQ:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn193(m, H, bi)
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
u:
	s = bh
	goto v
w:
	G = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(s)) % 32))
	goto x
y:
	if H != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, b3, b4, aL, b5, t, aM, y, b6, aN, b7, b8, aO, b9, ca int32
	var cb, z, aP, aQ, cc, cd, ce, e, aR, n, aS, aT, aU, cf, A, B int32
	var aV, aW, aX, cg, C, ch, ci, D, E, aY, cj, F, aZ, ck, cl, G int32
	var H, a0, cm, I, a1, cn, J, u, co, cp, a2, v, cq, f, a3, o int32
	var a4, a5, a6, cr, K, L, a7, a8, a9, cs, N, ct, cu, O, P, ba int32
	var cv, Q, bb, cw, cx, R, S, bc, cy, T, bd, cz, U, cA, cB, cC int32
	var cD, k, cE, V, be, w, cF, g, bf, p, bg, bh, bi, cG, W, X int32
	var bj, bk, bl, cH, Y, cI, cJ, Z, aa, bm, cK, ab, bn, cL, cM, ac int32
	var ad, bo, cN, ae, bp, cO, af, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var h, bq, q, br, bs, bt, cY, ag, ah, bu, bv, bw, cZ, ai, c0, c1 int32
	var aj, ak, bx, c2, al, by, c3, c4, am, an, bz, c5, ao, bA, c6, ap int32
	var l, c7, bB, bC, aq, bD, x, c8, i, bE, r, bF, bG, bH, c9, ar int32
	var as, bI, bJ, bK, da, at, db, dc, au, av, bL, dd, aw, bM, de, df int32
	var ax, ay, bN, dg, az, bO, dh, aA, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, j, bP, s, bQ, bR, bS, dr, aB, aC, bT, bU, bV, ds, aD, dt int32
	var du, aE, aF, bW, dv, aG, bX, dw, dx, aH, aI, bY, dy, aJ, bZ, dz int32
	var aK, dA, dB, b0, b1, dC, dD, d int32
	var dE, dF, dG, dH int64
	b2 = m.G0
	c = b2 - 32
	m.G0 = c
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aL = b3<<16 | b4<<8
	if 4293855232 <= uint32(aL^55296-1114112) {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	cc = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, z, 21520176, 1)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if cd&128 == 0 {
		goto k
	}
	u = 1
	m.StepsLeft = b - 1
	co = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, z, 21519898, u)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		d = u
		goto a
	}
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	a2 = 16
	v = c + a2
	cq = m.G0
	f = cq - a2
	m.G0 = f
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a3&33554432 == 0 {
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 3
	P = cu
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 15
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(P&ba)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(O+f+7))) = uint8(cv)
	Q = O - 1
	bb = int32(uint32(P)>>4) & ba
	if bb != 0 {
		O = Q
		P = bb
		goto m
	}
	m.StepsLeft = b - 1
	cw = Fn255(m, v, 25338920, 2, Q+f+8, 3-Q)
	a = m.M
	b = m.StepsLeft
	U = cw
c:
	m.G0 = f + 16
	if U != 0 {
		d = u
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, cA, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		d = u
		goto a
	}
n:
	k = l0 + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if cE&128 != 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, cT, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		goto b
	}
	cX = m.G0
	h = cX - 16
	m.G0 = h
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq&33554432 == 0 {
		goto p
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 3
	ak = c1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 15
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&bx)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aj+h+7))) = uint8(c2)
	al = aj - 1
	by = int32(uint32(ak)>>4) & bx
	if by != 0 {
		aj = al
		ak = by
		goto q
	}
	m.StepsLeft = b - 1
	c3 = Fn255(m, l1, 25338920, 2, al+h+8, 3-al)
	a = m.M
	b = m.StepsLeft
	ap = c3
d:
	m.G0 = h + 16
	if ap != 0 {
		goto b
	}
r:
	l = l0 + 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if c7&128 != 0 {
		goto s
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, dm, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto t
	}
b:
	d = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = b - 1
	dD = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, b0, 21519901, 1)
	a = m.M
	b = m.StepsLeft
	d = dD
	goto a
t:
	dq = m.G0
	j = dq - 16
	m.G0 = j
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bP&33554432 == 0 {
		goto u
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aE = 3
	aF = du
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 15
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aF&bW)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+j+7))) = uint8(dv)
	aG = aE - 1
	bX = int32(uint32(aF)>>4) & bW
	if bX != 0 {
		aE = aG
		aF = bX
		goto v
	}
	m.StepsLeft = b - 1
	dw = Fn255(m, l1, 25338920, 2, aG+j+8, 3-aG)
	a = m.M
	b = m.StepsLeft
	aK = dw
f:
	m.G0 = j + 16
	if aK != 0 {
		d = 1
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = dB
	b1 = dA
	goto e
j:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	m.StepsLeft = b - 1
	b6 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, t, 39)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		d = 1
		goto a
	}
	m.StepsLeft = b - 1
	Fn300(m, c+16, aL|b5, 257)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if 129 <= uint32(aN) {
		goto w
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, t, aO+(c+16), aN-aO)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto b
	}
x:
	m.StepsLeft = b - 1
	cb = m.T0[y].(func(*base.Module, int32, int32) int32)(m, t, 39)
	a = m.M
	b = m.StepsLeft
	d = cb
	goto a
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	b8 = m.T0[y].(func(*base.Module, int32, int32) int32)(m, t, b7)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto x
	}
	goto b
k:
	ce = m.G0
	e = ce - 16
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR&33554432 == 0 {
		goto y
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 3
	E = ci
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 15
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(E&aY)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(D+e+7))) = uint8(cj)
	F = D - 1
	aZ = int32(uint32(E)>>4) & aY
	if aZ != 0 {
		D = F
		E = aZ
		goto z
	}
	m.StepsLeft = b - 1
	ck = Fn255(m, l1, 25338920, 2, F+e+8, 3-F)
	a = m.M
	b = m.StepsLeft
	J = ck
g:
	m.G0 = e + 16
	if J == 0 {
		goto n
	}
	goto b
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	G = 3
	H = cl
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 15
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(H&a0)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(G+e+12))) = uint8(cm)
	I = G - 1
	a1 = int32(uint32(H)>>4) & a0
	if a1 != 0 {
		G = I
		H = a1
		goto B
	}
	m.StepsLeft = b - 1
	cn = Fn255(m, l1, 25338920, 2, I+e+13, 3-I)
	a = m.M
	b = m.StepsLeft
	J = cn
	goto g
y:
	if aR&67108864 != 0 {
		goto A
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 10 <= uint32(n) {
		goto C
	}
	A = 3
	B = n
D:
	if B != 0 {
		goto E
	}
	aV = n
F:
	if aV == 0 {
		goto G
	}
	C = A
H:
	m.StepsLeft = b - 1
	ch = Fn255(m, l1, 1, 0, e+11+C, 3-C)
	a = m.M
	b = m.StepsLeft
	J = ch
	goto g
C:
	aS = 100
	aT = base.I32_div_u_s(n, aS)
	aU = 1
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((n-aT*aS)&255<<(uint(aU)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cf)
	A = aU
	B = aT
	goto D
E:
	aV = 0
	goto F
G:
	aW = 1
	aX = A - aW
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(aW)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aX+(e+11)))) = uint8(cg)
	C = aX
	goto H
I:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 3
	S = cx
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S&bc)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(R+f+12))) = uint8(cy)
	T = R - 1
	bd = int32(uint32(S)>>4) & bc
	if bd != 0 {
		R = T
		S = bd
		goto J
	}
	m.StepsLeft = b - 1
	cz = Fn255(m, v, 25338920, 2, T+f+13, 3-T)
	a = m.M
	b = m.StepsLeft
	U = cz
	goto c
l:
	if a3&67108864 != 0 {
		goto I
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 10 <= uint32(o) {
		goto K
	}
	K = 3
	L = o
L:
	if L != 0 {
		goto M
	}
	a7 = o
N:
	if a7 == 0 {
		goto O
	}
	N = K
P:
	m.StepsLeft = b - 1
	ct = Fn255(m, v, 1, 0, f+11+N, 3-N)
	a = m.M
	b = m.StepsLeft
	U = ct
	goto c
K:
	a4 = 100
	a5 = base.I32_div_u_s(o, a4)
	a6 = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32((o-a5*a4)&255<<(uint(a6)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cr)
	K = a6
	L = a5
	goto L
M:
	a7 = 0
	goto N
O:
	a8 = 1
	a9 = K - a8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(L<<(uint(a8)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(a9+(f+11)))) = uint8(cs)
	N = a9
	goto P
o:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c))) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	be = 16
	w = c + be
	cF = m.G0
	g = cF - be
	m.G0 = g
	bf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bf&33554432 == 0 {
		goto Q
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = 3
	aa = cJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 15
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aa&bm)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+g+7))) = uint8(cK)
	ab = Z - 1
	bn = int32(uint32(aa)>>4) & bm
	if bn != 0 {
		Z = ab
		aa = bn
		goto R
	}
	m.StepsLeft = b - 1
	cL = Fn255(m, w, 25338920, 2, ab+g+8, 3-ab)
	a = m.M
	b = m.StepsLeft
	af = cL
h:
	m.G0 = g + 16
	if af != 0 {
		d = V
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, cP, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if cS != 0 {
		d = V
		goto a
	}
	goto r
S:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ac = 3
	ad = cM
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 15
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad&bo)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+g+12))) = uint8(cN)
	ae = ac - 1
	bp = int32(uint32(ad)>>4) & bo
	if bp != 0 {
		ac = ae
		ad = bp
		goto T
	}
	m.StepsLeft = b - 1
	cO = Fn255(m, w, 25338920, 2, ae+g+13, 3-ae)
	a = m.M
	b = m.StepsLeft
	af = cO
	goto h
Q:
	if bf&67108864 != 0 {
		goto S
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 10 <= uint32(p) {
		goto U
	}
	W = 3
	X = p
V:
	if X != 0 {
		goto W
	}
	bj = p
X:
	if bj == 0 {
		goto Y
	}
	Y = W
Z:
	m.StepsLeft = b - 1
	cI = Fn255(m, w, 1, 0, g+11+Y, 3-Y)
	a = m.M
	b = m.StepsLeft
	af = cI
	goto h
U:
	bg = 100
	bh = base.I32_div_u_s(p, bg)
	bi = 1
	cG = int32(*(*uint16)(unsafe.Add(a, uint32((p-bh*bg)&255<<(uint(bi)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(cG)
	W = bi
	X = bh
	goto V
W:
	bj = 0
	goto X
Y:
	bk = 1
	bl = W - bk
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(X<<(uint(bk)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+(g+11)))) = uint8(cH)
	Y = bl
	goto Z
aa:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	am = 3
	an = c4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 15
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(an&bz)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(am+h+12))) = uint8(c5)
	ao = am - 1
	bA = int32(uint32(an)>>4) & bz
	if bA != 0 {
		am = ao
		an = bA
		goto ab
	}
	m.StepsLeft = b - 1
	c6 = Fn255(m, l1, 25338920, 2, ao+h+13, 3-ao)
	a = m.M
	b = m.StepsLeft
	ap = c6
	goto d
p:
	if bq&67108864 != 0 {
		goto aa
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 10 <= uint32(q) {
		goto ac
	}
	ag = 3
	ah = q
ad:
	if ah != 0 {
		goto ae
	}
	bu = q
af:
	if bu == 0 {
		goto ag
	}
	ai = ag
ah:
	m.StepsLeft = b - 1
	c0 = Fn255(m, l1, 1, 0, h+11+ai, 3-ai)
	a = m.M
	b = m.StepsLeft
	ap = c0
	goto d
ac:
	br = 100
	bs = base.I32_div_u_s(q, br)
	bt = 1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32((q-bs*br)&255<<(uint(bt)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(cY)
	ag = bt
	ah = bs
	goto ad
ae:
	bu = 0
	goto af
ag:
	bv = 1
	bw = ag - bv
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<(uint(bv)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bw+(h+11)))) = uint8(cZ)
	ai = bw
	goto ah
s:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	bD = 16
	x = c + bD
	c8 = m.G0
	i = c8 - bD
	m.G0 = i
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bE&33554432 == 0 {
		goto ai
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = 3
	av = dc
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 15
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(av&bL)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(au+i+7))) = uint8(dd)
	aw = au - 1
	bM = int32(uint32(av)>>4) & bL
	if bM != 0 {
		au = aw
		av = bM
		goto aj
	}
	m.StepsLeft = b - 1
	de = Fn255(m, x, 25338920, 2, aw+i+8, 3-aw)
	a = m.M
	b = m.StepsLeft
	aA = de
i:
	m.G0 = i + 16
	if aA != 0 {
		d = aq
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	m.StepsLeft = b - 1
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, di, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		d = aq
		goto a
	}
	b0 = bB
	b1 = bC
	goto e
ak:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ax = 3
	ay = df
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 15
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ay&bN)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+i+12))) = uint8(dg)
	az = ax - 1
	bO = int32(uint32(ay)>>4) & bN
	if bO != 0 {
		ax = az
		ay = bO
		goto al
	}
	m.StepsLeft = b - 1
	dh = Fn255(m, x, 25338920, 2, az+i+13, 3-az)
	a = m.M
	b = m.StepsLeft
	aA = dh
	goto i
ai:
	if bE&67108864 != 0 {
		goto ak
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 10 <= uint32(r) {
		goto am
	}
	ar = 3
	as = r
an:
	if as != 0 {
		goto ao
	}
	bI = r
ap:
	if bI == 0 {
		goto aq
	}
	at = ar
ar:
	m.StepsLeft = b - 1
	db = Fn255(m, x, 1, 0, i+11+at, 3-at)
	a = m.M
	b = m.StepsLeft
	aA = db
	goto i
am:
	bF = 100
	bG = base.I32_div_u_s(r, bF)
	bH = 1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32((r-bG*bF)&255<<(uint(bH)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(c9)
	ar = bH
	as = bG
	goto an
ao:
	bI = 0
	goto ap
aq:
	bJ = 1
	bK = ar - bJ
	da = int32(*(*uint8)(unsafe.Add(a, uint32(as<<(uint(bJ)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bK+(i+11)))) = uint8(da)
	at = bK
	goto ar
as:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aH = 3
	aI = dx
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 15
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aI&bY)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(aH+j+12))) = uint8(dy)
	aJ = aH - 1
	bZ = int32(uint32(aI)>>4) & bY
	if bZ != 0 {
		aH = aJ
		aI = bZ
		goto at
	}
	m.StepsLeft = b - 1
	dz = Fn255(m, l1, 25338920, 2, aJ+j+13, 3-aJ)
	a = m.M
	b = m.StepsLeft
	aK = dz
	goto f
u:
	if bP&67108864 != 0 {
		goto as
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 10 <= uint32(s) {
		goto au
	}
	aB = 3
	aC = s
av:
	if aC != 0 {
		goto aw
	}
	bT = s
ax:
	if bT == 0 {
		goto ay
	}
	aD = aB
az:
	m.StepsLeft = b - 1
	dt = Fn255(m, l1, 1, 0, j+11+aD, 3-aD)
	a = m.M
	b = m.StepsLeft
	aK = dt
	goto f
au:
	bQ = 100
	bR = base.I32_div_u_s(s, bQ)
	bS = 1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32((s-bR*bQ)&255<<(uint(bS)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(dr)
	aB = bS
	aC = bR
	goto av
aw:
	bT = 0
	goto ax
ay:
	bU = 1
	bV = aB - bU
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC<<(uint(bU)%32))+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(bV+(j+11)))) = uint8(ds)
	aD = bV
	goto az
}
func Fn571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, c, B, C, D, E, o, F, k, p, q, r, s, f, G int32
	var H, t, u, v, I, J, K, L, N, O, P, Q, R, S, T, w int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, h, ae, af, ag, x, y int32
	var ah, ai, aj, l, n, d, ak, i, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, g, j, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, e int32
	var aN, aO int64
	z = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 25338742, 5)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	m.StepsLeft = b - 1
	o = Fn253(m, c+8, 25338969, 4, l0, 72)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if F != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	p = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if G&128 == 0 {
		goto e
	}
	if s&1 == 0 {
		goto f
	}
g:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ad)
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	h = c + 16
	m.StepsLeft = b - 1
	ae = Fn286(m, h, 25338965, 4)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	af = Fn286(m, h, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn285(m, q, r, h, 21519904)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto b
	}
	x = 2
	y = k << (uint(x) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	aj = Fn286(m, h, 21519893, x)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		l = ai
		n = ah
		goto c
	}
	e = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aE&128 == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 21519899, 1)
	a = m.M
	b = m.StepsLeft
	e = aM
	goto a
b:
	e = 1
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ak&128 == 0 {
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	j = c + 16
	m.StepsLeft = b - 1
	aA = Fn286(m, j, 25338747, 7)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn286(m, j, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn285(m, n, l, j, 21519904)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn286(m, j, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto d
	}
	e = g
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	t = s & 1
	if t != 0 {
		goto j
	}
	u = 21519883
k:
	if t != 0 {
		goto l
	}
	v = 3
m:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, u, v)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 25338965, 4)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto b
	}
	w = k << 2
	U = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Y = Fn285(m, q, r, W, X)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		l = V
		n = U
		goto c
	}
	e = 1
	goto a
j:
	u = 21519886
	goto k
l:
	v = 2
	goto m
f:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 21519890, 3)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto b
	}
	goto g
i:
	i = 1
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		e = i
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 25338747, 7)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 21519888, 2)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		e = i
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	az = Fn285(m, n, l, ax, ay)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		e = i
		goto a
	}
	goto d
h:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 21519902, 2)
	a = m.M
	b = m.StepsLeft
	e = aI
	goto a
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, b, L, q, N, O, P, r, Q, s, f, t, R, S, T, U int32
	var V, W, u, i, v, w, j, d, k, X, Y, l, n, o, x, Z int32
	var g, y, aa, z, p, A, ab, B, C, ac, D, ad, ae, E, e, F int32
	var af, ag, ah, ai, aj, G, ak, h, H, al, am, an, ao, ap, I, aq int32
	var ar, J, as int32
	var at int64
	_, _ = L, W
	K = m.G0
	b = K - 624
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 187
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 208
	m.StepsLeft = c - 1
	L = Fn805(m, b+192, l4+28)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+192))
	N = 25946920
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[12]))))
	if O != -1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	r = P - 1
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32((Q-s)>>2) <= uint32(r) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(s+r<<2)))
	if f == 0 {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(t)
	R = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = c - 1
	S = Fn787(m, b+620, l2, l3, b+192, R, l5, b+191, f, b+200, b+196, b+608)
	a = m.M
	c = m.StepsLeft
	if S == t {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+183)) = T
	at = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+48))
	m.StepsLeft = c - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+176, b+186, b+128)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+196))
	i = *(*int32)(unsafe.Add(a, uint32(b)+200))
	v = u - i
	if 393 <= v {
		goto g
	}
	d = b + 16
	k = 0
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	if X == 1 {
		goto i
	}
	l = d
j:
	if uint32(i) < uint32(u) {
		goto k
	}
	D = l
l:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	m.StepsLeft = c - 1
	ae = Fn992(m, d, b)
	a = m.M
	c = m.StepsLeft
	if ae != 1 {
		goto m
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
b:
	E = 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+620))
	if e == 0 {
		h = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F == af {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj
o:
	if G != -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	h = E
c:
	if l2 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if H == al {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap
s:
	if h^base.B2i32(I == -1) != 0 {
		goto d
	}
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aq | 2
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+620))
	m.StepsLeft = c - 1
	Fn806(m, b+192)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if J != 0 {
		goto u
	}
v:
	m.G0 = b + 624
	m.StepsLeft = c
	return ar
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 16
	m.StepsLeft = c - 1
	Fn605(m, 25946920, b+128, 186)
	a = m.M
	c = m.StepsLeft
	goto f
m:
	m.StepsLeft = c - 1
	Fn11063(m, 8455811, 8627439)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = c - 1
	Fn624(m, 8518526, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 2
	m.StepsLeft = c - 1
	j = Fn1061(m, int32(uint32(v)>>(uint(w)%32))+w)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto w
	}
	d = j
	k = j
	goto h
i:
	Y = 45
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Y)
	l = d + 1
	goto j
k:
	n = l
	o = i
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = b + 128
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	g = x
	y = 10
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z == aa {
		goto z
	}
	z = y - 1
	if z != 0 {
		g = g + 4
		y = z
		goto y
	}
	p = 0
A:
	if p != 0 {
		goto B
	}
	A = b + 168
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+176+(A-x)>>2))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ab)
	B = n + 1
	C = o + 4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if uint32(C) < uint32(ac) {
		n = B
		o = C
		goto x
	}
	D = B
	goto l
z:
	p = g
	goto A
B:
	A = p
	goto C
n:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	m.StepsLeft = c - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	G = ai
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+620))
	h = base.B2i32(ak == 0)
	goto c
q:
	if h != 0 {
		goto t
	}
	goto d
r:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	m.StepsLeft = c - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	c = m.StepsLeft
	I = ao
	goto s
u:
	as = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	m.T0[as].(func(*base.Module, int32))(m, J)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, G, H, q, az, aA, r, I, J, aB, aC, aD, aE, aF, s int32
	var d, K, aG, f, aH, aI, aJ, L, aK, aL, aM, aN, aO, aP, aQ, t int32
	var aR, aS, aT, aU, aV, N, aW, aX, u, v, O, w, aY, P, i, l int32
	var aZ, x, a0, a1, a2, a3, a4, a5, a6, a7, a8, Q, R, S, T, U int32
	var V, a9, W, y, z, A, X, ba, Y, Z, bb, B, aa, ab, n, C int32
	var o, bc, bd, be, g, bf, ac, bg, h, j, bh, ad, ae, af, bi, ag int32
	var ah, ai, bj, aj, ak, al, am, bk, bl, an, ao, D, bm, bn, bo, bp int32
	var bq, ap, aq, br, bs, bt, bu, bv, bw, bx, by, ar, bz, bA, k, bB int32
	var bC, p int32
	var as, E, at, e, au, av, F, aw, ax, bD int64
	ay = m.G0
	c = ay - 32
	m.G0 = c
	if l3 == 0 {
		p = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az != 25358736 {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aA&4 != 0 {
		goto f
	}
	r = 0
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if I == r {
		s = r
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(J)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	if I != aD {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)+1152))
	if aE == 0 {
		s = r
		goto g
	}
f:
	m.StepsLeft = b - 1
	aF = Fn1136(m, G)
	a = m.M
	b = m.StepsLeft
	s = aF
g:
	if base.B2i32(4294967295 < uint64(l2))|s != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aG&2 != 0 {
		goto b
	}
	f = base.I32_wrap_i64(l2)
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 25358736 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = aJ - 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aK&2 == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(aL) <= uint32(l3+f) {
		goto b
	}
h:
	m.StepsLeft = b - 1
	aM = Fn1141(m, d, l0, f, l3)
	a = m.M
	b = m.StepsLeft
	switch aM - 1 {
	case 0:
		goto p
	case 1:
		goto b
	default:
		p = 0
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 48
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bb
	B = l0 + 52
	aa = 1
	ab = c + 24
	n = c + 8
	e = l2
	C = base.I32_wrap_i64(l2)<<(uint(aa)%32) | aa
	o = l4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bc == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bd = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto i
	}
	k = 0
c:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	p = k
	goto e
p:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 25358736 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = aQ - 16
	aR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(l3+f) < uint32(aR) {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aS
j:
	if l3 == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != 0 {
		goto r
	}
	V = l3 << 3
	if V != 0 {
		goto s
	}
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if a9 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = W + f<<3
	z = l3
	A = 0 - f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(at) < 18446743571198377984 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&-1048576)))
	if X == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W-16)))
	m.StepsLeft = b - 1
	Fn1174(m, X, d, 1, int32(uint32(ba)>>21)-A, z)
	a = m.M
	b = m.StepsLeft
v:
	p = 1
	goto e
d:
	goto v
r:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(N-16)))
	u = f + int32(uint32(aX)>>21)
	v = l4
	O = l3
	w = f << 3
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = aY + w
	as = *(*int64)(unsafe.Add(a, uint32(P)))
	if uint64(as) < 18446743571198377984 {
		goto a
	}
	i = base.I32_wrap_i64(as)
	l = i & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+32))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a0 == 0 {
		goto a
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if a2 == 1 {
		goto x
	}
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, a6, i, a8)
	a = m.M
	b = m.StepsLeft
a:
	E = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(P))) = E
	if uint64(E) < 18446743571198377984 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if Q == 0 {
		goto l
	}
	R = 1
	m.StepsLeft = b - 1
	Fn1174(m, Q, d, R, u, R)
	a = m.M
	b = m.StepsLeft
l:
	S = 8
	T = 1
	U = O - T
	if U != 0 {
		u = u + T
		v = v + S
		O = U
		w = w + S
		goto w
	}
	goto d
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if a4 != a5 {
		goto a
	}
	goto y
s:
	base.MemoryCopy(m, N+f<<3, l4, V)
	goto t
k:
	Y = 1
	Z = z - Y
	if Z != 0 {
		y = y + 8
		z = Z
		A = A - Y
		goto u
	}
	goto d
m:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	k = 0
	goto c
z:
	k = 1
	goto c
i:
	if uint64(e) <= 2147483647 {
		goto A
	}
	be = m.G0
	g = be - 48
	m.G0 = g
	if uint64(e) <= 4294967295 {
		goto B
	}
	ac = g + 16
	if 10000000000 <= uint64(e) {
		goto C
	}
	F = e
	h = ac
D:
	aw = 100000000
	ax = base.I64_div_u_s(F, aw)
	j = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ax)<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bh)
	ad = base.I32_wrap_i64(F - ax*aw)
	ae = 1000000
	af = base.I32_div_u_s(ad, ae)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(bi)
	ag = ad - af*ae
	ah = 10000
	ai = base.I32_div_u_s(ag, ah)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bj)
	aj = ag - ai*ah
	ak = 65535
	al = 100
	am = base.I32_div_u_s(aj&ak, al)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((aj-am*al)&ak<<(uint(j)%32))+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(bl)
	an = h + 10
E:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = g + 16
	m.StepsLeft = b - 1
	D = Fn6707(m, l0, ao, an-ao, g+8)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto F
	}
G:
	m.G0 = g + 48
	if D == 0 {
		k = 0
		goto c
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if ap == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if aq == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	br = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, n, o, ab, c+12)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto o
	}
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto H
B:
	m.StepsLeft = b - 1
	bf = Fn622(m, g+16, base.I32_wrap_i64(e))
	a = m.M
	b = m.StepsLeft
	an = bf
	goto E
C:
	au = 10000000000
	av = base.I64_div_u_s(e, au)
	m.StepsLeft = b - 1
	bg = Fn622(m, ac, base.I32_wrap_i64(av))
	a = m.M
	b = m.StepsLeft
	F = e - av*au
	h = bg
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	goto G
o:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
J:
	ar = o + 8
	if uint32(ar) < uint32(l4+l3<<3) {
		e = e + 1
		C = C + 2
		o = ar
		goto q
	}
	goto z
n:
	m.StepsLeft = b - 1
	bs = Fn7013(m, l0, l1, n, o, ab, c+12)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto m
	}
	goto o
I:
	m.StepsLeft = b - 1
	bu = Fn1070(m, c+12, l0, l1, n)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bu != 0 {
		goto J
	}
	k = 0
	goto c
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, v, w, x, e, y, z, A, f, g, B, C, D, h, i int32
	var E, F, G, j, H, I int32
	var k, l, J, n, o, K, p, q, L, r, s, N, t, u, O int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446743571198377984 <= uint64(k) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
		} else {
			l = *(*int64)(unsafe.Add(a, uint32(b)+24))
			J = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if l == J {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		e = x + 1
	} else {
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 18446743571198377984 <= uint64(n) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		y = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if z == 0 {
		} else {
			o = *(*int64)(unsafe.Add(a, uint32(b)+24))
			K = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if o == K {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
			}
		}
		A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = A
	} else {
		f = e
	}
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 18446743571198377984 <= uint64(p) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if C == 0 {
		} else {
			q = *(*int64)(unsafe.Add(a, uint32(b)+24))
			L = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if q == L {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
			}
		}
		D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		h = D
	} else {
		h = g
	}
	i = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if 18446743571198377984 <= uint64(r) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if F == 0 {
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+24))
			N = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if s == N {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = s
			}
		}
		G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		j = G
	} else {
		j = i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j + 1
	t = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(t) < 18446743571198377984 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
		H = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if I == 0 {
		} else {
			u = *(*int64)(unsafe.Add(a, uint32(b)+24))
			O = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if u == O {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, g, x, h, i, d, y, z, A, B, j, C, D, E, F int32
	var G, H, I, J, K, k, l, n, L, N, O, P, Q, R, S, T int32
	var U, o, V, W, p, q, X, Y, Z, aa, ab, ac, e, r, ad, ae int32
	var s, t, af, f, ag, ah, u, ai, aj, v, ak, al, am, an int32
	var ao, ap, aq int64
	_, _ = Q, ab
	w = m.G0
	b = w - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	g = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 48
	i = b + h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = l0 + h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+1984))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	j = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	m.StepsLeft = c - 1
	C = Fn6978(m, l0, l2, b+80, b+44, b+56)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if C != 0 {
		goto b
	}
	v = 0
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = b + 112
	m.StepsLeft = c
	return v
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+976))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j | 4
	ap = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	K = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358768
	k = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	l = b + 32
	n = b + 12
	m.StepsLeft = c - 1
	L = Fn7000(m, l0, l2, l, b+88, n)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if L != 0 {
		goto d
	}
e:
	u = 0
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	v = u
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	o = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T | o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | o
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	W = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	p = b + 20
	q = b + 68
	m.StepsLeft = c - 1
	X = Fn7000(m, l0, l2, p, b+88, q)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if X != 0 {
		goto h
	}
i:
	f = 0
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	u = f
	goto f
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Q = Fn1070(m, n, l0, l2, l)
	a = m.M
	c = m.StepsLeft
	goto e
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r&16384 != 0 {
		f = 1
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = 31
	m.StepsLeft = c - 1
	af = Fn5878(m, l0, l2, r|16384, ae, int32(uint32(s)>>6)&(s<<27>>(uint(t)%32))&t)
	a = m.M
	c = m.StepsLeft
	f = af
	goto a
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	ab = Fn1070(m, q, l0, l2, p)
	a = m.M
	c = m.StepsLeft
	goto i
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, p, u, O, P, Q, R, S, e, v, T, w, U, V, W int32
	var X, Y, Z, c, r, aa, x, ab, y, z, ac, ad, A, B, ae, af int32
	var h, d, C, ag, ah, ai, D, E, aj, ak, al, am, f, F, G, H int32
	var I, an, s, J, n int32
	var i, ao, k, ap, q, o, t int64
	var aq, j, K, l, L float64
	N = m.G0
	g = N - 32
	m.G0 = g
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(i) {
		goto k
	}
	q = i
l:
	G = 10
	if l1 == 0 {
		s = G
		goto e
	}
	H = l2 + 16
	o = *(*int64)(unsafe.Add(a, uint32(H)))
	t = o & -4294967296
	if t == -523986010112 {
		s = G
		goto e
	}
	if t == -541165879296 {
		l = base.F64_convert_i32_s(base.I32_wrap_i64(o))
		goto f
	}
	if uint64(o) < 18446743528248705024 {
		goto m
	}
	if t != -489626271744 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	if I&2048 == 0 {
		goto h
	}
	l = base.F64_convert_i32_u(int32(uint32(I) >> 16))
f:
	if base.F64_lt(l, float64(2)) != 0 {
		goto i
	}
	if base.F64_gt(l, float64(36)) == 0 {
		goto n
	}
i:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 112, 0, 1)
	a = m.M
	b = m.StepsLeft
o:
	n = 0
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return n
k:
	if i&-4294967296 != -498216206336 {
		k = i
		goto g
	}
	p = base.I32_wrap_i64(i)
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25377272 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if Q&48 != 0 {
		k = i
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 25437567 {
		k = i
		goto g
	}
	e = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if T&48 != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if U != 25437567 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+672))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if W == Y {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if Z != 0 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		h = c
		goto b
	}
	r = c & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if aa != 0 {
		h = c
		goto b
	}
	x = r - -64
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(c)>>6)&16380-256)))))
	y = int32(uint32(c) >> 3)
	if int32(uint32(ab)>>(uint(y)%32))&1 != 0 {
		h = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if ac != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ad == 1 {
		h = c
		goto b
	}
	A = 1
	B = y&131071 + A
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(B)>>3)&32764-256)))))
	if int32(uint32(af)>>(uint(B)%32))&A == ae {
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
d:
	if d != 0 {
		goto v
	}
w:
	if d == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 25377272 {
		F = d
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = ao
g:
	D = 0
	if 18446743528248705024 <= uint64(k) {
		goto y
	}
	E = D
z:
	switch E {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ap = *(*int64)(unsafe.Add(a, uint32(F+16)))
	q = ap
	goto l
p:
	F = p
	goto j
r:
	d = e
	goto d
s:
	d = e
	goto d
t:
	d = e
	goto d
u:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto d
v:
	if e != d {
		e = d
		goto q
	}
	goto w
x:
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, C, 1)
	a = m.M
	b = m.StepsLeft
	n = C
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(g))) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, g, 2)
	a = m.M
	b = m.StepsLeft
	n = D
	goto c
C:
	f = 8477382
	goto a
D:
	f = 8534366
	goto a
E:
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto a
F:
	f = 8411591
	goto a
H:
	f = 8479425
	goto a
G:
	f = 8493787
	goto a
A:
	f = 8480040
	goto a
B:
	f = 8529440
	goto a
y:
	E = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto z
e:
	if uint64(q) < 18446743528248705024 {
		goto I
	}
	L = base.F64_convert_i32_s(base.I32_wrap_i64(q))
J:
	m.StepsLeft = b - 1
	J = Fn1790(m, l0, L, s)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(J) | -489626271744
	n = 1
	goto c
n:
	s = base.I32_trunc_sat_f64_s(l)
	goto e
m:
	j = base.F64_reinterpret_i64(o)
L:
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	if base.F64_eq(j, j) != 0 {
		goto M
	}
	K = float64(0)
N:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		l = K
		goto f
	}
	l = base.F64_add(base.F64_trunc(j), float64(0))
	goto f
h:
	m.StepsLeft = b - 1
	an = Fn1672(m, l0, H, g+24)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto o
	}
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	j = aq
	goto L
M:
	K = j
	goto N
I:
	L = base.F64_reinterpret_i64(q)
	goto J
K:
	n = 0
	goto c
}
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, C, W, aW, X, aX, Y, Z, aa, aY, ab, aZ, e, ac, D int32
	var a0, f, a1, ad, a2, E, ae, F, a3, n, o, a4, j, w, a5, af int32
	var ag, G, a6, ah, ai, a7, aj, ak, H, a8, al, am, I, x, an, J int32
	var ao, K, a9, p, ba, bb, L, ap, aq, N, bc, k, y, bd, ar, l int32
	var z, be, as, at, O, bf, au, av, bg, aw, ax, P, bh, ay, az, r int32
	var aA, aB, aC, aD, bi, s, g, bj, bk, bl, bm, aE, aF, t, Q, bn int32
	var h, bo, A, aG, bp, bq, br, aH, bs, aI, bt, aJ, bu, aK, aL, aM int32
	var aN, bv, bw, aO, aP, aQ, R, bx, by, bz, aR, bA, aS, bB, bC, bD int32
	var bE, bF, aT, bG, bH, bI, i, bJ, bK, q, bL, bM, bN, bO, bP, bQ int32
	var S, T, U int32
	var aU, u, v, bR, B, V, aV int64
	d = m.G0
	c = d + -64
	m.G0 = c
	if l1 != 0 {
		goto n
	}
	C = 8637704
o:
	aU = *(*int64)(unsafe.Add(a, uint32(C)))
	if aU&-4294967296 != -498216206336 {
		goto p
	}
	Y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	Z = base.I32_wrap_i64(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aY
	if uint32(l1) <= 1 {
		goto r
	}
	ab = l2 + 24
s:
	u = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ
	e = d + -36
	ac = d + -24
	v = u & -4294967296
	if v <= -489626271745 {
		goto t
	}
	if v == -485331304448 {
		goto u
	}
	if v != -489626271744 {
		goto e
	}
	L = base.I32_wrap_i64(u)
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap&8 == 0 {
		goto v
	}
	k = L
	y = ap
w:
	if y&512 == 0 {
		s = k
		goto d
	}
	if y&2048 != 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar&64 != 0 {
		goto y
	}
	l = bd
z:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ar&1024 != 0 {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aw = (bg + 208) & 255
	if uint32(z) < 2 {
		r = aw
		goto f
	}
	ax = aw
	P = l + 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	ay = ax*10 + (bh+208)&255
	az = P + 2
	if uint32(az) < uint32(l+z<<1) {
		ax = ay
		P = az
		goto B
	}
	r = ay
f:
	if r < 0 {
		s = k
		goto d
	}
	aA = r
C:
	aB = 1
	s = aA<<(uint(aB)%32) | aB
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
h:
	g = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aE = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if aE != 0 {
		goto D
	}
E:
	t = d + -48
	Q = 0
	bn = m.G0
	h = bn - 16
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(Q)
	m.StepsLeft = b - 1
	bo = Fn6997(m, l0, g, e, h+8)
	a = m.M
	b = m.StepsLeft
	if bo == Q {
		i = Q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if aG == 0 {
		goto F
	}
	aJ = 1
	aV = *(*int64)(unsafe.Add(a, uint32(h)+8))
	switch base.I32_wrap_i64(int64(uint64(aV)>>32))&255 - 3 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	R = base.I32_wrap_i64(aV)
i:
	if R&1 == 0 {
		goto I
	}
	if aG == 4 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aR = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if aR != 0 {
		goto K
	}
	aS = 0
L:
	m.StepsLeft = b - 1
	bB = Fn7018(m, l0, aS, g, e, t)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		i = 0
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if bC != 0 {
		i = 1
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bD == 3 {
		goto M
	}
	aT = 0
	m.StepsLeft = b - 1
	bG = Fn5900(m, l0, g, e)
	a = m.M
	b = m.StepsLeft
	if bG == aT {
		i = aT
		goto a
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bI = Fn6704(m, l0, g, bH)
	a = m.M
	b = m.StepsLeft
	i = bI
a:
	m.G0 = h + 16
	if i != 0 {
		goto j
	}
	q = 0
b:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	S = q
	T = bP
	U = bQ
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = c - -64
	m.StepsLeft = b
	return S
n:
	C = l2 + 16
	goto o
p:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	m.StepsLeft = b - 1
	aW = Fn6542(m, l0, C, d+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8395148
	*(*int32)(unsafe.Add(a, uint32(c))) = 8537657
	m.StepsLeft = b - 1
	Fn11038(m, l0, 56, c, 2)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if X != 0 {
		goto O
	}
P:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	S = W
	T = l0 + 12
	U = aX
	goto k
O:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto P
q:
	S = 0
	T = Y
	U = aa
	goto k
r:
	ab = 8637704
	goto s
u:
	s = base.I32_wrap_i64(u) | 4
	goto d
e:
	m.StepsLeft = b - 1
	bi = Fn6727(m, l0, ac, e)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto h
	}
	q = 0
	goto b
Q:
	aC = base.I32_wrap_i64(u)
	if aC < 0 {
		goto e
	}
	aD = 1
	s = aC<<(uint(aD)%32) | aD
	goto d
t:
	if v == -541165879296 {
		goto Q
	}
	if v != -498216206336 {
		goto e
	}
	D = 0
	a0 = m.G0
	f = a0 - 16
	m.G0 = f
	bR = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	ad = f + 8
	m.StepsLeft = b - 1
	a2 = Fn6869(m, l0, 3, ad)
	a = m.M
	b = m.StepsLeft
	if a2 == D {
		p = D
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = B & -4294967296
	if V != -541165879296 {
		goto R
	}
	ao = base.I32_wrap_i64(B)
	if ao < 0 {
		goto l
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao<<(uint(K)%32) | K
	p = K
c:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	m.G0 = f + 16
	if p != 0 {
		goto h
	}
	q = 0
	goto b
l:
	m.StepsLeft = b - 1
	a9 = Fn6727(m, l0, ad, e)
	a = m.M
	b = m.StepsLeft
	p = a9
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_wrap_i64(B) | 4
	p = 1
	goto c
R:
	if V == -485331304448 {
		goto S
	}
	if V != -489626271744 {
		goto l
	}
	E = base.I32_wrap_i64(B)
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae&8 == 0 {
		goto T
	}
	n = ae
	o = E
U:
	if n&512 == 0 {
		J = o
		goto m
	}
	if n&2048 != 0 {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if n&64 != 0 {
		goto W
	}
	j = a4
X:
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if n&1024 != 0 {
		goto Y
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aj = (a7 + 208) & 255
	if uint32(w) < 2 {
		x = aj
		goto g
	}
	ak = aj
	H = j + 2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	al = ak*10 + (a8+208)&255
	am = H + 2
	if uint32(am) < uint32(j+w<<1) {
		ak = al
		H = am
		goto Z
	}
	I = al
aa:
	if I < 0 {
		J = o
		goto m
	}
	x = I
g:
	an = 1
	J = x<<(uint(an)%32) | an
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	p = 1
	goto c
T:
	m.StepsLeft = b - 1
	F = Fn6706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		p = D
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	n = a3
	o = F
	goto U
V:
	x = int32(uint32(n) >> 16)
	goto g
W:
	j = o + 8
	goto X
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	af = (a5 - 48) & 255
	if uint32(w) < 2 {
		x = af
		goto g
	}
	ag = af
	G = j + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ah = ag*10 + (a6-48)&255
	ai = G + 1
	if uint32(ai) < uint32(j+w) {
		ag = ah
		G = ai
		goto ab
	}
	I = ah
	goto aa
v:
	aq = 0
	m.StepsLeft = b - 1
	N = Fn6706(m, l0, L)
	a = m.M
	b = m.StepsLeft
	if N == aq {
		q = aq
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	k = N
	y = bc
	goto w
x:
	aA = int32(uint32(y) >> 16)
	goto C
y:
	l = k + 8
	goto z
A:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	as = (be - 48) & 255
	if uint32(z) < 2 {
		r = as
		goto f
	}
	at = as
	O = l + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = at*10 + (bf-48)&255
	av = O + 1
	if uint32(av) < uint32(l+z) {
		at = au
		O = av
		goto ac
	}
	r = au
	goto f
j:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(bK == 0)) | -515396075520
	q = 1
	goto b
ad:
	m.StepsLeft = b - 1
	bJ = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, e, d+-48)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto j
	}
	q = 0
	goto b
D:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF != 0 {
		goto ad
	}
	goto E
F:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aH = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if aH != 0 {
		goto ae
	}
	aI = 0
af:
	m.StepsLeft = b - 1
	bt = Fn7018(m, l0, aI, g, e, t)
	a = m.M
	b = m.StepsLeft
	i = bt
	goto a
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bs
	goto af
H:
	aN = 7
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(aO) < 25494368 {
		goto ag
	}
	aP = aN
ah:
	if uint32(aO) < 25494080 {
		goto ai
	}
	aQ = aP
aj:
	R = aQ
	goto i
G:
	bu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(bu-16)))
	if aK&32 != 0 {
		goto ak
	}
	aL = 7
al:
	if aK&64 != 0 {
		goto am
	}
	aM = aL
an:
	R = aM
	goto i
ak:
	aL = 6
	goto al
am:
	aM = 2
	goto an
ag:
	aP = 2
	goto ah
ai:
	aQ = aN
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = 10
	i = aJ
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = 10
	i = aJ
	goto a
K:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = bA
	goto L
M:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn1165(m, bE, bF)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn2147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, J, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var K, aM, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, i int32
	var aZ, a0, a1, a2, f, a3, N, O, a4, a5, P, z, Q, a6, R, a7 int32
	var a8, a9, ba, j, S, T, A, k, l, bb, B, U, d, bc, V, r int32
	var bd, be, bf, bg, W, bh, X, bi, bj, bk, bl, bm, Y, Z, aa, ab int32
	var g, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, v, bz, ac int32
	var h, ad, o, bA, bB, bC, bD, ae, bE, bF, bG, bH, bI, af, C, w int32
	var ag, ah, ai, D, E, bJ, aj, F, ak, s, bK, bL, bM, bN, al, bO int32
	var bP, bQ, am, bR, bS, bT, an, ao, ap, aq, bU, G, ar, bV, bW, bX int32
	var bY, t, bZ, as, b0, at, b1, b2, b3, x, b4, p, b5, au, av, aw int32
	var u int32
	var y, ax, H, b6, n, q, ay, I, b7 int64
	_ = bc
	az = m.G0
	c = az - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(y == -506806140923))
	ax = y & -4294967296
	if ax != -489626271744 {
		goto m
	}
	A = base.I32_wrap_i64(y)
n:
	k = 0
	if A == k {
		u = k
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5450(m, l0, A, 34)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		u = k
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954168
	bb = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383688
	B = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | U
	d = c + 12
	bc = 8623563
	V = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if bd == U {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bk-r) <= 11 {
		goto p
	}
	Y = r
q:
	Z = Y + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if uint32(r) <= uint32(Z) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return u
m:
	if ax != -498216206336 {
		goto t
	}
	J = base.I32_wrap_i64(y)
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 25380952 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if a0&48 == 0 {
		m.StepsLeft = b - 1
		a1 = Fn5044(m, l0, 1019, 1036, c)
		a = m.M
		b = m.StepsLeft
		u = a1
		goto d
	}
t:
	a2 = m.G0
	f = a2 - 32
	m.G0 = f
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	N = a3 - 16
	ay = *(*int64)(unsafe.Add(a, uint32(N)))
	if ay&-4294967296 == -498216206336 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	z = Fn6416(m, l0, 1, N, 25355324)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, f+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = f + 32
	u = 0
	goto d
u:
	aD = m.G0
	e = aD - 16
	m.G0 = e
	H = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if H&-4294967296 == -498216206336 {
		goto x
	}
	n = H
y:
	q = n & -4294967296
	if q != -541165879296 {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	i = aI
b:
	m.G0 = e + 16
	A = i
	goto n
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+1300))
	i = aY
	goto b
B:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	i = 0
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE
	m.StepsLeft = b - 1
	aF = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto B
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	n = b6
	goto y
C:
	if uint64(n) <= 18446743528248705023 {
		goto D
	}
	if q <= -493921239041 {
		goto E
	}
	if q != -493921239040 {
		goto F
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	m.StepsLeft = b - 1
	aO = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	i = aO
	goto b
z:
	if q != -489626271744 {
		goto C
	}
	i = base.I32_wrap_i64(n)
	goto b
D:
	m.StepsLeft = b - 1
	aJ = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	i = aJ
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+2112))
	i = aT
	goto b
E:
	if q == -532575944704 {
		goto A
	}
	if q != -515396075520 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	if base.I32_wrap_i64(n) != 0 {
		goto G
	}
	K = 544
H:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+K)))
	i = aM
	goto b
G:
	K = 1876
	goto H
F:
	if q != -485331304448 {
		goto i
	}
	L = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, L)
	a = m.M
	b = m.StepsLeft
	i = L
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	m.StepsLeft = b - 1
	Q = Fn5683(m, l0, O, f+28)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto J
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(f)+28))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	if S == T {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto g
v:
	O = base.I32_wrap_i64(ay)
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	P = *(*int32)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(P == 25515568)|base.B2i32(P == 25515592) != 0 {
		goto I
	}
	goto w
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(a6-8)))
	if 18446743528248705024 <= uint64(I) {
		goto L
	}
	R = 0
M:
	switch R {
	case 0, 2:
		j = 8463970
		goto a
	default:
	case 4:
		goto N
	case 6:
		goto O
	case 8:
		goto P
	case 10:
		goto Q
	case 12:
		goto R
	case 13:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, f)
	a = m.M
	b = m.StepsLeft
	goto K
P:
	j = 8477382
	goto a
Q:
	j = 8534366
	goto a
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	j = ba
	goto a
S:
	j = 8411591
	goto a
U:
	j = 8479425
	goto a
T:
	j = 8493787
	goto a
N:
	j = 8480040
	goto a
O:
	j = 8529440
	goto a
L:
	R = base.I32_wrap_i64(int64(uint64(I)>>32)) & 15
	goto M
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch b5 - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	u = p
	goto d
f:
	if v == 0 {
		p = k
		goto c
	}
	m.StepsLeft = b - 1
	bz = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	ac = bz + l
	h = ac - l
	ad = c + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if bA == 1 {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bG-o) < uint32(h) {
		goto Y
	}
	af = o
Z:
	C = af + h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if uint32(C) < uint32(o) {
		goto aa
	}
	if l != 0 {
		goto ab
	}
	w = 1
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		goto ad
	}
	ah = 2
ae:
	ai = o<<1 + ah
	if uint32(h) <= 15 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn315(m, w, h, ai, C-o)
	a = m.M
	b = m.StepsLeft
h:
	F = 1
j:
	if F == 0 {
		p = k
		goto c
	}
	ak = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bK == 1 {
		goto ag
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bR-s) <= 1 {
		goto ah
	}
	an = s
ai:
	ao = an + 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	if uint32(ao) < uint32(s) {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ap != 0 {
		goto aj
	}
	aq = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(s<<1+aq))) = 2687017
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = bU
al:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if ar == G {
		goto am
	}
	if 1073741823 <= uint32(G-ar) {
		goto an
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if b1 == 1 {
		goto ao
	}
	m.StepsLeft = b - 1
	b3 = Fn5138(m, c+12, at, 0)
	a = m.M
	b = m.StepsLeft
	x = b3
k:
	if x == 0 {
		p = k
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b4-16))) = base.I64_extend_i32_u(x) | -489626271744
	p = 1
	goto c
o:
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(be) < uint32(r+12) {
		goto ap
	}
	W = r
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = W + bh
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bi
	b7 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(X))) = b7
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bj + 12
	v = 1
	goto f
ap:
	m.StepsLeft = b - 1
	bf = Fn1105(m, V, 12)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
		W = bg
		goto aq
	}
	v = 0
	goto f
p:
	m.StepsLeft = b - 1
	bl = Fn1106(m, V, 12)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
		Y = bm
		goto q
	}
	v = 0
	goto f
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto ar
	}
	ab = 2
as:
	g = r<<1 + ab
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(bx)
	by = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(g)+22)) = uint16(by)
	v = 1
	goto f
ar:
	ab = aa
	goto as
aa:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bB) < uint32(h+o) {
		goto at
	}
	ae = o
au:
	if h != 0 {
		goto av
	}
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bF + h
	goto h
at:
	m.StepsLeft = b - 1
	bC = Fn1105(m, ad, h)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
		ae = bD
		goto au
	}
	F = 0
	goto j
av:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, bE+ae, l, h)
	goto aw
Y:
	m.StepsLeft = b - 1
	bH = Fn1106(m, ad, h)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
		af = bI
		goto Z
	}
	F = 0
	goto j
ab:
	w = l
	goto ac
ad:
	ah = ag
	goto ae
af:
	if l == ac {
		goto h
	}
	D = ai
	E = w
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bJ)
	aj = E + 1
	if uint32(aj) < uint32(h+w) {
		D = D + 2
		E = aj
		goto ax
	}
	goto h
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bL) < uint32(s+2) {
		goto ay
	}
	al = s
az:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = 10537
	*(*uint16)(unsafe.Add(a, uint32(al+bO))) = uint16(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = bQ + 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	G = am
	goto al
ay:
	m.StepsLeft = b - 1
	bM = Fn1105(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		p = k
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = bN
	goto az
ah:
	m.StepsLeft = b - 1
	bS = Fn1106(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		p = k
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = bT
	goto ai
aj:
	aq = ap
	goto ak
am:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[18])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+448))
	x = bY
	goto k
an:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+160))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = bZ + as
	m.StepsLeft = b - 1
	Fn11038(m, t, 129, 0, as)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = b0 - 1
	p = k
	goto c
ao:
	m.StepsLeft = b - 1
	b2 = Fn5137(m, c+12, at, 0)
	a = m.M
	b = m.StepsLeft
	x = b2
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if av == B {
		goto e
	}
	aw = av
	goto l
V:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au != B {
		aw = au
		goto l
	}
	goto e
	goto e
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, w, e, x, y, z, f, g, h, A, B, C, D, i int32
	var E, F, G, H, I, j, k, l, J, K, L, N, n, o, p, O int32
	var P, Q, R, q, r, s, S, T, U, V, t, u, v, W, X, Y int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b) < uint32(d) {
		goto c
	}
	if b == d {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(e) {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = aa
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(f) {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
a:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o) <= uint32(n) {
		goto l
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = R
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Q
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(r) <= uint32(q) {
		goto n
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = an
	*(*int64)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(u) <= uint32(t) {
		goto p
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	*(*int64)(unsafe.Add(a, uint32(l1))) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
b:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(i) {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	*(*int64)(unsafe.Add(a, uint32(l2))) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(w) < uint32(c) {
		goto c
	}
	goto g
h:
	if b != e {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if uint32(x) <= uint32(c) {
		goto a
	}
	goto i
j:
	if f != g {
		goto a
	}
	h = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if uint32(A) <= uint32(B) {
		goto a
	}
	goto k
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(k) <= uint32(j) {
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aj
	*(*int64)(unsafe.Add(a, uint32(l2))) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	goto a
q:
	if b != i {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if uint32(E) <= uint32(c) {
		goto e
	}
	goto r
s:
	if j != k {
		goto a
	}
	l = 4
	J = *(*int32)(unsafe.Add(a, uint32(l2+l)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	if uint32(J) <= uint32(K) {
		goto a
	}
	goto t
l:
	if n != o {
		goto b
	}
	p = 4
	O = *(*int32)(unsafe.Add(a, uint32(l3+p)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+p)))
	if uint32(O) <= uint32(P) {
		goto b
	}
	goto m
n:
	if q != r {
		goto b
	}
	s = 4
	S = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	T = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	if uint32(S) <= uint32(T) {
		goto b
	}
	goto o
p:
	if t != u {
		goto b
	}
	v = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if uint32(W) <= uint32(X) {
		goto b
	}
	goto d
	goto d
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, F, p, G, q, r, H, s, I, J, K, L, t, u, h int32
	var v, N, O, P, w, x, Q, R, S, T, U, V, W, X, Y, i int32
	var j, Z, aa, ab, ac, ad, k, ae, af, ag, ah, y, ai, aj, ak, al int32
	var z, am, A, f, an, ao, ap, aq, ar, as, B int32
	var l, e, g, n, o, C int64
	var D, E float64
	d = m.G0
	b = d + -64
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	if l&-4294967296 != -498216206336 {
		goto e
	}
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	q = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	r = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = d + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + -60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	t = d + -8
	u = d + -52
	h = d + -40
	v = d + -20
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	w = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if w != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Q = Fn6978(m, l0, v, t, u, h)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if Q != 0 {
		goto c
	}
	f = 0
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	B = f
h:
	m.G0 = b - -64
	m.StepsLeft = c
	return B
e:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	B = 1
	goto h
c:
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = e & -4294967296
	if g != -541165879296 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(base.I32_wrap_i64(e) != 0))
a:
	f = 1
	goto b
j:
	m.StepsLeft = c - 1
	T = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v, t, u, h)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if T != 0 {
		goto c
	}
	f = 0
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto j
	}
	goto g
k:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	if C&-4294967296 == -498216206336 {
		goto l
	}
	A = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	goto a
n:
	if e&-17179869184 == -532575944704 {
		goto o
	}
	if uint64(e) <= 18446743528248705023 {
		goto p
	}
	if g == -485331304448 {
		goto q
	}
	n = *(*int64)(unsafe.Add(a, uint32(h)))
	o = n & -4294967296
	if o != -493921239040 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))+4))
	y = base.B2i32(ah != 0)
t:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(y)
	goto a
i:
	if g == -523986010112 {
		goto k
	}
	if g != -515396075520 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(base.I32_wrap_i64(e) != 0))
	goto a
o:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(W)
	goto a
p:
	D = base.F64_reinterpret_i64(e)
	E = float64(0)
	X = base.F64_gt(D, E) | base.F64_lt(D, E)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(X)
	goto a
q:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Y)
	goto a
u:
	i = base.I32_wrap_i64(n)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if Z&48 != 0 {
		k = j
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab != 25437567 {
		k = j
		goto d
	}
	m.StepsLeft = c - 1
	ac = Fn5119(m, i)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
d:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	y = base.B2i32(ag&64 == 0)
	goto t
r:
	if o == -489626271744 {
		goto s
	}
	if o == -498216206336 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(C)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	m.StepsLeft = c - 1
	aj = Fn1120(m, l0, d+-8, b)
	a = m.M
	c = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	z = 0
	if aj == z {
		f = z
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	A = base.B2i32(am == 5)
	goto m
}
func Fn2652(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, b, O, P, q, Q, z, r, R, S, d, A, B, C, D int32
	var T, U, V, s, W, t, X, Y, Z, aa, ab, i, ac, ad, ae, af int32
	var ag, j, ah, E, k, u, F, G, ai, H, I, aj, ak, J, K, al int32
	var am, an, l, ao, ap, n, v, w, x, aq, ar, y, as, at, f, au int32
	var av, aw, ax, g, L, o, ay, az, aA, N, p, aB, aC, aD, aE, aF int32
	var aG, aH int32
	var aI int64
	e = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int32)(unsafe.Add(a, uint32(l0+O<<5+628)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 16
	Q = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h + -20
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(z)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h + -52
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(S)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	C = B + z
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == e {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if s == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+140))
	j = *(*int32)(unsafe.Add(a, uint32(ag+s<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = s - 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if ah == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if E == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
b:
	base.MemoryFill(m, j, int32(0), int32(393))
	k = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		g = e
		goto a
	}
	m.StepsLeft = c - 1
	u = Fn2641(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		g = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if F != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	aj = Fn3324(m, l0+948, h+-8, 2)
	a = m.M
	c = m.StepsLeft
	if aj == 0 {
		g = e
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	J = ak
j:
	if J != 14 {
		goto k
	}
	K = h + -52
	m.StepsLeft = c - 1
	al = Fn2617(m, l0, K)
	a = m.M
	c = m.StepsLeft
	if al == 0 {
		g = e
		goto a
	}
	m.StepsLeft = c - 1
	Fn2678(m, h+-8, l0, K)
	a = m.M
	c = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if am == 0 {
		g = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(ao) <= 27 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = (0-v)&7 + v
	x = w + 28
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aq) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	if w != 0 {
		f = w
		goto e
	}
d:
	m.StepsLeft = c - 1
	ar = Fn2611(m, l, 28)
	a = m.M
	c = m.StepsLeft
	y = ar
m:
	if y != 0 {
		f = y
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+73)) = uint8(at)
	g = 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 0 {
		goto p
	}
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	m.G0 = b - -64
	m.StepsLeft = c
	return g
g:
	T = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8409645
	m.StepsLeft = c - 1
	Fn11114(m, T, 133, b, 2)
	a = m.M
	c = m.StepsLeft
	g = e
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(X) < uint32(t) {
		goto r
	}
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(Z) < uint32(t) {
		goto t
	}
u:
	m.StepsLeft = c - 1
	i = Fn1061(m, 400)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		base.MemoryFill(m, i, int32(0), int32(400))
		ac = *(*int32)(unsafe.Add(a, uint32(d)))
		ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(ac+ad<<2))) = i
		ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae + 1
		k = i
		goto c
	}
f:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+73)) = uint8(af)
	k = 0
	goto c
r:
	m.StepsLeft = c - 1
	Y = Fn2953(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto f
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = c - 1
	ab = Fn2953(m, d+140, t-aa)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto f
	}
	goto u
i:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = F - G
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = (ai + G) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(I)
	J = I
	goto j
k:
	m.StepsLeft = c - 1
	Fn11116(m, l0, 203, 192, P, 1040)
	a = m.M
	c = m.StepsLeft
	g = e
	goto a
e:
	au = 1077
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aw = av & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aw)
	aI = *(*int64)(unsafe.Add(a, uint32(u)+4))
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = aI
	g = f
	goto a
l:
	m.StepsLeft = c - 1
	ap = Fn2612(m, l, 28)
	a = m.M
	c = m.StepsLeft
	y = ap
	goto m
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+700))
	az = *(*int32)(unsafe.Add(a, uint32(o)+704))
	*(*int32)(unsafe.Add(a, uint32(ay+az<<2))) = L
	aA = *(*int32)(unsafe.Add(a, uint32(o)+704))
	*(*int32)(unsafe.Add(a, uint32(o)+704)) = aA + 1
	goto o
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(aB+aC<<2))) = N
	aD = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = aD + 1
	goto q
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, h, J, K, f, g, n, v, w, L, x, y, N, z, i, O int32
	var A, P, Q, o, R, S, p, T, q, U, B, C, V, D, E, W int32
	var X, F, j, e, Y, Z, G, H, aa, ab, ac, ad, ae, k, af, ag int32
	var l, r, s, t, ah, ai, u, aj, ak, c, al, am, an, d int32
	var ao, ap int64
	I = m.G0
	h = I - 16
	m.G0 = h
	if l2 == 11 {
		goto f
	}
	m.StepsLeft = b - 1
	K = Fn2719(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	f = K
g:
	g = 0
	if f == g {
		d = g
		goto a
	}
	n = 0
	if base.B2i32(l3 == n)|base.B2i32(l5 == n) == n {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn3324(m, l0+948, h+15, 2)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	F = X
k:
	if F&255 != 110 {
		goto l
	}
	j = 0
	m.StepsLeft = b - 1
	e = Fn2650(m, l0, base.B2i32(l5 != j), l4, 1, j, j)
	a = m.M
	b = m.StepsLeft
	if e == j {
		d = g
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if Y != 1030 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if Z&1 != 0 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if G != 1099 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac != 0 {
		goto b
	}
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ae = ad | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ae)
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	af = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(af) <= 23 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = (0-r)&7 + r
	t = s + 24
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ah) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	if s != 0 {
		c = s
		goto e
	}
d:
	m.StepsLeft = b - 1
	ai = Fn2611(m, k, 24)
	a = m.M
	b = m.StepsLeft
	u = ai
o:
	if u != 0 {
		c = u
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+73)) = uint8(ak)
	d = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b - 1
	J = Fn2718(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	f = J
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto p
	}
	y = h + 14
	m.StepsLeft = b - 1
	N = Fn3324(m, l0+948, y, 1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		d = g
		goto a
	}
	z = y
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(i == 65)|base.B2i32(i == 94) == 0 {
		goto r
	}
s:
	if i != 94 {
		goto t
	}
	S = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(S)
	p = 0
	m.StepsLeft = b - 1
	T = Fn2649(m, l0, p, l4, 1, p, p)
	a = m.M
	b = m.StepsLeft
	q = T
u:
	if q == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	d = f
	goto a
p:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (L + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	z = l0 + x<<5 + 624
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O + A
	P = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (P - A) & 3
	goto s
v:
	U = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(U)
	goto i
t:
	if i != 65 {
		goto v
	}
	Q = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(Q)
	o = 0
	m.StepsLeft = b - 1
	R = Fn2650(m, l0, o, l4, 1, o, o)
	a = m.M
	b = m.StepsLeft
	q = R
	goto u
j:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (V + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(E)
	F = E
	goto k
l:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 160, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
m:
	if G != 1047 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+69)))
	if aa&24 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ab == 0 {
		goto c
	}
	goto b
e:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	al = 1148
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	an = am & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ao | ap<<32
	d = c
	goto a
n:
	m.StepsLeft = b - 1
	ag = Fn2612(m, k, 24)
	a = m.M
	b = m.StepsLeft
	u = ag
	goto o
}
func Fn2773(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, pr, d, b, ps, pt, ad, eT, pu, eU, pv, eV, ae, af, eW, ag int32
	var eX, eY, pw, eZ, e0, px, e1, e, e2, e3, e4, e5, f, ah, e6, ai int32
	var aj, e7, e8, ak, e9, fa, fb, al, fc, am, an, ao, py, fd, fe, ap int32
	var ff, pz, fg, fh, pA, pB, fi, fj, fk, fl, pC, fm, pD, fn, aq, ar int32
	var fo, as, fp, fq, pE, fr, fs, pF, ft, g, fu, fv, fw, fx, h, at int32
	var fy, au, av, fz, fA, aw, fB, fC, fD, ax, fE, ay, az, aA, pG, fF int32
	var fG, aB, fH, pH, fI, fJ, pI, pJ, fK, fL, fM, pK, fN, pL, fO, aC int32
	var aD, fP, aE, fQ, fR, pM, fS, fT, pN, fU, i, fV, fW, fX, fY, j int32
	var aF, fZ, aG, aH, f0, f1, aI, f2, f3, f4, aJ, f5, aK, aL, aM, pO int32
	var f6, f7, aN, f8, pP, f9, ga, pQ, pR, gb, gc, gd, pS, ge, pT, gf int32
	var aO, aP, gg, aQ, gh, gi, pU, gj, gk, pV, gl, k, gm, gn, gp, gq int32
	var l, aR, gr, aS, aT, gs, gt, aU, gu, gv, gw, aV, gx, aW, aX, aY int32
	var pW, gy, gz, aZ, gA, pX, gB, gC, pY, pZ, gD, gE, gF, p0, gG, p1 int32
	var gH, a0, a1, gI, a2, gJ, gK, p2, gL, gM, p3, gN, n, gO, gP, gQ int32
	var gR, o, a3, gS, a4, a5, gT, gU, a6, gV, gW, gX, a7, gY, a8, a9 int32
	var ba, p4, gZ, g0, bb, g1, p5, g2, g3, p6, p7, g4, g5, g6, p8, g7 int32
	var p9, g8, bc, bd, g9, be, ha, hb, qa, hc, hd, qb, he, p, hf, hg int32
	var hh, hi, q, bf, hj, bg, bh, hk, hl, bi, hm, hn, ho, bj, hp, bk int32
	var bl, bm, qc, hq, hr, bn, hs, qd, ht, hu, qe, qf, hv, hw, hx, qg int32
	var hy, qh, hz, bo, bp, hA, bq, hB, hC, qi, hD, hE, qj, hF, r, hG int32
	var hH, hI, hJ, s, br, hK, bs, bt, hL, hM, bu, hN, hO, hP, bv, hQ int32
	var bw, bx, by, qk, hR, hS, bz, hT, ql, hU, hV, qm, qn, hW, hX, hY int32
	var qo, hZ, qp, h0, bA, bB, h1, bC, h2, h3, qq, h4, h5, qr, h6, t int32
	var h7, h8, h9, ia, u, bD, ib, bE, bF, ic, id, bG, ie, ig, ih, bH int32
	var ii, bI, bJ, bK, qs, ij, ik, bL, il, qt, im, in, qu, qv, io, ip int32
	var iq, qw, ir, qx, is, bM, bN, it, bO, iu, iv, qy, iw, ix, qz, iy int32
	var v, iz, iA, iB, iC, w, bP, iD, bQ, bR, iE, iF, bS, iG, iH, iI int32
	var bT, iJ, bU, bV, bW, qA, iK, iL, bX, iM, qB, iN, iO, qC, qD, iP int32
	var iQ, iR, qE, iS, qF, iT, bY, bZ, iU, b0, iV, iW, qG, iX, iY, qH int32
	var iZ, x, i0, i1, i2, i3, y, b1, i4, b2, b3, i5, i6, b4, i7, i8 int32
	var i9, b5, ja, b6, b7, b8, qI, jb, jc, b9, jd, qJ, je, jf, qK, qL int32
	var jg, jh, ji, qM, jj, qN, jk, ca, cb, jl, cc, jm, jn, qO, jo, jp int32
	var qP, jq, z, jr, js, jt, ju, A, cd, jv, ce, cf, jw, jx, cg, jy int32
	var jz, jA, ch, jB, ci, cj, ck, qQ, jC, jD, cl, jE, qR, jF, jG, qS int32
	var qT, jH, jI, jJ, qU, jK, qV, jL, cm, cn, jM, co, jN, jO, qW, jP int32
	var jQ, qX, jR, B, jS, jT, jU, jV, C, cp, jW, cq, cr, jX, jY, cs int32
	var jZ, j0, j1, ct, j2, cu, cv, cw, qY, j3, j4, cx, j5, qZ, j6, j7 int32
	var q0, q1, j8, j9, ka, q2, kb, q3, kc, cy, cz, kd, cA, ke, kf, q4 int32
	var kg, kh, q5, ki, D, kj, kk, kl, km, E, cB, kn, cC, cD, ko, kp int32
	var cE, kq, kr, ks, cF, kt, cG, cH, cI, q6, ku, kv, cJ, kw, q7, kx int32
	var ky, q8, q9, kz, kA, kB, ra, kC, rb, kD, cK, cL, kE, cM, kF, kG int32
	var rc, kH, kI, rd, kJ, F, kK, kL, kM, kN, G, cN, kO, cO, cP, kP int32
	var kQ, cQ, kR, kS, kT, cR, kU, cS, cT, cU, re, kV, kW, cV, kX, rf int32
	var kY, kZ, rg, rh, k0, k1, k2, ri, k3, rj, k4, cW, cX, k5, cY, k6 int32
	var k7, rk, k8, k9, rl, la, H, lb, lc, ld, le, I, cZ, lf, c0, c1 int32
	var lg, lh, c2, li, lj, lk, c3, ll, c4, c5, c6, rm, lm, ln, c7, lo int32
	var rn, lp, lq, ro, rp, lr, ls, lt, rq, lu, rr, lv, c8, c9, lw, da int32
	var lx, ly, rs, lz, lA, rt, lB, J, lC, lD, lE, lF, K, db, lG, dc int32
	var dd, lH, lI, de, lJ, lK, lL, df, lM, dg, dh, di, ru, lN, lO, dj int32
	var lP, rv, lQ, lR, rw, rx, lS, lT, lU, ry, lV, rz, lW, dk, dl, lX int32
	var dm, lY, lZ, rA, l1, l2, rB, l3, L, l4, l5, l6, l7, N, dn, l8 int32
	var do, dp, l9, ma, dq, mb, mc, md, dr, me, ds, dt, du, rC, mf, mg int32
	var dv, mh, rD, mi, mj, rE, rF, mk, ml, mm, rG, mn, rH, mo, dw, dx int32
	var mp, dy, mq, mr, rI, ms, mt, rJ, mu, O, mv, mw, mx, my, P, dz int32
	var mz, dA, dB, mA, mB, dC, mC, mD, mE, dD, mF, dE, dF, dG, rK, mG int32
	var mH, dH, mI, rL, mJ, mK, rM, rN, mL, mM, mN, rO, mO, rP, mP, dI int32
	var dJ, mQ, dK, mR, mS, rQ, mT, mU, rR, mV, Q, mW, mX, mY, mZ, R int32
	var dL, m0, dM, dN, m1, m2, dO, m3, m4, m5, dP, m6, dQ, dR, dS, rS int32
	var m7, m8, dT, m9, rT, na, nb, rU, rV, nc, nd, ne, rW, nf, rX, ng int32
	var dU, dV, nh, dW, ni, nj, rY, nk, nl, rZ, nm, S, nn, no, np, nq int32
	var T, dX, nr, dY, dZ, ns, nt, d0, nu, nv, nw, d1, nx, d2, d3, d4 int32
	var r0, ny, nz, d5, nA, r1, nB, nC, r2, r3, nD, nE, nF, r4, nG, r5 int32
	var nH, d6, d7, nI, d8, nJ, nK, r6, nL, nM, r7, nN, U, nO, nP, nQ int32
	var nR, V, d9, nS, ea, eb, nT, nU, ec, nV, nW, nX, ed, nY, ee, ef int32
	var eg, r8, nZ, n0, eh, n1, r9, n2, n3, sa, sb, n4, n5, n6, sc, n7 int32
	var sd, n8, ei, ej, n9, ek, oa, ob, se, oc, od, sf, oe, W, of, og int32
	var oh, oi, X, el, oj, em, en, ok, ol, eo, om, on, oo, ep, op, eq int32
	var er, es, sg, oq, or, et, os, sh, ot, ou, si, sj, ov, ow, ox, sk int32
	var oy, sl, oz, eu, ev, oA, ew, oB, oC, sm, oD, oE, sn, oF, Y, oG int32
	var oH, oI, oJ, Z, ex, oK, ey, ez, oL, oM, eA, oN, oO, oP, eB, oQ int32
	var eC, eD, eE, so, oR, oS, eF, oT, sp, oU, oV, sq, sr, oW, oX, oY int32
	var ss, oZ, st, o0, eG, eH, o1, eI, o2, o3, su, o4, o5, sv, o6, aa int32
	var o7, o8, o9, pa, ab, eJ, pb, eK, eL, pc, pd, eM, pe, pf, pg, eN int32
	var ph, eO, eP, eQ, sw, pi, pj, eR, pk, sx, pl, pm, sy, sz, pn, sA int32
	var po, pp, sB, pq, eS int32
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int64
	ac = 0
	pr = m.G0
	d = pr - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 27
	b = d + 8
	m.StepsLeft = c - 1
	ps = Fn2954(m, b, 64)
	a = m.M
	c = m.StepsLeft
	if ps == 2 {
		goto a
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+392)))
	if pt != 0 {
		goto d
	}
	ad = l0 + 8
	eT = 0
	pu = *(*int32)(unsafe.Add(a, uint32(ad)))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ae = 32 - eV
	af = int32(1) << (uint(ae) % 32)
	eW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eW != 0 {
		goto e
	}
	ag = eT
f:
	if uint32(int32(uint32(ag*3)>>2)) <= uint32(eU+pv) {
		goto g
	}
	e1 = eV
	e = eW
	e2 = ae
	e3 = af
h:
	e4 = -2
	e5 = pu * -1640531527
	if uint32(e5) <= 1 {
		goto i
	}
	f = e5 & e4
j:
	ah = int32(uint32(f) >> (uint(e1) % 32))
	e6 = 2
	ai = e + ah<<(uint(e6)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(aj) < uint32(e6) {
		goto k
	}
	e8 = -1
	ak = 1
	e9 = ah
	fa = ai
	fb = aj
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb | al
	fc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = (ak + e9) & int32(int64(e8<<(uint(e2)%32))^int64(e8))
	an = fc + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(al) < uint32(ao) {
		ak = ak + al
		e9 = am
		fa = an
		fb = ao
		goto l
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fd = an
	fe = ao
	ap = fc + int32(1)<<(uint(32-py)%32)<<2 + am<<4
m:
	ff = 1
	if fe == ff {
		goto n
	}
	fh = f
o:
	*(*int32)(unsafe.Add(a, uint32(fd))) = fh
	pA = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = pA
	sC = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = sC
	pB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pB + 1
	fi = ff
p:
	if fi == 0 {
		goto a
	}
	fj = l0 + 24
	fk = 32
	fl = 0
	pC = *(*int32)(unsafe.Add(a, uint32(fj)))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = fk - fn
	ar = int32(1) << (uint(aq) % 32)
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fo != 0 {
		goto q
	}
	as = fl
r:
	if uint32(int32(uint32(as*3)>>2)) <= uint32(fm+pD) {
		goto s
	}
	ft = fn
	g = fo
	fu = aq
	fv = ar
t:
	fw = -2
	fx = pC * -1640531527
	if uint32(fx) <= 1 {
		goto u
	}
	h = fx & fw
v:
	at = int32(uint32(h) >> (uint(ft) % 32))
	fy = 2
	au = g + at<<(uint(fy)%32)
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(av) < uint32(fy) {
		goto w
	}
	fA = -1
	aw = 1
	fB = at
	fC = au
	fD = av
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD | ax
	fE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = (aw + fB) & int32(int64(fA<<(uint(fu)%32))^int64(fA))
	az = fE + ay<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ax) < uint32(aA) {
		aw = aw + ax
		fB = ay
		fC = az
		fD = aA
		goto x
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fF = az
	fG = aA
	aB = fE + int32(1)<<(uint(32-pG)%32)<<2 + ay<<4
y:
	fH = 1
	if fG == fH {
		goto z
	}
	fJ = h
A:
	*(*int32)(unsafe.Add(a, uint32(fF))) = fJ
	pI = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = pI
	sD = *(*int64)(unsafe.Add(a, uint32(l0+fk)))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = sD
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pJ + 1
	fK = fH
B:
	if fK == 0 {
		goto a
	}
	fL = l0 + 40
	fM = 0
	pK = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aC = 32 - fO
	aD = int32(1) << (uint(aC) % 32)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fP != 0 {
		goto C
	}
	aE = fM
D:
	if uint32(int32(uint32(aE*3)>>2)) <= uint32(fN+pL) {
		goto E
	}
	fU = fO
	i = fP
	fV = aC
	fW = aD
F:
	fX = -2
	fY = pK * -1640531527
	if uint32(fY) <= 1 {
		goto G
	}
	j = fY & fX
H:
	aF = int32(uint32(j) >> (uint(fU) % 32))
	fZ = 2
	aG = i + aF<<(uint(fZ)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(aH) < uint32(fZ) {
		goto I
	}
	f1 = -1
	aI = 1
	f2 = aF
	f3 = aG
	f4 = aH
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4 | aJ
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = (aI + f2) & int32(int64(f1<<(uint(fV)%32))^int64(f1))
	aL = f5 + aK<<2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aJ) < uint32(aM) {
		aI = aI + aJ
		f2 = aK
		f3 = aL
		f4 = aM
		goto J
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f6 = aL
	f7 = aM
	aN = f5 + int32(1)<<(uint(32-pO)%32)<<2 + aK<<4
K:
	f8 = 1
	if f7 == f8 {
		goto L
	}
	ga = j
M:
	*(*int32)(unsafe.Add(a, uint32(f6))) = ga
	pQ = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = pQ
	sE = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = sE
	pR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pR + 1
	gb = f8
N:
	if gb == 0 {
		goto a
	}
	gc = l0 + 56
	gd = 0
	pS = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO = 32 - gf
	aP = int32(1) << (uint(aO) % 32)
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gg != 0 {
		goto O
	}
	aQ = gd
P:
	if uint32(int32(uint32(aQ*3)>>2)) <= uint32(ge+pT) {
		goto Q
	}
	gl = gf
	k = gg
	gm = aO
	gn = aP
R:
	gp = -2
	gq = pS * -1640531527
	if uint32(gq) <= 1 {
		goto S
	}
	l = gq & gp
T:
	aR = int32(uint32(l) >> (uint(gl) % 32))
	gr = 2
	aS = k + aR<<(uint(gr)%32)
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(aT) < uint32(gr) {
		goto U
	}
	gt = -1
	aU = 1
	gu = aR
	gv = aS
	gw = aT
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw | aV
	gx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = (aU + gu) & int32(int64(gt<<(uint(gm)%32))^int64(gt))
	aX = gx + aW<<2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(aV) < uint32(aY) {
		aU = aU + aV
		gu = aW
		gv = aX
		gw = aY
		goto V
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gy = aX
	gz = aY
	aZ = gx + int32(1)<<(uint(32-pW)%32)<<2 + aW<<4
W:
	gA = 1
	if gz == gA {
		goto X
	}
	gC = l
Y:
	*(*int32)(unsafe.Add(a, uint32(gy))) = gC
	pY = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pY
	sF = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = sF
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pZ + 1
	gD = gA
Z:
	if gD == 0 {
		goto a
	}
	gE = l0 + 72
	gF = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a0 = 32 - gH
	a1 = int32(1) << (uint(a0) % 32)
	gI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gI != 0 {
		goto aa
	}
	a2 = gF
ab:
	if uint32(int32(uint32(a2*3)>>2)) <= uint32(gG+p1) {
		goto ac
	}
	gN = gH
	n = gI
	gO = a0
	gP = a1
ad:
	gQ = -2
	gR = p0 * -1640531527
	if uint32(gR) <= 1 {
		goto ae
	}
	o = gR & gQ
af:
	a3 = int32(uint32(o) >> (uint(gN) % 32))
	gS = 2
	a4 = n + a3<<(uint(gS)%32)
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a5) < uint32(gS) {
		goto ag
	}
	gU = -1
	a6 = 1
	gV = a3
	gW = a4
	gX = a5
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX | a7
	gY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = (a6 + gV) & int32(int64(gU<<(uint(gO)%32))^int64(gU))
	a9 = gY + a8<<2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(a7) < uint32(ba) {
		a6 = a6 + a7
		gV = a8
		gW = a9
		gX = ba
		goto ah
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gZ = a9
	g0 = ba
	bb = gY + int32(1)<<(uint(32-p4)%32)<<2 + a8<<4
ai:
	g1 = 1
	if g0 == g1 {
		goto aj
	}
	g3 = o
ak:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g3
	p6 = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = p6
	sG = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = sG
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p7 + 1
	g4 = g1
al:
	if g4 == 0 {
		goto a
	}
	g5 = l0 + 88
	g6 = 0
	p8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bc = 32 - g8
	bd = int32(1) << (uint(bc) % 32)
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g9 != 0 {
		goto am
	}
	be = g6
an:
	if uint32(int32(uint32(be*3)>>2)) <= uint32(g7+p9) {
		goto ao
	}
	he = g8
	p = g9
	hf = bc
	hg = bd
ap:
	hh = -2
	hi = p8 * -1640531527
	if uint32(hi) <= 1 {
		goto aq
	}
	q = hi & hh
ar:
	bf = int32(uint32(q) >> (uint(he) % 32))
	hj = 2
	bg = p + bf<<(uint(hj)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(bh) < uint32(hj) {
		goto as
	}
	hl = -1
	bi = 1
	hm = bf
	hn = bg
	ho = bh
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho | bj
	hp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = (bi + hm) & int32(int64(hl<<(uint(hf)%32))^int64(hl))
	bl = hp + bk<<2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(bj) < uint32(bm) {
		bi = bi + bj
		hm = bk
		hn = bl
		ho = bm
		goto at
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hq = bl
	hr = bm
	bn = hp + int32(1)<<(uint(32-qc)%32)<<2 + bk<<4
au:
	hs = 1
	if hr == hs {
		goto av
	}
	hu = q
aw:
	*(*int32)(unsafe.Add(a, uint32(hq))) = hu
	qe = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = qe
	sH = *(*int64)(unsafe.Add(a, uint32(l0+96)))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = sH
	qf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qf + 1
	hv = hs
ax:
	if hv == 0 {
		goto a
	}
	hw = l0 + 104
	hx = 0
	qg = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bo = 32 - hz
	bp = int32(1) << (uint(bo) % 32)
	hA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hA != 0 {
		goto ay
	}
	bq = hx
az:
	if uint32(int32(uint32(bq*3)>>2)) <= uint32(hy+qh) {
		goto aA
	}
	hF = hz
	r = hA
	hG = bo
	hH = bp
aB:
	hI = -2
	hJ = qg * -1640531527
	if uint32(hJ) <= 1 {
		goto aC
	}
	s = hJ & hI
aD:
	br = int32(uint32(s) >> (uint(hF) % 32))
	hK = 2
	bs = r + br<<(uint(hK)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(bt) < uint32(hK) {
		goto aE
	}
	hM = -1
	bu = 1
	hN = br
	hO = bs
	hP = bt
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(hO))) = hP | bv
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = (bu + hN) & int32(int64(hM<<(uint(hG)%32))^int64(hM))
	bx = hQ + bw<<2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(bv) < uint32(by) {
		bu = bu + bv
		hN = bw
		hO = bx
		hP = by
		goto aF
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hR = bx
	hS = by
	bz = hQ + int32(1)<<(uint(32-qk)%32)<<2 + bw<<4
aG:
	hT = 1
	if hS == hT {
		goto aH
	}
	hV = s
aI:
	*(*int32)(unsafe.Add(a, uint32(hR))) = hV
	qm = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = qm
	sI = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = sI
	qn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qn + 1
	hW = hT
aJ:
	if hW == 0 {
		goto a
	}
	hX = l0 + 120
	hY = 0
	qo = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bA = 32 - h0
	bB = int32(1) << (uint(bA) % 32)
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h1 != 0 {
		goto aK
	}
	bC = hY
aL:
	if uint32(int32(uint32(bC*3)>>2)) <= uint32(hZ+qp) {
		goto aM
	}
	h6 = h0
	t = h1
	h7 = bA
	h8 = bB
aN:
	h9 = -2
	ia = qo * -1640531527
	if uint32(ia) <= 1 {
		goto aO
	}
	u = ia & h9
aP:
	bD = int32(uint32(u) >> (uint(h6) % 32))
	ib = 2
	bE = t + bD<<(uint(ib)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(bF) < uint32(ib) {
		goto aQ
	}
	id = -1
	bG = 1
	ie = bD
	ig = bE
	ih = bF
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih | bH
	ii = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = (bG + ie) & int32(int64(id<<(uint(h7)%32))^int64(id))
	bJ = ii + bI<<2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bH) < uint32(bK) {
		bG = bG + bH
		ie = bI
		ig = bJ
		ih = bK
		goto aR
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ij = bJ
	ik = bK
	bL = ii + int32(1)<<(uint(32-qs)%32)<<2 + bI<<4
aS:
	il = 1
	if ik == il {
		goto aT
	}
	in = u
aU:
	*(*int32)(unsafe.Add(a, uint32(ij))) = in
	qu = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = qu
	sJ = *(*int64)(unsafe.Add(a, uint32(l0+128)))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = sJ
	qv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qv + 1
	io = il
aV:
	if io == 0 {
		goto a
	}
	ip = l0 + 136
	iq = 0
	qw = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bM = 32 - is
	bN = int32(1) << (uint(bM) % 32)
	it = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if it != 0 {
		goto aW
	}
	bO = iq
aX:
	if uint32(int32(uint32(bO*3)>>2)) <= uint32(ir+qx) {
		goto aY
	}
	iy = is
	v = it
	iz = bM
	iA = bN
aZ:
	iB = -2
	iC = qw * -1640531527
	if uint32(iC) <= 1 {
		goto a0
	}
	w = iC & iB
a1:
	bP = int32(uint32(w) >> (uint(iy) % 32))
	iD = 2
	bQ = v + bP<<(uint(iD)%32)
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(bR) < uint32(iD) {
		goto a2
	}
	iF = -1
	bS = 1
	iG = bP
	iH = bQ
	iI = bR
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI | bT
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = (bS + iG) & int32(int64(iF<<(uint(iz)%32))^int64(iF))
	bV = iJ + bU<<2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(bT) < uint32(bW) {
		bS = bS + bT
		iG = bU
		iH = bV
		iI = bW
		goto a3
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	iK = bV
	iL = bW
	bX = iJ + int32(1)<<(uint(32-qA)%32)<<2 + bU<<4
a4:
	iM = 1
	if iL == iM {
		goto a5
	}
	iO = w
a6:
	*(*int32)(unsafe.Add(a, uint32(iK))) = iO
	qC = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = qC
	sK = *(*int64)(unsafe.Add(a, uint32(l0+144)))
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = sK
	qD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qD + 1
	iP = iM
a7:
	if iP == 0 {
		goto a
	}
	iQ = l0 + 152
	iR = 0
	qE = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bY = 32 - iT
	bZ = int32(1) << (uint(bY) % 32)
	iU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if iU != 0 {
		goto a8
	}
	b0 = iR
a9:
	if uint32(int32(uint32(b0*3)>>2)) <= uint32(iS+qF) {
		goto ba
	}
	iZ = iT
	x = iU
	i0 = bY
	i1 = bZ
bb:
	i2 = -2
	i3 = qE * -1640531527
	if uint32(i3) <= 1 {
		goto bc
	}
	y = i3 & i2
bd:
	b1 = int32(uint32(y) >> (uint(iZ) % 32))
	i4 = 2
	b2 = x + b1<<(uint(i4)%32)
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(b3) < uint32(i4) {
		goto be
	}
	i6 = -1
	b4 = 1
	i7 = b1
	i8 = b2
	i9 = b3
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(i8))) = i9 | b5
	ja = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b6 = (b4 + i7) & int32(int64(i6<<(uint(i0)%32))^int64(i6))
	b7 = ja + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(b5) < uint32(b8) {
		b4 = b4 + b5
		i7 = b6
		i8 = b7
		i9 = b8
		goto bf
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jb = b7
	jc = b8
	b9 = ja + int32(1)<<(uint(32-qI)%32)<<2 + b6<<4
bg:
	jd = 1
	if jc == jd {
		goto bh
	}
	jf = y
bi:
	*(*int32)(unsafe.Add(a, uint32(jb))) = jf
	qK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = qK
	sL = *(*int64)(unsafe.Add(a, uint32(l0+160)))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = sL
	qL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qL + 1
	jg = jd
bj:
	if jg == 0 {
		goto a
	}
	jh = l0 + 168
	ji = 0
	qM = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ca = 32 - jk
	cb = int32(1) << (uint(ca) % 32)
	jl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jl != 0 {
		goto bk
	}
	cc = ji
bl:
	if uint32(int32(uint32(cc*3)>>2)) <= uint32(jj+qN) {
		goto bm
	}
	jq = jk
	z = jl
	jr = ca
	js = cb
bn:
	jt = -2
	ju = qM * -1640531527
	if uint32(ju) <= 1 {
		goto bo
	}
	A = ju & jt
bp:
	cd = int32(uint32(A) >> (uint(jq) % 32))
	jv = 2
	ce = z + cd<<(uint(jv)%32)
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uint32(cf) < uint32(jv) {
		goto bq
	}
	jx = -1
	cg = 1
	jy = cd
	jz = ce
	jA = cf
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(jz))) = jA | ch
	jB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ci = (cg + jy) & int32(int64(jx<<(uint(jr)%32))^int64(jx))
	cj = jB + ci<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(ch) < uint32(ck) {
		cg = cg + ch
		jy = ci
		jz = cj
		jA = ck
		goto br
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jC = cj
	jD = ck
	cl = jB + int32(1)<<(uint(32-qQ)%32)<<2 + ci<<4
bs:
	jE = 1
	if jD == jE {
		goto bt
	}
	jG = A
bu:
	*(*int32)(unsafe.Add(a, uint32(jC))) = jG
	qS = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = qS
	sM = *(*int64)(unsafe.Add(a, uint32(l0+176)))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = sM
	qT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qT + 1
	jH = jE
bv:
	if jH == 0 {
		goto a
	}
	jI = l0 + 184
	jJ = 0
	qU = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cm = 32 - jL
	cn = int32(1) << (uint(cm) % 32)
	jM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jM != 0 {
		goto bw
	}
	co = jJ
bx:
	if uint32(int32(uint32(co*3)>>2)) <= uint32(jK+qV) {
		goto by
	}
	jR = jL
	B = jM
	jS = cm
	jT = cn
bz:
	jU = -2
	jV = qU * -1640531527
	if uint32(jV) <= 1 {
		goto bA
	}
	C = jV & jU
bB:
	cp = int32(uint32(C) >> (uint(jR) % 32))
	jW = 2
	cq = B + cp<<(uint(jW)%32)
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(cr) < uint32(jW) {
		goto bC
	}
	jY = -1
	cs = 1
	jZ = cp
	j0 = cq
	j1 = cr
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1 | ct
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = (cs + jZ) & int32(int64(jY<<(uint(jS)%32))^int64(jY))
	cv = j2 + cu<<2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if uint32(ct) < uint32(cw) {
		cs = cs + ct
		jZ = cu
		j0 = cv
		j1 = cw
		goto bD
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j3 = cv
	j4 = cw
	cx = j2 + int32(1)<<(uint(32-qY)%32)<<2 + cu<<4
bE:
	j5 = 1
	if j4 == j5 {
		goto bF
	}
	j7 = C
bG:
	*(*int32)(unsafe.Add(a, uint32(j3))) = j7
	q0 = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = q0
	sN = *(*int64)(unsafe.Add(a, uint32(l0+192)))
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = sN
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q1 + 1
	j8 = j5
bH:
	if j8 == 0 {
		goto a
	}
	j9 = l0 + 200
	ka = 0
	q2 = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cy = 32 - kc
	cz = int32(1) << (uint(cy) % 32)
	kd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if kd != 0 {
		goto bI
	}
	cA = ka
bJ:
	if uint32(int32(uint32(cA*3)>>2)) <= uint32(kb+q3) {
		goto bK
	}
	ki = kc
	D = kd
	kj = cy
	kk = cz
bL:
	kl = -2
	km = q2 * -1640531527
	if uint32(km) <= 1 {
		goto bM
	}
	E = km & kl
bN:
	cB = int32(uint32(E) >> (uint(ki) % 32))
	kn = 2
	cC = D + cB<<(uint(kn)%32)
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(cD) < uint32(kn) {
		goto bO
	}
	kp = -1
	cE = 1
	kq = cB
	kr = cC
	ks = cD
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(kr))) = ks | cF
	kt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = (cE + kq) & int32(int64(kp<<(uint(kj)%32))^int64(kp))
	cH = kt + cG<<2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(cF) < uint32(cI) {
		cE = cE + cF
		kq = cG
		kr = cH
		ks = cI
		goto bP
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ku = cH
	kv = cI
	cJ = kt + int32(1)<<(uint(32-q6)%32)<<2 + cG<<4
bQ:
	kw = 1
	if kv == kw {
		goto bR
	}
	ky = E
bS:
	*(*int32)(unsafe.Add(a, uint32(ku))) = ky
	q8 = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = q8
	sO = *(*int64)(unsafe.Add(a, uint32(l0+208)))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = sO
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q9 + 1
	kz = kw
bT:
	if kz == 0 {
		goto a
	}
	kA = l0 + 216
	kB = 0
	ra = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cK = 32 - kD
	cL = int32(1) << (uint(cK) % 32)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if kE != 0 {
		goto bU
	}
	cM = kB
bV:
	if uint32(int32(uint32(cM*3)>>2)) <= uint32(kC+rb) {
		goto bW
	}
	kJ = kD
	F = kE
	kK = cK
	kL = cL
bX:
	kM = -2
	kN = ra * -1640531527
	if uint32(kN) <= 1 {
		goto bY
	}
	G = kN & kM
bZ:
	cN = int32(uint32(G) >> (uint(kJ) % 32))
	kO = 2
	cO = F + cN<<(uint(kO)%32)
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if uint32(cP) < uint32(kO) {
		goto b0
	}
	kQ = -1
	cQ = 1
	kR = cN
	kS = cO
	kT = cP
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT | cR
	kU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = (cQ + kR) & int32(int64(kQ<<(uint(kK)%32))^int64(kQ))
	cT = kU + cS<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(cR) < uint32(cU) {
		cQ = cQ + cR
		kR = cS
		kS = cT
		kT = cU
		goto b1
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kV = cT
	kW = cU
	cV = kU + int32(1)<<(uint(32-re)%32)<<2 + cS<<4
b2:
	kX = 1
	if kW == kX {
		goto b3
	}
	kZ = G
b4:
	*(*int32)(unsafe.Add(a, uint32(kV))) = kZ
	rg = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = rg
	sP = *(*int64)(unsafe.Add(a, uint32(l0+224)))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = sP
	rh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rh + 1
	k0 = kX
b5:
	if k0 == 0 {
		goto a
	}
	k1 = l0 + 232
	k2 = 0
	ri = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cW = 32 - k4
	cX = int32(1) << (uint(cW) % 32)
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k5 != 0 {
		goto b6
	}
	cY = k2
b7:
	if uint32(int32(uint32(cY*3)>>2)) <= uint32(k3+rj) {
		goto b8
	}
	la = k4
	H = k5
	lb = cW
	lc = cX
b9:
	ld = -2
	le = ri * -1640531527
	if uint32(le) <= 1 {
		goto ca
	}
	I = le & ld
cb:
	cZ = int32(uint32(I) >> (uint(la) % 32))
	lf = 2
	c0 = H + cZ<<(uint(lf)%32)
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(c1) < uint32(lf) {
		goto cc
	}
	lh = -1
	c2 = 1
	li = cZ
	lj = c0
	lk = c1
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk | c3
	ll = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = (c2 + li) & int32(int64(lh<<(uint(lb)%32))^int64(lh))
	c5 = ll + c4<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(c3) < uint32(c6) {
		c2 = c2 + c3
		li = c4
		lj = c5
		lk = c6
		goto cd
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lm = c5
	ln = c6
	c7 = ll + int32(1)<<(uint(32-rm)%32)<<2 + c4<<4
ce:
	lo = 1
	if ln == lo {
		goto cf
	}
	lq = I
cg:
	*(*int32)(unsafe.Add(a, uint32(lm))) = lq
	ro = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ro
	sQ = *(*int64)(unsafe.Add(a, uint32(l0+240)))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = sQ
	rp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rp + 1
	lr = lo
ch:
	if lr == 0 {
		goto a
	}
	ls = l0 + 248
	lt = 0
	rq = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c8 = 32 - lv
	c9 = int32(1) << (uint(c8) % 32)
	lw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if lw != 0 {
		goto ci
	}
	da = lt
cj:
	if uint32(int32(uint32(da*3)>>2)) <= uint32(lu+rr) {
		goto ck
	}
	lB = lv
	J = lw
	lC = c8
	lD = c9
cl:
	lE = -2
	lF = rq * -1640531527
	if uint32(lF) <= 1 {
		goto cm
	}
	K = lF & lE
cn:
	db = int32(uint32(K) >> (uint(lB) % 32))
	lG = 2
	dc = J + db<<(uint(lG)%32)
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if uint32(dd) < uint32(lG) {
		goto co
	}
	lI = -1
	de = 1
	lJ = db
	lK = dc
	lL = dd
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	df = 1
	*(*int32)(unsafe.Add(a, uint32(lK))) = lL | df
	lM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dg = (de + lJ) & int32(int64(lI<<(uint(lC)%32))^int64(lI))
	dh = lM + dg<<2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(df) < uint32(di) {
		de = de + df
		lJ = dg
		lK = dh
		lL = di
		goto cp
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lN = dh
	lO = di
	dj = lM + int32(1)<<(uint(32-ru)%32)<<2 + dg<<4
cq:
	lP = 1
	if lO == lP {
		goto cr
	}
	lR = K
cs:
	*(*int32)(unsafe.Add(a, uint32(lN))) = lR
	rw = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = rw
	sR = *(*int64)(unsafe.Add(a, uint32(l0+256)))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = sR
	rx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rx + 1
	lS = lP
ct:
	if lS == 0 {
		goto a
	}
	lT = l0 + 264
	lU = 0
	ry = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dk = 32 - lW
	dl = int32(1) << (uint(dk) % 32)
	lX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if lX != 0 {
		goto cu
	}
	dm = lU
cv:
	if uint32(int32(uint32(dm*3)>>2)) <= uint32(lV+rz) {
		goto cw
	}
	l3 = lW
	L = lX
	l4 = dk
	l5 = dl
cx:
	l6 = -2
	l7 = ry * -1640531527
	if uint32(l7) <= 1 {
		goto cy
	}
	N = l7 & l6
cz:
	dn = int32(uint32(N) >> (uint(l3) % 32))
	l8 = 2
	do = L + dn<<(uint(l8)%32)
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(dp) < uint32(l8) {
		goto cA
	}
	ma = -1
	dq = 1
	mb = dn
	mc = do
	md = dp
cB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(mc))) = md | dr
	me = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ds = (dq + mb) & int32(int64(ma<<(uint(l4)%32))^int64(ma))
	dt = me + ds<<2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(dr) < uint32(du) {
		dq = dq + dr
		mb = ds
		mc = dt
		md = du
		goto cB
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mf = dt
	mg = du
	dv = me + int32(1)<<(uint(32-rC)%32)<<2 + ds<<4
cC:
	mh = 1
	if mg == mh {
		goto cD
	}
	mj = N
cE:
	*(*int32)(unsafe.Add(a, uint32(mf))) = mj
	rE = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = rE
	sS = *(*int64)(unsafe.Add(a, uint32(l0+272)))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = sS
	rF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rF + 1
	mk = mh
cF:
	if mk == 0 {
		goto a
	}
	ml = l0 + 280
	mm = 0
	rG = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dw = 32 - mo
	dx = int32(1) << (uint(dw) % 32)
	mp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mp != 0 {
		goto cG
	}
	dy = mm
cH:
	if uint32(int32(uint32(dy*3)>>2)) <= uint32(mn+rH) {
		goto cI
	}
	mu = mo
	O = mp
	mv = dw
	mw = dx
cJ:
	mx = -2
	my = rG * -1640531527
	if uint32(my) <= 1 {
		goto cK
	}
	P = my & mx
cL:
	dz = int32(uint32(P) >> (uint(mu) % 32))
	mz = 2
	dA = O + dz<<(uint(mz)%32)
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if uint32(dB) < uint32(mz) {
		goto cM
	}
	mB = -1
	dC = 1
	mC = dz
	mD = dA
	mE = dB
cN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(mD))) = mE | dD
	mF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dE = (dC + mC) & int32(int64(mB<<(uint(mv)%32))^int64(mB))
	dF = mF + dE<<2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(dD) < uint32(dG) {
		dC = dC + dD
		mC = dE
		mD = dF
		mE = dG
		goto cN
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mG = dF
	mH = dG
	dH = mF + int32(1)<<(uint(32-rK)%32)<<2 + dE<<4
cO:
	mI = 1
	if mH == mI {
		goto cP
	}
	mK = P
cQ:
	*(*int32)(unsafe.Add(a, uint32(mG))) = mK
	rM = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = rM
	sT = *(*int64)(unsafe.Add(a, uint32(l0+288)))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = sT
	rN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rN + 1
	mL = mI
cR:
	if mL == 0 {
		goto a
	}
	mM = l0 + 296
	mN = 0
	rO = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dI = 32 - mP
	dJ = int32(1) << (uint(dI) % 32)
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mQ != 0 {
		goto cS
	}
	dK = mN
cT:
	if uint32(int32(uint32(dK*3)>>2)) <= uint32(mO+rP) {
		goto cU
	}
	mV = mP
	Q = mQ
	mW = dI
	mX = dJ
cV:
	mY = -2
	mZ = rO * -1640531527
	if uint32(mZ) <= 1 {
		goto cW
	}
	R = mZ & mY
cX:
	dL = int32(uint32(R) >> (uint(mV) % 32))
	m0 = 2
	dM = Q + dL<<(uint(m0)%32)
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if uint32(dN) < uint32(m0) {
		goto cY
	}
	m2 = -1
	dO = 1
	m3 = dL
	m4 = dM
	m5 = dN
cZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(m4))) = m5 | dP
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dQ = (dO + m3) & int32(int64(m2<<(uint(mW)%32))^int64(m2))
	dR = m6 + dQ<<2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if uint32(dP) < uint32(dS) {
		dO = dO + dP
		m3 = dQ
		m4 = dR
		m5 = dS
		goto cZ
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m7 = dR
	m8 = dS
	dT = m6 + int32(1)<<(uint(32-rS)%32)<<2 + dQ<<4
c0:
	m9 = 1
	if m8 == m9 {
		goto c1
	}
	nb = R
c2:
	*(*int32)(unsafe.Add(a, uint32(m7))) = nb
	rU = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = rU
	sU = *(*int64)(unsafe.Add(a, uint32(l0+304)))
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = sU
	rV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rV + 1
	nc = m9
c3:
	if nc == 0 {
		goto a
	}
	nd = l0 + 312
	ne = 0
	rW = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dU = 32 - ng
	dV = int32(1) << (uint(dU) % 32)
	nh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nh != 0 {
		goto c4
	}
	dW = ne
c5:
	if uint32(int32(uint32(dW*3)>>2)) <= uint32(nf+rX) {
		goto c6
	}
	nm = ng
	S = nh
	nn = dU
	no = dV
c7:
	np = -2
	nq = rW * -1640531527
	if uint32(nq) <= 1 {
		goto c8
	}
	T = nq & np
c9:
	dX = int32(uint32(T) >> (uint(nm) % 32))
	nr = 2
	dY = S + dX<<(uint(nr)%32)
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if uint32(dZ) < uint32(nr) {
		goto da
	}
	nt = -1
	d0 = 1
	nu = dX
	nv = dY
	nw = dZ
db:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(nv))) = nw | d1
	nx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d2 = (d0 + nu) & int32(int64(nt<<(uint(nn)%32))^int64(nt))
	d3 = nx + d2<<2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if uint32(d1) < uint32(d4) {
		d0 = d0 + d1
		nu = d2
		nv = d3
		nw = d4
		goto db
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ny = d3
	nz = d4
	d5 = nx + int32(1)<<(uint(32-r0)%32)<<2 + d2<<4
dc:
	nA = 1
	if nz == nA {
		goto dd
	}
	nC = T
de:
	*(*int32)(unsafe.Add(a, uint32(ny))) = nC
	r2 = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = r2
	sV = *(*int64)(unsafe.Add(a, uint32(l0+320)))
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = sV
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r3 + 1
	nD = nA
df:
	if nD == 0 {
		goto a
	}
	nE = l0 + 328
	nF = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d6 = 32 - nH
	d7 = int32(1) << (uint(d6) % 32)
	nI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nI != 0 {
		goto dg
	}
	d8 = nF
dh:
	if uint32(int32(uint32(d8*3)>>2)) <= uint32(nG+r5) {
		goto di
	}
	nN = nH
	U = nI
	nO = d6
	nP = d7
dj:
	nQ = -2
	nR = r4 * -1640531527
	if uint32(nR) <= 1 {
		goto dk
	}
	V = nR & nQ
dl:
	d9 = int32(uint32(V) >> (uint(nN) % 32))
	nS = 2
	ea = U + d9<<(uint(nS)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(eb) < uint32(nS) {
		goto dm
	}
	nU = -1
	ec = 1
	nV = d9
	nW = ea
	nX = eb
dn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(nW))) = nX | ed
	nY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ee = (ec + nV) & int32(int64(nU<<(uint(nO)%32))^int64(nU))
	ef = nY + ee<<2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if uint32(ed) < uint32(eg) {
		ec = ec + ed
		nV = ee
		nW = ef
		nX = eg
		goto dn
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nZ = ef
	n0 = eg
	eh = nY + int32(1)<<(uint(32-r8)%32)<<2 + ee<<4
do:
	n1 = 1
	if n0 == n1 {
		goto dp
	}
	n3 = V
dq:
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n3
	sa = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = sa
	sW = *(*int64)(unsafe.Add(a, uint32(l0+336)))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = sW
	sb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sb + 1
	n4 = n1
dr:
	if n4 == 0 {
		goto a
	}
	n5 = l0 + 344
	n6 = 0
	sc = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ei = 32 - n8
	ej = int32(1) << (uint(ei) % 32)
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n9 != 0 {
		goto ds
	}
	ek = n6
dt:
	if uint32(int32(uint32(ek*3)>>2)) <= uint32(n7+sd) {
		goto du
	}
	oe = n8
	W = n9
	of = ei
	og = ej
dv:
	oh = -2
	oi = sc * -1640531527
	if uint32(oi) <= 1 {
		goto dw
	}
	X = oi & oh
dx:
	el = int32(uint32(X) >> (uint(oe) % 32))
	oj = 2
	em = W + el<<(uint(oj)%32)
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if uint32(en) < uint32(oj) {
		goto dy
	}
	ol = -1
	eo = 1
	om = el
	on = em
	oo = en
dz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(on))) = oo | ep
	op = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eq = (eo + om) & int32(int64(ol<<(uint(of)%32))^int64(ol))
	er = op + eq<<2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if uint32(ep) < uint32(es) {
		eo = eo + ep
		om = eq
		on = er
		oo = es
		goto dz
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oq = er
	or = es
	et = op + int32(1)<<(uint(32-sg)%32)<<2 + eq<<4
dA:
	os = 1
	if or == os {
		goto dB
	}
	ou = X
dC:
	*(*int32)(unsafe.Add(a, uint32(oq))) = ou
	si = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(et))) = si
	sX = *(*int64)(unsafe.Add(a, uint32(l0+352)))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = sX
	sj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sj + 1
	ov = os
dD:
	if ov == 0 {
		goto a
	}
	ow = l0 + 360
	ox = 0
	sk = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	eu = 32 - oz
	ev = int32(1) << (uint(eu) % 32)
	oA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if oA != 0 {
		goto dE
	}
	ew = ox
dF:
	if uint32(int32(uint32(ew*3)>>2)) <= uint32(oy+sl) {
		goto dG
	}
	oF = oz
	Y = oA
	oG = eu
	oH = ev
dH:
	oI = -2
	oJ = sk * -1640531527
	if uint32(oJ) <= 1 {
		goto dI
	}
	Z = oJ & oI
dJ:
	ex = int32(uint32(Z) >> (uint(oF) % 32))
	oK = 2
	ey = Y + ex<<(uint(oK)%32)
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if uint32(ez) < uint32(oK) {
		goto dK
	}
	oM = -1
	eA = 1
	oN = ex
	oO = ey
	oP = ez
dL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(oO))) = oP | eB
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eC = (eA + oN) & int32(int64(oM<<(uint(oG)%32))^int64(oM))
	eD = oQ + eC<<2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if uint32(eB) < uint32(eE) {
		eA = eA + eB
		oN = eC
		oO = eD
		oP = eE
		goto dL
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oR = eD
	oS = eE
	eF = oQ + int32(1)<<(uint(32-so)%32)<<2 + eC<<4
dM:
	oT = 1
	if oS == oT {
		goto dN
	}
	oV = Z
dO:
	*(*int32)(unsafe.Add(a, uint32(oR))) = oV
	sq = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = sq
	sY = *(*int64)(unsafe.Add(a, uint32(l0+368)))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = sY
	sr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sr + 1
	oW = oT
dP:
	if oW == 0 {
		goto a
	}
	oX = l0 + 376
	oY = 0
	ss = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	st = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	eG = 32 - o0
	eH = int32(1) << (uint(eG) % 32)
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o1 != 0 {
		goto dQ
	}
	eI = oY
dR:
	if uint32(int32(uint32(eI*3)>>2)) <= uint32(oZ+st) {
		goto dS
	}
	o6 = o0
	aa = o1
	o7 = eG
	o8 = eH
dT:
	o9 = -2
	pa = ss * -1640531527
	if uint32(pa) <= 1 {
		goto dU
	}
	ab = pa & o9
dV:
	eJ = int32(uint32(ab) >> (uint(o6) % 32))
	pb = 2
	eK = aa + eJ<<(uint(pb)%32)
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if uint32(eL) < uint32(pb) {
		goto dW
	}
	pd = -1
	eM = 1
	pe = eJ
	pf = eK
	pg = eL
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(pf))) = pg | eN
	ph = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eO = (eM + pe) & int32(int64(pd<<(uint(o7)%32))^int64(pd))
	eP = ph + eO<<2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if uint32(eN) < uint32(eQ) {
		eM = eM + eN
		pe = eO
		pf = eP
		pg = eQ
		goto dX
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pi = eP
	pj = eQ
	eR = ph + int32(1)<<(uint(32-sw)%32)<<2 + eO<<4
dY:
	pk = 1
	if pj == pk {
		goto dZ
	}
	pm = ab
d0:
	*(*int32)(unsafe.Add(a, uint32(pi))) = pm
	sy = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = sy
	sZ = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = sZ
	sz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sz + 1
	pn = pk
d1:
	if pn == 0 {
		goto a
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+392)))
	if sA == 0 {
		goto b
	}
	po = *(*int32)(unsafe.Add(a, uint32(ad)))
	if po == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, po)
	a = m.M
	c = m.StepsLeft
b:
	pp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+392)) = uint8(pp)
	s0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s0
	sB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sB
	s1 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = s1
	eS = pp
c:
	m.G0 = d + 32
	m.StepsLeft = c
	return eS
d:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
a:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if pq == 0 {
		eS = ac
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, pq)
	a = m.M
	c = m.StepsLeft
	eS = ac
	goto c
e:
	ag = af
	goto f
g:
	eX = 2
	if uint32(eU) < uint32(int32(uint32(ag)>>(uint(eX)%32))) {
		goto d2
	}
	eY = af
d3:
	m.StepsLeft = c - 1
	pw = Fn2954(m, b, eY)
	a = m.M
	c = m.StepsLeft
	if pw == 2 {
		fi = eT
		goto p
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e0 = 32 - eZ
	px = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = eZ
	e = px
	e2 = e0
	e3 = int32(1) << (uint(e0) % 32)
	goto h
d2:
	eY = eX << (uint(ae) % 32)
	goto d3
i:
	f = e4
	goto j
k:
	if e != 0 {
		goto d4
	}
	e7 = 0
d5:
	fd = ai
	fe = aj
	ap = e + e7<<2 + ah<<4
	goto m
d4:
	e7 = e3
	goto d5
n:
	pz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pz - fg
	fh = f | fg
	goto o
q:
	as = ar
	goto r
s:
	fp = 2
	if uint32(fm) < uint32(int32(uint32(as)>>(uint(fp)%32))) {
		goto d6
	}
	fq = ar
d7:
	m.StepsLeft = c - 1
	pE = Fn2954(m, b, fq)
	a = m.M
	c = m.StepsLeft
	if pE == 2 {
		fK = fl
		goto B
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fs = 32 - fr
	pF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ft = fr
	g = pF
	fu = fs
	fv = int32(1) << (uint(fs) % 32)
	goto t
d6:
	fq = fp << (uint(aq) % 32)
	goto d7
u:
	h = fw
	goto v
w:
	if g != 0 {
		goto d8
	}
	fz = 0
d9:
	fF = au
	fG = av
	aB = g + fz<<2 + at<<4
	goto y
d8:
	fz = fv
	goto d9
z:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pH - fI
	fJ = h | fI
	goto A
C:
	aE = aD
	goto D
E:
	fQ = 2
	if uint32(fN) < uint32(int32(uint32(aE)>>(uint(fQ)%32))) {
		goto ea
	}
	fR = aD
eb:
	m.StepsLeft = c - 1
	pM = Fn2954(m, b, fR)
	a = m.M
	c = m.StepsLeft
	if pM == 2 {
		gb = fM
		goto N
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	fT = 32 - fS
	pN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fU = fS
	i = pN
	fV = fT
	fW = int32(1) << (uint(fT) % 32)
	goto F
ea:
	fR = fQ << (uint(aC) % 32)
	goto eb
G:
	j = fX
	goto H
I:
	if i != 0 {
		goto ec
	}
	f0 = 0
ed:
	f6 = aG
	f7 = aH
	aN = i + f0<<2 + aF<<4
	goto K
ec:
	f0 = fW
	goto ed
L:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pP - f9
	ga = j | f9
	goto M
O:
	aQ = aP
	goto P
Q:
	gh = 2
	if uint32(ge) < uint32(int32(uint32(aQ)>>(uint(gh)%32))) {
		goto ee
	}
	gi = aP
ef:
	m.StepsLeft = c - 1
	pU = Fn2954(m, b, gi)
	a = m.M
	c = m.StepsLeft
	if pU == 2 {
		gD = gd
		goto Z
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gk = 32 - gj
	pV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gl = gj
	k = pV
	gm = gk
	gn = int32(1) << (uint(gk) % 32)
	goto R
ee:
	gi = gh << (uint(aO) % 32)
	goto ef
S:
	l = gp
	goto T
U:
	if k != 0 {
		goto eg
	}
	gs = 0
eh:
	gy = aS
	gz = aT
	aZ = k + gs<<2 + aR<<4
	goto W
eg:
	gs = gn
	goto eh
X:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pX - gB
	gC = l | gB
	goto Y
aa:
	a2 = a1
	goto ab
ac:
	gJ = 2
	if uint32(gG) < uint32(int32(uint32(a2)>>(uint(gJ)%32))) {
		goto ei
	}
	gK = a1
ej:
	m.StepsLeft = c - 1
	p2 = Fn2954(m, b, gK)
	a = m.M
	c = m.StepsLeft
	if p2 == 2 {
		g4 = gF
		goto al
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gM = 32 - gL
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gN = gL
	n = p3
	gO = gM
	gP = int32(1) << (uint(gM) % 32)
	goto ad
ei:
	gK = gJ << (uint(a0) % 32)
	goto ej
ae:
	o = gQ
	goto af
ag:
	if n != 0 {
		goto ek
	}
	gT = 0
el:
	gZ = a4
	g0 = a5
	bb = n + gT<<2 + a3<<4
	goto ai
ek:
	gT = gP
	goto el
aj:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p5 - g2
	g3 = o | g2
	goto ak
am:
	be = bd
	goto an
ao:
	ha = 2
	if uint32(g7) < uint32(int32(uint32(be)>>(uint(ha)%32))) {
		goto em
	}
	hb = bd
en:
	m.StepsLeft = c - 1
	qa = Fn2954(m, b, hb)
	a = m.M
	c = m.StepsLeft
	if qa == 2 {
		hv = g6
		goto ax
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hd = 32 - hc
	qb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	he = hc
	p = qb
	hf = hd
	hg = int32(1) << (uint(hd) % 32)
	goto ap
em:
	hb = ha << (uint(bc) % 32)
	goto en
aq:
	q = hh
	goto ar
as:
	if p != 0 {
		goto eo
	}
	hk = 0
ep:
	hq = bg
	hr = bh
	bn = p + hk<<2 + bf<<4
	goto au
eo:
	hk = hg
	goto ep
av:
	qd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ht = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qd - ht
	hu = q | ht
	goto aw
ay:
	bq = bp
	goto az
aA:
	hB = 2
	if uint32(hy) < uint32(int32(uint32(bq)>>(uint(hB)%32))) {
		goto eq
	}
	hC = bp
er:
	m.StepsLeft = c - 1
	qi = Fn2954(m, b, hC)
	a = m.M
	c = m.StepsLeft
	if qi == 2 {
		hW = hx
		goto aJ
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hE = 32 - hD
	qj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hF = hD
	r = qj
	hG = hE
	hH = int32(1) << (uint(hE) % 32)
	goto aB
eq:
	hC = hB << (uint(bo) % 32)
	goto er
aC:
	s = hI
	goto aD
aE:
	if r != 0 {
		goto es
	}
	hL = 0
et:
	hR = bs
	hS = bt
	bz = r + hL<<2 + br<<4
	goto aG
es:
	hL = hH
	goto et
aH:
	ql = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ql - hU
	hV = s | hU
	goto aI
aK:
	bC = bB
	goto aL
aM:
	h2 = 2
	if uint32(hZ) < uint32(int32(uint32(bC)>>(uint(h2)%32))) {
		goto eu
	}
	h3 = bB
ev:
	m.StepsLeft = c - 1
	qq = Fn2954(m, b, h3)
	a = m.M
	c = m.StepsLeft
	if qq == 2 {
		io = hY
		goto aV
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h5 = 32 - h4
	qr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h6 = h4
	t = qr
	h7 = h5
	h8 = int32(1) << (uint(h5) % 32)
	goto aN
eu:
	h3 = h2 << (uint(bA) % 32)
	goto ev
aO:
	u = h9
	goto aP
aQ:
	if t != 0 {
		goto ew
	}
	ic = 0
ex:
	ij = bE
	ik = bF
	bL = t + ic<<2 + bD<<4
	goto aS
ew:
	ic = h8
	goto ex
aT:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	im = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qt - im
	in = u | im
	goto aU
aW:
	bO = bN
	goto aX
aY:
	iu = 2
	if uint32(ir) < uint32(int32(uint32(bO)>>(uint(iu)%32))) {
		goto ey
	}
	iv = bN
ez:
	m.StepsLeft = c - 1
	qy = Fn2954(m, b, iv)
	a = m.M
	c = m.StepsLeft
	if qy == 2 {
		iP = iq
		goto a7
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ix = 32 - iw
	qz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iy = iw
	v = qz
	iz = ix
	iA = int32(1) << (uint(ix) % 32)
	goto aZ
ey:
	iv = iu << (uint(bM) % 32)
	goto ez
a0:
	w = iB
	goto a1
a2:
	if v != 0 {
		goto eA
	}
	iE = 0
eB:
	iK = bQ
	iL = bR
	bX = v + iE<<2 + bP<<4
	goto a4
eA:
	iE = iA
	goto eB
a5:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qB - iN
	iO = w | iN
	goto a6
a8:
	b0 = bZ
	goto a9
ba:
	iV = 2
	if uint32(iS) < uint32(int32(uint32(b0)>>(uint(iV)%32))) {
		goto eC
	}
	iW = bZ
eD:
	m.StepsLeft = c - 1
	qG = Fn2954(m, b, iW)
	a = m.M
	c = m.StepsLeft
	if qG == 2 {
		jg = iR
		goto bj
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	iY = 32 - iX
	qH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iZ = iX
	x = qH
	i0 = iY
	i1 = int32(1) << (uint(iY) % 32)
	goto bb
eC:
	iW = iV << (uint(bY) % 32)
	goto eD
bc:
	y = i2
	goto bd
be:
	if x != 0 {
		goto eE
	}
	i5 = 0
eF:
	jb = b2
	jc = b3
	b9 = x + i5<<2 + b1<<4
	goto bg
eE:
	i5 = i1
	goto eF
bh:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	je = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qJ - je
	jf = y | je
	goto bi
bk:
	cc = cb
	goto bl
bm:
	jm = 2
	if uint32(jj) < uint32(int32(uint32(cc)>>(uint(jm)%32))) {
		goto eG
	}
	jn = cb
eH:
	m.StepsLeft = c - 1
	qO = Fn2954(m, b, jn)
	a = m.M
	c = m.StepsLeft
	if qO == 2 {
		jH = ji
		goto bv
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jp = 32 - jo
	qP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jq = jo
	z = qP
	jr = jp
	js = int32(1) << (uint(jp) % 32)
	goto bn
eG:
	jn = jm << (uint(ca) % 32)
	goto eH
bo:
	A = jt
	goto bp
bq:
	if z != 0 {
		goto eI
	}
	jw = 0
eJ:
	jC = ce
	jD = cf
	cl = z + jw<<2 + cd<<4
	goto bs
eI:
	jw = js
	goto eJ
bt:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qR - jF
	jG = A | jF
	goto bu
bw:
	co = cn
	goto bx
by:
	jN = 2
	if uint32(jK) < uint32(int32(uint32(co)>>(uint(jN)%32))) {
		goto eK
	}
	jO = cn
eL:
	m.StepsLeft = c - 1
	qW = Fn2954(m, b, jO)
	a = m.M
	c = m.StepsLeft
	if qW == 2 {
		j8 = jJ
		goto bH
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jQ = 32 - jP
	qX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jR = jP
	B = qX
	jS = jQ
	jT = int32(1) << (uint(jQ) % 32)
	goto bz
eK:
	jO = jN << (uint(cm) % 32)
	goto eL
bA:
	C = jU
	goto bB
bC:
	if B != 0 {
		goto eM
	}
	jX = 0
eN:
	j3 = cq
	j4 = cr
	cx = B + jX<<2 + cp<<4
	goto bE
eM:
	jX = jT
	goto eN
bF:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qZ - j6
	j7 = C | j6
	goto bG
bI:
	cA = cz
	goto bJ
bK:
	ke = 2
	if uint32(kb) < uint32(int32(uint32(cA)>>(uint(ke)%32))) {
		goto eO
	}
	kf = cz
eP:
	m.StepsLeft = c - 1
	q4 = Fn2954(m, b, kf)
	a = m.M
	c = m.StepsLeft
	if q4 == 2 {
		kz = ka
		goto bT
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kh = 32 - kg
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ki = kg
	D = q5
	kj = kh
	kk = int32(1) << (uint(kh) % 32)
	goto bL
eO:
	kf = ke << (uint(cy) % 32)
	goto eP
bM:
	E = kl
	goto bN
bO:
	if D != 0 {
		goto eQ
	}
	ko = 0
eR:
	ku = cC
	kv = cD
	cJ = D + ko<<2 + cB<<4
	goto bQ
eQ:
	ko = kk
	goto eR
bR:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q7 - kx
	ky = E | kx
	goto bS
bU:
	cM = cL
	goto bV
bW:
	kF = 2
	if uint32(kC) < uint32(int32(uint32(cM)>>(uint(kF)%32))) {
		goto eS
	}
	kG = cL
eT:
	m.StepsLeft = c - 1
	rc = Fn2954(m, b, kG)
	a = m.M
	c = m.StepsLeft
	if rc == 2 {
		k0 = kB
		goto b5
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kI = 32 - kH
	rd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kJ = kH
	F = rd
	kK = kI
	kL = int32(1) << (uint(kI) % 32)
	goto bX
eS:
	kG = kF << (uint(cK) % 32)
	goto eT
bY:
	G = kM
	goto bZ
b0:
	if F != 0 {
		goto eU
	}
	kP = 0
eV:
	kV = cO
	kW = cP
	cV = F + kP<<2 + cN<<4
	goto b2
eU:
	kP = kL
	goto eV
b3:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rf - kY
	kZ = G | kY
	goto b4
b6:
	cY = cX
	goto b7
b8:
	k6 = 2
	if uint32(k3) < uint32(int32(uint32(cY)>>(uint(k6)%32))) {
		goto eW
	}
	k7 = cX
eX:
	m.StepsLeft = c - 1
	rk = Fn2954(m, b, k7)
	a = m.M
	c = m.StepsLeft
	if rk == 2 {
		lr = k2
		goto ch
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k9 = 32 - k8
	rl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	la = k8
	H = rl
	lb = k9
	lc = int32(1) << (uint(k9) % 32)
	goto b9
eW:
	k7 = k6 << (uint(cW) % 32)
	goto eX
ca:
	I = ld
	goto cb
cc:
	if H != 0 {
		goto eY
	}
	lg = 0
eZ:
	lm = c0
	ln = c1
	c7 = H + lg<<2 + cZ<<4
	goto ce
eY:
	lg = lc
	goto eZ
cf:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rn - lp
	lq = I | lp
	goto cg
ci:
	da = c9
	goto cj
ck:
	lx = 2
	if uint32(lu) < uint32(int32(uint32(da)>>(uint(lx)%32))) {
		goto e0
	}
	ly = c9
e1:
	m.StepsLeft = c - 1
	rs = Fn2954(m, b, ly)
	a = m.M
	c = m.StepsLeft
	if rs == 2 {
		lS = lt
		goto ct
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lA = 32 - lz
	rt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lB = lz
	J = rt
	lC = lA
	lD = int32(1) << (uint(lA) % 32)
	goto cl
e0:
	ly = lx << (uint(c8) % 32)
	goto e1
cm:
	K = lE
	goto cn
co:
	if J != 0 {
		goto e2
	}
	lH = 0
e3:
	lN = dc
	lO = dd
	dj = J + lH<<2 + db<<4
	goto cq
e2:
	lH = lD
	goto e3
cr:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rv - lQ
	lR = K | lQ
	goto cs
cu:
	dm = dl
	goto cv
cw:
	lY = 2
	if uint32(lV) < uint32(int32(uint32(dm)>>(uint(lY)%32))) {
		goto e4
	}
	lZ = dl
e5:
	m.StepsLeft = c - 1
	rA = Fn2954(m, b, lZ)
	a = m.M
	c = m.StepsLeft
	if rA == 2 {
		mk = lU
		goto cF
	}
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l2 = 32 - l1
	rB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l3 = l1
	L = rB
	l4 = l2
	l5 = int32(1) << (uint(l2) % 32)
	goto cx
e4:
	lZ = lY << (uint(dk) % 32)
	goto e5
cy:
	N = l6
	goto cz
cA:
	if L != 0 {
		goto e6
	}
	l9 = 0
e7:
	mf = do
	mg = dp
	dv = L + l9<<2 + dn<<4
	goto cC
e6:
	l9 = l5
	goto e7
cD:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rD - mi
	mj = N | mi
	goto cE
cG:
	dy = dx
	goto cH
cI:
	mq = 2
	if uint32(mn) < uint32(int32(uint32(dy)>>(uint(mq)%32))) {
		goto e8
	}
	mr = dx
e9:
	m.StepsLeft = c - 1
	rI = Fn2954(m, b, mr)
	a = m.M
	c = m.StepsLeft
	if rI == 2 {
		mL = mm
		goto cR
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mt = 32 - ms
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mu = ms
	O = rJ
	mv = mt
	mw = int32(1) << (uint(mt) % 32)
	goto cJ
e8:
	mr = mq << (uint(dw) % 32)
	goto e9
cK:
	P = mx
	goto cL
cM:
	if O != 0 {
		goto fa
	}
	mA = 0
fb:
	mG = dA
	mH = dB
	dH = O + mA<<2 + dz<<4
	goto cO
fa:
	mA = mw
	goto fb
cP:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rL - mJ
	mK = P | mJ
	goto cQ
cS:
	dK = dJ
	goto cT
cU:
	mR = 2
	if uint32(mO) < uint32(int32(uint32(dK)>>(uint(mR)%32))) {
		goto fc
	}
	mS = dJ
fd:
	m.StepsLeft = c - 1
	rQ = Fn2954(m, b, mS)
	a = m.M
	c = m.StepsLeft
	if rQ == 2 {
		nc = mN
		goto c3
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mU = 32 - mT
	rR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mV = mT
	Q = rR
	mW = mU
	mX = int32(1) << (uint(mU) % 32)
	goto cV
fc:
	mS = mR << (uint(dI) % 32)
	goto fd
cW:
	R = mY
	goto cX
cY:
	if Q != 0 {
		goto fe
	}
	m1 = 0
ff:
	m7 = dM
	m8 = dN
	dT = Q + m1<<2 + dL<<4
	goto c0
fe:
	m1 = mX
	goto ff
c1:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	na = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rT - na
	nb = R | na
	goto c2
c4:
	dW = dV
	goto c5
c6:
	ni = 2
	if uint32(nf) < uint32(int32(uint32(dW)>>(uint(ni)%32))) {
		goto fg
	}
	nj = dV
fh:
	m.StepsLeft = c - 1
	rY = Fn2954(m, b, nj)
	a = m.M
	c = m.StepsLeft
	if rY == 2 {
		nD = ne
		goto df
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nl = 32 - nk
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nm = nk
	S = rZ
	nn = nl
	no = int32(1) << (uint(nl) % 32)
	goto c7
fg:
	nj = ni << (uint(dU) % 32)
	goto fh
c8:
	T = np
	goto c9
da:
	if S != 0 {
		goto fi
	}
	ns = 0
fj:
	ny = dY
	nz = dZ
	d5 = S + ns<<2 + dX<<4
	goto dc
fi:
	ns = no
	goto fj
dd:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r1 - nB
	nC = T | nB
	goto de
dg:
	d8 = d7
	goto dh
di:
	nJ = 2
	if uint32(nG) < uint32(int32(uint32(d8)>>(uint(nJ)%32))) {
		goto fk
	}
	nK = d7
fl:
	m.StepsLeft = c - 1
	r6 = Fn2954(m, b, nK)
	a = m.M
	c = m.StepsLeft
	if r6 == 2 {
		n4 = nF
		goto dr
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nM = 32 - nL
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nN = nL
	U = r7
	nO = nM
	nP = int32(1) << (uint(nM) % 32)
	goto dj
fk:
	nK = nJ << (uint(d6) % 32)
	goto fl
dk:
	V = nQ
	goto dl
dm:
	if U != 0 {
		goto fm
	}
	nT = 0
fn:
	nZ = ea
	n0 = eb
	eh = U + nT<<2 + d9<<4
	goto do
fm:
	nT = nP
	goto fn
dp:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r9 - n2
	n3 = V | n2
	goto dq
ds:
	ek = ej
	goto dt
du:
	oa = 2
	if uint32(n7) < uint32(int32(uint32(ek)>>(uint(oa)%32))) {
		goto fo
	}
	ob = ej
fp:
	m.StepsLeft = c - 1
	se = Fn2954(m, b, ob)
	a = m.M
	c = m.StepsLeft
	if se == 2 {
		ov = n6
		goto dD
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	od = 32 - oc
	sf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oe = oc
	W = sf
	of = od
	og = int32(1) << (uint(od) % 32)
	goto dv
fo:
	ob = oa << (uint(ei) % 32)
	goto fp
dw:
	X = oh
	goto dx
dy:
	if W != 0 {
		goto fq
	}
	ok = 0
fr:
	oq = em
	or = en
	et = W + ok<<2 + el<<4
	goto dA
fq:
	ok = og
	goto fr
dB:
	sh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ot = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sh - ot
	ou = X | ot
	goto dC
dE:
	ew = ev
	goto dF
dG:
	oB = 2
	if uint32(oy) < uint32(int32(uint32(ew)>>(uint(oB)%32))) {
		goto fs
	}
	oC = ev
ft:
	m.StepsLeft = c - 1
	sm = Fn2954(m, b, oC)
	a = m.M
	c = m.StepsLeft
	if sm == 2 {
		oW = ox
		goto dP
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oE = 32 - oD
	sn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oF = oD
	Y = sn
	oG = oE
	oH = int32(1) << (uint(oE) % 32)
	goto dH
fs:
	oC = oB << (uint(eu) % 32)
	goto ft
dI:
	Z = oI
	goto dJ
dK:
	if Y != 0 {
		goto fu
	}
	oL = 0
fv:
	oR = ey
	oS = ez
	eF = Y + oL<<2 + ex<<4
	goto dM
fu:
	oL = oH
	goto fv
dN:
	sp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sp - oU
	oV = Z | oU
	goto dO
dQ:
	eI = eH
	goto dR
dS:
	o2 = 2
	if uint32(oZ) < uint32(int32(uint32(eI)>>(uint(o2)%32))) {
		goto fw
	}
	o3 = eH
fx:
	m.StepsLeft = c - 1
	su = Fn2954(m, b, o3)
	a = m.M
	c = m.StepsLeft
	if su == 2 {
		pn = oY
		goto d1
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o5 = 32 - o4
	sv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o6 = o4
	aa = sv
	o7 = o5
	o8 = int32(1) << (uint(o5) % 32)
	goto dT
fw:
	o3 = o2 << (uint(eG) % 32)
	goto fx
dU:
	ab = o9
	goto dV
dW:
	if aa != 0 {
		goto fy
	}
	pc = 0
fz:
	pi = eK
	pj = eL
	eR = aa + pc<<2 + eJ<<4
	goto dY
fy:
	pc = o8
	goto fz
dZ:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sx - pl
	pm = ab | pl
	goto d0
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aF, c, d, h, n, o, D, E, aG, F, G, s, aH, aI, t int32
	var H, aJ, i, aK, aL, u, j, I, J, K, aM, L, N, aN, O, p int32
	var aO, P, aP, aQ, Q, aR, aS, R, aT, v, aU, S, T, aV, U, V int32
	var aW, aX, W, w, aY, X, e, aZ, Y, a0, Z, aa, a1, ab, ac, a2 int32
	var ad, a3, ae, af, a4, ag, ah, x, a5, a6, ai, y, a7, k, a8, a9 int32
	var z, l, aj, ak, al, ba, am, an, bb, ao, q, bc, ap, bd, be, aq int32
	var bf, bg, ar, bh, A, bi, as, at, bj, au, av, bk, bl, aw, B, bm int32
	var ax, f, C, bn, bo, ay, az, bp, aA, aB, bq, aC, br, bs, aD, bt int32
	var aE, g int32
	r = 0
	aF = m.G0
	c = aF - 16
	m.G0 = c
	switch l2 - 1057 {
	case 0:
		d = 3
		h = r
		goto d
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604369
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = l0 + 624
	o = l0 + 936
	D = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if D != 0 {
		goto m
	}
	s = 0
	m.StepsLeft = b - 1
	aH = Fn3341(m, o, c+14, s)
	a = m.M
	b = m.StepsLeft
	if aH == s {
		g = s
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	t = aI
n:
	H = t & 255
	switch H - 11 {
	case 0, 2:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	aZ = Fn2822(m, l0, d, H, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto e
	}
p:
	if l2 == 1057 {
		goto q
	}
	Y = 9
r:
	if l3 != 0 {
		goto s
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto u
	}
	ac = c + 15
	m.StepsLeft = b - 1
	a2 = Fn3341(m, o, ac, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto e
	}
	ad = ac
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a3 == 3 {
		goto f
	}
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bs + aD
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bt - aD) & 3
g:
	g = Y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
i:
	d = 5
	h = r
	goto d
k:
	d = 7
	h = 1
	goto d
j:
	d = 6
	h = 1
	goto d
l:
	d = 4
	h = r
	goto d
m:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = D - E
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	F = (aG + E) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n+F<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(G)
	t = G
	goto n
e:
	g = 0
	goto a
h:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 154, aE, 1)
	a = m.M
	b = m.StepsLeft
	g = aE
	goto a
o:
	if h != 0 {
		goto h
	}
	aJ = m.G0
	i = aJ - 16
	m.G0 = i
	if t&255 == 11 {
		goto x
	}
	m.StepsLeft = b - 1
	aL = Fn2816(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	u = aL
y:
	j = 0
	if u == j {
		e = j
		goto b
	}
	I = 0
	if 0|base.B2i32(l3 == I) == I {
		goto z
	}
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if S != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn3341(m, l0+936, i+15, 2)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		e = j
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	W = aX
C:
	if W&255 != 110 {
		goto D
	}
	w = 0
	m.StepsLeft = b - 1
	aY = Fn2781(m, l0, base.B2i32(l3 != w), l1, 1, w)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto E
	}
	X = w
F:
	e = X
b:
	m.G0 = i + 16
	if e != 0 {
		goto p
	}
	goto e
x:
	m.StepsLeft = b - 1
	aK = Fn2815(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	u = aK
	goto y
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if J != 0 {
		goto G
	}
	N = i + 14
	m.StepsLeft = b - 1
	aN = Fn3341(m, l0+936, N, 1)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		e = j
		goto b
	}
	O = N
H:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(p == 65)|base.B2i32(p == 94) == 0 {
		goto I
	}
J:
	if p != 94 {
		goto K
	}
	aS = 1093
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aS)
	R = 0
	m.StepsLeft = b - 1
	aT = Fn2780(m, l0, R, l1, 1, R)
	a = m.M
	b = m.StepsLeft
	v = aT
L:
	if v == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	e = u
	goto b
G:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = J - K
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = (aM + K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = L
	O = l0 + L<<5 + 624
	goto H
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO + P
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aP - P) & 3
	goto J
M:
	aU = 1095
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aU)
	goto A
K:
	if p != 65 {
		goto M
	}
	aQ = 1094
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aQ)
	Q = 0
	m.StepsLeft = b - 1
	aR = Fn2781(m, l0, Q, l1, 1, Q)
	a = m.M
	b = m.StepsLeft
	v = aR
	goto L
B:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S - T
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = (aV + T) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(V)
	W = V
	goto C
D:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 160, 0)
	a = m.M
	b = m.StepsLeft
	e = j
	goto b
E:
	X = 33
	goto F
q:
	Y = 8
	goto r
s:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if a0 != 1095 {
		goto g
	}
	goto t
u:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z - aa
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = (a1 + aa) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ab
	ad = n + ab<<5
	goto v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ae != 0 {
		goto N
	}
	x = 0
	m.StepsLeft = b - 1
	a5 = Fn3341(m, o, c+14, x)
	a = m.M
	b = m.StepsLeft
	if a5 == x {
		g = x
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	ai = a6
O:
	y = ai & 255
	switch y - 11 {
	case 0, 2:
		goto P
	default:
	}
	C = 0
	m.StepsLeft = b - 1
	bn = Fn2822(m, l0, d, y, C, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bn == C {
		g = C
		goto a
	}
Q:
	if l3 != 0 {
		goto R
	}
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ay != 0 {
		goto T
	}
	aB = c + 15
	m.StepsLeft = b - 1
	bq = Fn3341(m, o, aB, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto e
	}
	aC = aB
U:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if br == 3 {
		goto f
	}
	goto w
N:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae - af
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (a4 + af) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+ag<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ah)
	ai = ah
	goto O
P:
	if h != 0 {
		goto h
	}
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	if y == 11 {
		goto V
	}
	m.StepsLeft = b - 1
	a9 = Fn2816(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	z = a9
W:
	l = 0
	if z == l {
		f = l
		goto c
	}
	aj = 0
	if 1|base.B2i32(l3 == aj) == aj {
		goto X
	}
Y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if as != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bk = Fn3341(m, l0+936, k+15, 2)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		f = l
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	aw = bl
aa:
	if aw&255 != 110 {
		goto ab
	}
	B = 0
	m.StepsLeft = b - 1
	bm = Fn2781(m, l0, base.B2i32(l3 != B), l1, 1, B)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto ac
	}
	ax = B
ad:
	f = ax
c:
	m.G0 = k + 16
	if f != 0 {
		goto Q
	}
	g = 0
	goto a
V:
	m.StepsLeft = b - 1
	a8 = Fn2815(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	z = a8
	goto W
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ak != 0 {
		goto ae
	}
	an = k + 14
	m.StepsLeft = b - 1
	bb = Fn3341(m, l0+936, an, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		f = l
		goto c
	}
	ao = an
af:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if base.B2i32(q == 65)|base.B2i32(q == 94) == 0 {
		goto ag
	}
ah:
	if q != 94 {
		goto ai
	}
	bg = 1093
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bg)
	ar = 0
	m.StepsLeft = b - 1
	bh = Fn2780(m, l0, ar, l1, 1, ar)
	a = m.M
	b = m.StepsLeft
	A = bh
aj:
	if A == 0 {
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	f = z
	goto c
ae:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak - al
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	am = (ba + al) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = am
	ao = l0 + am<<5 + 624
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bc + ap
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bd - ap) & 3
	goto ah
ak:
	bi = 1095
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bi)
	goto Y
ai:
	if q != 65 {
		goto ak
	}
	be = 1094
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(be)
	aq = 0
	m.StepsLeft = b - 1
	bf = Fn2781(m, l0, aq, l1, 1, aq)
	a = m.M
	b = m.StepsLeft
	A = bf
	goto aj
Z:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = as - at
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	au = (bj + at) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(av)
	aw = av
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 160, 0)
	a = m.M
	b = m.StepsLeft
	f = l
	goto c
ac:
	ax = 33
	goto ad
R:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if bo != 1095 {
		goto g
	}
	goto S
T:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - az
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bp + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aC = n + aA<<5
	goto U
}
func Fn2841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, c, ao, J, x, ap, K, y, aq, ar, d, L, N, O, P int32
	var as, at, au, z, av, A, aw, ax, ay, az, aA, n, aB, aC, aD, aE int32
	var aF, o, aG, Q, p, B, R, S, aH, T, U, aI, aJ, V, k, i int32
	var e, aK, aL, W, l, X, aM, Y, aN, aO, C, Z, aa, ab, ac, ad int32
	var aP, aQ, ae, af, q, ag, ah, ai, aR, aS, aT, D, aj, r, s, aU int32
	var aV, ak, aW, E, al, aX, aY, aZ, t, a0, a1, u, F, G, H, a2 int32
	var a3, I, a4, a5, g, a6, a7, a8, a9, h, am, v, ba, bb, bc, an int32
	var w, bd, be, bf, bg, bh, bi, bj int32
	var bk int64
	f = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = *(*int32)(unsafe.Add(a, uint32(l0+ao<<5+628)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 16
	ap = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j + -20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(K)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j + -52
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	O = N + K
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == f {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if z == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	o = *(*int32)(unsafe.Add(a, uint32(aF+z<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = z - 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+392)))
	if aG == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
b:
	base.MemoryFill(m, o, int32(0), int32(393))
	p = o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	if p == 0 {
		h = f
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn2833(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		h = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aI = Fn3351(m, l0+948, j+-8, 2)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		h = f
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	V = aJ
l:
	if V != 14 {
		goto m
	}
	al = j + -52
	m.StepsLeft = b - 1
	aX = Fn2617(m, l0, al)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		h = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn2678(m, j+-8, l0, al)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if aY == 0 {
		h = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(a0) <= 27 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = (0-F)&7 + F
	H = G + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(a2) < uint32(H))|base.B2i32(uint32(H) < uint32(F)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	if G != 0 {
		g = G
		goto e
	}
d:
	m.StepsLeft = b - 1
	a3 = Fn2611(m, t, 28)
	a = m.M
	b = m.StepsLeft
	I = a3
o:
	if I != 0 {
		g = I
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+73)) = uint8(a5)
	h = 0
a:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am != 0 {
		goto p
	}
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an != 0 {
		goto r
	}
s:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = c - -64
	m.StepsLeft = b
	return h
i:
	as = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, as, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	h = f
	goto a
j:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aw) < uint32(A) {
		goto t
	}
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(ay) < uint32(A) {
		goto v
	}
w:
	m.StepsLeft = b - 1
	n = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		base.MemoryFill(m, n, int32(0), int32(400))
		aB = *(*int32)(unsafe.Add(a, uint32(d)))
		aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(aB+aC<<2))) = n
		aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD + 1
		p = n
		goto c
	}
f:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+73)) = uint8(aE)
	p = 0
	goto c
t:
	m.StepsLeft = b - 1
	ax = Fn2953(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto f
	}
	goto u
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	aA = Fn2953(m, d+140, A-az)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto f
	}
	goto w
k:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = R - S
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (aH + S) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+T<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(U)
	V = U
	goto l
m:
	k = m.G0
	i = k + -64
	m.G0 = i
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	W = e + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	m.StepsLeft = b - 1
	l = Fn3273(m, l0+88, J)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(X) <= uint32(l) {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	Y = aM + l
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	C = J - aO
	if l != 0 {
		goto z
	}
	ac = 1073741823
	if uint32(C-ac) < 3221225472 {
		q = ac
		goto g
	}
	ad = 1073741823
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	ae = aQ + C
	if uint32(ad) <= uint32(ae) {
		goto A
	}
	af = ae
B:
	q = af
g:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = q
	ag = k + -11
	ah = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, ag, ah, k+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	ai = k + -22
	m.StepsLeft = b - 1
	Fn2728(m, ai, ah, k+-48)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	m.StepsLeft = b - 1
	aT = Fn1116(m, e, aS, aR, Y, q, 192, i)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 0 {
		goto D
	}
	E = D
E:
	if E != W {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = i - -64
	h = f
	goto a
y:
	m.StepsLeft = b - 1
	Fn10874(m, l, X)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+73)) = uint8(aL)
	goto h
z:
	Z = 1073741823
	aa = C + 1
	if uint32(Z) <= uint32(aa) {
		goto H
	}
	ab = aa
I:
	q = ab
	goto g
H:
	ab = Z
	goto I
A:
	af = ad
	goto B
C:
	m.StepsLeft = b - 1
	Fn2729(m, l0, e, 203)
	a = m.M
	b = m.StepsLeft
	goto h
D:
	r = D
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if s != 0 {
		goto K
	}
L:
	ak = r + 4
	if uint32(ak) < uint32(D+aj<<2) {
		r = ak
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aW
	goto E
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if aU&1 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto N
F:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto G
e:
	a6 = 1077
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	a8 = a7 & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a8)
	bk = *(*int64)(unsafe.Add(a, uint32(B)+4))
	a9 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bk
	h = g
	goto a
n:
	m.StepsLeft = b - 1
	a1 = Fn2612(m, t, 28)
	a = m.M
	b = m.StepsLeft
	I = a1
	goto o
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+700))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+704))
	*(*int32)(unsafe.Add(a, uint32(ba+bb<<2))) = am
	bc = *(*int32)(unsafe.Add(a, uint32(v)+704))
	*(*int32)(unsafe.Add(a, uint32(v)+704)) = bc + 1
	goto q
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+140))
	be = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(bd+be<<2))) = an
	bf = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(w)+144)) = bf + 1
	goto s
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, h, J, K, f, g, n, v, w, L, x, y, N, z, i, O int32
	var A, P, Q, o, R, S, p, T, q, U, B, C, V, D, E, W int32
	var X, F, j, e, Y, Z, G, H, aa, ab, ac, ad, ae, k, af, ag int32
	var l, r, s, t, ah, ai, u, aj, ak, c, al, am, an, d int32
	var ao, ap int64
	I = m.G0
	h = I - 16
	m.G0 = h
	if l2 == 11 {
		goto f
	}
	m.StepsLeft = b - 1
	K = Fn2884(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	f = K
g:
	g = 0
	if f == g {
		d = g
		goto a
	}
	n = 0
	if base.B2i32(l3 == n)|base.B2i32(l5 == n) == n {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if B != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn3351(m, l0+948, h+15, 2)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	F = X
k:
	if F&255 != 110 {
		goto l
	}
	j = 0
	m.StepsLeft = b - 1
	e = Fn2839(m, l0, base.B2i32(l5 != j), l4, 1, j, j)
	a = m.M
	b = m.StepsLeft
	if e == j {
		d = g
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if Y != 1030 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if Z&1 != 0 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if G != 1099 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac != 0 {
		goto b
	}
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ae = ad | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ae)
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	af = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(af) <= 23 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = (0-r)&7 + r
	t = s + 24
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ah) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	if s != 0 {
		c = s
		goto e
	}
d:
	m.StepsLeft = b - 1
	ai = Fn2611(m, k, 24)
	a = m.M
	b = m.StepsLeft
	u = ai
o:
	if u != 0 {
		c = u
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+73)) = uint8(ak)
	d = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b - 1
	J = Fn2883(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	f = J
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto p
	}
	y = h + 14
	m.StepsLeft = b - 1
	N = Fn3351(m, l0+948, y, 1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		d = g
		goto a
	}
	z = y
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(i == 65)|base.B2i32(i == 94) == 0 {
		goto r
	}
s:
	if i != 94 {
		goto t
	}
	S = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(S)
	p = 0
	m.StepsLeft = b - 1
	T = Fn2838(m, l0, p, l4, 1, p, p)
	a = m.M
	b = m.StepsLeft
	q = T
u:
	if q == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	d = f
	goto a
p:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - w
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = (L + w) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = x
	z = l0 + x<<5 + 624
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O + A
	P = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (P - A) & 3
	goto s
v:
	U = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(U)
	goto i
t:
	if i != 65 {
		goto v
	}
	Q = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(Q)
	o = 0
	m.StepsLeft = b - 1
	R = Fn2839(m, l0, o, l4, 1, o, o)
	a = m.M
	b = m.StepsLeft
	q = R
	goto u
j:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = B - C
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	D = (V + C) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(E)
	F = E
	goto k
l:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 160, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
m:
	if G != 1047 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+69)))
	if aa&24 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ab == 0 {
		goto c
	}
	goto b
e:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	al = 1148
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	an = am & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ao | ap<<32
	d = c
	goto a
n:
	m.StepsLeft = b - 1
	ag = Fn2612(m, k, 24)
	a = m.M
	b = m.StepsLeft
	u = ag
	goto o
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aF, c, d, h, n, o, D, E, aG, F, G, s, aH, aI, t int32
	var H, aJ, i, aK, aL, u, j, I, J, K, aM, L, N, aN, O, p int32
	var aO, P, aP, aQ, Q, aR, aS, R, aT, v, aU, S, T, aV, U, V int32
	var aW, aX, W, w, aY, X, e, aZ, Y, a0, Z, aa, a1, ab, ac, a2 int32
	var ad, a3, ae, af, a4, ag, ah, x, a5, a6, ai, y, a7, k, a8, a9 int32
	var z, l, aj, ak, al, ba, am, an, bb, ao, q, bc, ap, bd, be, aq int32
	var bf, bg, ar, bh, A, bi, as, at, bj, au, av, bk, bl, aw, B, bm int32
	var ax, f, C, bn, bo, ay, az, bp, aA, aB, bq, aC, br, bs, aD, bt int32
	var aE, g int32
	r = 0
	aF = m.G0
	c = aF - 16
	m.G0 = c
	switch l2 - 1057 {
	case 0:
		d = 3
		h = r
		goto d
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
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604369
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = l0 + 624
	o = l0 + 936
	D = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if D != 0 {
		goto m
	}
	s = 0
	m.StepsLeft = b - 1
	aH = Fn3359(m, o, c+14, s)
	a = m.M
	b = m.StepsLeft
	if aH == s {
		g = s
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	t = aI
n:
	H = t & 255
	switch H - 11 {
	case 0, 2:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	aZ = Fn2942(m, l0, d, H, 1, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto e
	}
p:
	if l2 == 1057 {
		goto q
	}
	Y = 9
r:
	if l3 != 0 {
		goto s
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Z != 0 {
		goto u
	}
	ac = c + 15
	m.StepsLeft = b - 1
	a2 = Fn3359(m, o, ac, 1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto e
	}
	ad = ac
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a3 == 3 {
		goto f
	}
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bs + aD
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bt - aD) & 3
g:
	g = Y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
i:
	d = 5
	h = r
	goto d
k:
	d = 7
	h = 1
	goto d
j:
	d = 6
	h = 1
	goto d
l:
	d = 4
	h = r
	goto d
m:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = D - E
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	F = (aG + E) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n+F<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(G)
	t = G
	goto n
e:
	g = 0
	goto a
h:
	aE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 154, aE, 1)
	a = m.M
	b = m.StepsLeft
	g = aE
	goto a
o:
	if h != 0 {
		goto h
	}
	aJ = m.G0
	i = aJ - 16
	m.G0 = i
	if t&255 == 11 {
		goto x
	}
	m.StepsLeft = b - 1
	aL = Fn2939(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	u = aL
y:
	j = 0
	if u == j {
		e = j
		goto b
	}
	I = 0
	if 0|base.B2i32(l3 == I) == I {
		goto z
	}
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if S != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn3359(m, l0+936, i+15, 2)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		e = j
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	W = aX
C:
	if W&255 != 110 {
		goto D
	}
	w = 0
	m.StepsLeft = b - 1
	aY = Fn2907(m, l0, base.B2i32(l3 != w), l1, 1, w)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto E
	}
	X = w
F:
	e = X
b:
	m.G0 = i + 16
	if e != 0 {
		goto p
	}
	goto e
x:
	m.StepsLeft = b - 1
	aK = Fn2938(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	u = aK
	goto y
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if J != 0 {
		goto G
	}
	N = i + 14
	m.StepsLeft = b - 1
	aN = Fn3359(m, l0+936, N, 1)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		e = j
		goto b
	}
	O = N
H:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(p == 65)|base.B2i32(p == 94) == 0 {
		goto I
	}
J:
	if p != 94 {
		goto K
	}
	aS = 1093
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aS)
	R = 0
	m.StepsLeft = b - 1
	aT = Fn2906(m, l0, R, l1, 1, R)
	a = m.M
	b = m.StepsLeft
	v = aT
L:
	if v == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	e = u
	goto b
G:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = J - K
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = (aM + K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = L
	O = l0 + L<<5 + 624
	goto H
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO + P
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aP - P) & 3
	goto J
M:
	aU = 1095
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aU)
	goto A
K:
	if p != 65 {
		goto M
	}
	aQ = 1094
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aQ)
	Q = 0
	m.StepsLeft = b - 1
	aR = Fn2907(m, l0, Q, l1, 1, Q)
	a = m.M
	b = m.StepsLeft
	v = aR
	goto L
B:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S - T
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = (aV + T) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(V)
	W = V
	goto C
D:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 160, 0)
	a = m.M
	b = m.StepsLeft
	e = j
	goto b
E:
	X = 33
	goto F
q:
	Y = 8
	goto r
s:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if a0 != 1095 {
		goto g
	}
	goto t
u:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z - aa
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = (a1 + aa) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ab
	ad = n + ab<<5
	goto v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ae != 0 {
		goto N
	}
	x = 0
	m.StepsLeft = b - 1
	a5 = Fn3359(m, o, c+14, x)
	a = m.M
	b = m.StepsLeft
	if a5 == x {
		g = x
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	ai = a6
O:
	y = ai & 255
	switch y - 11 {
	case 0, 2:
		goto P
	default:
	}
	C = 0
	m.StepsLeft = b - 1
	bn = Fn2942(m, l0, d, y, C, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bn == C {
		g = C
		goto a
	}
Q:
	if l3 != 0 {
		goto R
	}
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ay != 0 {
		goto T
	}
	aB = c + 15
	m.StepsLeft = b - 1
	bq = Fn3359(m, o, aB, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto e
	}
	aC = aB
U:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if br == 3 {
		goto f
	}
	goto w
N:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae - af
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (a4 + af) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+ag<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ah)
	ai = ah
	goto O
P:
	if h != 0 {
		goto h
	}
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	if y == 11 {
		goto V
	}
	m.StepsLeft = b - 1
	a9 = Fn2939(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	z = a9
W:
	l = 0
	if z == l {
		f = l
		goto c
	}
	aj = 0
	if 1|base.B2i32(l3 == aj) == aj {
		goto X
	}
Y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if as != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bk = Fn3359(m, l0+936, k+15, 2)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		f = l
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	aw = bl
aa:
	if aw&255 != 110 {
		goto ab
	}
	B = 0
	m.StepsLeft = b - 1
	bm = Fn2907(m, l0, base.B2i32(l3 != B), l1, 1, B)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto ac
	}
	ax = B
ad:
	f = ax
c:
	m.G0 = k + 16
	if f != 0 {
		goto Q
	}
	g = 0
	goto a
V:
	m.StepsLeft = b - 1
	a8 = Fn2938(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	z = a8
	goto W
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ak != 0 {
		goto ae
	}
	an = k + 14
	m.StepsLeft = b - 1
	bb = Fn3359(m, l0+936, an, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		f = l
		goto c
	}
	ao = an
af:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if base.B2i32(q == 65)|base.B2i32(q == 94) == 0 {
		goto ag
	}
ah:
	if q != 94 {
		goto ai
	}
	bg = 1093
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bg)
	ar = 0
	m.StepsLeft = b - 1
	bh = Fn2906(m, l0, ar, l1, 1, ar)
	a = m.M
	b = m.StepsLeft
	A = bh
aj:
	if A == 0 {
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	f = z
	goto c
ae:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak - al
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	am = (ba + al) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = am
	ao = l0 + am<<5 + 624
	goto af
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bc + ap
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bd - ap) & 3
	goto ah
ak:
	bi = 1095
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bi)
	goto Y
ai:
	if q != 65 {
		goto ak
	}
	be = 1094
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(be)
	aq = 0
	m.StepsLeft = b - 1
	bf = Fn2907(m, l0, aq, l1, 1, aq)
	a = m.M
	b = m.StepsLeft
	A = bf
	goto aj
Z:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = as - at
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	au = (bj + at) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+au<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(av)
	aw = av
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 160, 0)
	a = m.M
	b = m.StepsLeft
	f = l
	goto c
ac:
	ax = 33
	goto ad
R:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if bo != 1095 {
		goto g
	}
	goto S
T:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - az
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bp + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aC = n + aA<<5
	goto U
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, aU, c, b, aV, W, X, f, Y, g, Z, p, aa, q, ab, ac int32
	var r, aW, aX, ad, s, t, ae, u, af, ag, ah, aY, e, v, w, x int32
	var y, ai, aj, z, aZ, ak, al, am, h, a0, an, A, a1, a2, ao, ap int32
	var a3, aq, a4, ar, B, C, as, D, at, au, a5, av, aw, a6, ax, i int32
	var ay, az, aA, aB, j, E, aC, F, G, aD, aE, H, aF, aG, aH, I int32
	var aI, J, K, L, a7, aJ, aK, N, aL, a8, aM, aN, a9, ba, aO, aP int32
	var bb, bc, O, P, aQ, bd, aR, Q, R, S, T, be, bf, bg, bh, aS int32
	var aT, bi, bj, bk, U, V, bl, bm, k, l, bn, bo, bp, n int64
	o = 0
	aU = m.G0
	c = aU - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if aV != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = al << 4
	if al != 0 {
		goto k
	}
l:
	A = am | 8
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	if A == 392 {
		goto n
	}
	aP = A + b
	*(*int32)(unsafe.Add(a, uint32(aP))) = l2
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bp
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if bb == 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 48
	m.StepsLeft = d
	return aS
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+73)) = uint8(bh)
	aS = 0
	goto f
b:
	aS = 1
	goto f
c:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if be == T {
		goto e
	}
	m.StepsLeft = d - 1
	bf = Fn3098(m, b, c+16, c+40, l3)
	a = m.M
	d = m.StepsLeft
	if bf == 0 {
		goto a
	}
	goto b
d:
	O = base.I32_wrap_i64(int64(uint64(n) >> 32))
	P = base.I32_wrap_i64(n)
	if P == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1 < uint32(bd) {
		goto q
	}
	aR = 0
r:
	Q = O
	R = P
	S = aR
	goto c
j:
	W = -2
	X = l2 * -1640531527
	if uint32(X) <= 1 {
		goto s
	}
	f = X & W
t:
	Y = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == Y {
		Q = o
		R = o
		S = Y
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	Z = base.I32_wrap_i64(aT) & 255
	p = int32(uint32(f) >> (uint(Z) % 32))
	aa = 2
	q = g + p<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	ab = 32 - Z
	ac = g + int32(1)<<(uint(ab)%32)<<(uint(aa)%32) + p<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto u
	}
	if r&-2 != f {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l2 != aW {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = bj
	goto d
s:
	f = W
	goto t
u:
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = bi
	goto d
g:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aX)
	ad = -1
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	s = g
	t = 1
	ae = p
	u = r
	af = q
	ag = o
	U = aT
	V = bk
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ah = c + 40
	if ag != 0 {
		e = s
		v = ah
		k = U
		l = V
		w = 1
		goto h
	}
	if u == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = u | 1
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aY
	v = c + 8
	k = bm
	l = V
	w = 0
h:
	x = (t + ae) & int32(int64(ad<<(uint(ab)%32))^int64(ad))
	y = e + x<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if e != 0 {
		goto x
	}
	ai = 0
y:
	aj = e + ai<<2 + x<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto z
	}
	ak = v
A:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	bn = *(*int64)(unsafe.Add(a, uint32(ak)))
	n = bn
	goto d
w:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = s
	v = ah
	k = U
	l = bl
	w = 1
	goto h
x:
	ai = int32(1) << (uint(32-base.I32_wrap_i64(k)&255) % 32)
	goto y
i:
	s = e
	t = t + 1
	ae = x
	u = z
	af = y
	ag = w
	U = k
	V = l
	goto v
z:
	if z&-2 != f {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if l2 != aZ {
		goto i
	}
	ak = c + 8
	goto A
B:
	A = h + 8
	goto m
k:
	h = 0
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+(b+8))))
	if l2 == a0 {
		goto B
	}
	an = h + 16
	if am != an {
		h = an
		goto C
	}
	goto l
n:
	m.StepsLeft = d - 1
	a1 = Fn2773(m, b)
	a = m.M
	d = m.StepsLeft
	if a1 == 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if a2 == 0 {
		goto e
	}
	ao = c + 40
	ap = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = 32 - ar
	C = int32(1) << (uint(B) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as != 0 {
		goto D
	}
	D = ap
E:
	if uint32(int32(uint32(D*3)>>2)) <= uint32(aq+a4) {
		goto F
	}
	ax = ar
	i = as
	ay = B
	az = C
G:
	aA = -2
	aB = a3 * -1640531527
	if uint32(aB) <= 1 {
		goto H
	}
	j = aB & aA
I:
	E = int32(uint32(j) >> (uint(ax) % 32))
	aC = 2
	F = i + E<<(uint(aC)%32)
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) < uint32(aC) {
		goto J
	}
	aE = -1
	H = 1
	aF = E
	aG = F
	aH = G
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH | I
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = (H + aF) & int32(int64(aE<<(uint(ay)%32))^int64(aE))
	K = aI + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(I) < uint32(L) {
		H = H + I
		aF = J
		aG = K
		aH = L
		goto K
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = K
	aK = L
	N = aI + int32(1)<<(uint(32-a7)%32)<<2 + J<<4
L:
	aL = 1
	if aK == aL {
		goto M
	}
	aN = j
N:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aN
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bo
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 1
	aO = aL
O:
	if aO != 0 {
		goto b
	}
	goto a
D:
	D = C
	goto E
F:
	at = 2
	if uint32(aq) < uint32(int32(uint32(D)>>(uint(at)%32))) {
		goto P
	}
	au = C
Q:
	m.StepsLeft = d - 1
	a5 = Fn2954(m, b, au)
	a = m.M
	d = m.StepsLeft
	if a5 == 2 {
		aO = ap
		goto O
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aw = 32 - av
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = av
	i = a6
	ay = aw
	az = int32(1) << (uint(aw) % 32)
	goto G
P:
	au = at << (uint(B) % 32)
	goto Q
H:
	j = aA
	goto I
J:
	if i != 0 {
		goto R
	}
	aD = 0
S:
	aJ = F
	aK = G
	N = i + aD<<2 + E<<4
	goto L
R:
	aD = az
	goto S
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8 - aM
	aN = j | aM
	goto N
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 1
	goto b
p:
	aQ = 0
	Q = O
	R = aQ
	S = aQ
	goto c
q:
	aR = P
	goto r
}
func Fn3113(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, T, U, x, y, g, d, z, A, f, n, B, C, D, E, o int32
	var F, h, V, W, i, p, q, r, X, Y, s, Z, aa, b, ab, ac int32
	var G, H, ad, ae, I, J, af, ag, ah, ai, aj, t, K, ak, e, L int32
	var al, am, an, ao, ap, N, aq, ar, as, at, au, av, j, aw, u, O int32
	var ax, P, k, Q, v float64
	var l, R, ay, az, S int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if T != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch z - 1034 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 8, 9:
		goto k
	}
a:
	u = 1
b:
	O = u
l:
	m.StepsLeft = c
	return O
g:
	m.StepsLeft = c - 1
	U = Fn3105(m, l0, w+16)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		O = 0
		goto l
	}
	goto h
m:
	av = m.G0
	j = av - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	m.StepsLeft = c - 1
	aw = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(K) <= uint32(t) {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	e = ak + t<<4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if L != 1008 {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if am == 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	if S == int64(-9223372036854775807-1) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0 - S
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	N = an&-2 | ap&1
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(N)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	as = ar&2 | N&253
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if A == 1120 {
		goto p
	}
	if A == 1008 {
		goto q
	}
	Q = k
r:
	v = Q
d:
	h = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(V) <= 31 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = (0-p)&7 + p
	r = q + 32
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(X) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	if q != 0 {
		b = q
		goto f
	}
e:
	m.StepsLeft = c - 1
	Y = Fn2611(m, h, 32)
	a = m.M
	c = m.StepsLeft
	s = Y
t:
	if s != 0 {
		b = s
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(aa)
	u = 0
	goto b
k:
	if z == 1042 {
		goto u
	}
	P = float64(0)
v:
	k = P
	goto c
i:
	ax = *(*float64)(unsafe.Add(a, uint32(d)+16))
	k = ax
	goto c
u:
	P = float64(1)
	goto v
p:
	l = base.I64_reinterpret_f64(k)
	f = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		v = float64(-1)
		goto d
	}
	n = (f - 1023) & 65535
	B = 52
	if 1076 <= uint32(f) {
		goto w
	}
	R = int64(uint64(l) >> (uint(base.I64_extend_i32_u(B-n)) % 64))
x:
	C = base.I32_wrap_i64(R)
	D = 1
	E = D << (uint(n) % 32)
	if uint32(f) < 1055 {
		goto y
	}
	o = C
z:
	if l < 0 {
		goto A
	}
	F = o
B:
	v = base.F64_convert_i32_s(F ^ -1)
	goto d
w:
	R = l << (uint(base.I64_extend_i32_u(n-B)) % 64)
	goto x
y:
	o = int32(int64(C&(E-D)) + int64(E))
	goto z
A:
	F = 0 - o
	goto B
q:
	Q = base.F64_neg(k)
	goto r
f:
	ab = 1034
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	G = ac & -8
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	ay = *(*int64)(unsafe.Add(a, uint32(g)+4))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ay
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	I = 1
	J = ae&I | G
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(J)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	ah = ag&2 | J
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	u = I
	goto b
s:
	m.StepsLeft = c - 1
	W = Fn2612(m, h, 32)
	a = m.M
	c = m.StepsLeft
	s = W
	goto t
n:
	if L != 1120 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al == 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = az ^ -1
	goto o
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ap uint32
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, q, aq, b, ar, K, r, as, L, N, O, s, P, t, i, f int32
	var at, Q, au, av, R, S, T, U, V, u, c, d, aw, v, w, ax int32
	var ay, W, X, Y, Z, az, aa, ab, aA, ac, x, y, z, j, k, g int32
	var ad, aB, A, B, C, aC, ae, aD, af, ag, ah, ai, aE, aj, D, E int32
	var F, l, n, h, ak, aF, G, H, I, aG, al, aH, am, an, ao, J int32
	var aI, o, aJ int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q != 0 {
		goto c
	}
	b = p
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if ar != 1 {
		J = p
		goto b
	}
	K = 15
	if uint32(l2) <= uint32(K) {
		goto e
	}
	r = l2
f:
	if 32 <= uint32(l2) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if as&(int32(-1)<<(uint(r)%32))&131070 == 0 {
		J = p
		goto b
	}
	if b == q {
		goto h
	}
i:
	O = b + 200
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = -2
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(s&P)+12)) = t | s&i
	*(*int32)(unsafe.Add(a, uint32(t&P)+16)) = s | t&i
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+152)), uint32(i))
	f = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+20)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+24)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+28)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+32)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+36)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+40)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+44)), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+48)), uint32(f))
	at = 192
	Q = b + at
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+192))))
	if au&i == f {
		goto j
	}
	V = f
k:
	u = V
l:
	ap++
	if ap&2047 == 0 {
		base.SpinRelax()
	}
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c = u<<14 + b
	d = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+4)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+8)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+12)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+16)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+20)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+24)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+28)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+32)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+36)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+40)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+44)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+48)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+52)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+56)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+60)), uint32(d))
	aw = 64
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+64)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+68)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+72)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+76)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+80)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+84)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+88)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+92)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+96)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+100)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+104)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+108)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+112)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+116)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+120)), uint32(d))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+124)), uint32(d))
	v = u + 1
	if v == aw {
		goto a
	}
	w = int32(uint32(v) >> 5)
	ax = 0
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+w<<2)))))
	W = ay & (int32(-1) << (uint(v) % 32))
	if W == ax {
		goto m
	}
	Y = W
	Z = w
n:
	u = base.I32_ctz(Y) | Z<<5
	goto l
c:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b = aq & -2
	goto d
g:
	aI = m.G0
	o = aI - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(uint32(r) >> 5)
	m.StepsLeft = e - 1
	aJ = Fn10873(m, 8584077, o)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aJ
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = e
	return J
e:
	r = K
	goto f
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L&1 != 0 {
		goto o
	}
	N = L & -2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = N
	goto i
o:
	N = 0
	goto p
q:
	if l1 != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ah == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = -2
	D = aE & aj
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(E&aj)+16)) = E&1 | b
t:
	F = 0
	l = O
	n = l0 + 96
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h != 0 {
		goto v
	}
w:
	am = 4
	an = F + 1
	if an != 17 {
		F = an
		l = l + am
		n = n + am
		goto u
	}
x:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	J = 1
	goto b
a:
	goto q
j:
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	R = av & -2
	if R != 0 {
		goto y
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+196))))
	if S == 0 {
		goto a
	}
	T = S
	U = 32
z:
	V = U | base.I32_ctz(T)
	goto k
y:
	T = R
	U = 0
	goto z
m:
	if w == 1 {
		goto a
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)+196))))
	if X == 0 {
		goto a
	}
	Y = X
	Z = 1
	goto n
r:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+157)) = uint8(az)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = -2
	x = aA & ac
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(y&ac)+16)) = y&1 | b
B:
	z = 0
	j = O
	k = l0 + 24
C:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g != 0 {
		goto D
	}
E:
	af = 4
	ag = z + 1
	if ag != 17 {
		z = ag
		j = j + af
		k = k + af
		goto C
	}
	goto x
A:
	ab = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	goto B
D:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	A = -2
	B = aB & A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	ae = aC & A
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(C&A)+4)) = C&1 | ae
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = int32(int64(aD) | int64(int32(1)<<(uint(z)%32)))
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	goto G
s:
	ai = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	goto t
v:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	G = -2
	H = aF & G
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	al = aG & G
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	*(*int32)(unsafe.Add(a, uint32(I&G)+4)) = I&1 | al
I:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = int32(int64(aH) | int64(int32(1)<<(uint(F)%32)))
	goto w
H:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	goto I
}
func Fn3549(m *base.Module, l0 int32, l1 int32) {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, e, f, j, c, l, W, n, o, X, Y, p, q, g, r, s int32
	var Z, t, u, aa, ab, h, ac, ad, v, w, ae, af, x, y, z, A int32
	var ag, ah, B, C, D, ai, E, aj, F, G, H, ak, i, k, al, am int32
	var an, ao, ap, aq, ar, I, J, as, K, at, d, au, L, N, O, P int32
	var av, aw, Q, R, S, ax, T, ay int32
	_, _, _, _, _, _, _, _ = Y, ab, ah, aj, ao, ar, aw, ay
	V = m.G0
	e = V - 16
	m.G0 = e
	f = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+j)))
	if c == 2 {
		goto a
	}
	switch c & 7 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
a:
	I = j + 4
	if I != 36 {
		j = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J&32 != 0 {
		goto j
	}
	if J&8 != 0 {
		goto k
	}
	K = 76
l:
	at = *(*int32)(unsafe.Add(a, uint32(f+K)+4))
	d = at & -8
m:
	if d == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	L = int32(uint32(d) >> 3)
	N = int32(1) << (uint(L) % 32)
	O = d&-1048576 | 64
	P = O + int32(uint32(d)>>6)&16380 - 256
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if N&av != 0 {
		goto b
	}
	if au == 2 {
		goto n
	}
	Q = 1
	R = L&131071 + Q
	S = O + int32(uint32(R)>>3)&32764 - 256
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	T = Q << (uint(R) % 32)
	if ax&T != 0 {
		goto b
	}
	ay = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T)))
	f = d
	goto c
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return
i:
	h = c & -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ac != ad {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ae != 1 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if int32(1)<<(uint(af)%32)&140 == 0 {
		goto a
	}
d:
	x = int32(uint32(c) >> 3)
	y = int32(1) << (uint(x) % 32)
	z = h - -64
	A = z + int32(uint32(c)>>6)&16380 - 256
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if y&ag != 0 {
		goto a
	}
	if v == 2 {
		goto p
	}
	B = 1
	C = x&131071 + B
	D = z + int32(uint32(C)>>3)&32764 - 256
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	E = B << (uint(C) % 32)
	if ai&E != 0 {
		goto a
	}
	aj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E)))
q:
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(h)+32))
	H = 0
	if c == F {
		i = H
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 0 {
		i = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G
	i = l0
e:
	k = *(*int32)(unsafe.Add(a, uint32(c^F)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if al != 1 {
		goto r
	}
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+8, 8470205)
	a = m.M
	b = m.StepsLeft
f:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = 0
	goto a
h:
	l = c & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if W != 0 {
		goto a
	}
	n = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	o = l + int32(uint32(c)>>6)&16380 - 192
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if n&X != 0 {
		goto a
	}
	Y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16 == 0 {
		m.StepsLeft = b - 1
		Fn3545(m, l0, c)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	if p&32 == 0 {
		goto a
	}
	q = c
s:
	U++
	if U&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r&16 == 0 {
		goto a
	}
	s = g & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z != 0 {
		goto a
	}
	t = int32(1) << (uint(int32(uint32(g)>>3)) % 32)
	u = s + int32(uint32(g)>>6)&16380 - 192
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if t&aa != 0 {
		goto a
	}
	ab = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(t)))
	if r&32 != 0 {
		q = g
		goto s
	}
	goto a
p:
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(y)))
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+28))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, 8479317)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	goto o
j:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d = as
	goto m
k:
	K = 52
	goto l
n:
	aw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(N)))
	f = d
	goto c
}
func Fn3558(m *base.Module, l0 int32, l1 int32) {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, n, c, A, as, B, o, at, au, av, aw, C, D, h, E int32
	var F, ax, G, p, ay, az, aA, aB, q, aC, aD, H, I, aE, aF, J int32
	var K, L, r, aG, aH, aI, aJ, N, O, s, aK, P, aL, aM, aN, Q int32
	var aO, t, R, e, S, T, aP, U, aQ, V, W, j, k, X, Y, aR int32
	var aS, Z, aT, aa, aU, u, l, ab, ac, i, v, ad, ae, af, aV, w int32
	var aW, x, ag, aX, ah, aY, aZ, ai, aj, a0, ak, a1, f, a2, al, am int32
	var an, y, a3, a4, a5, a6, ao, ap, z, a7, aq, a8, a9, ba int32
	_, _, _, _, _, _, _ = au, az, aH, aL, aW, a4, a8
	d = l0 + 36
	g = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g+n)))
	if c == 2 {
		goto a
	}
	switch c & 7 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
a:
	ai = n + 4
	if ai != 36 {
		n = ai
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj&32 != 0 {
		goto i
	}
	if aj&8 != 0 {
		goto j
	}
	ak = 76
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+ak)+4))
	f = a1 & -8
l:
	if f == 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	al = int32(uint32(f) >> 3)
	am = int32(1) << (uint(al) % 32)
	an = f&-1048576 | 64
	y = an + int32(uint32(f)>>6)&16380 - 256
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if am&a3 != 0 {
		goto b
	}
	if a2 == 2 {
		goto m
	}
	ao = 1
	ap = al&131071 + ao
	z = an + int32(uint32(ap)>>3)&32764 - 256
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	aq = ao << (uint(ap) % 32)
	if a7&aq != 0 {
		goto b
	}
	a8 = 0
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	ba = int32(int64(a9) | int64(aq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(ba))
	g = f
	goto d
n:
	m.StepsLeft = b
	return
h:
	q = c & -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC != aD {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if H != 1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aE != 1 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if int32(1)<<(uint(aF)%32)&140 == 0 {
		goto a
	}
e:
	J = int32(uint32(c) >> 3)
	K = int32(1) << (uint(J) % 32)
	L = q - -64
	r = L + int32(uint32(c)>>6)&16380 - 256
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if K&aG != 0 {
		goto a
	}
	if H == 2 {
		goto o
	}
	N = 1
	O = J&131071 + N
	s = L + int32(uint32(O)>>3)&32764 - 256
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	P = N << (uint(O) % 32)
	if aK&P != 0 {
		goto a
	}
	aL = 0
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	aN = int32(int64(aM) | int64(P))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(aN))
p:
	Q = c ^ 4
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aO) < uint32(t+1) {
		goto q
	}
	Z = t
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(aT+Z<<(uint(aa)%32)))) = Q | aa
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aU + 1
	goto a
g:
	A = c & -1048576
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as != 0 {
		goto a
	}
	B = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	o = A + int32(uint32(c)>>6)&16380 - 192
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if B&at != 0 {
		goto a
	}
	au = 0
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	aw = int32(int64(av) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(aw))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&16 == 0 {
		m.StepsLeft = b - 1
		Fn3533(m, l0, c)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	if C&32 == 0 {
		goto a
	}
	D = c
s:
	ar++
	if ar&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E&16 == 0 {
		goto a
	}
	F = h & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	if ax != 0 {
		goto a
	}
	G = int32(1) << (uint(int32(uint32(h)>>3)) % 32)
	p = F + int32(uint32(h)>>6)&16380 - 192
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if G&ay != 0 {
		goto a
	}
	az = 0
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	aB = int32(int64(aA) | int64(G))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(aB))
	if E&32 != 0 {
		D = h
		goto s
	}
	goto a
o:
	aH = 0
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aJ = int32(int64(aI) | int64(K))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aJ))
	goto p
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = l + 5352
	m.StepsLeft = b - 1
	ac = Fn1044(m, ab)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto u
	}
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY+40))) = ac
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = 1
	e = R << (uint(0-base.I32_clz(t)) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == S {
		j = e
		k = R
		goto c
	}
	T = 0
	if 1073741823 < uint32(e) {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn1064(m, aP, e<<2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) < uint32(V) {
		goto x
	}
	W = e
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	j = e
	k = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = j - X
	if Y != 0 {
		goto z
	}
A:
	if k == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = aS
	goto r
v:
	j = S
	k = T
	goto c
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aQ
	k = T
	goto c
x:
	W = V
	goto y
z:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, aR+X<<2, int32(159), Y)
	goto A
B:
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZ+40))) = ah
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = Q & -4096
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if v&2 == 0 {
		goto C
	}
	w = v
D:
	aW = base.B2i32(u == 2)
	if u == 2 {
		goto E
	}
	x = 8
F:
	if w&x == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	ah = Fn1046(m, ab)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto B
	}
	goto a
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+3456))
	ae = v | 2
	if ad != 0 {
		goto I
	}
	af = ae
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+3456)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = aV
	goto D
I:
	af = int32(uint32(ad)>>8)&16777200 | ae&15
	goto J
E:
	x = 4
	goto F
G:
	if u == 2 {
		goto K
	}
	ag = -9
L:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w&ag | x
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+3460)) = uint8(aX)
	goto H
K:
	ag = -5
	goto L
b:
	goto n
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	f = a0
	goto l
j:
	ak = 52
	goto k
m:
	a4 = 0
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	a6 = int32(int64(a5) | int64(am))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(a6))
	g = f
	goto d
}
func Fn3717(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	switch l0 {
	case 0:
		a = 8558707
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 26:
		goto A
	case 27:
		goto B
	case 28:
		goto C
	case 29:
		goto D
	case 30:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 34:
		goto I
	case 35:
		goto J
	case 36:
		goto K
	case 37:
		goto L
	case 38:
		goto M
	case 39:
		goto N
	case 40:
		goto O
	case 41:
		goto P
	case 42:
		goto Q
	case 43:
		goto R
	case 44:
		goto S
	case 45:
		goto T
	case 46:
		goto U
	case 47:
		goto V
	case 48:
		goto W
	case 49:
		goto X
	case 50:
		goto Y
	case 51:
		goto Z
	case 52:
		goto aa
	case 53:
		goto ab
	case 54:
		goto ac
	case 55:
		goto ad
	case 56:
		goto ae
	case 57:
		goto af
	default:
	case 90:
		goto ag
	case 91:
		goto ah
	case 92:
		goto ai
	case 93:
		goto aj
	case 94:
		goto ak
	case 95:
		goto al
	case 96:
		goto am
	case 97:
		goto an
	case 98:
		goto ao
	case 99:
		goto ap
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = 8592603
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return a
b:
	a = 8551017
	goto a
ap:
	return 8554448
ao:
	return 8573525
an:
	return 8573890
am:
	return 8574451
al:
	return 8574536
ak:
	return 8574929
aj:
	return 8575021
ai:
	return 8576659
ah:
	return 8577080
ag:
	return 8578319
af:
	return 8571456
ae:
	return 8547444
ad:
	return 8550595
ac:
	return 8556769
ab:
	return 8554054
aa:
	return 8561813
Z:
	return 8577090
Y:
	return 8572254
X:
	return 8550688
W:
	return 8578329
V:
	return 8572094
U:
	return 8550714
T:
	return 8571628
S:
	return 8547434
R:
	return 8556755
Q:
	return 8554073
P:
	return 8540642
O:
	return 8567414
N:
	return 8576669
M:
	return 8568598
L:
	return 8571387
K:
	return 8571263
J:
	return 8563541
I:
	return 8547418
H:
	return 8547401
G:
	return 8546990
F:
	return 8575031
E:
	return 8551271
D:
	return 8567152
C:
	return 8551299
B:
	return 8551434
A:
	return 8560556
z:
	return 8572075
y:
	return 8572051
x:
	return 8540498
w:
	return 8551476
v:
	return 8551254
u:
	return 8551382
t:
	return 8551458
s:
	return 8551494
r:
	return 8551359
q:
	return 8572006
p:
	return 8571246
o:
	return 8554846
n:
	return 8544895
m:
	return 8551324
l:
	return 8540580
k:
	return 8540594
j:
	return 8545171
i:
	return 8569575
h:
	return 8572085
g:
	return 8551023
f:
	return 8571636
e:
	return 8559442
d:
	return 8569528
c:
	return 8564671
}
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, y, n, z, o, A, B, ac, C, D, e, g, p, h, q, E int32
	var b, f, F, ad, ae, G, H, I, af, ag, r, J, K, s, t, L int32
	var ah, N, ai, aj, ak, al, i, O, P, u, Q, am, R, an, ao, ap int32
	var j, k, l, S, T, U, V, aq, W, v, ar, as, w, X, Y, Z int32
	var aa, ab int32
	var d int64
	_, _, _, _ = aj, ak, ao, ap
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[32]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[33]))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == o&65535 {
		goto c
	}
	C = o
	D = z
d:
	e = l0
	g = C
	p = D
	h = 64
	q = x
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = p & 65535
	b = l0 + E
	f = b & -1048576
	F = f | 64
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(b)>>6)&16380-256)))))
	G = int32(uint32(b) >> 3)
	if int32(uint32(ae)>>(uint(G)%32))&1 == ad {
		goto f
	}
g:
	r = E & 4095
	if r != h&65535 {
		goto h
	}
	K = e
i:
	j = K
	k = r - -64
	l = q + 1
j:
	S = p + n
	T = 65535
	U = S & T
	if base.B2i32(4095 < uint32(U))|base.B2i32(U != g&T) == 0 {
		goto k
	}
	W = g
	v = S
l:
	if v&65535 != 4096 {
		e = j
		g = W
		p = v
		h = k
		q = l
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar & -2
	if k&65535 != 4096 {
		w = j
		X = k
		Y = l
		goto a
	}
	aa = j
	ab = l
m:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	m.StepsLeft = c
	return ab
a:
	Z = 4032
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(X)
	aa = l0 | Z
	ab = Y
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as & -2
	w = l0
	X = 64
	Y = x
	goto a
c:
	A = int32(uint32(o) >> 16)
	B = n + A
	if B&65535 == 4096 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = ac
	D = B
	goto d
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&64 == 0 {
		i = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		i = s
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if L != 0 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah == 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	i = al
b:
	if i&128 != 0 {
		goto t
	}
u:
	d = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	j = e
	k = h
	l = q
	goto j
f:
	H = 1
	I = G&131071 + H
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(ag)>>(uint(I)%32))&H == af {
		goto o
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	J = r + -64
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(J)
	K = J&65535 + l0
	goto i
p:
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai == 5 {
		goto v
	}
w:
	ak = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+48)), base.Ui32(int32(40))))
	goto s
v:
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+56)), base.Ui32(int32(40))))
	goto w
t:
	if i&8 != 0 {
		goto x
	}
	O = 76
y:
	P = b + O
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if u != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto u
x:
	O = 52
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if Q != 0 {
		goto B
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		goto D
	}
E:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an == 5 {
		goto F
	}
G:
	ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+48)), base.Ui32(int32(24))))
	goto E
F:
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+56)), base.Ui32(int32(24))))
	goto G
k:
	V = int32(uint32(g) >> 16)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	W = aq
	v = n + V
	goto l
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, j, aq, k, K, q, ar, as, h, at, au, av, d, z, L, aw int32
	var ax, N, O, ay, az, aA, P, i, aB, A, Q, R, aC, aD, S, aE int32
	var l, g, r, T, aF, U, aG, aH, V, W, X, c, Y, aI, aJ, aK int32
	var aL, Z, aM, aN, aO, aa, aP, aQ, aR, ab, ac, aS, aT, aU, ad, aV int32
	var aW, aX, aY, aZ, a0, a1, n, a2, s, ae, a3, o, a4, t, a5, a6 int32
	var u, B, C, D, a7, a8, E, p, v, w, F, a9, ba, bb, x, af int32
	var y, ag, bc, ah, ai, aj, bd, be, ak, bf, bg, e, al, bh, bi, bj int32
	var bk, bl, G, am, bm, bn, bo, H, bp, bq, I, an, ao, br, bs, f int32
	var J, bt int32
	var bu, bv int64
	_, _, _, _ = aU, aZ, bg, bp
	ap = m.G0
	j = ap - 16
	m.G0 = j
	aq = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	k = aq & -4
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = (K+1)&16777215 | K&-16777216
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if ar != 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1310)))
	if as != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(h)+152))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(l1&1048575|au<<20) <= uint32(at) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if av&-536870912 == 1073741824 {
		goto i
	}
	d = q + 1616
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	L = z + 24
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(L) <= uint32(aw) {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+68))
	P = 0
	i = *(*int32)(unsafe.Add(a, uint32(aA)+80))
	m.StepsLeft = b - 1
	aB = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if aB != 99 {
		l = P
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = A + 8
	R = A + 24
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aC) < uint32(R) {
		l = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(A))) = 3 | d
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = aD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	if S != 200 {
		l = Q
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = d
	l = Q
e:
	if l != 0 {
		c = l
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(q)+516))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if uint32(r) < uint32(T) {
		goto l
	}
	if r == 0 {
		goto m
	}
	U = g + T
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(aH)
n:
	V = g + r
	if V != 0 {
		c = V
		goto a
	}
m:
	W = 0
	m.StepsLeft = b - 1
	X = Fn3394(m, q+208, 31, W)
	a = m.M
	b = m.StepsLeft
	if X == W {
		goto o
	}
	c = X
a:
	Y = c & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI != 0 {
		goto p
	}
q:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bv
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aK + 16
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL + Z
	aM = c | Z
	aN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(aM))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aN)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if 256 <= uint32(aa) {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+81)) = uint8(aR)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(base.B2i32(aQ != ab))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, j+12, 8457397)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad == aV {
		goto f
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ad))
f:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW != 0 {
		goto t
	}
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a0 != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if a1&1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if c == a2 {
		goto b
	}
	s = c & -4096
	ae = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ae == 25952916 {
		goto v
	}
	an = ae
w:
	ao = an + int32(uint32(c)>>6)&60
	br = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = int32(int64(br) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = c
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aO)
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(aa)
	m.G0 = j + 16
	m.StepsLeft = b
	return c
o:
	bs = m.G0
	f = bs - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8572203
	J = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, J, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn973(m, bt, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = J
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(z))) = d | 3
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	O = z + 8
	if N != 200 {
		c = O
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = d
	c = O
	goto a
l:
	aF = r + 16
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aF)
	goto n
p:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aJ)
	goto q
r:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+81)) = uint8(aP)
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+32))
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if a4 == 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(a5) <= 71 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = (0-B)&7 + B
	D = C + 72
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(a7) < uint32(D))|base.B2i32(uint32(D) < uint32(B)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = D
	if C != 0 {
		p = C
		goto z
	}
g:
	m.StepsLeft = b - 1
	a8 = Fn2611(m, t, 72)
	a = m.M
	b = m.StepsLeft
	E = a8
A:
	if E == 0 {
		goto B
	}
	p = E
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	base.MemoryFill(m, p+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	v = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w != 0 {
		goto C
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ba == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	x = bb
h:
	af = 0
	if x != 0 {
		goto E
	}
	aj = af
F:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	if uint32(aj) < uint32(bd) {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	if be == 0 {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+144))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+968))
	if bi == 3 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if bj != 99 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = bl - 1
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(am) <= uint32(G) {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(e))) = bn - -1048576
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	H = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(H)+1260)), base.Ui32(int32(1))))
	bq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+1276)), uint32(bq))
	m.StepsLeft = b - 1
	Fn7353(m, H)
	a = m.M
	b = m.StepsLeft
c:
	I = p
J:
	if I == 0 {
		goto b
	}
	an = I
	goto w
x:
	I = 0
	goto J
I:
	m.StepsLeft = b - 1
	Fn10874(m, G, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	a6 = Fn2612(m, t, 72)
	a = m.M
	b = m.StepsLeft
	E = a6
	goto A
C:
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if F != w {
		x = F
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if a9 != w+16 {
		x = F
		goto h
	}
	goto D
E:
	y = x
	ag = af
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = bc + (ag - y) - 16
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != 0 {
		y = ai
		ag = ah
		goto K
	}
	aj = ah
	goto F
G:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = uint8(ak)
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	bg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bf)+2284)), base.Ui32(ak)))
	goto H
}
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, f, i, g, ab, ac, G, H, ad, j, I, q, k, J, ae int32
	var K, l, n, af, L, ag, N, ah, d, r, O, ai, aj, ak, P, Q int32
	var s, t, R, al, am, u, S, an, o, ao, ap, p, v, w, x, aq int32
	var ar, y, h, as, z, A, at, T, au, U, av, aw, B, V, ax, e int32
	var C, W, ay, az, aA, X, Y, D, E, Z, aB, aC, F int32
	aa = m.G0
	c = aa - 32
	m.G0 = c
	f = l1<<16 | l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	G = 1
	H = base.I32_popcnt(g)
	if uint32(H) <= uint32(G) {
		j = (g - G) & f
		goto c
	}
	if uint32(f) < uint32(g) {
		j = f
		goto c
	}
	ad = base.I32_rem_u_s(f, g)
	j = ad
c:
	I = *(*int32)(unsafe.Add(a, uint32(ac+j<<2)))
	if I == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if q == 0 {
		goto a
	}
	if uint32(H) < 2 {
		goto f
	}
	l = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != f {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ag == f {
		B = i
		goto d
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		l = N
		goto g
	}
a:
	if base.B2i32(l3 != 56320)|base.B2i32(l4 != 57343) == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(ao) <= 11 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = (0-v)&7 + v
	x = w + 12
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(aq) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	if w != 0 {
		h = w
		goto l
	}
e:
	m.StepsLeft = b - 1
	ar = Fn2611(m, o, 12)
	a = m.M
	b = m.StepsLeft
	y = ar
m:
	if y == 0 {
		goto n
	}
	h = y
l:
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A < z {
		goto o
	}
	T = 0
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	m.StepsLeft = b - 1
	Fn4111(m, c+24, au, U, c+20)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aw
d:
	V = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	m.StepsLeft = b - 1
	Fn4111(m, c+24, B, V, c+20)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C < W {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	X = 1
	Y = W<<(uint(X)%32) | X
	m.StepsLeft = b - 1
	D = Fn11164(m, aA, Y, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < E {
		goto r
	}
	F = E
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F + 1
	*(*int64)(unsafe.Add(a, uint32(D+F<<3))) = base.I64_extend_i32_u(l3) | base.I64_extend_i32_u(l4)<<32
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	k = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if J != f {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ae == f {
		B = i
		goto d
	}
v:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != 0 {
		k = K
		goto t
	}
	goto a
u:
	if (g-1)&J == j {
		goto v
	}
	goto a
h:
	if uint32(g) <= uint32(n) {
		goto w
	}
	L = n
x:
	if L == j {
		goto i
	}
	goto a
w:
	af = base.I32_rem_u_s(n, g)
	L = af
	goto x
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r < O {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	P = 1
	Q = O<<(uint(P)%32) | P
	m.StepsLeft = b - 1
	s = Fn11164(m, ak, Q, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < t {
		goto z
	}
	u = t
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + 1
	*(*int64)(unsafe.Add(a, uint32(s+u<<3))) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l2)<<32
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ai+r<<3))) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l2)<<32
	goto b
z:
	R = t << 3
	if R != 0 {
		goto B
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = am
	goto A
B:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, s, al, R)
	goto C
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	ap = Fn2612(m, o, 12)
	a = m.M
	b = m.StepsLeft
	y = ap
	goto m
o:
	m.StepsLeft = b - 1
	at = Fn4037(m, as, z)
	a = m.M
	b = m.StepsLeft
	T = at
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C + 1
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ay+C<<3))) = base.I64_extend_i32_u(l3) | base.I64_extend_i32_u(l4)<<32
	goto b
r:
	Z = E << 3
	if Z != 0 {
		goto D
	}
E:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = aC
	goto s
D:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, D, aB, Z)
	goto E
}
func Fn4394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, c, a0, ad, a1, k, a2, a3, a4, D, s, a5, J, t, a6, K int32
	var ae, af, a7, ag, ah, a8, a9, ba, g, ai, bb, aj, ak, h, al, bc int32
	var bd, am, be, bf, an, ao, ap, aq, ar, l, as, bg, bh, E, bi, at int32
	var L, bj, au, bk, N, O, av, bl, bm, bn, bo, bp, bq, n, u, br int32
	var P, v, bs, Q, aw, ax, bt, ay, az, bu, bv, bw, i, aA, w, bx int32
	var R, x, by, S, aB, aC, bz, aD, aE, bA, bB, bC, f, bD, aF, y int32
	var F, aG, bE, bF, z, T, bG, bH, bI, aH, bJ, o, aI, bK, bL, bM int32
	var bN, bO, bP, d, U, bQ, aJ, bR, aK, V, bS, bT, aL, aM, bU, bV int32
	var aN, bW, aO, aP, bX, bY, aQ, bZ, G, b0, W, b1, b2, b3, j, aR int32
	var b4, X, b5, aS, aT, b6, A, b7, p, B, H, b8, Y, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, Z, cj, C, ck, cl, cm, cn, co, I int32
	var cp int32
	var aa, aU, q, cq, ab, e, aV, aW, r, ac int64
	var aX, aY float64
	_ = bb
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 52
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	a1 = m.G0
	k = a1 - ad
	m.G0 = k
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(a2) < uint32(a3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
q:
	co = m.G0
	I = co - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(I))) = X
	m.StepsLeft = b - 1
	cp = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = cp
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if F != 0 {
		goto s
	}
t:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	m.G0 = c + 32
	m.StepsLeft = b
	return F
p:
	m.StepsLeft = b - 1
	Fn4698(m, k+4, l2)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch a4&383 - 12 {
	case 0, 1, 2, 3:
		goto u
	default:
	case 36, 37, 38, 39, 40:
		goto v
	}
	m.StepsLeft = b - 1
	cq = Fn4943(m, l2, k+4, 0)
	a = m.M
	b = m.StepsLeft
	ab = cq
k:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = ab
	F = 1
l:
	m.G0 = k + 16
	goto r
u:
	E = k + 4
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	switch bi&383 - 12 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
v:
	D = 0
	m.StepsLeft = b - 1
	aa = Fn4955(m, l2, k+4)
	a = m.M
	b = m.StepsLeft
	aU = aa >> 63
	q = aa ^ aU - aU
	if q == 0 {
		goto z
	}
	bb = base.B2i32(uint64(q) < 4294967296)
	if uint64(q) < 4294967296 {
		goto A
	}
	aj = 2
B:
	ak = 0
	m.StepsLeft = b - 1
	h = Fn5350(m, l1, aj, ak, D)
	a = m.M
	b = m.StepsLeft
	if h == ak {
		ar = D
		goto C
	}
	al = h + 8
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bd) < 3 {
		goto D
	}
	am = bc
E:
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(q)
	if uint64(q) < 4294967296 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bf) < 3 {
		goto G
	}
	an = be
H:
	ao = an
	ap = base.I32_wrap_i64(int64(uint64(q) >> 32))
	aq = h
I:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ap
	ar = aq
C:
	l = ar
m:
	as = 0
	if base.B2i32(l == as)|base.B2i32(0 <= aa) == as {
		goto J
	}
	if l == 0 {
		F = D
		goto l
	}
K:
	ab = base.I64_extend_i32_u(l) | -493921239040
	goto k
z:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if uint32(D) < uint32(a5) {
		goto L
	}
	m.StepsLeft = b - 1
	ba = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = ba
e:
	if g == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ai = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ai))
	ao = g
	ap = ai
	aq = g
	goto I
L:
	J = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = K + 24
	if !(uint32(ae) <= uint32(a6)) {
		m.StepsLeft = b - 1
		a9 = Fn3395(m, l1, 1, 42, 16, J)
		a = m.M
		b = m.StepsLeft
		g = a9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	af = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = J | af
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	ag = a7 + af
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = ag
	ah = K + 8
	if ag != 200 {
		g = ah
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = J
	g = ah
	goto e
M:
	l = 0
	goto m
A:
	aj = 1
	goto B
D:
	am = al
	goto E
F:
	l = h
	goto m
G:
	an = al
	goto H
J:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = bg | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(bh))
	goto K
f:
	if n == 0 {
		goto N
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1313)))
	if bx != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bC = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = bC
g:
	if f == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bD = int32(uint32(n)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bD))
	aF = n >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n ^ aF - aF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	y = f
h:
	if y == 0 {
		goto Q
	}
	ab = base.I64_extend_i32_u(y) | -493921239040
	goto k
y:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bo-bp)))
	n = bq
	goto f
R:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	n = bn
	goto f
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if av != 1 {
		goto U
	}
	if N == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(E)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(int32(uint32(bj-au)>>3)) <= uint32(at) {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L+au+at<<3)))
	n = bk
	goto f
V:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if int32(uint32(bl)>>(uint(N)%32))&1 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if av == 2 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1313)))
	if br != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bw = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	i = bw
i:
	if i == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	aA = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(aA))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	y = i
	goto h
W:
	P = u + 1424
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = Q + 24
	if !(uint32(aw) <= uint32(bs)) {
		m.StepsLeft = b - 1
		bv = Fn3395(m, l1, 1, 42, 16, P)
		a = m.M
		b = m.StepsLeft
		i = bv
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ax
	bt = *(*int32)(unsafe.Add(a, uint32(u)+1440))
	ay = bt + ax
	*(*int32)(unsafe.Add(a, uint32(u)+1440)) = ay
	az = Q + 8
	if ay != 200 {
		i = az
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)+156))
	*(*int32)(unsafe.Add(a, uint32(u)+1432)) = bu
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = P
	i = az
	goto i
X:
	y = 0
	goto h
O:
	R = w + 1424
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	by = *(*int32)(unsafe.Add(a, uint32(x)+4))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aB = S + 24
	if !(uint32(aB) <= uint32(by)) {
		m.StepsLeft = b - 1
		bB = Fn3395(m, l1, 1, 42, 16, R)
		a = m.M
		b = m.StepsLeft
		f = bB
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aC
	bz = *(*int32)(unsafe.Add(a, uint32(w)+1440))
	aD = bz + aC
	*(*int32)(unsafe.Add(a, uint32(w)+1440)) = aD
	aE = S + 8
	if aD != 200 {
		f = aE
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1432)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = R
	f = aE
	goto g
P:
	y = 0
	goto h
Q:
	F = 0
	goto l
s:
	e = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aV = e & -4294967296
	if aV != -541165879296 {
		goto Y
	}
	j = base.B2i32(base.I32_wrap_i64(e) != 0)
a:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(j^aR) | -515396075520
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	X = b4 - aR
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if uint32(aT) <= uint32(X) {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = b6 + X<<3
	b7 = m.G0
	p = b7 - 16
	m.G0 = p
	r = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(r) < 18446743571198377984 {
		goto d
	}
	B = base.I32_wrap_i64(r)
	H = B & -1048576
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b8 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H)+32))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if b9 == 0 {
		goto d
	}
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(ca)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if cb == 1 {
		goto Z
	}
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, cg, B, ci)
	a = m.M
	b = m.StepsLeft
d:
	ac = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if Z == 0 {
		goto n
	}
	if 18446743571198377984 <= uint64(r) {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	m.StepsLeft = b - 1
	Fn1422(m, Z, Z, p+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = p + 16
	goto t
ad:
	if e&-17179869184 == -532575944704 {
		goto ae
	}
	if uint64(e) <= 18446743528248705023 {
		goto af
	}
	aW = int64(uint64(e+498216206336) >> 32)
	if uint64(aW) <= 3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if aV != -515396075520 {
		goto ad
	}
	j = base.B2i32(base.I32_wrap_i64(e) != 0)
	goto a
ae:
	j = 0
	goto a
af:
	aX = base.F64_reinterpret_i64(e)
	aY = float64(0)
	j = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
	goto a
ah:
	z = base.I32_wrap_i64(e)
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if bG&48 != 0 {
		W = T
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI != 25437567 {
		W = T
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if bJ&48 != 0 {
		G = z
		goto j
	}
	o = z
	aI = aH
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL != 25437567 {
		G = o
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+672))
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bN == bP {
		G = o
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if d == 0 {
		goto c
	}
	U = d & -1048576
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if bQ != 0 {
		goto c
	}
	aJ = U - -64
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+int32(uint32(d)>>6)&16380-256)))))
	aK = int32(uint32(d) >> 3)
	if int32(uint32(bR)>>(uint(aK)%32))&1 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+32))
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if bS != 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bW == 1 {
		goto c
	}
	aO = 1
	aP = aK&131071 + aO
	bX = 0
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+int32(uint32(aP)>>3)&32764-256)))))
	if int32(uint32(bY)>>(uint(aP)%32))&aO == bX {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if bZ&48 == 0 {
		o = d
		aI = aQ
		goto ai
	}
	G = d
j:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	W = b0
o:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	j = base.B2i32(b3&64 == 0)
	goto a
ag:
	aG = 1
	switch base.I32_wrap_i64(aW) - aG {
	case 0:
	case 1:
		goto ak
	case 2:
		j = aG
		goto a
	default:
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))+4))
	j = base.B2i32(bF != 0)
	goto a
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))+4))
	j = base.B2i32(bE != 0)
	goto a
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aL = 7
	aM = d & aL
	if aM == aL {
		goto al
	}
	aN = aM
am:
	m.StepsLeft = b - 1
	Fn3508(m, bT, d&-8, aN)
	a = m.M
	b = m.StepsLeft
	goto c
al:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[16])))
	aN = bV
	goto am
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+68))
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce+172)))
	if cd != cf {
		goto d
	}
	goto aa
n:
	if uint64(r) < 18446743571198377984 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if ck != 1 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if A == cl {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1413(m, C, p+12)
	a = m.M
	b = m.StepsLeft
	goto b
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if cj != 0 {
		goto b
	}
	goto ac
an:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 0
	goto b
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, x, g, j, N, O, am, an, n, ao, o, ap, aq, ar, as, y int32
	var at, P, au, Q, R, av, p, z, q, aw, ax, S, A, T, U, V int32
	var W, X, ay, Y, k, r, az, B, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, c, s, e, Z, C, h, aa, aK, aL, ab, D, E, F, ac int32
	var aM, aN, aO, aP, aQ, t, ad, aR, ae, af, l, u, aS, G, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, d, v, f, ag, H, i, ah, a3 int32
	var a4, ai, I, J, K, aj, a5, a6, a7, a8, a9, w int32
	var ak, al int64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = L - 16
	g = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = g + 2
	N = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(N) < uint32(j) {
		goto l
	}
	p = x
	z = L
	q = g
m:
	if uint32(q) < uint32(j) {
		goto n
	}
	W = z
	X = p
o:
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = W + g<<3
	ak = *(*int64)(unsafe.Add(a, uint32(Y)))
	if uint64(ak) < 18446743571198377984 {
		goto a
	}
	k = base.I32_wrap_i64(ak)
	r = k & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aA == 0 {
		goto a
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if aC == 1 {
		goto p
	}
q:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, k, aJ)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(Y))) = l2
	if uint64(l2) < 18446743571198377984 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l2)&-1048576)))
	if c == 0 {
		goto d
	}
	s = 1
	e = int32(uint32(ay)>>21) + g
	Z = *(*int32)(unsafe.Add(a, uint32(c)+188))
	C = l0 | s
	if Z != C {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(h) {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ab = aL + h
	if uint32(ab) < uint32(e) {
		goto e
	}
	D = e + s
	E = ab
s:
	if uint32(e) < uint32(h) {
		goto t
	}
	F = h
u:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = F
	if uint32(D) < uint32(E) {
		goto v
	}
	ac = D
w:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ac - F
d:
	t = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	ae = g + t
	af = ad + ae<<3
	al = *(*int64)(unsafe.Add(a, uint32(af)))
	if uint64(al) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(al)
	u = l & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if aS != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aT == 0 {
		goto b
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aU)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aV == 1 {
		goto x
	}
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, a0, l, a2)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(af))) = l3
	if uint64(l3) < 18446743571198377984 {
		w = t
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l3)&-1048576)))
	if d == 0 {
		w = t
		goto f
	}
	v = 1
	f = int32(uint32(aR)>>21) + ae
	ag = *(*int32)(unsafe.Add(a, uint32(d)+188))
	H = l0 | v
	if ag != H {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(i) {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ai = a4 + i
	if uint32(ai) < uint32(f) {
		goto g
	}
	I = f + v
	J = ai
A:
	if uint32(f) < uint32(i) {
		goto B
	}
	K = i
C:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = K
	if uint32(I) < uint32(J) {
		goto D
	}
	aj = I
E:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aj - K
F:
	w = t
f:
	m.StepsLeft = b
	return w
l:
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if am&64 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	n = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+72))
	o = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ap != l0 {
		goto G
	}
	y = n + 1140
j:
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if at != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
c:
	P = 0
	m.StepsLeft = b - 1
	au = Fn6989(m, l0, l1, j)
	a = m.M
	b = m.StepsLeft
	if au == P {
		w = P
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Q - 16
	av = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = R
	z = Q
	q = av
	goto m
H:
	y = n + 1148
	goto j
G:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aq != 0 {
		goto I
	}
J:
	as = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if l0 != as {
		goto c
	}
	y = n + 1156
	goto j
I:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if l0 == ar {
		goto H
	}
	goto J
n:
	if uint32(q) < uint32(g) {
		goto K
	}
	S = z
L:
	A = S + q<<3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = -506806140927
	T = A + 8
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != U+j<<3 {
		A = T
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U-12))) = j
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V
	X = V - 16
	goto o
K:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw | 128
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = ax
	goto L
p:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto a
	}
	goto q
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aM != 1 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if aN != 0 {
		goto h
	}
	if Z != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = C
	aP = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aP) < uint32(aQ) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
h:
	goto d
r:
	aa = e + s
	if uint32(aa) < uint32(h) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	D = aa
	E = aK + h
	goto s
t:
	F = e
	goto u
v:
	ac = E
	goto w
P:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	aO = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto P
	}
	goto O
x:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+172)))
	if aX != aZ {
		goto b
	}
	goto y
g:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if a5 != 1 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if a6 != 0 {
		goto i
	}
	if ag != 0 {
		goto Q
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = H
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a8) < uint32(a9) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
i:
	goto F
z:
	ah = f + v
	if uint32(ah) < uint32(i) {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	I = ah
	J = a3 + i
	goto A
B:
	K = f
	goto C
D:
	aj = J
	goto E
R:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	a7 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto R
	}
	goto k
	goto k
}
func Fn4726(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	if c != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+636))
	if d != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if e != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+608))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+588))
	if g != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, g)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+576))
	if h != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, h)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	if i != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, i)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+540))
	if j != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, j)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	if k != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, k)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	if l != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, l)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+492))
	if n != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+480))
	if o != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, o)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+464))
	if p != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, p)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+444))
	if q != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+432))
	if r != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, r)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	if s != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, s)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	if t != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, t)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+384))
	if u != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, u)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+368))
	if v != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, v)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	if w != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, w)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if x != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, x)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if y != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, y)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+300))
	if z != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, z)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	if A != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, A)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if B != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, B)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+252))
	if C != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, C)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+240))
	if D != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, D)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+224))
	if E != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, E)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if F != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, F)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if G != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, G)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if H != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, H)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if I != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, I)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if J != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, J)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if K != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, K)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if L != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, L)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if N != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, N)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if O != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, O)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if P != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, P)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if Q != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, Q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if R != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, R)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if S != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, S)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	if T != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, T)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, c, aQ, B, T, U, aR, d, C, aS, e, aT, V, aU, D, W int32
	var E, aV, k, l, aW, i, u, aX, X, Y, F, aY, Z, aa, aZ, ab int32
	var ac, G, a0, ad, ae, H, v, af, I, ag, J, a1, n, a2, a3, K int32
	var ah, ai, L, a4, o, p, a5, j, w, a6, aj, ak, N, a7, al, am int32
	var a8, an, ao, O, a9, ap, aq, P, x, ar, as, at, ba, r, f, bb int32
	var bc, bd, be, au, av, s, Q, bf, g, bg, y, aw, bh, bi, bj, ax int32
	var bk, ay, bl, az, bm, aA, aB, aC, aD, bn, bo, aE, aF, aG, R, bp int32
	var bq, br, aH, bs, aI, bt, bu, bv, bw, bx, aJ, by, bz, bA, h, bB int32
	var bC, q, bD, bE, bF, bG, aK, aL, aM int32
	var aN, z, t, bH, A, S, aO int64
	aP = m.G0
	c = aP - 32
	m.G0 = c
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aN&-4294967296 == -498216206336 {
		goto m
	}
	m.StepsLeft = b - 1
	aQ = Fn6873(m, l0, l1, -2, l2)
	a = m.M
	b = m.StepsLeft
	B = aQ
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	T = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if B == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	d = c + 16
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = z & -4294967296
	if t <= -489626271745 {
		goto p
	}
	if t == -485331304448 {
		goto q
	}
	if t != -489626271744 {
		goto e
	}
	K = base.I32_wrap_i64(z)
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah&8 == 0 {
		goto r
	}
	o = ah
	p = K
s:
	if o&512 == 0 {
		r = p
		goto d
	}
	if o&2048 != 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o&64 != 0 {
		goto u
	}
	j = a5
v:
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if o&1024 != 0 {
		goto w
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	an = (a8 + 208) & 255
	if uint32(w) < 2 {
		x = an
		goto f
	}
	ao = an
	O = j + 2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ap = ao*10 + (a9+208)&255
	aq = O + 2
	if uint32(aq) < uint32(j+w<<1) {
		ao = ap
		O = aq
		goto x
	}
	P = ap
y:
	if P < 0 {
		r = p
		goto d
	}
	x = P
f:
	ar = 1
	r = x<<(uint(ar)%32) | ar
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
h:
	f = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	au = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if au != 0 {
		goto z
	}
A:
	s = c + 4
	Q = 0
	bf = m.G0
	g = bf - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(Q)
	m.StepsLeft = b - 1
	bg = Fn6997(m, l0, f, d, g+8)
	a = m.M
	b = m.StepsLeft
	if bg == Q {
		h = Q
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aw == 0 {
		goto B
	}
	az = 1
	aO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	switch base.I32_wrap_i64(int64(uint64(aO)>>32))&255 - 3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	R = base.I32_wrap_i64(aO)
i:
	if R&1 == 0 {
		goto E
	}
	if aw == 4 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aH = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if aH != 0 {
		goto G
	}
	aI = 0
H:
	m.StepsLeft = b - 1
	bt = Fn7018(m, l0, aI, f, d, s)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		h = 0
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if bu != 0 {
		h = 1
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bv == 3 {
		goto I
	}
	aJ = 0
	m.StepsLeft = b - 1
	by = Fn5900(m, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if by == aJ {
		h = aJ
		goto a
	}
J:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bA = Fn6704(m, l0, f, bz)
	a = m.M
	b = m.StepsLeft
	h = bA
a:
	m.G0 = g + 16
	if h != 0 {
		goto j
	}
	q = 0
b:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = q
	aL = bG
	aM = bF
K:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	m.G0 = c + 32
	m.StepsLeft = b
	return aK
m:
	B = base.I32_wrap_i64(aN)
	goto n
o:
	aK = 0
	aL = U
	aM = T
	goto K
q:
	r = base.I32_wrap_i64(z) | 4
	goto d
e:
	m.StepsLeft = b - 1
	ba = Fn6727(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto h
	}
	q = 0
	goto b
L:
	as = base.I32_wrap_i64(z)
	if as < 0 {
		goto e
	}
	at = 1
	r = as<<(uint(at)%32) | at
	goto d
p:
	if t == -541165879296 {
		goto L
	}
	if t != -498216206336 {
		goto e
	}
	C = 0
	aS = m.G0
	e = aS - 16
	m.G0 = e
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	V = e + 8
	m.StepsLeft = b - 1
	aU = Fn6869(m, l0, 3, V)
	a = m.M
	b = m.StepsLeft
	if aU == C {
		n = C
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	S = A & -4294967296
	if S != -541165879296 {
		goto M
	}
	ag = base.I32_wrap_i64(A)
	if ag < 0 {
		goto k
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag<<(uint(J)%32) | J
	n = J
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	m.G0 = e + 16
	if n != 0 {
		goto h
	}
	q = 0
	goto b
k:
	m.StepsLeft = b - 1
	a1 = Fn6727(m, l0, V, d)
	a = m.M
	b = m.StepsLeft
	n = a1
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_wrap_i64(A) | 4
	n = 1
	goto c
M:
	if S == -485331304448 {
		goto N
	}
	if S != -489626271744 {
		goto k
	}
	D = base.I32_wrap_i64(A)
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W&8 == 0 {
		goto O
	}
	k = W
	l = D
P:
	if k&512 == 0 {
		I = l
		goto l
	}
	if k&2048 != 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k&64 != 0 {
		goto R
	}
	i = aW
S:
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k&1024 != 0 {
		goto T
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ab = (aZ + 208) & 255
	if uint32(u) < 2 {
		v = ab
		goto g
	}
	ac = ab
	G = i + 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ad = ac*10 + (a0+208)&255
	ae = G + 2
	if uint32(ae) < uint32(i+u<<1) {
		ac = ad
		G = ae
		goto U
	}
	H = ad
V:
	if H < 0 {
		I = l
		goto l
	}
	v = H
g:
	af = 1
	I = v<<(uint(af)%32) | af
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	n = 1
	goto c
O:
	m.StepsLeft = b - 1
	E = Fn6706(m, l0, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		n = C
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aV
	l = E
	goto P
Q:
	v = int32(uint32(k) >> 16)
	goto g
R:
	i = l + 8
	goto S
T:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = (aX - 48) & 255
	if uint32(u) < 2 {
		v = X
		goto g
	}
	Y = X
	F = i + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Z = Y*10 + (aY-48)&255
	aa = F + 1
	if uint32(aa) < uint32(i+u) {
		Y = Z
		F = aa
		goto W
	}
	H = Z
	goto V
r:
	ai = 0
	m.StepsLeft = b - 1
	L = Fn6706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	if L == ai {
		q = ai
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	o = a4
	p = L
	goto s
t:
	x = int32(uint32(o) >> 16)
	goto f
u:
	j = p + 8
	goto v
w:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aj = (a6 - 48) & 255
	if uint32(w) < 2 {
		x = aj
		goto f
	}
	ak = aj
	N = j + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	al = ak*10 + (a7-48)&255
	am = N + 1
	if uint32(am) < uint32(j+w) {
		ak = al
		N = am
		goto X
	}
	P = al
	goto y
j:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(bC == 0))
	q = 1
	goto b
Y:
	m.StepsLeft = b - 1
	bB = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, d, c+4)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto j
	}
	q = 0
	goto b
z:
	av = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if av != 0 {
		goto Y
	}
	goto A
B:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if ax != 0 {
		goto Z
	}
	ay = 0
aa:
	m.StepsLeft = b - 1
	bl = Fn7018(m, l0, ay, f, d, s)
	a = m.M
	b = m.StepsLeft
	h = bl
	goto a
Z:
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bk
	goto aa
D:
	aD = 7
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	aE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(aE) < 25494368 {
		goto ab
	}
	aF = aD
ac:
	if uint32(aE) < 25494080 {
		goto ad
	}
	aG = aF
ae:
	R = aG
	goto i
C:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(bm-16)))
	if aA&32 != 0 {
		goto af
	}
	aB = 7
ag:
	if aA&64 != 0 {
		goto ah
	}
	aC = aB
ai:
	R = aC
	goto i
af:
	aB = 6
	goto ag
ah:
	aC = 2
	goto ai
ab:
	aF = 2
	goto ac
ad:
	aG = aD
	goto ae
E:
	*(*int32)(unsafe.Add(a, uint32(s))) = 10
	h = az
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(s))) = 10
	h = az
	goto a
G:
	bs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bs
	goto H
I:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn1165(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aD, h, bv, q, O, bw, bx, aE, by, aF, P, aG, bz, aH, aI, aJ int32
	var bA, bB, aK, r, aL, d, aM, i, aN, bC, bD, aO, Q, R, S, aP int32
	var bE, bF, bG, bH, bI, T, bJ, bK, aQ, bL, aR, U, aS, bM, V, b int32
	var bN, y, bO, bP, j, W, bQ, bR, bS, bT, aT, bU, bV, aU, z, bW int32
	var bX, bY, bZ, b0, aV, b1, aW, s, A, b2, X, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, t, cc, k, u, B, cd, Y, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, Z, co, v, cp, cq, aX, C, cr, aY, l, aZ int32
	var cs, ct, cu, a0, cv, a1, cw, D, w, e, f, n, a2, aa, cx, ab int32
	var a3, x, a4, E, ac, F, ad, ae, a5, a6, cy, a7, a8, a9, ba, af int32
	var bb, ag, ah, bc, bd, be, ai, bf, aj, ak, G, H, I, al, bg, bh int32
	var bi, cz, bj, am, bk, bl, bm, an, ao, ap, aq, ar, J, K, bn, bo int32
	var bp, as, at, au, av, aw, L, N, bq, br, bs, ax, ay, az, aA, cA int32
	var cB int32
	var aB, bt, g, bu, cC, o, p, aC, cD int64
	aD = m.G0
	h = aD + -64
	m.G0 = h
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if bv&96 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if O == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(by) <= uint32(aE) {
		goto i
	}
	aF = O + 8
	if aF != 0 {
		goto o
	}
	P = 4
p:
	if P != 0 {
		goto q
	}
	aG = 4
r:
	bz = *(*int32)(unsafe.Add(a, uint32(aE<<2+aG)))
	aH = bz & -8
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if int32(1)<<(uint(aI)%32)&12800 != 0 {
		goto s
	}
	aJ = 0
t:
	if aJ == 0 {
		goto u
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+40))
	aK = 201326592
	if bB&aK != aK {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(l1) | -498216206336
	r = 2
	aL = aD + -56
	aB = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = aB
	if uint64(aB) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aB)&-1048576)))
	if d == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aM != l2 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(r) < uint32(i) {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aO = bD + i
	if uint32(aO) < uint32(r) {
		goto g
	}
	Q = 3
	R = aO
x:
	if uint32(r) < uint32(i) {
		goto y
	}
	S = i
z:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = S
	if uint32(Q) < uint32(R) {
		goto A
	}
	aP = Q
B:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aP - S
C:
	T = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if T == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bL) <= uint32(aQ) {
		goto j
	}
	aR = T + 8
	if aR != 0 {
		goto D
	}
	U = 4
E:
	if U != 0 {
		goto F
	}
	aS = 4
G:
	bM = *(*int32)(unsafe.Add(a, uint32(aQ<<2+aS)))
	V = bM & -8
	m.StepsLeft = c - 1
	b = Fn5667(m, aL, V)
	a = m.M
	c = m.StepsLeft
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bN == 0 {
		goto H
	}
I:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bS) <= uint32(bR) {
		goto J
	}
K:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aT == bU {
		goto d
	}
	bV = m.G1
	aU = l3 + 16
	z = aT
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+z<<2))))
	if bX&1 != 0 {
		goto M
	}
N:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if C&7 == 0 {
		goto O
	}
	aY = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(C&1 == aY)|base.B2i32(uint32(aZ) <= uint32(l)) == aY {
		goto P
	}
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu+l<<2)))
	if a0&1 != 0 {
		goto R
	}
	a1 = 0
	if base.B2i32(C&2 == a1)|(base.B2i32(C&8 == a1)|base.B2i32(uint32(a0) < 4))&base.B2i32(uint32(l) < uint32(aZ)) != 0 {
		D = l
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw + 1
	D = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if w&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == f {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w&7 == 0 {
		goto S
	}
	a3 = w & 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w&2 == 0 {
		goto T
	}
	bf = w & 8
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3 != 0 {
		goto U
	}
	if bf != 0 {
		goto V
	}
	av = e
	aw = n + e<<2
	L = aj
	N = x
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 3 < uint32(bq) {
		goto a
	}
	if bq&1 != 0 {
		goto X
	}
	if uint32(av) < uint32(E) {
		ax = L
		ay = N
		goto k
	}
	bs = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	ax = bs
	ay = N
k:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if az != f {
		av = az
		aw = aw + 4
		L = ax
		N = ay
		goto W
	}
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(cA) <= uint32(aA) {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aA != cB {
		z = aA
		goto L
	}
d:
	m.G0 = h - -64
	m.StepsLeft = c
	return
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	P = aF
	goto p
q:
	aG = P
	goto r
s:
	aJ = base.B2i32(uint32(aI) <= 13)
	goto t
u:
	bA = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bA == 0 {
		goto d
	}
	goto v
Y:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto C
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bE != 1 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if bF != 0 {
		goto b
	}
	if aM != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l2
	bH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bH) < uint32(bI) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
w:
	aN = 3
	if uint32(aN) < uint32(i) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Q = aN
	R = bC + i
	goto x
y:
	S = r
	goto z
A:
	aP = R
	goto B
Z:
	m.StepsLeft = c - 1
	bG = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		goto Y
	}
	goto aa
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
D:
	U = aR
	goto E
F:
	aS = U
	goto G
H:
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+12)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(y)+14)))
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 24
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934592
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(W)
	bQ = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	m.StepsLeft = c - 1
	Fn2594(m, b)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	goto K
M:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(z) < uint32(bZ) {
		goto ab
	}
	bt = base.I64_extend_i32_u(bY+14) | -506806140928
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b0&7 != 0 {
		goto ad
	}
	g = -506806140915
ae:
	*(*int64)(unsafe.Add(a, uint32(h))) = g
	aV = z & 65535
	b1 = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if b1 != 0 {
		goto af
	}
	t = aU + aV<<3
	cc = m.G0
	k = cc - 16
	m.G0 = k
	p = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(p) < 18446743571198377984 {
		goto e
	}
	u = base.I32_wrap_i64(p)
	B = u & -1048576
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if cd != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if ce == 0 {
		goto e
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(cf)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if cg == 1 {
		goto ag
	}
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	Fn3508(m, cl, u, cn)
	a = m.M
	c = m.StepsLeft
e:
	aC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aC
	if uint64(aC) < 18446743571198377984 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if Z == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(p) {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	m.StepsLeft = c - 1
	Fn1422(m, Z, Z, k+8, 19)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = k + 16
ak:
	aX = l2 + 16
	cD = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = cD&4294967279 | -541165879280
	goto N
ab:
	bt = -506806140915
	goto ac
ad:
	g = bt
	goto ae
af:
	aW = aU + aV<<3
	bu = *(*int64)(unsafe.Add(a, uint32(aW)))
	if uint64(bu) < 18446743571198377984 {
		o = g
		goto f
	}
	s = base.I32_wrap_i64(bu)
	A = s & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b2 != 0 {
		o = g
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)+32))
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if b3 == 0 {
		o = g
		goto f
	}
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(b4)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		o = g
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if b5 == 1 {
		goto al
	}
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	Fn3508(m, b9, s, cb)
	a = m.M
	c = m.StepsLeft
	cC = *(*int64)(unsafe.Add(a, uint32(h)))
	o = cC
f:
	*(*int64)(unsafe.Add(a, uint32(aW))) = o
	goto ak
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+68))
	b8 = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if b7 != b8 {
		o = g
		goto f
	}
	goto am
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+68))
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj+172)))
	if ci != ck {
		goto e
	}
	goto ah
l:
	if uint64(p) < 18446743571198377984 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if cp != 1 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if t == cq {
		goto an
	}
	m.StepsLeft = c - 1
	Fn1413(m, v, k+12)
	a = m.M
	c = m.StepsLeft
	goto c
ai:
	co = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if co != 0 {
		goto c
	}
	goto aj
an:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 0
	goto c
O:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = cr
	goto h
P:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	ct = cs + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(ct)
	goto Q
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv + 1
	D = l
	goto h
S:
	a2 = e
	aa = n + e<<2
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 3 < uint32(cx) {
		goto a
	}
	ab = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	if ab != f {
		a2 = ab
		aa = aa + 4
		goto ao
	}
	goto a
T:
	if a3 != 0 {
		goto ap
	}
	bb = e
	ag = n + e<<2
	ah = x
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 3 < uint32(bc) {
		goto a
	}
	if bc&1 != 0 {
		goto ar
	}
	be = ah
as:
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	if ai != f {
		bb = ai
		ag = ag + 4
		ah = be
		goto aq
	}
	goto a
ap:
	ac = e
	F = n + e<<2
	ad = x
	ae = a4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 3 < uint32(a5) {
		goto a
	}
	if uint32(ac) < uint32(E) {
		goto au
	}
	a7 = ae
	a8 = a5
av:
	if a8&1 != 0 {
		goto aw
	}
	ba = ad
ax:
	af = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != f {
		ac = af
		F = F + 4
		ad = ba
		ae = a7
		goto at
	}
	goto a
au:
	a6 = ae + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(a6)
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	a7 = a6
	a8 = cy
	goto av
aw:
	a9 = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = a9
	goto ax
ar:
	bd = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = bd
	goto as
U:
	ak = e
	G = n + e<<2
	H = aj
	I = x
	al = a4
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 3 < uint32(bg) {
		goto a
	}
	bh = base.B2i32(uint32(E) <= uint32(ak))
	if bh == 0 {
		goto az
	}
	bj = al
	am = bg
aA:
	if am&1 != 0 {
		goto aB
	}
	bl = 0
	if base.B2i32(bh == bl)&(base.B2i32(bf == bl)|base.B2i32(uint32(am) < 4)) != 0 {
		an = H
		ao = I
		goto m
	}
	bm = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	an = bm
	ao = I
m:
	ap = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	if ap != f {
		ak = ap
		G = G + 4
		H = an
		I = ao
		al = bj
		goto ay
	}
	goto a
az:
	bi = al + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(bi)
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	bj = bi
	am = cz
	goto aA
aB:
	bk = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	an = H
	ao = bk
	goto m
V:
	aq = e
	ar = n + e<<2
	J = aj
	K = x
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 3 < uint32(bn) {
		goto a
	}
	if bn&1 != 0 {
		goto aD
	}
	if uint32(aq) < uint32(E) {
		as = J
		at = K
		goto n
	}
	bp = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	as = bp
	at = K
n:
	au = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	if au != f {
		aq = au
		ar = ar + 4
		J = as
		K = at
		goto aC
	}
	goto a
aD:
	bo = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	as = J
	at = bo
	goto n
X:
	br = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	ax = L
	ay = br
	goto k
}
func Fn5555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aV, c, aW, aX, ab, aY, ac, ad, aZ, ae, F, a0, a1, a2, af int32
	var a3, a4, G, w, n, ag, ah, o, x, a5, H, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, d, ai, i, aj, bg, bh, ak, I, J, K, al int32
	var bi, bj, bk, bl, bm, bn, bo, p, am, h, q, an, r, y, bp, L int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, e, ao, j, ap, bA, bB int32
	var aq, N, O, P, ar, bC, bD, bE, bF, bG, as, s, z, bH, Q, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, g, at, A, bS, bT, au, R int32
	var av, aw, ax, bU, bV, bW, bX, bY, ay, az, t, B, bZ, S, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, C, u, aA, v, D, ca, T, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, f, aB, k, aC, cl, cm, aD int32
	var U, V, W, aE, cn, co, cp, cq, cr, X, cs, aF, aG, ct, E, cu int32
	var cv, cw, cx int32
	var aH, cy, aI, aJ, Y, cz, aK, Z, aL, aM, aN, aO, aP, aQ, aR, aa int64
	var cA, aS, aT, aU int64
	l = 0
	aV = m.G0
	c = aV - 48
	m.G0 = c
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	ab = 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + ab
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	m.StepsLeft = b - 1
	ad = Fn1633(m, l0, 9, l, c+ab, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	if ad == l {
		E = l
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if aH&-4294967296 != -523986010112 {
		goto o
	}
	F = 24
	cy = *(*int64)(unsafe.Add(a, uint32(ae+F)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + F
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+1856))
	af = 32
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+af))))
	m.StepsLeft = b - 1
	G = Fn5545(m, a2, l0, c+af, a4)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto p
	}
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	p = G
r:
	if p == 0 {
		E = l
		goto j
	}
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	q = 3
	an = h + 40
	aK = *(*int64)(unsafe.Add(a, uint32(an)))
	if uint64(aK) < 18446743571198377984 {
		goto d
	}
	r = base.I32_wrap_i64(aK)
	y = r & -1048576
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if bp != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bq == 0 {
		goto d
	}
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(br)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if bs == 1 {
		goto s
	}
t:
	bx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, bx, r, bz)
	a = m.M
	b = m.StepsLeft
d:
	Z = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(an))) = Z
	if uint64(Z) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z)&-1048576)))
	if e == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ao != h {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(q) < uint32(j) {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aq = bB + j
	if uint32(aq) < uint32(q) {
		goto k
	}
	N = 4
	O = aq
v:
	if uint32(q) < uint32(j) {
		goto w
	}
	P = j
x:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = P
	if uint32(N) < uint32(O) {
		goto y
	}
	ar = N
z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ar - P
A:
	as = h + 24
	aL = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint64(aL) < 18446743571198377984 {
		goto e
	}
	s = base.I32_wrap_i64(aL)
	z = s & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if bI == 0 {
		goto e
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bK == 1 {
		goto B
	}
C:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, s, bR)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(am) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(am&-1048576)))
	if g == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if at != h {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 2 <= uint32(A) {
		goto D
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+196))
	au = bT + A
	if au == 0 {
		goto l
	}
	R = au
E:
	av = base.B2i32(A != 0)
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = av
	aw = 2
	if uint32(R) <= uint32(aw) {
		goto F
	}
	ax = R
G:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ax - av
H:
	ay = h + 32
	aM = -541165879296
	aN = *(*int64)(unsafe.Add(a, uint32(ay)))
	if aN&-4294967296 != aM {
		goto I
	}
	aO = aN & 4294967040
J:
	*(*int64)(unsafe.Add(a, uint32(ay))) = cz | aO | -541165879296
	az = h + 16
	aP = *(*int64)(unsafe.Add(a, uint32(az)))
	if uint64(aP) < 18446743571198377984 {
		goto g
	}
	t = base.I32_wrap_i64(aP)
	B = t & -1048576
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bZ != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if b0 == 0 {
		goto g
	}
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(b1)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto g
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if b2 == 1 {
		goto K
	}
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, b7, t, b9)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(az))) = -541165879296
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = -502511173632
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(p) | aQ
	u = 3
	aA = C + 40
	aR = *(*int64)(unsafe.Add(a, uint32(aA)))
	if uint64(aR) < uint64(aQ) {
		goto h
	}
	v = base.I32_wrap_i64(aR)
	D = v & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if ca != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if cb == 0 {
		goto h
	}
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cc)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto h
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if cd == 1 {
		goto M
	}
N:
	ci = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, ci, v, ck)
	a = m.M
	b = m.StepsLeft
h:
	aa = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if f == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aB != C {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(k) {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aD = cm + k
	if uint32(aD) < uint32(u) {
		goto m
	}
	U = 4
	V = aD
P:
	if uint32(u) < uint32(k) {
		goto Q
	}
	W = k
R:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = W
	if uint32(U) < uint32(V) {
		goto S
	}
	aE = U
T:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aE - W
U:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cs != 1 {
		E = X
		goto j
	}
	aF = 32
	aG = X + aF
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(ct+aF)))
	aS = -541165879296
	aT = *(*int64)(unsafe.Add(a, uint32(aG)))
	if aT&-4294967296 != aS {
		goto V
	}
	aU = aT & 4294967039
W:
	*(*int64)(unsafe.Add(a, uint32(aG))) = cA&256 | aU | -541165879296
	E = X
j:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	m.G0 = c + 48
	m.StepsLeft = b
	return E
o:
	p = base.I32_wrap_i64(aH)
	goto r
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = -502511173632
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(G) | aI
	n = 3
	ag = 40
	ah = w + ag
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)))
	if uint64(aJ) < uint64(aI) {
		goto i
	}
	o = base.I32_wrap_i64(aJ)
	x = o & -1048576
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+32))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if a6 == 0 {
		goto i
	}
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(a7)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a8 == 1 {
		goto X
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, bd, o, bf)
	a = m.M
	b = m.StepsLeft
i:
	Y = *(*int64)(unsafe.Add(a, uint32(c+ag)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if d == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ai != w {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(i) {
		goto Z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ak = bh + i
	if uint32(ak) < uint32(n) {
		goto n
	}
	I = 4
	J = ak
aa:
	if uint32(n) < uint32(i) {
		goto ab
	}
	K = i
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = K
	if uint32(I) < uint32(J) {
		goto ad
	}
	al = I
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = al - K
af:
	goto q
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb+172)))
	if ba != bc {
		goto i
	}
	goto Y
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto af
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bi != 1 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if bj != 0 {
		goto c
	}
	if ai != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bl) < uint32(bm) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto c
Z:
	aj = 4
	if uint32(aj) < uint32(i) {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+196))
	I = aj
	J = bg + i
	goto aa
ab:
	K = n
	goto ac
ad:
	al = J
	goto ae
ah:
	m.StepsLeft = b - 1
	bk = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto ag
	}
	goto ai
s:
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+172)))
	if bu != bw {
		goto d
	}
	goto t
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto A
k:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bC != 1 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bD != 0 {
		goto a
	}
	if ao != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	bF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bF) < uint32(bG) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	ap = 4
	if uint32(ap) < uint32(j) {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+196))
	N = ap
	O = bA + j
	goto v
w:
	P = q
	goto x
y:
	ar = O
	goto z
ak:
	m.StepsLeft = b - 1
	bE = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aj
	}
	goto al
B:
	bL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+172)))
	if bM != bO {
		goto e
	}
	goto C
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto H
l:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bU != 1 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if bV != 0 {
		goto f
	}
	if at != 0 {
		goto an
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = h
	bX = *(*int32)(unsafe.Add(a, uint32(g)+172))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(bX) < uint32(bY) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto f
D:
	if A != 2 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+196))
	R = bS + 2
	goto E
F:
	ax = aw
	goto G
an:
	m.StepsLeft = b - 1
	bW = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto am
	}
	goto ao
I:
	aO = aM
	goto J
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+172)))
	if b4 != b6 {
		goto g
	}
	goto L
M:
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+68))
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg+172)))
	if cf != ch {
		goto h
	}
	goto N
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto U
m:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cn != 1 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if co != 0 {
		goto b
	}
	if aB != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = C
	cq = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cq) < uint32(cr) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	aC = 4
	if uint32(aC) < uint32(k) {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+196))
	U = aC
	V = cl + k
	goto P
Q:
	W = u
	goto R
S:
	aE = V
	goto T
aq:
	m.StepsLeft = b - 1
	cp = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto ap
	}
	goto ar
V:
	aU = aS
	goto W
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, W, o, x, X, Y, Z, aa, g, q, ab, ac, ad, ae, af int32
	var h, y, ag, z, ah, ai, aj, ak, al, am, d, s, an, A, ao, B int32
	var C, ap, aq, D, E, ar, as, l, i, at, au, av, t, aw, ax, r int32
	var F, ay, az, aA, j, G, aB, H, aC, aD, aE, aF, aG, aH, e, u int32
	var aI, I, aJ, J, K, aK, aL, L, N, aM, aN, n, f, aO, aP, aQ int32
	var aR, O, aS, P, v, aT, aU, Q, R, S, w, aV, aW int32
	var p, T, U, V int64
	k = m.G0
	c = k + -64
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto l
	}
	q = base.I32_wrap_i64(p)
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 25488168 {
		goto m
	}
	h = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ag&48 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ah != 25437567 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+672))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aj == al {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if am != 0 {
		l = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		l = d
		goto b
	}
	s = d & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an != 0 {
		l = d
		goto b
	}
	A = s - -64
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(d)>>6)&16380-256)))))
	B = int32(uint32(d) >> 3)
	if int32(uint32(ao)>>(uint(B)%32))&1 != 0 {
		l = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if ap != 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aq == 1 {
		l = d
		goto b
	}
	D = 1
	E = B&131071 + D
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(as)>>(uint(E)%32))&D == ar {
		l = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	l = d
b:
	i = l
d:
	if i != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8606501
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511202
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	w = 0
f:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	m.G0 = c - -64
	m.StepsLeft = b
	return w
l:
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	x = 0
x:
	switch x {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn11038(m, l0, 55, k+-48, 1)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto f
A:
	g = 8477382
	goto a
B:
	g = 8534366
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto a
D:
	g = 8411591
	goto a
F:
	g = 8479425
	goto a
E:
	g = 8493787
	goto a
y:
	g = 8480040
	goto a
z:
	g = 8529440
	goto a
w:
	x = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	w = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	V = -532575944704
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aS
	P = 0
	m.StepsLeft = b - 1
	v = Fn5631(m, l0, F, k+-4, P, k+-13)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -28
	if v == P {
		S = Q
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(v+24)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	R = base.I32_wrap_i64(T)
	if R < 0 {
		goto G
	}
	U = T&4294967295 | -541165879296
H:
	V = U
	goto g
j:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	S = aR
	goto h
k:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 25488168 {
		goto I
	}
	j = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aB&48 != 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aC != 25437567 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+672))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE == aG {
		goto M
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aH != 0 {
		n = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		n = e
		goto c
	}
	u = e & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		n = e
		goto c
	}
	I = u - -64
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(e)>>6)&16380-256)))))
	J = int32(uint32(e) >> 3)
	if int32(uint32(aJ)>>(uint(J)%32))&1 != 0 {
		n = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if aK != 0 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aL == 1 {
		n = e
		goto c
	}
	L = 1
	N = J&131071 + L
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aN)>>(uint(N)%32))&L == aM {
		n = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	n = e
c:
	f = n
e:
	if f != 0 {
		goto O
	}
P:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 25488168 {
		O = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+296))
	r = q
	F = af
	goto k
o:
	i = h
	goto d
p:
	i = h
	goto d
q:
	i = h
	goto d
r:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto d
s:
	if h != i {
		h = i
		goto n
	}
	goto t
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if t == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+296))
	r = t
	F = ax
	goto k
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25488168 {
		goto Q
	}
	goto v
I:
	O = r
	goto i
K:
	f = j
	goto e
L:
	f = j
	goto e
M:
	f = j
	goto e
N:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto e
O:
	if j != f {
		j = f
		goto J
	}
	goto P
G:
	U = base.I64_reinterpret_f64(base.F64_convert_i32_u(R))
	goto H
}
func Fn5633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, W, o, w, X, Y, Z, aa, g, q, ab, ac, ad, ae, af int32
	var h, x, ag, y, ah, ai, aj, ak, al, am, d, s, an, z, ao, A int32
	var B, ap, aq, C, D, ar, as, l, i, at, au, av, t, aw, ax, r int32
	var E, ay, az, aA, j, F, aB, G, aC, aD, aE, aF, aG, aH, e, u int32
	var aI, H, aJ, I, J, aK, aL, K, L, aM, aN, n, f, aO, aP, aQ int32
	var aR, N, aS, O, P, aT, aU, Q, R, S, v, aV, aW int32
	var p, T, U, V int64
	k = m.G0
	c = k + -64
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto l
	}
	q = base.I32_wrap_i64(p)
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 25488168 {
		goto m
	}
	h = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ag&48 != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ah != 25437567 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+672))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aj == al {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if am != 0 {
		l = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		l = d
		goto b
	}
	s = d & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an != 0 {
		l = d
		goto b
	}
	z = s - -64
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(d)>>6)&16380-256)))))
	A = int32(uint32(d) >> 3)
	if int32(uint32(ao)>>(uint(A)%32))&1 != 0 {
		l = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if ap != 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aq == 1 {
		l = d
		goto b
	}
	C = 1
	D = A&131071 + C
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(as)>>(uint(D)%32))&C == ar {
		l = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	l = d
b:
	i = l
d:
	if i != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8600624
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511202
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	v = 0
f:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	m.G0 = c - -64
	m.StepsLeft = b
	return v
l:
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	w = 0
x:
	switch w {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn11038(m, l0, 55, k+-48, 1)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
A:
	g = 8477382
	goto a
B:
	g = 8534366
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto a
D:
	g = 8411591
	goto a
F:
	g = 8479425
	goto a
E:
	g = 8493787
	goto a
y:
	g = 8480040
	goto a
z:
	g = 8529440
	goto a
w:
	w = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	v = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	V = -532575944704
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aS
	O = 0
	m.StepsLeft = b - 1
	P = Fn5631(m, l0, E, k+-4, O, k+-13)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -28
	if P == O {
		S = Q
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(P+32)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	R = base.I32_wrap_i64(T)
	if R < 0 {
		goto G
	}
	U = T&4294967295 | -541165879296
H:
	V = U
	goto g
j:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	S = aR
	goto h
k:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 25488168 {
		goto I
	}
	j = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aB&48 != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aC != 25437567 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+672))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE == aG {
		goto M
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aH != 0 {
		n = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		n = e
		goto c
	}
	u = e & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		n = e
		goto c
	}
	H = u - -64
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(e)>>6)&16380-256)))))
	I = int32(uint32(e) >> 3)
	if int32(uint32(aJ)>>(uint(I)%32))&1 != 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if aK != 0 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aL == 1 {
		n = e
		goto c
	}
	K = 1
	L = I&131071 + K
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(L)>>3)&32764-256)))))
	if int32(uint32(aN)>>(uint(L)%32))&K == aM {
		n = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	n = e
c:
	f = n
e:
	if f != 0 {
		goto O
	}
P:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 25488168 {
		N = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+296))
	r = q
	E = af
	goto k
o:
	i = h
	goto d
p:
	i = h
	goto d
q:
	i = h
	goto d
r:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto d
s:
	if h != i {
		h = i
		goto n
	}
	goto t
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if t == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+296))
	r = t
	E = ax
	goto k
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 25488168 {
		goto Q
	}
	goto v
I:
	N = r
	goto i
K:
	f = j
	goto e
L:
	f = j
	goto e
M:
	f = j
	goto e
N:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto e
O:
	if j != f {
		j = f
		goto J
	}
	goto P
G:
	U = base.I64_reinterpret_f64(base.F64_convert_i32_u(R))
	goto H
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, V, o, w, W, X, Y, Z, g, q, aa, ab, ac, ad, ae int32
	var h, x, af, y, ag, ah, ai, aj, ak, al, d, s, am, z, an, A int32
	var B, ao, ap, C, D, aq, ar, l, i, as, at, au, t, av, aw, r int32
	var E, ax, ay, az, j, F, aA, G, aB, aC, aD, aE, aF, aG, e, u int32
	var aH, H, aI, I, J, aJ, aK, K, L, aL, aM, n, f, aN, aO, aP int32
	var aQ, N, aR, O, P, aS, aT, Q, R, v, aU, aV int32
	var p, S, T, U int64
	k = m.G0
	c = k + -64
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto l
	}
	q = base.I32_wrap_i64(p)
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 25488168 {
		goto m
	}
	h = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if af&48 != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ag != 25437567 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+672))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai == ak {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if al != 0 {
		l = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		l = d
		goto b
	}
	s = d & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if am != 0 {
		l = d
		goto b
	}
	z = s - -64
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(d)>>6)&16380-256)))))
	A = int32(uint32(d) >> 3)
	if int32(uint32(an)>>(uint(A)%32))&1 != 0 {
		l = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if ao != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ap == 1 {
		l = d
		goto b
	}
	C = 1
	D = A&131071 + C
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(ar)>>(uint(D)%32))&C == aq {
		l = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	l = d
b:
	i = l
d:
	if i != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8593486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511202
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	v = 0
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	m.G0 = c - -64
	m.StepsLeft = b
	return v
l:
	if 18446743528248705024 <= uint64(p) {
		goto w
	}
	w = 0
x:
	switch w {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn11038(m, l0, 55, k+-48, 1)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
A:
	g = 8477382
	goto a
B:
	g = 8534366
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto a
D:
	g = 8411591
	goto a
F:
	g = 8479425
	goto a
E:
	g = 8493787
	goto a
y:
	g = 8480040
	goto a
z:
	g = 8529440
	goto a
w:
	w = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto x
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	v = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	U = -532575944704
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	O = 0
	m.StepsLeft = b - 1
	P = Fn5631(m, l0, E, k+-4, O, k+-13)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -28
	if P == O {
		R = Q
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(P+40)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if S&2147483648 == 0 {
		goto G
	}
	T = -541165879295
H:
	U = T
	goto g
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	R = aQ
	goto h
k:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25488168 {
		goto I
	}
	j = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aA&48 != 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aB != 25437567 {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+672))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aD == aF {
		goto M
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aG != 0 {
		n = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		n = e
		goto c
	}
	u = e & -1048576
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH != 0 {
		n = e
		goto c
	}
	H = u - -64
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(e)>>6)&16380-256)))))
	I = int32(uint32(e) >> 3)
	if int32(uint32(aI)>>(uint(I)%32))&1 != 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if aJ != 0 {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aK == 1 {
		n = e
		goto c
	}
	K = 1
	L = I&131071 + K
	aL = 0
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(L)>>3)&32764-256)))))
	if int32(uint32(aM)>>(uint(L)%32))&K == aL {
		n = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	n = e
c:
	f = n
e:
	if f != 0 {
		goto O
	}
P:
	if f == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 25488168 {
		N = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+296))
	r = q
	E = ae
	goto k
o:
	i = h
	goto d
p:
	i = h
	goto d
q:
	i = h
	goto d
r:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto d
s:
	if h != i {
		h = i
		goto n
	}
	goto t
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if t == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+296))
	r = t
	E = aw
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 25488168 {
		goto Q
	}
	goto v
I:
	N = r
	goto i
K:
	f = j
	goto e
L:
	f = j
	goto e
M:
	f = j
	goto e
N:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto e
O:
	if j != f {
		j = f
		goto J
	}
	goto P
G:
	T = S&4294967295 | -541165879296
	goto H
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bP, c, bQ, R, C, bR, bS, D, S, T, az, s, i, aA, aB int32
	var U, aC, aD, aE, aF, t, o, u, aG, aH, aI, V, aJ, aK, aL, aM int32
	var g, aN, aO, W, aP, aQ, aR, aS, X, d, aT, aU, v, bT, aV, Y int32
	var n, e, aW, bU, E, aX, Z, aY, aZ, aa, a0, a1, ab, p, ac, bV int32
	var bW, ad, F, a2, bX, G, a3, H, a4, I, ae, a5, bY, bZ, af, b0 int32
	var b1, a6, a7, ag, a8, ah, ai, a9, ba, b2, bb, b3, bc, bd, aj, ak int32
	var be, b4, bf, w, j, bg, bh, al, bi, bj, bk, bl, x, q, y, bm int32
	var bn, bo, am, bp, bq, br, bs, h, bt, bu, an, bv, bw, bx, by, ao int32
	var f, ap, bz, aq, b5, J, z, b6, ar, bA, bB, b7, A, r, B, bC int32
	var bD, bE, as, bF, bG, bH, bI, bJ, K, bK, b8, b9, bL, bM, ca, at int32
	var cb, cc, au, cd, ce, bN, L int32
	var bO, av, k, aw, cf, cg, ch, N, O, l, ax, P int64
	var ci, cj, ay, ck float64
	Q = 0
	bP = m.G0
	c = bP - 128
	m.G0 = c
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	C = *(*int32)(unsafe.Add(a, uint32(R-12)))
	if C == Q {
		v = Q
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+40)))
	D = R
	S = bS
	T = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(bO) < 18446743536838639616 {
		goto f
	}
	av = bO & -4294967296
	if base.B2i32(av == -532575944704)|base.B2i32(av == -515396075520) != 0 {
		goto f
	}
	if av != -523986010112 {
		v = T
		goto e
	}
f:
	k = *(*int64)(unsafe.Add(a, uint32(D)))
	aw = k & -4294967296
	if aw == -541165879296 {
		goto q
	}
	if uint64(k) <= 18446743528248705023 {
		goto r
	}
	if aw == -532575944704 {
		goto s
	}
	if aw == -515396075520 {
		goto t
	}
	X = 32256
g:
	d = X
a:
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(d)
	aT = 1
	aU = T + aT
	if C != aU {
		D = D + 8
		S = S + 2
		T = aU
		goto p
	}
	L = aT
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return L
e:
	if v == C {
		L = 1
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	aV = 56
	Y = c + aV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + aV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bT
	n = C - v
	if 9 <= uint32(n) {
		goto u
	}
	a6 = Y
	a7 = 0
v:
	ag = 3
	a8 = R + v<<(uint(ag)%32)
	ah = a7<<(uint(ag)%32) + a6
	ai = a8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ch
	a9 = 8
	ba = ai + a9
	if uint32(ba) < uint32(a8+n<<(uint(ag)%32)) {
		ah = ah + a9
		ai = ba
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = b2 + n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	if bb == 0 {
		goto x
	}
	bc = c + 8
	bd = 0
	aj = bd
	ak = v << 1
	be = bd
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	N = *(*int64)(unsafe.Add(a, uint32(b4+aj)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	if uint64(N) < 18446743536838639616 {
		goto h
	}
	O = N & -4294967296
	if base.B2i32(O == -532575944704)|base.B2i32(O == -515396075520) != 0 {
		goto h
	}
	if O != -523986010112 {
		goto z
	}
h:
	l = *(*int64)(unsafe.Add(a, uint32(bc)))
	ax = l & -4294967296
	if ax == -541165879296 {
		goto A
	}
	if uint64(l) <= 18446743528248705023 {
		goto B
	}
	if ax == -532575944704 {
		goto C
	}
	if ax == -515396075520 {
		goto D
	}
	ao = 32256
i:
	f = ao
b:
	bK = f
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+40)))
	*(*uint16)(unsafe.Add(a, uint32(b9+ak))) = uint16(bK)
	bL = 1
	bM = be + bL
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(bM) < uint32(ca) {
		aj = aj + 8
		ak = ak + 2
		be = bM
		goto y
	}
	at = bL
j:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	au = at
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bN == Y {
		L = au
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	L = au
	goto c
q:
	az = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(k)))
	s = int32(uint32(az)>>16) & 32768
	i = az & 2147483647
	if 2139095040 <= uint32(i) {
		goto G
	}
	if 1199570944 <= uint32(i) {
		goto H
	}
	if 947912704 <= uint32(i) {
		goto I
	}
	if uint32(i) < 855638016 {
		X = s
		goto g
	}
	U = i&8388607 | 8388608
	aC = int32(uint32(i) >> 23)
	aD = 125 - aC
	aE = int32(uint32(U) >> (uint(126-aC) % 32))
	aF = -1
	d = int32(uint32(U)>>(uint(aD)%32))&(aE|base.B2i32(U&int32(int64(aF<<(uint(aD)%32))^int64(aF)) != 0))&1 + (s | aE)
	goto a
G:
	if i != 2139095040 {
		goto J
	}
	aA = 0
K:
	d = s | aA | 31744
	goto a
J:
	aA = int32(uint32(i)>>13)&511 | 512
	goto K
H:
	d = s | 31744
	goto a
I:
	aB = int32(uint32(i) >> 13)
	d = (aB|base.B2i32(i&4095 != 0))&int32(uint32(i)>>12)&1 + (aB - 114688 | s)
	goto a
r:
	t = base.I32_wrap_i64(int64(uint64(k)>>48)) & 32768
	o = base.I32_wrap_i64(int64(uint64(k) >> 32))
	u = o & 2147483647
	if 2146435072 <= uint32(u) {
		goto L
	}
	if 1089470464 <= uint32(u) {
		goto M
	}
	aH = base.I32_wrap_i64(k)
	if 1058013184 <= uint32(u) {
		goto N
	}
	if uint32(u) < 1046478848 {
		X = t
		goto g
	}
	V = o&1048575 | 1048576
	aJ = int32(uint32(u) >> 20)
	aK = 1018 - aJ
	aL = int32(uint32(V) >> (uint(1019-aJ) % 32))
	aM = -1
	d = int32(uint32(V)>>(uint(aK)%32))&(aL|base.B2i32(V&int32(int64(aM<<(uint(aK)%32))^int64(aM))|aH != 0))&1 + (t | aL)
	goto a
L:
	if k&4503599627370495 == 0 {
		goto O
	}
	aG = int32(uint32(o)>>10)&511 | 512
P:
	d = t | aG | 31744
	goto a
O:
	aG = 0
	goto P
M:
	d = t | 31744
	goto a
N:
	aI = int32(uint32(o) >> 10)
	d = (aI|base.B2i32(o&511|aH != 0))&int32(uint32(o)>>9)&1 + (aI&2097151 - 1032192 | t)
	goto a
s:
	d = 0
	goto a
t:
	if base.I32_wrap_i64(k) != 0 {
		goto Q
	}
	g = 0
R:
	if 2139095040 <= uint32(g) {
		goto S
	}
	if 1199570943 < uint32(g) {
		goto T
	}
	if 947912704 <= uint32(g) {
		goto U
	}
	if uint32(g) < 855638016 {
		goto V
	}
	W = g&8388607 | 8388608
	aP = int32(uint32(g) >> 23)
	aQ = 125 - aP
	aR = int32(uint32(W) >> (uint(126-aP) % 32))
	aS = -1
	d = int32(uint32(W)>>(uint(aQ)%32))&(aR|base.B2i32(W&int32(int64(aS<<(uint(aQ)%32))^int64(aS)) != 0))&1 + aR
	goto a
Q:
	g = 1065353216
	goto R
S:
	if g == 2139095040 {
		goto W
	}
	aN = int32(uint32(g)>>13)&511 | 32256
X:
	d = aN
	goto a
W:
	aN = 31744
	goto X
T:
	d = 31744
	goto a
U:
	aO = int32(uint32(g) >> 13)
	d = aO + (aO|base.B2i32(g&4095 != 0))&int32(uint32(g)>>12)&1 - 114688
	goto a
V:
	d = 0
	goto a
u:
	e = c + 32
	aW = c + 56
	if n == 1 {
		goto Y
	}
Z:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = 1
	if n == aX {
		goto aa
	}
	aa = n + E
	if base.B2i32(uint32(aa) < uint32(n))|base.B2i32(134217727 < uint32(aa)) != 0 {
		ab = 0
		goto k
	}
	a0 = 1
	a1 = 3
	ab = int32(uint32(a0<<(uint(0-base.I32_clz(aa<<(uint(a1)%32)-a0))%32)) >> (uint(a1) % 32))
k:
	p = ab
l:
	if p == 0 {
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bW != aW {
		goto ac
	}
	ad = p
ad:
	m.StepsLeft = b - 1
	F = Fn163(m, e, ad)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto ae
	}
af:
	af = base.B2i32(F != 0)
m:
	if af == 0 {
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a6 = b0
	a7 = b1
	goto v
ac:
	m.StepsLeft = b - 1
	H = Fn163(m, e, p)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto ah
	}
ai:
	af = base.B2i32(H != 0)
	goto m
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU == aW {
		ad = 16
		goto ad
	}
	goto Z
aa:
	if E == 0 {
		ab = aX
		goto k
	}
	if 134217727 < uint32(E) {
		p = 0
		goto l
	}
	Z = 1
	aY = E << (uint(Z) % 32)
	aZ = aY << 3
	p = base.B2i32(7 < uint32(Z<<(uint(0-base.I32_clz(aZ-Z))%32)-aZ)) | aY
	goto l
ab:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&1 != 0 {
		goto aj
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+74)) = uint8(bV)
ak:
	af = 0
	goto m
aj:
	m.StepsLeft = b - 1
	Fn6732(m, ac&-2)
	a = m.M
	b = m.StepsLeft
	goto ak
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = G + a2
	if !(uint32(a3) < uint32(a2+bX<<3)) {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
		goto af
	}
	cf = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(G+F))) = cf
	G = G + 8
	goto al
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = 0
	ae = a4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = I + a4
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(uint32(a5) < uint32(ae+bY<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, ae)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
		goto ai
	}
	cg = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(I+H))) = cg
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = I + 8
	ae = bZ
	goto am
ag:
	au = 0
	goto F
x:
	at = 1
	goto j
an:
	at = 0
	goto j
n:
	goto an
z:
	if O == -489626271744 {
		goto ao
	}
	m.StepsLeft = b - 1
	b7 = Fn1672(m, l0, bc, c+120)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto n
	}
ap:
	ck = *(*float64)(unsafe.Add(a, uint32(c)+120))
	P = base.I64_reinterpret_f64(ck)
	A = base.I32_wrap_i64(int64(uint64(P)>>48)) & 32768
	r = base.I32_wrap_i64(int64(uint64(P) >> 32))
	B = r & 2147483647
	if 2146435072 <= uint32(B) {
		goto aq
	}
	if 1089470464 <= uint32(B) {
		goto ar
	}
	bD = base.I32_wrap_i64(P)
	if 1058013184 <= uint32(B) {
		goto as
	}
	if 1046478848 <= uint32(B) {
		goto at
	}
	bJ = A
au:
	K = bJ
d:
	bK = K
	goto E
A:
	bf = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(l)))
	w = int32(uint32(bf)>>16) & 32768
	j = bf & 2147483647
	if 2139095040 <= uint32(j) {
		goto av
	}
	if 1199570944 <= uint32(j) {
		goto aw
	}
	if 947912704 <= uint32(j) {
		goto ax
	}
	if uint32(j) < 855638016 {
		ao = w
		goto i
	}
	al = j&8388607 | 8388608
	bi = int32(uint32(j) >> 23)
	bj = 125 - bi
	bk = int32(uint32(al) >> (uint(126-bi) % 32))
	bl = -1
	f = int32(uint32(al)>>(uint(bj)%32))&(bk|base.B2i32(al&int32(int64(bl<<(uint(bj)%32))^int64(bl)) != 0))&1 + (w | bk)
	goto b
av:
	if j != 2139095040 {
		goto ay
	}
	bg = 0
az:
	f = w | bg | 31744
	goto b
ay:
	bg = int32(uint32(j)>>13)&511 | 512
	goto az
aw:
	f = w | 31744
	goto b
ax:
	bh = int32(uint32(j) >> 13)
	f = (bh|base.B2i32(j&4095 != 0))&int32(uint32(j)>>12)&1 + (bh - 114688 | w)
	goto b
B:
	x = base.I32_wrap_i64(int64(uint64(l)>>48)) & 32768
	q = base.I32_wrap_i64(int64(uint64(l) >> 32))
	y = q & 2147483647
	if 2146435072 <= uint32(y) {
		goto aA
	}
	if 1089470464 <= uint32(y) {
		goto aB
	}
	bn = base.I32_wrap_i64(l)
	if 1058013184 <= uint32(y) {
		goto aC
	}
	if uint32(y) < 1046478848 {
		ao = x
		goto i
	}
	am = q&1048575 | 1048576
	bp = int32(uint32(y) >> 20)
	bq = 1018 - bp
	br = int32(uint32(am) >> (uint(1019-bp) % 32))
	bs = -1
	f = int32(uint32(am)>>(uint(bq)%32))&(br|base.B2i32(am&int32(int64(bs<<(uint(bq)%32))^int64(bs))|bn != 0))&1 + (x | br)
	goto b
aA:
	if l&4503599627370495 == 0 {
		goto aD
	}
	bm = int32(uint32(q)>>10)&511 | 512
aE:
	f = x | bm | 31744
	goto b
aD:
	bm = 0
	goto aE
aB:
	f = x | 31744
	goto b
aC:
	bo = int32(uint32(q) >> 10)
	f = (bo|base.B2i32(q&511|bn != 0))&int32(uint32(q)>>9)&1 + (bo&2097151 - 1032192 | x)
	goto b
C:
	f = 0
	goto b
D:
	if base.I32_wrap_i64(l) != 0 {
		goto aF
	}
	h = 0
aG:
	if 2139095040 <= uint32(h) {
		goto aH
	}
	if 1199570943 < uint32(h) {
		goto aI
	}
	if 947912704 <= uint32(h) {
		goto aJ
	}
	if uint32(h) < 855638016 {
		goto aK
	}
	an = h&8388607 | 8388608
	bv = int32(uint32(h) >> 23)
	bw = 125 - bv
	bx = int32(uint32(an) >> (uint(126-bv) % 32))
	by = -1
	f = int32(uint32(an)>>(uint(bw)%32))&(bx|base.B2i32(an&int32(int64(by<<(uint(bw)%32))^int64(by)) != 0))&1 + bx
	goto b
aF:
	h = 1065353216
	goto aG
aH:
	if h == 2139095040 {
		goto aL
	}
	bt = int32(uint32(h)>>13)&511 | 32256
aM:
	f = bt
	goto b
aL:
	bt = 31744
	goto aM
aI:
	f = 31744
	goto b
aJ:
	bu = int32(uint32(h) >> 13)
	f = bu + (bu|base.B2i32(h&4095 != 0))&int32(uint32(h)>>12)&1 - 114688
	goto b
aK:
	f = 0
	goto b
ao:
	ap = base.I32_wrap_i64(N)
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bz&16 == 0 {
		goto aN
	}
	J = ap
	z = bz
aO:
	if z&2048 != 0 {
		ay = base.F64_convert_i32_u(int32(uint32(z) >> 16))
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if z&64 != 0 {
		goto aP
	}
	ar = b6
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if z&1024 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	cj = Fn1803(m, ar, bA)
	a = m.M
	b = m.StepsLeft
	ay = cj
o:
	*(*float64)(unsafe.Add(a, uint32(c+120))) = ay
	bB = 1
aS:
	if bB != 0 {
		goto ap
	}
	goto n
aN:
	m.StepsLeft = b - 1
	aq = Fn5955(m, ap, l0)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
		J = aq
		z = b5
		goto aO
	}
	bB = 0
	goto aS
aP:
	ar = J + 8
	goto aQ
aR:
	m.StepsLeft = b - 1
	ci = Fn1801(m, ar, bA)
	a = m.M
	b = m.StepsLeft
	ay = ci
	goto o
aq:
	if P&4503599627370495 == 0 {
		goto aT
	}
	bC = int32(uint32(r)>>10)&511 | 512
aU:
	K = A | bC | 31744
	goto d
aT:
	bC = 0
	goto aU
ar:
	K = A | 31744
	goto d
as:
	bE = int32(uint32(r) >> 10)
	K = (bE|base.B2i32(r&511|bD != 0))&int32(uint32(r)>>9)&1 + (bE&2097151 - 1032192 | A)
	goto d
at:
	as = r&1048575 | 1048576
	bF = int32(uint32(B) >> 20)
	bG = 1018 - bF
	bH = int32(uint32(as) >> (uint(1019-bF) % 32))
	bI = -1
	bJ = int32(uint32(as)>>(uint(bG)%32))&(bH|base.B2i32(as&int32(int64(bI<<(uint(bG)%32))^int64(bI))|bD != 0))&1 + (bH | A)
	goto au
}
func Fn5861(m *base.Module, l0 int32) int32 {
	H := m.M
	var c, h int64
	var n, e, b, o, p, i, q, r, s, t, f, d, g, u, v, w int32
	var j, x, y, z, A, a, B, C, k, D, E, F, G, l int32
	c = *(*int64)(unsafe.Add(H, uint32(l0)))
	h = c & -4294967296
	if h == -541165879296 {
		goto b
	}
	if uint64(c) <= 18446743528248705023 {
		goto c
	}
	if h == -532575944704 {
		goto d
	}
	if h == -515396075520 {
		goto e
	}
	l = 32256
a:
	return l
b:
	n = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(c)))
	e = int32(uint32(n)>>16) & 32768
	b = n & 2147483647
	if 2139095040 <= uint32(b) {
		goto f
	}
	if 1199570944 <= uint32(b) {
		goto g
	}
	if 947912704 <= uint32(b) {
		goto h
	}
	if uint32(b) < 855638016 {
		l = e
		goto a
	}
	i = b&8388607 | 8388608
	q = int32(uint32(b) >> 23)
	r = 125 - q
	s = int32(uint32(i) >> (uint(126-q) % 32))
	t = -1
	return int32(uint32(i)>>(uint(r)%32))&(s|base.B2i32(i&int32(int64(t<<(uint(r)%32))^int64(t)) != 0))&1 + (e | s)
f:
	if b != 2139095040 {
		goto i
	}
	o = 0
j:
	return e | o | 31744
i:
	o = int32(uint32(b)>>13)&511 | 512
	goto j
g:
	return e | 31744
h:
	p = int32(uint32(b) >> 13)
	return (p|base.B2i32(b&4095 != 0))&int32(uint32(b)>>12)&1 + (p - 114688 | e)
c:
	f = base.I32_wrap_i64(int64(uint64(c)>>48)) & 32768
	d = base.I32_wrap_i64(int64(uint64(c) >> 32))
	g = d & 2147483647
	if 2146435072 <= uint32(g) {
		goto k
	}
	if 1089470464 <= uint32(g) {
		goto l
	}
	v = base.I32_wrap_i64(c)
	if 1058013184 <= uint32(g) {
		goto m
	}
	if uint32(g) < 1046478848 {
		l = f
		goto a
	}
	j = d&1048575 | 1048576
	x = int32(uint32(g) >> 20)
	y = 1018 - x
	z = int32(uint32(j) >> (uint(1019-x) % 32))
	A = -1
	return int32(uint32(j)>>(uint(y)%32))&(z|base.B2i32(j&int32(int64(A<<(uint(y)%32))^int64(A))|v != 0))&1 + (f | z)
k:
	if c&4503599627370495 == 0 {
		goto n
	}
	u = int32(uint32(d)>>10)&511 | 512
o:
	return f | u | 31744
n:
	u = 0
	goto o
l:
	return f | 31744
m:
	w = int32(uint32(d) >> 10)
	return (w|base.B2i32(d&511|v != 0))&int32(uint32(d)>>9)&1 + (w&2097151 - 1032192 | f)
d:
	return 0
e:
	if base.I32_wrap_i64(c) != 0 {
		goto p
	}
	a = 0
q:
	if 2139095040 <= uint32(a) {
		goto r
	}
	if 1199570943 < uint32(a) {
		goto s
	}
	if 947912704 <= uint32(a) {
		goto t
	}
	if uint32(a) < 855638016 {
		goto u
	}
	k = a&8388607 | 8388608
	D = int32(uint32(a) >> 23)
	E = 125 - D
	F = int32(uint32(k) >> (uint(126-D) % 32))
	G = -1
	return int32(uint32(k)>>(uint(E)%32))&(F|base.B2i32(k&int32(int64(G<<(uint(E)%32))^int64(G)) != 0))&1 + F
p:
	a = 1065353216
	goto q
r:
	if a == 2139095040 {
		goto v
	}
	B = int32(uint32(a)>>13)&511 | 32256
w:
	return B
v:
	B = 31744
	goto w
s:
	return 31744
t:
	C = int32(uint32(a) >> 13)
	return C + (C|base.B2i32(a&4095 != 0))&int32(uint32(a)>>12)&1 - 114688
u:
	return 0
}
func Fn5928(m *base.Module, l0 int32) int32 {
	var a2 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, a3, f, a4, a5, g, ac, a6, ad, j, ae, af, ag int32
	var v, k, e, l, ah, ai, w, x, aj, a7, ak, y, z, A, al, am int32
	var an, B, ao, C, ap, aq, ar, as, at, au, D, n, av, E, aw, ax int32
	var a8, ay, F, G, H, az, aA, aB, I, aC, J, aD, aE, aF, K, aG int32
	var L, o, a9, p, d, q, ba, h, bb, aH, bc, N, i, bd, aI, be int32
	var aJ, aK, bf, bg, r, bh, O, s, aL, bi, aM, aN, t, bj, aO, aP int32
	var aQ, aR, P, Q, R, S, T, bk, U, u, bl, V, W, bm, aS, aT int32
	var bn, bo, aU, bp, bq, aV, br, bs, bt, bu, X, bv, bw, aW, bx, by int32
	var aX, aY, bz, bA, aZ, bB, bC, a0, bD, bE, bF, bG, Y, bH, bI, a1 int32
	var bJ int32
	_, _, _, _, _, _ = bh, bl, bv, bx, bH, bJ
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return l0
o:
	by = m.G1
	aX = 40
	*(*int32)(unsafe.Add(a, uint32(by+aX))) = W
	aY = 8530192
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aX)))
	m.StepsLeft = b - 1
	aZ = Fn927(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, _consts[43]))
	if bB < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bC = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a0 = bC
q:
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	bE = *(*int32)(unsafe.Add(a, _consts[45]))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bF == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bG = Fn1018(m, aY)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	bH = Fn985(m, aY, bG, 1, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Y)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	bI = Fn1018(m, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = 25925896
	m.StepsLeft = b - 1
	bJ = Fn985(m, aZ, bI, 1, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = bE
	*(*int32)(unsafe.Add(a, _consts[44])) = bD
	if base.B2i32(a0 == 0) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606914
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bm = m.G1
	aS = 40
	*(*int32)(unsafe.Add(a, uint32(bm+aS))) = aa
	aT = 8530256
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aS)))
	m.StepsLeft = b - 1
	aU = Fn927(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, _consts[43]))
	if bp < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bq = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aV = bq
y:
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	bs = *(*int32)(unsafe.Add(a, _consts[45]))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bt == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bu = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	bv = Fn985(m, aT, bu, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, X)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	bw = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	bx = Fn985(m, aU, bw, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = bs
	*(*int32)(unsafe.Add(a, _consts[44])) = br
	if base.B2i32(aV == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	aa = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a3 - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a4 != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = -2
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = a6 * -1640531527
	if uint32(ad) <= 1 {
		goto C
	}
	j = ad & ac
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	af = int32(uint32(j) >> (uint(ae) % 32))
	ag = af << 2
	v = g + ag
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	if k == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 32 - ae
	if g != 0 {
		goto E
	}
	ai = 0
F:
	w = g + ai<<2
	if k&-2 != j {
		goto e
	}
	x = ag + w
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if a7 != e {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == l {
		p = k
		d = x
		q = v
		goto f
	}
	y = 0
	if e == y {
		C = y
		goto g
	}
	z = ak
	A = l
	al = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am == an {
		goto H
	}
	C = am - an
g:
	if C == 0 {
		p = k
		d = x
		q = v
		goto f
	}
e:
	ap = -1
	aq = int32(int64(ap<<(uint(ah)%32)) ^ int64(ap))
	ar = aq & (af + 1)
	as = ar << 2
	at = g + as
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto a
	}
	D = 2
	n = as + w
	av = au
	E = at
	aw = ar
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av&-2 != j {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a8 != e {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == l {
		L = n
		o = E
		goto i
	}
	F = 0
	if e == F {
		J = F
		goto j
	}
	G = ay
	H = l
	az = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aA == aB {
		goto K
	}
	J = aA - aB
j:
	if J == 0 {
		L = n
		o = E
		goto i
	}
h:
	aD = (D + aw) & aq
	aE = aD << 2
	aF = w + aE
	K = aE + g
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if aG != 0 {
		D = D + 1
		n = aF
		av = aG
		E = K
		aw = aD
		goto I
	}
	L = aF
	o = K
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = a9
	d = L
	q = o
f:
	if uint32(p) < 2 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba != f {
		goto a
	}
	if p&1 != 0 {
		goto L
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if i == N {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bd != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if aI != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
k:
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = 1
	aK = be - aJ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aK
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bg != 0 {
		goto O
	}
	r = 0
P:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aK)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bh = Fn5929(m, c+24, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
d:
	O = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = s & 128
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = s & 15
	if aM == O {
		Q = O
		R = O
		goto b
	}
	aN = m.G1
	t = aN + 52
	bj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bj != aO&1073741823 {
		V = 63
		goto c
	}
	if s&3 != 1 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aP == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP - 1
	W = 0
Q:
	if W != 0 {
		goto o
	}
	goto n
C:
	j = ac
	goto D
E:
	ai = int32(1) << (uint(ah) % 32)
	goto F
H:
	B = 1
	ao = al - B
	if ao != 0 {
		z = z + B
		A = A + B
		al = ao
		goto G
	}
	C = y
	goto g
K:
	I = 1
	aC = az - I
	if aC != 0 {
		G = G + I
		H = H + I
		az = aC
		goto J
	}
	J = F
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if h != 0 {
		goto R
	}
S:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bc + 1
	goto k
R:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bb != 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if aH != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto U
M:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	r = aJ << (uint(32-bf) % 32)
	goto P
c:
	W = V
	goto Q
b:
	S = c + 4
V:
	a2++
	if a2&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(T), base.Ui32(Q)))
	if T != bk {
		goto V
	}
	U = 0
	if base.B2i32(aM == U)|base.B2i32(aL == U) == U {
		goto W
	}
X:
	u = 0
	if base.B2i32(bi == u)&base.B2i32(u <= T) != 0 {
		V = u
		goto c
	}
	bl = base.AtomicNotify(m, S, int32(0), int32(1))
	V = u
	goto c
l:
	if aL != 0 {
		goto Y
	}
Z:
	aQ = aO << 1 & (s << 29) >> 31 & 2147483647
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	if P == aN+124 {
		Q = aQ
		R = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P-4))) = aR
	Q = aQ
	R = t
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = c + 16
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = 0
	goto X
x:
	aV = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
p:
	a0 = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, o, al, c, p, am, q, r, an, s, h, d, ao, ap, aq, G int32
	var H, ar, as, I, at, J, K, au, i, e, av, aw, t, j, u, v int32
	var ax, L, N, w, O, x, P, Q, R, k, S, ay, y, T, az, U int32
	var V, W, aA, z, X, aB, Y, Z, aC, aD, A, l, f, aE, aF, aG int32
	var aa, ab, aH, aI, ac, aJ, ad, ae, aK, B, C, aL, aM, af, n, aN int32
	var aO, ag, ah, ai, D, aj, g, ak, aP, aQ, E int32
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F&16 == 0 {
		goto f
	}
	c = l2
	p = F
g:
	if p&8 == 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&1024 != 0 {
		goto j
	}
	if r&32 != 0 {
		goto k
	}
	x = c
	P = r
l:
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k = *(*int32)(unsafe.Add(a, uint32(Q)+256))
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if W == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+80))
	z = aA
	X = W << 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(R-aB) <= 1048575 {
		goto b
	}
	Y = 4
	Z = X - Y
	if Z != 0 {
		z = z + Y
		X = Z
		goto o
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&64 != 0 {
		goto p
	}
	ag = aN
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&32 != 0 {
		goto r
	}
	g = c
	ak = ah
s:
	aP = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aP == 0 {
		E = g
		goto d
	}
	aQ = ak | 32768
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aQ))
	E = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	o = Fn5955(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(o)))
		c = o
		p = al
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	am = p | 16384
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(am))
	goto i
t:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if an != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 103079215104
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 | s
	h = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	d = q << (uint(s) % 32)
	if d != 0 {
		goto v
	}
	i = h
	e = q
w:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw&64 != 0 {
		goto x
	}
	t = av
y:
	if t != 0 {
		goto z
	}
	j = 1
A:
	if uint32(e) <= 15 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn316(m, j, e, i, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	E = c
	goto d
v:
	if uint32(d) < 25 {
		goto C
	}
	m.StepsLeft = b - 1
	ao = Fn11124(m, l0+20, d, 32)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = ap
	H = aq
E:
	if d != 0 {
		goto F
	}
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ar + d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if as == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 0 {
		m.StepsLeft = b
		return 0
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = I
	e = au
	goto w
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if at == 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != J {
		goto I
	}
J:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K)
	m.StepsLeft = b
	return K
C:
	G = h
	H = 0
	goto E
F:
	base.MemoryFill(m, G+H, int32(0), d)
	goto G
H:
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto J
x:
	t = c + 8
	goto y
z:
	j = t
	goto A
B:
	if e == 0 {
		goto e
	}
	u = j
	v = i
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ax)
	L = u + 1
	if uint32(L) < uint32(j+e) {
		u = L
		v = v + 2
		goto K
	}
	goto e
k:
	N = c
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O&32 != 0 {
		N = w
		goto L
	}
	x = w
	P = O
	goto l
b:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aC == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = ay
	T = S << 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(R-az) <= 1048575 {
		goto b
	}
	U = 4
	V = T - U
	if V != 0 {
		y = y + U
		T = V
		goto N
	}
	goto n
a:
	m.StepsLeft = b
	return n
O:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 103079215104
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1 | A
	l = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	f = aD << (uint(A) % 32)
	if f != 0 {
		goto P
	}
	B = l
	C = 0
Q:
	if C != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	n = 1
	goto a
P:
	if uint32(f) < 25 {
		goto T
	}
	m.StepsLeft = b - 1
	aE = Fn5970(m, l0+20, f)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = aF
	ab = aG
V:
	if f != 0 {
		goto W
	}
X:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aH + f
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aI == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == 0 {
		n = 0
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = ac
	C = aK << 1
	goto Q
U:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aJ == 0 {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != ad {
		goto Z
	}
aa:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ae)
	n = ae
	goto a
T:
	aa = l
	ab = 0
	goto V
W:
	base.MemoryFill(m, aa+ab, int32(0), f)
	goto X
Y:
	n = 0
	goto a
Z:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto aa
R:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&64 != 0 {
		goto ab
	}
	af = aL
ac:
	base.MemoryCopy(m, B, af, C)
	goto S
ab:
	af = c + 8
	goto ac
p:
	ag = c + 8
	goto q
r:
	ai = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if aj&32 != 0 {
		ai = D
		goto ad
	}
	g = D
	ak = aj
	goto s
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aL, d, g, aM, aN, aO, c, t, u, ah, aP, h, ai, v, aQ int32
	var U, V, aj, i, ak, w, aR, aS, x, aT, aU, aV, al, aW, W, y int32
	var aX, aY, j, am, aZ, an, a0, a1, X, ao, e, Y, a2, a3, a4, z int32
	var a5, k, A, B, a6, Z, aa, ap, l, C, a7, f, D, ab, aq, E int32
	var n, ar, F, G, a8, as, at, au, H, I, a9, av, aw, J, ba, ax int32
	var bb, ac, K, bc, bd, ay, L, az, be, N, aA, aB, aC, bf, bg, aD int32
	var ad, O, P, aE, bh, o, aF, Q, bi, ae, af, aG, p, aH, R, bj int32
	var bk, S, bl, bm, bn, aI, bo, ag, T, bp, bq, q, aJ, br, aK, bs int32
	var r int32
	var bt, bu int64
	s = 0
	aL = m.G0
	d = aL - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g < s {
		r = s
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aM<<28&-2147483648|g) | base.I64_extend_i32_u(l1)<<32
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aN != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, bs)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aO == 0 {
		goto c
	}
	c = l0 + 4
	t = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 8 - t
	ah = d + 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if g == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a1) < 3 {
		goto r
	}
	X = a0
s:
	if X != 0 {
		goto t
	}
	ao = 4
u:
	e = l0 + 8
	Y = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ao+Y<<2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a3 == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a4 == 0 {
		goto c
	}
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto c
	}
	A = 4 - z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	C = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a7 == B {
		goto z
	}
	ax = B
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = bb + ax*12
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = k
	if uint32(k) < uint32(A) {
		goto B
	}
	K = A
C:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ac))) = C
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd + K
	N = K
	aA = C
D:
	if N != 0 {
		goto E
	}
F:
	aB = z + N
	if uint32(aB) < 4 {
		z = aB
		goto w
	}
	aC = Y + 1
	if aC != g {
		Y = aC
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bg == 0 {
		goto c
	}
	aD = 1
	ad = g << 2 & 4
	if ad == 0 {
		r = aD
		goto a
	}
	O = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ad - O
	aE = d + 12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bh != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if am != 0 {
		goto I
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = aZ + t
	if uint32(an) < 8 {
		t = an
		goto n
	}
	goto p
K:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto d
L:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h == 0 {
		goto M
	}
	ai = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	U = aQ + v*12
	V = *(*int32)(unsafe.Add(a, uint32(U-4)))
	aj = U - 8
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(V) < uint32(i) {
		goto L
	}
	if i == V {
		goto h
	}
	ak = V - i
	if uint32(ak) < uint32(u) {
		goto N
	}
	w = u
O:
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + i
	aR = *(*int32)(unsafe.Add(a, uint32(U-12)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aS + w
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	j = aR + i
	goto d
h:
	m.StepsLeft = b - 1
	x = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aT == v {
		goto Q
	}
	al = v
R:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = aW + al*12
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = h
	if uint32(h) < uint32(u) {
		goto S
	}
	y = u
T:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY + y
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	j = x
	goto d
N:
	w = ak
	goto O
P:
	j = 0
	goto d
Q:
	m.StepsLeft = b - 1
	aU = Fn2399(m, ai)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = aV
	goto R
S:
	y = h
	goto T
I:
	base.MemoryCopy(m, j, t+d, am)
	goto J
q:
	r = 1
	goto a
r:
	X = l2 + 8
	goto s
t:
	ao = X
	goto u
U:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	ay = aa - l
	if uint32(ay) < uint32(A) {
		goto W
	}
	L = A
X:
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + l
	az = *(*int32)(unsafe.Add(a, uint32(Z-12)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = be + L
	if az == 0 {
		goto b
	}
	N = L
	aA = az + l
	goto D
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = a6 + B*12
	aa = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	ap = Z - 8
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(aa) < uint32(l) {
		goto m
	}
	if l != aa {
		goto V
	}
	goto y
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == l0+20 {
		E = 2
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		E = 1
		goto i
	}
	if 89478485 < uint32(D) {
		goto Y
	}
	ab = 1
	aq = D * 24
	E = D<<(uint(ab)%32) | base.B2i32(11 < uint32(ab<<(uint(0-base.I32_clz(aq-ab))%32)-aq))
i:
	m.StepsLeft = b - 1
	n = Fn1061(m, E*12)
	a = m.M
	b = m.StepsLeft
	if l0+20 == f {
		goto Z
	}
	if n == 0 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	J = 1
g:
	if J == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = ba
	goto A
Y:
	J = 0
	goto g
Z:
	if n == 0 {
		goto ad
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 0 {
		goto j
	}
	F = n
	G = f
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a8
	bt = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(F))) = bt
	as = 12
	at = G + as
	if uint32(at) < uint32(f+ar*12) {
		F = F + as
		G = at
		goto ae
	}
	goto j
ad:
	J = 0
	goto g
aa:
	J = 0
	goto g
ab:
	H = f
	I = n
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a9
	bu = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(I))) = bu
	av = 12
	aw = H + av
	if uint32(aw) < uint32(f+au*12) {
		H = aw
		I = I + av
		goto af
	}
	goto ac
B:
	K = k
	goto C
W:
	L = ay
	goto X
E:
	base.MemoryCopy(m, aA, z+d, N)
	goto F
ag:
	r = aD
	goto a
e:
	if q == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto ah
	}
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = br + O
	if uint32(aK) < uint32(ad) {
		O = aK
		goto G
	}
	goto ag
aj:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto e
ak:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
H:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto al
	}
	aF = l0 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	ae = bi + Q*12
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	aG = ae - 8
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(af) < uint32(p) {
		goto ak
	}
	if p == af {
		goto k
	}
	aH = af - p
	if uint32(aH) < uint32(P) {
		goto am
	}
	R = P
an:
	*(*int32)(unsafe.Add(a, uint32(aG))) = R + p
	bj = *(*int32)(unsafe.Add(a, uint32(ae-12)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk + R
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	q = bj + p
	goto e
k:
	m.StepsLeft = b - 1
	S = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl == Q {
		goto ap
	}
	aI = Q
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = bo + aI*12
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	if uint32(o) < uint32(P) {
		goto ar
	}
	T = P
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ag))) = S
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp + 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bq + T
	*(*int32)(unsafe.Add(a, uint32(aE))) = T
	q = S
	goto e
am:
	R = aH
	goto an
ao:
	q = 0
	goto e
ap:
	m.StepsLeft = b - 1
	bm = Fn2399(m, aF)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = bn
	goto aq
ar:
	T = o
	goto as
ah:
	base.MemoryCopy(m, q, O+d, aJ)
	goto ai
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bc, ah, d3, d4, d5, d6, bd, d7, be, bf, d8, bg, ai, aj, bh, t int32
	var s, d9, ea, ak, bi, bj, bk, bl, bm, bn, al, am, bo, eb, bp, y int32
	var c, bq, br, an, bs, bt, bu, bv, z, bw, bx, ao, ap, by, ec, d int32
	var bz, bA, aq, bB, bC, bD, bE, A, bF, bG, ar, as, bH, ed, bI, B int32
	var e, bJ, bK, at, bL, bM, bN, bO, C, bP, bQ, au, av, bR, ee, f int32
	var bS, bT, aw, bU, bV, bW, bX, D, bY, bZ, ax, ay, b0, ef, b1, E int32
	var g, b2, b3, az, b4, b5, b6, b7, F, b8, aA, aB, b9, eg, h, ca int32
	var cb, aC, cc, cd, ce, cf, G, cg, aD, aE, ch, ci, H, i, cj, ck int32
	var aF, cl, cm, cn, co, I, cp, aG, aH, cq, J, v, K, cr, cs, ct int32
	var aI, cu, cv, cw, cx, L, cy, cz, cA, u, eh, ei, aJ, cB, cC, cD int32
	var ej, cE, cF, ek, N, el, em, w, cG, ac, en, cH, cI, eo, ep, eq int32
	var er, es, et, aK, ad, j, cJ, eu, ev, aL, cK, cL, cM, cN, aM, aN int32
	var cO, ew, cP, O, k, cQ, cR, aO, cS, cT, cU, cV, P, cW, cX, aP int32
	var aQ, cY, ex, l, cZ, c0, aR, c1, c2, c3, c4, Q, c5, c6, aS, aT int32
	var c7, ey, c8, R, n, c9, da, aU, db, dc, dd, de, S, df, dg, aV int32
	var aW, dh, ez, o, di, dj, aX, dk, dl, dm, dn, T, do, dp, aY, aZ int32
	var dq, eA, dr, U, p, ds, dt, a0, du, dv, dw, dx, V, dy, a1, a2 int32
	var dz, eB, q, dA, dB, a3, dC, dD, dE, dF, W, dG, a4, a5, dH, dI int32
	var X, r, dJ, dK, a6, dL, dM, dN, dO, Y, dP, a7, a8, dQ, Z, x int32
	var aa, dR, dS, dT, a9, dU, dV, dW, dX, ab, dY, ae int32
	var ba, bb, dZ, d0, af, d1, d2, ag int64
	bc = 0
	if l2 == bc {
		goto A
	}
	ba = *(*int64)(unsafe.Add(b, uint32(l0+16)))
	if ba&-4294967296 != -498216206336 {
		goto x
	}
	ah = l1 + 16
	bb = *(*int64)(unsafe.Add(b, uint32(ah)))
	if bb&-4294967296 != -498216206336 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(d3-16))))
	if d4&8 == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(d5-16))))
	if d6&8 == 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(ba)+16)))
	d7 = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if d7 != 0 {
		goto B
	}
	be = 24
C:
	bf = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(bb)+16)))
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if d8 != 0 {
		goto D
	}
	bg = 24
E:
	if bd+be != bf+bg {
		ai = ah
		goto u
	}
z:
	cz = 1
	d1 = *(*int64)(unsafe.Add(b, uint32(l0+40)))
	if d1&-4294967296 != -523986010112 {
		goto F
	}
	cA = 0
G:
	u = l3<<(uint(cz)%32) + cA
	eh = *(*int32)(unsafe.Add(b, uint32(l1)))
	ei = *(*int32)(unsafe.Add(b, uint32(eh)))
	aJ = *(*int32)(unsafe.Add(b, uint32(ei)))
	cB = 25494368
	if uint32(aJ) < uint32(cB) {
		goto H
	}
	cC = cB
I:
	if uint32(aJ) < 25494080 {
		goto J
	}
	cD = cC
K:
	ej = base.I32_div_s(aJ-cD, int32(24))
	switch ej {
	case 0, 1, 8:
		N = cz
		goto c
	case 2, 3:
		goto L
	case 4, 5, 6:
		goto M
	case 7, 9, 10, 13:
		goto N
	case 11:
		goto O
	default:
	case 14:
		goto P
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return ae
u:
	aj = 1
	dZ = *(*int64)(unsafe.Add(b, uint32(l0+40)))
	if dZ&-4294967296 != -523986010112 {
		goto Q
	}
	bh = 0
R:
	t = l3<<(uint(aj)%32) + bh
	d0 = *(*int64)(unsafe.Add(b, uint32(ai)+24))
	if d0&-4294967296 != -523986010112 {
		goto S
	}
	s = 0
T:
	d9 = *(*int32)(unsafe.Add(b, uint32(l1)))
	ea = *(*int32)(unsafe.Add(b, uint32(d9)))
	ak = *(*int32)(unsafe.Add(b, uint32(ea)))
	bi = 25494368
	if uint32(ak) < uint32(bi) {
		goto U
	}
	bj = bi
V:
	if uint32(ak) < 25494080 {
		goto W
	}
	bk = bj
X:
	bl = ak - bk
	if bl == 264 {
		goto Y
	}
	bn = base.I32_div_s(bl, int32(24))
	switch bn {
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
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.I32_wrap_i64(ba) == base.I32_wrap_i64(bb) {
		goto z
	}
	ai = ah
	goto u
x:
	if l0 == l1 {
		goto z
	}
	ai = l1 + 16
	goto u
B:
	be = 96
	goto C
D:
	bg = 96
	goto E
Q:
	bh = base.I32_wrap_i64(dZ)
	goto R
S:
	s = base.I32_wrap_i64(d0)
	goto T
U:
	bj = 25494080
	goto V
W:
	bk = 25493792
	goto X
Y:
	bm = l2 << 1
	if bm == 0 {
		ae = aj
		goto d
	}
	base.MemoryCopy(m, t, s, bm)
	m.StepsLeft = a
	return 1
ah:
	ae = aj
	goto d
a:
	goto ah
ag:
	aG = t
	aH = s
	cq = l2
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int64)(unsafe.Add(b, uint32(aH)))
	J = base.I32_wrap_i64(int64(uint64(af)>>48)) & 32768
	v = base.I32_wrap_i64(int64(uint64(af) >> 32))
	K = v & 2147483647
	if 2146435072 <= uint32(K) {
		goto aj
	}
	if 1089470464 <= uint32(K) {
		goto ak
	}
	cs = base.I32_wrap_i64(af)
	if 1058013184 <= uint32(K) {
		goto al
	}
	if uint32(K) < 1046478848 {
		L = J
		goto e
	}
	aI = v&1048575 | 1048576
	cu = int32(uint32(K) >> 20)
	cv = 1018 - cu
	cw = int32(uint32(aI) >> (uint(1019-cu) % 32))
	cx = -1
	L = int32(uint32(aI)>>(uint(cv)%32))&(cw|base.B2i32(aI&int32(int64(cx<<(uint(cv)%32))^int64(cx))|cs != 0))&1 + (J | cw)
e:
	*(*uint16)(unsafe.Add(b, uint32(aG))) = uint16(L)
	cy = cq - 1
	if cy != 0 {
		aG = aG + 2
		aH = aH + 8
		cq = cy
		goto ai
	}
	goto a
af:
	aD = t
	aE = s
	ch = l2
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(aE)))
	H = int32(uint32(ci)>>16) & 32768
	i = ci & 2147483647
	if 2139095040 <= uint32(i) {
		goto an
	}
	if 1199570944 <= uint32(i) {
		goto ao
	}
	if 947912704 <= uint32(i) {
		goto ap
	}
	if uint32(i) < 855638016 {
		I = H
		goto f
	}
	aF = i&8388607 | 8388608
	cl = int32(uint32(i) >> 23)
	cm = 125 - cl
	cn = int32(uint32(aF) >> (uint(126-cl) % 32))
	co = -1
	I = int32(uint32(aF)>>(uint(cm)%32))&(cn|base.B2i32(aF&int32(int64(co<<(uint(cm)%32))^int64(co)) != 0))&1 + (cn | H)
f:
	*(*uint16)(unsafe.Add(b, uint32(aD))) = uint16(I)
	cp = ch - 1
	if cp != 0 {
		aD = aD + 2
		aE = aE + 4
		ch = cp
		goto am
	}
	goto a
ae:
	aA = t
	aB = s
	b9 = l2
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eg = *(*int32)(unsafe.Add(b, uint32(aB)))
	h = base.I32_reinterpret_f32(base.F32_convert_i32_u(eg))
	if 2139095040 <= uint32(h) {
		goto ar
	}
	if 1199570943 < uint32(h) {
		G = 31744
		goto g
	}
	if 947912704 <= uint32(h) {
		goto as
	}
	if uint32(h) < 855638016 {
		G = 0
		goto g
	}
	aC = h&8388607 | 8388608
	cc = int32(uint32(h) >> 23)
	cd = 125 - cc
	ce = int32(uint32(aC) >> (uint(126-cc) % 32))
	cf = -1
	G = int32(uint32(aC)>>(uint(cd)%32))&(ce|base.B2i32(aC&int32(int64(cf<<(uint(cd)%32))^int64(cf)) != 0))&1 + ce
g:
	*(*uint16)(unsafe.Add(b, uint32(aA))) = uint16(G)
	cg = b9 - 1
	if cg != 0 {
		aA = aA + 2
		aB = aB + 4
		b9 = cg
		goto aq
	}
	goto a
ad:
	ax = t
	ay = s
	b0 = l2
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = *(*int32)(unsafe.Add(b, uint32(ay)))
	b1 = base.I32_reinterpret_f32(base.F32_convert_i32_s(ef))
	E = int32(uint32(b1)>>16) & 32768
	g = b1 & 2147483647
	if 2139095040 <= uint32(g) {
		goto au
	}
	if 1199570944 <= uint32(g) {
		goto av
	}
	if 947912704 <= uint32(g) {
		goto aw
	}
	if uint32(g) < 855638016 {
		F = E
		goto h
	}
	az = g&8388607 | 8388608
	b4 = int32(uint32(g) >> 23)
	b5 = 125 - b4
	b6 = int32(uint32(az) >> (uint(126-b4) % 32))
	b7 = -1
	F = int32(uint32(az)>>(uint(b5)%32))&(b6|base.B2i32(az&int32(int64(b7<<(uint(b5)%32))^int64(b7)) != 0))&1 + (b6 | E)
h:
	*(*uint16)(unsafe.Add(b, uint32(ax))) = uint16(F)
	b8 = b0 - 1
	if b8 != 0 {
		ax = ax + 2
		ay = ay + 4
		b0 = b8
		goto at
	}
	goto a
ac:
	au = t
	av = s
	bR = l2
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ee = int32(*(*uint16)(unsafe.Add(b, uint32(av))))
	f = base.I32_reinterpret_f32(base.F32_convert_i32_u(ee))
	if 2139095040 <= uint32(f) {
		goto ay
	}
	if 1199570943 < uint32(f) {
		D = 31744
		goto i
	}
	if 947912704 <= uint32(f) {
		goto az
	}
	if uint32(f) < 855638016 {
		D = 0
		goto i
	}
	aw = f&8388607 | 8388608
	bU = int32(uint32(f) >> 23)
	bV = 125 - bU
	bW = int32(uint32(aw) >> (uint(126-bU) % 32))
	bX = -1
	D = int32(uint32(aw)>>(uint(bV)%32))&(bW|base.B2i32(aw&int32(int64(bX<<(uint(bV)%32))^int64(bX)) != 0))&1 + bW
i:
	bY = 2
	*(*uint16)(unsafe.Add(b, uint32(au))) = uint16(D)
	bZ = bR - 1
	if bZ != 0 {
		au = au + bY
		av = av + bY
		bR = bZ
		goto ax
	}
	goto a
ab:
	ar = t
	as = s
	bH = l2
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ed = int32(*(*int16)(unsafe.Add(b, uint32(as))))
	bI = base.I32_reinterpret_f32(base.F32_convert_i32_s(ed))
	B = int32(uint32(bI)>>16) & 32768
	e = bI & 2147483647
	if 2139095040 <= uint32(e) {
		goto aB
	}
	if 1199570944 <= uint32(e) {
		goto aC
	}
	if 947912704 <= uint32(e) {
		goto aD
	}
	if uint32(e) < 855638016 {
		C = B
		goto j
	}
	at = e&8388607 | 8388608
	bL = int32(uint32(e) >> 23)
	bM = 125 - bL
	bN = int32(uint32(at) >> (uint(126-bL) % 32))
	bO = -1
	C = int32(uint32(at)>>(uint(bM)%32))&(bN|base.B2i32(at&int32(int64(bO<<(uint(bM)%32))^int64(bO)) != 0))&1 + (bN | B)
j:
	bP = 2
	*(*uint16)(unsafe.Add(b, uint32(ar))) = uint16(C)
	bQ = bH - 1
	if bQ != 0 {
		ar = ar + bP
		as = as + bP
		bH = bQ
		goto aA
	}
	goto a
aa:
	ao = t
	ap = s
	by = l2
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	d = base.I32_reinterpret_f32(base.F32_convert_i32_u(ec))
	if 2139095040 <= uint32(d) {
		goto aF
	}
	if 1199570943 < uint32(d) {
		A = 31744
		goto k
	}
	if 947912704 <= uint32(d) {
		goto aG
	}
	if uint32(d) < 855638016 {
		A = 0
		goto k
	}
	aq = d&8388607 | 8388608
	bB = int32(uint32(d) >> 23)
	bC = 125 - bB
	bD = int32(uint32(aq) >> (uint(126-bB) % 32))
	bE = -1
	A = int32(uint32(aq)>>(uint(bC)%32))&(bD|base.B2i32(aq&int32(int64(bE<<(uint(bC)%32))^int64(bE)) != 0))&1 + bD
k:
	bF = 1
	*(*uint16)(unsafe.Add(b, uint32(ao))) = uint16(A)
	bG = by - bF
	if bG != 0 {
		ao = ao + 2
		ap = ap + bF
		by = bG
		goto aE
	}
	goto a
Z:
	al = t
	am = s
	bo = l2 - bn
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eb = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	bp = base.I32_reinterpret_f32(base.F32_convert_i32_s(eb))
	y = int32(uint32(bp)>>16) & 32768
	c = bp & 2147483647
	if 2139095040 <= uint32(c) {
		goto aI
	}
	if 1199570944 <= uint32(c) {
		goto aJ
	}
	if 947912704 <= uint32(c) {
		goto aK
	}
	if uint32(c) < 855638016 {
		z = y
		goto l
	}
	an = c&8388607 | 8388608
	bs = int32(uint32(c) >> 23)
	bt = 125 - bs
	bu = int32(uint32(an) >> (uint(126-bs) % 32))
	bv = -1
	z = int32(uint32(an)>>(uint(bt)%32))&(bu|base.B2i32(an&int32(int64(bv<<(uint(bt)%32))^int64(bv)) != 0))&1 + (bu | y)
l:
	bw = 1
	*(*uint16)(unsafe.Add(b, uint32(al))) = uint16(z)
	bx = bo - bw
	if bx != 0 {
		al = al + 2
		am = am + bw
		bo = bx
		goto aH
	}
	goto a
aI:
	if c != 2139095040 {
		goto aL
	}
	bq = 0
aM:
	z = y | bq | 31744
	goto l
aL:
	bq = int32(uint32(c)>>13)&511 | 512
	goto aM
aJ:
	z = y | 31744
	goto l
aK:
	br = int32(uint32(c) >> 13)
	z = (br|base.B2i32(c&4095 != 0))&int32(uint32(c)>>12)&1 + (br - 114688 | y)
	goto l
aF:
	if d == 2139095040 {
		goto aN
	}
	bz = int32(uint32(d)>>13)&511 | 32256
aO:
	A = bz
	goto k
aN:
	bz = 31744
	goto aO
aG:
	bA = int32(uint32(d) >> 13)
	A = bA + (bA|base.B2i32(d&4095 != 0))&int32(uint32(d)>>12)&1 - 114688
	goto k
aB:
	if e != 2139095040 {
		goto aP
	}
	bJ = 0
aQ:
	C = B | bJ | 31744
	goto j
aP:
	bJ = int32(uint32(e)>>13)&511 | 512
	goto aQ
aC:
	C = B | 31744
	goto j
aD:
	bK = int32(uint32(e) >> 13)
	C = (bK|base.B2i32(e&4095 != 0))&int32(uint32(e)>>12)&1 + (bK - 114688 | B)
	goto j
ay:
	if f == 2139095040 {
		goto aR
	}
	bS = int32(uint32(f)>>13)&511 | 32256
aS:
	D = bS
	goto i
aR:
	bS = 31744
	goto aS
az:
	bT = int32(uint32(f) >> 13)
	D = bT + (bT|base.B2i32(f&4095 != 0))&int32(uint32(f)>>12)&1 - 114688
	goto i
au:
	if g != 2139095040 {
		goto aT
	}
	b2 = 0
aU:
	F = E | b2 | 31744
	goto h
aT:
	b2 = int32(uint32(g)>>13)&511 | 512
	goto aU
av:
	F = E | 31744
	goto h
aw:
	b3 = int32(uint32(g) >> 13)
	F = (b3|base.B2i32(g&4095 != 0))&int32(uint32(g)>>12)&1 + (b3 - 114688 | E)
	goto h
ar:
	if h == 2139095040 {
		goto aV
	}
	ca = int32(uint32(h)>>13)&511 | 32256
aW:
	G = ca
	goto g
aV:
	ca = 31744
	goto aW
as:
	cb = int32(uint32(h) >> 13)
	G = cb + (cb|base.B2i32(h&4095 != 0))&int32(uint32(h)>>12)&1 - 114688
	goto g
an:
	if i != 2139095040 {
		goto aX
	}
	cj = 0
aY:
	I = H | cj | 31744
	goto f
aX:
	cj = int32(uint32(i)>>13)&511 | 512
	goto aY
ao:
	I = H | 31744
	goto f
ap:
	ck = int32(uint32(i) >> 13)
	I = (ck|base.B2i32(i&4095 != 0))&int32(uint32(i)>>12)&1 + (ck - 114688 | H)
	goto f
aj:
	if af&4503599627370495 == 0 {
		goto aZ
	}
	cr = int32(uint32(v)>>10)&511 | 512
a0:
	L = J | cr | 31744
	goto e
aZ:
	cr = 0
	goto a0
ak:
	L = J | 31744
	goto e
al:
	ct = int32(uint32(v) >> 10)
	L = (ct|base.B2i32(v&511|cs != 0))&int32(uint32(v)>>9)&1 + (ct&2097151 - 1032192 | J)
	goto e
F:
	cA = base.I32_wrap_i64(d1)
	goto G
c:
	el = *(*int32)(unsafe.Add(b, uint32(l0)))
	em = *(*int32)(unsafe.Add(b, uint32(el&-1048576)+32))
	w = l2 * N
	m.StepsLeft = a - 1
	cG = Fn1061(m, w)
	b = m.M
	a = m.StepsLeft
	if cG == 0 {
		goto a1
	}
	j = cG
a2:
	if w != 0 {
		goto a3
	}
a4:
	eu = *(*int32)(unsafe.Add(b, uint32(l1)))
	ev = *(*int32)(unsafe.Add(b, uint32(eu)))
	aL = *(*int32)(unsafe.Add(b, uint32(ev)))
	cK = 25494368
	if uint32(aL) < uint32(cK) {
		goto a5
	}
	cL = cK
a6:
	if uint32(aL) < 25494080 {
		goto a7
	}
	cM = cL
a8:
	cN = base.I32_div_s(aL-cM, int32(24))
	switch cN {
	case 0:
		goto a9
	case 1, 8:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	default:
	case 11:
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
L:
	N = 2
	goto c
P:
	N = 16
	goto c
N:
	N = 8
	goto c
M:
	N = 4
	goto c
O:
	cE = 1
	cF = l2 << (uint(cE) % 32)
	if cF == 0 {
		ae = cE
		goto d
	}
	ek = *(*int32)(unsafe.Add(b, uint32(l1+40)))
	base.MemoryCopy(m, u, ek, cF)
	m.StepsLeft = a
	return 1
H:
	cC = 25494080
	goto I
J:
	cD = 25493792
	goto K
a1:
	ac = 0
	en = m.G1
	cH = *(*int32)(unsafe.Add(b, uint32(en+172)))
	cI = *(*int32)(unsafe.Add(b, uint32(em)))
	eo = *(*int32)(unsafe.Add(b, uint32(cI)+68))
	if cH != eo {
		aK = ac
		goto v
	}
	ep = *(*int32)(unsafe.Add(b, uint32(cH)+112))
	eq = *(*int32)(unsafe.Add(b, uint32(ep)+968))
	if eq != 0 {
		aK = ac
		goto v
	}
	m.StepsLeft = a - 1
	Fn3511(m, cI+832)
	b = m.M
	a = m.StepsLeft
	switch ac {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ad == 0 {
		ae = bc
		goto d
	}
	j = ad
	goto a2
v:
	ad = aK
	goto w
bh:
	m.StepsLeft = a - 1
	et = Fn1061(m, w)
	b = m.M
	a = m.StepsLeft
	aK = et
	goto v
bj:
	m.StepsLeft = a - 1
	es = Fn1064(m, ac, w)
	b = m.M
	a = m.StepsLeft
	ad = es
	goto w
bi:
	m.StepsLeft = a - 1
	er = Fn1063(m, w, 1)
	b = m.M
	a = m.StepsLeft
	ad = er
	goto w
a3:
	d2 = *(*int64)(unsafe.Add(b, uint32(l1+40)))
	if d2&-4294967296 != -523986010112 {
		goto bk
	}
	cJ = 0
bl:
	base.MemoryCopy(m, j, cJ, w)
	goto a4
bk:
	cJ = base.I32_wrap_i64(d2)
	goto bl
a5:
	cL = 25494080
	goto a6
a7:
	cM = 25493792
	goto a8
bm:
	m.StepsLeft = a - 1
	Fn1062(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 1
b:
	goto bm
bg:
	a7 = u
	a8 = j
	dQ = l2
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a8)))
	Z = base.I32_wrap_i64(int64(uint64(ag)>>48)) & 32768
	x = base.I32_wrap_i64(int64(uint64(ag) >> 32))
	aa = x & 2147483647
	if 2146435072 <= uint32(aa) {
		goto bo
	}
	if 1089470464 <= uint32(aa) {
		goto bp
	}
	dS = base.I32_wrap_i64(ag)
	if 1058013184 <= uint32(aa) {
		goto bq
	}
	if uint32(aa) < 1046478848 {
		ab = Z
		goto m
	}
	a9 = x&1048575 | 1048576
	dU = int32(uint32(aa) >> 20)
	dV = 1018 - dU
	dW = int32(uint32(a9) >> (uint(1019-dU) % 32))
	dX = -1
	ab = int32(uint32(a9)>>(uint(dV)%32))&(dW|base.B2i32(a9&int32(int64(dX<<(uint(dV)%32))^int64(dX))|dS != 0))&1 + (Z | dW)
m:
	*(*uint16)(unsafe.Add(b, uint32(a7))) = uint16(ab)
	dY = dQ - 1
	if dY != 0 {
		a7 = a7 + 2
		a8 = a8 + 8
		dQ = dY
		goto bn
	}
	goto b
bf:
	a4 = u
	a5 = j
	dH = l2
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dI = *(*int32)(unsafe.Add(b, uint32(a5)))
	X = int32(uint32(dI)>>16) & 32768
	r = dI & 2147483647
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
		Y = X
		goto n
	}
	a6 = r&8388607 | 8388608
	dL = int32(uint32(r) >> 23)
	dM = 125 - dL
	dN = int32(uint32(a6) >> (uint(126-dL) % 32))
	dO = -1
	Y = int32(uint32(a6)>>(uint(dM)%32))&(dN|base.B2i32(a6&int32(int64(dO<<(uint(dM)%32))^int64(dO)) != 0))&1 + (dN | X)
n:
	*(*uint16)(unsafe.Add(b, uint32(a4))) = uint16(Y)
	dP = dH - 1
	if dP != 0 {
		a4 = a4 + 2
		a5 = a5 + 4
		dH = dP
		goto br
	}
	goto b
be:
	a1 = u
	a2 = j
	dz = l2
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eB = *(*int32)(unsafe.Add(b, uint32(a2)))
	q = base.I32_reinterpret_f32(base.F32_convert_i32_u(eB))
	if 2139095040 <= uint32(q) {
		goto bw
	}
	if 1199570943 < uint32(q) {
		W = 31744
		goto o
	}
	if 947912704 <= uint32(q) {
		goto bx
	}
	if uint32(q) < 855638016 {
		W = 0
		goto o
	}
	a3 = q&8388607 | 8388608
	dC = int32(uint32(q) >> 23)
	dD = 125 - dC
	dE = int32(uint32(a3) >> (uint(126-dC) % 32))
	dF = -1
	W = int32(uint32(a3)>>(uint(dD)%32))&(dE|base.B2i32(a3&int32(int64(dF<<(uint(dD)%32))^int64(dF)) != 0))&1 + dE
o:
	*(*uint16)(unsafe.Add(b, uint32(a1))) = uint16(W)
	dG = dz - 1
	if dG != 0 {
		a1 = a1 + 2
		a2 = a2 + 4
		dz = dG
		goto bv
	}
	goto b
bd:
	aY = u
	aZ = j
	dq = l2
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eA = *(*int32)(unsafe.Add(b, uint32(aZ)))
	dr = base.I32_reinterpret_f32(base.F32_convert_i32_s(eA))
	U = int32(uint32(dr)>>16) & 32768
	p = dr & 2147483647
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
		V = U
		goto p
	}
	a0 = p&8388607 | 8388608
	du = int32(uint32(p) >> 23)
	dv = 125 - du
	dw = int32(uint32(a0) >> (uint(126-du) % 32))
	dx = -1
	V = int32(uint32(a0)>>(uint(dv)%32))&(dw|base.B2i32(a0&int32(int64(dx<<(uint(dv)%32))^int64(dx)) != 0))&1 + (dw | U)
p:
	*(*uint16)(unsafe.Add(b, uint32(aY))) = uint16(V)
	dy = dq - 1
	if dy != 0 {
		aY = aY + 2
		aZ = aZ + 4
		dq = dy
		goto by
	}
	goto b
bc:
	aV = u
	aW = j
	dh = l2
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint16)(unsafe.Add(b, uint32(aW))))
	o = base.I32_reinterpret_f32(base.F32_convert_i32_u(ez))
	if 2139095040 <= uint32(o) {
		goto bD
	}
	if 1199570943 < uint32(o) {
		T = 31744
		goto q
	}
	if 947912704 <= uint32(o) {
		goto bE
	}
	if uint32(o) < 855638016 {
		T = 0
		goto q
	}
	aX = o&8388607 | 8388608
	dk = int32(uint32(o) >> 23)
	dl = 125 - dk
	dm = int32(uint32(aX) >> (uint(126-dk) % 32))
	dn = -1
	T = int32(uint32(aX)>>(uint(dl)%32))&(dm|base.B2i32(aX&int32(int64(dn<<(uint(dl)%32))^int64(dn)) != 0))&1 + dm
q:
	do = 2
	*(*uint16)(unsafe.Add(b, uint32(aV))) = uint16(T)
	dp = dh - 1
	if dp != 0 {
		aV = aV + do
		aW = aW + do
		dh = dp
		goto bC
	}
	goto b
bb:
	aS = u
	aT = j
	c7 = l2
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ey = int32(*(*int16)(unsafe.Add(b, uint32(aT))))
	c8 = base.I32_reinterpret_f32(base.F32_convert_i32_s(ey))
	R = int32(uint32(c8)>>16) & 32768
	n = c8 & 2147483647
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
		S = R
		goto r
	}
	aU = n&8388607 | 8388608
	db = int32(uint32(n) >> 23)
	dc = 125 - db
	dd = int32(uint32(aU) >> (uint(126-db) % 32))
	de = -1
	S = int32(uint32(aU)>>(uint(dc)%32))&(dd|base.B2i32(aU&int32(int64(de<<(uint(dc)%32))^int64(de)) != 0))&1 + (dd | R)
r:
	df = 2
	*(*uint16)(unsafe.Add(b, uint32(aS))) = uint16(S)
	dg = c7 - 1
	if dg != 0 {
		aS = aS + df
		aT = aT + df
		c7 = dg
		goto bF
	}
	goto b
ba:
	aP = u
	aQ = j
	cY = l2
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	l = base.I32_reinterpret_f32(base.F32_convert_i32_u(ex))
	if 2139095040 <= uint32(l) {
		goto bK
	}
	if 1199570943 < uint32(l) {
		Q = 31744
		goto s
	}
	if 947912704 <= uint32(l) {
		goto bL
	}
	if uint32(l) < 855638016 {
		Q = 0
		goto s
	}
	aR = l&8388607 | 8388608
	c1 = int32(uint32(l) >> 23)
	c2 = 125 - c1
	c3 = int32(uint32(aR) >> (uint(126-c1) % 32))
	c4 = -1
	Q = int32(uint32(aR)>>(uint(c2)%32))&(c3|base.B2i32(aR&int32(int64(c4<<(uint(c2)%32))^int64(c4)) != 0))&1 + c3
s:
	c5 = 1
	*(*uint16)(unsafe.Add(b, uint32(aP))) = uint16(Q)
	c6 = cY - c5
	if c6 != 0 {
		aP = aP + 2
		aQ = aQ + c5
		cY = c6
		goto bJ
	}
	goto b
a9:
	aM = u
	aN = j
	cO = l2 - cN
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ew = int32(*(*int8)(unsafe.Add(b, uint32(aN))))
	cP = base.I32_reinterpret_f32(base.F32_convert_i32_s(ew))
	O = int32(uint32(cP)>>16) & 32768
	k = cP & 2147483647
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
		P = O
		goto t
	}
	aO = k&8388607 | 8388608
	cS = int32(uint32(k) >> 23)
	cT = 125 - cS
	cU = int32(uint32(aO) >> (uint(126-cS) % 32))
	cV = -1
	P = int32(uint32(aO)>>(uint(cT)%32))&(cU|base.B2i32(aO&int32(int64(cV<<(uint(cT)%32))^int64(cV)) != 0))&1 + (cU | O)
t:
	cW = 1
	*(*uint16)(unsafe.Add(b, uint32(aM))) = uint16(P)
	cX = cO - cW
	if cX != 0 {
		aM = aM + 2
		aN = aN + cW
		cO = cX
		goto bM
	}
	goto b
bN:
	if k != 2139095040 {
		goto bQ
	}
	cQ = 0
bR:
	P = O | cQ | 31744
	goto t
bQ:
	cQ = int32(uint32(k)>>13)&511 | 512
	goto bR
bO:
	P = O | 31744
	goto t
bP:
	cR = int32(uint32(k) >> 13)
	P = (cR|base.B2i32(k&4095 != 0))&int32(uint32(k)>>12)&1 + (cR - 114688 | O)
	goto t
bK:
	if l == 2139095040 {
		goto bS
	}
	cZ = int32(uint32(l)>>13)&511 | 32256
bT:
	Q = cZ
	goto s
bS:
	cZ = 31744
	goto bT
bL:
	c0 = int32(uint32(l) >> 13)
	Q = c0 + (c0|base.B2i32(l&4095 != 0))&int32(uint32(l)>>12)&1 - 114688
	goto s
bG:
	if n != 2139095040 {
		goto bU
	}
	c9 = 0
bV:
	S = R | c9 | 31744
	goto r
bU:
	c9 = int32(uint32(n)>>13)&511 | 512
	goto bV
bH:
	S = R | 31744
	goto r
bI:
	da = int32(uint32(n) >> 13)
	S = (da|base.B2i32(n&4095 != 0))&int32(uint32(n)>>12)&1 + (da - 114688 | R)
	goto r
bD:
	if o == 2139095040 {
		goto bW
	}
	di = int32(uint32(o)>>13)&511 | 32256
bX:
	T = di
	goto q
bW:
	di = 31744
	goto bX
bE:
	dj = int32(uint32(o) >> 13)
	T = dj + (dj|base.B2i32(o&4095 != 0))&int32(uint32(o)>>12)&1 - 114688
	goto q
bz:
	if p != 2139095040 {
		goto bY
	}
	ds = 0
bZ:
	V = U | ds | 31744
	goto p
bY:
	ds = int32(uint32(p)>>13)&511 | 512
	goto bZ
bA:
	V = U | 31744
	goto p
bB:
	dt = int32(uint32(p) >> 13)
	V = (dt|base.B2i32(p&4095 != 0))&int32(uint32(p)>>12)&1 + (dt - 114688 | U)
	goto p
bw:
	if q == 2139095040 {
		goto b0
	}
	dA = int32(uint32(q)>>13)&511 | 32256
b1:
	W = dA
	goto o
b0:
	dA = 31744
	goto b1
bx:
	dB = int32(uint32(q) >> 13)
	W = dB + (dB|base.B2i32(q&4095 != 0))&int32(uint32(q)>>12)&1 - 114688
	goto o
bs:
	if r != 2139095040 {
		goto b2
	}
	dJ = 0
b3:
	Y = X | dJ | 31744
	goto n
b2:
	dJ = int32(uint32(r)>>13)&511 | 512
	goto b3
bt:
	Y = X | 31744
	goto n
bu:
	dK = int32(uint32(r) >> 13)
	Y = (dK|base.B2i32(r&4095 != 0))&int32(uint32(r)>>12)&1 + (dK - 114688 | X)
	goto n
bo:
	if ag&4503599627370495 == 0 {
		goto b4
	}
	dR = int32(uint32(x)>>10)&511 | 512
b5:
	ab = Z | dR | 31744
	goto m
b4:
	dR = 0
	goto b5
bp:
	ab = Z | 31744
	goto m
bq:
	dT = int32(uint32(x) >> 10)
	ab = (dT|base.B2i32(x&511|dS != 0))&int32(uint32(x)>>9)&1 + (dT&2097151 - 1032192 | Z)
	goto m
}
func Fn6324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var u, o, F, S, T, U, V, W, X, p int64
	var q float64
	var Y, Z, aG, aH, aa, i, aI, aJ, ab, aK, aL, aM, aN, c, ac, aO int32
	var aP, ad, aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, ae, af, ag, G int32
	var aZ, ah, a0, ai, a1, v, a2, aj, ak, j, a3, a4, al, a5, a6, a7 int32
	var a8, d, am, a9, ba, an, bb, bc, bd, be, bf, bg, bh, bi, bj, s int32
	var ao, ap, aq, H, bk, ar, bl, as, I, e, k, f, w, bm, at, x int32
	var J, y, bn, au, z, K, A, bo, L, B, N, C, bp, av, aw, g int32
	var h, t, ax, bq, D, O, br, ay, az, aA, aB, P, aC, Q, l, n int32
	var E, aD, bs, aE, aF, R int32
	u = -1
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18446743536838639615 < uint64(o) {
		p = u
		goto f
	}
	if 18446743532543672320 <= uint64(o) {
		goto i
	}
	q = base.F64_reinterpret_i64(o)
	Y = 0
	if base.B2i32(base.F64_ge(q, float64(-9.223372036854776e+18)) == Y)|base.B2i32(9218868437227405311 < uint64(o&9223372036854775807))|(base.B2i32(base.F64_le(q, float64(9.223372036854775e+18)) == Y)|base.F64_ne(q, base.F64_trunc(q))) != 0 {
		p = u
		goto f
	}
	F = base.I64_trunc_sat_f64_s(q)
j:
	if 255 < uint64(F+128) {
		p = u
		goto f
	}
	Z = base.I32_wrap_i64(F)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG-16))))
	if aH&8 != 0 {
		goto k
	}
	if uint32(l2) <= uint32(l1) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ak != 0 {
		goto m
	}
	j = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 != 0 {
		d = j
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = j
		goto a
	}
	al = base.I32_wrap_i64(U)
	if al == 0 {
		d = j
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(al+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto n
	}
	if V&16 == 0 {
		d = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a5 != 0 {
		d = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a6 != 0 {
		d = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if a7 != 0 {
		d = 1
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(a8 != 0)
a:
	am = d
o:
	if am != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 25489056 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+8))))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto p
	}
	ao = 25494368
	if uint32(s) < uint32(ao) {
		goto q
	}
	ap = ao
r:
	if uint32(s) < 25494080 {
		goto s
	}
	aq = ap
t:
	H = base.I32_div_s(s-aq, int32(24))
	if base.B2i32(14 < uint32(H))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(H)%32))&1 == 0) != 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[48])))
	ar = bk
v:
	bl = base.I32_div_u_s(bg-bh, ar)
	as = bl
w:
	if uint32(as) < uint32(l2) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto x
	}
	I = 0
y:
	e = I + l1
	k = base.I32_extend8_s(Z)
	f = l2 - l1
	w = 0
	if base.B2i32(e&3 == w)|base.B2i32(f == w) == w {
		goto z
	}
	g = e
	h = f
	t = base.B2i32(f != w)
g:
	if t == 0 {
		goto h
	}
	ax = k & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(ax == bq)|base.B2i32(uint32(h) < 4) == 0 {
		goto A
	}
	aC = g
	Q = h
B:
	if Q == 0 {
		goto h
	}
	l = aC
	n = Q
d:
	E = l
	aD = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if k&255 == bs {
		goto D
	}
	aE = 1
	aF = aD - aE
	if aF != 0 {
		E = E + aE
		aD = aF
		goto C
	}
h:
	R = 0
E:
	if R != 0 {
		goto F
	}
	X = -1
G:
	p = X
f:
	m.StepsLeft = b
	return p
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = base.I64_extend32_s(o)
	goto j
k:
	if uint32(l2) <= uint32(l1) {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa != 0 {
		goto I
	}
	i = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI-16))))
	if aJ&8 != 0 {
		c = i
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if S&-4294967296 == -515396075520 {
		c = i
		goto b
	}
	ab = base.I32_wrap_i64(S)
	if ab == 0 {
		c = i
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(ab+40)))
	if base.B2i32(T&8 == 0) == 0 {
		goto J
	}
	if T&16 == 0 {
		c = i
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aK != 0 {
		c = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aL != 0 {
		c = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aM != 0 {
		c = 1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(aN != 0)
b:
	ac = c
K:
	if ac != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 25489056 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aT == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto L
	}
	ae = 25494368
	if uint32(r) < uint32(ae) {
		goto M
	}
	af = ae
N:
	if uint32(r) < 25494080 {
		goto O
	}
	ag = af
P:
	G = base.I32_div_s(r-ag, int32(24))
	if base.B2i32(14 < uint32(G))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(G)%32))&1 == 0) != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[48])))
	ah = aZ
R:
	a0 = base.I32_div_u_s(aV-aW, ah)
	ai = a0
S:
	if uint32(ai) < uint32(l2) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = l1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+v))))
	if Z&255 != a2 {
		goto U
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(v)
I:
	ai = aa
	goto S
J:
	ac = 1
	goto K
Q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ah = 1
	goto R
M:
	af = 25494080
	goto N
O:
	ag = 25493792
	goto P
U:
	aj = v + 1
	if l2 != aj {
		v = aj
		goto T
	}
	p = u
	goto f
m:
	as = ak
	goto w
n:
	am = 1
	goto o
u:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ar = 1
	goto v
q:
	ap = 25494080
	goto r
s:
	aq = 25493792
	goto t
x:
	I = base.I32_wrap_i64(W)
	goto y
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bm == k&255 {
		goto V
	}
	at = 1
	x = f - at
	J = 0
	y = e + at
	if base.B2i32(y&3 == J)|base.B2i32(x == J) != 0 {
		g = y
		h = x
		t = base.B2i32(x != J)
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bn == k&255 {
		l = y
		n = x
		goto d
	}
	au = 2
	z = f - au
	K = 0
	A = e + au
	if base.B2i32(A&3 == K)|base.B2i32(z == K) != 0 {
		g = A
		h = z
		t = base.B2i32(z != K)
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo == k&255 {
		l = A
		n = z
		goto d
	}
	L = 3
	B = f - L
	N = 0
	C = e + L
	if base.B2i32(C&L == N)|base.B2i32(B == N) != 0 {
		g = C
		h = B
		t = base.B2i32(B != N)
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bp == k&255 {
		l = C
		n = B
		goto d
	}
	av = 4
	aw = f - av
	g = e + av
	h = aw
	t = base.B2i32(aw != 0)
	goto g
V:
	l = e
	n = f
	goto d
A:
	D = g
	O = h
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = br ^ ax*16843009
	az = -2139062144
	if (16843008-ay|ay)&az != az {
		l = D
		n = O
		goto d
	}
	aA = 4
	aB = D + aA
	P = O - aA
	if 3 < uint32(P) {
		D = aB
		O = P
		goto W
	}
	aC = aB
	Q = P
	goto B
D:
	R = E
	goto E
F:
	X = base.I64_extend_i32_s(R - I)
	goto G
}
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, G, H, I, J, h, K, r, s, g, t, L, N, O, P int32
	var u, v, Q, R, S, T, U, V, W, w, X, x, y, Y, Z, aa int32
	var z, A, ab, ac, ad, ae, af, ag, i, j, ah, ai, aj, ak, al, k int32
	var am, an, ao, ap, B, e, C, aq, ar, as, D, at, au, l, av, aw int32
	var ax, ay int32
	var az, n, f, o, p, q int64
	var E, F float64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J | 4
	h = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = d + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = d + -8
	g = d + -40
	t = d + -20
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	Q = Fn6978(m, l0, l1, s, t, g)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if Q != 0 {
		goto b
	}
c:
	l = 0
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = b - -64
	m.StepsLeft = c
	return l
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if n&-4294967296 == -498216206336 {
		goto i
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(D)
	l = D
	goto d
j:
	m.StepsLeft = c - 1
	T = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, s, t, g)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if T == 0 {
		goto c
	}
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto j
	}
	goto h
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	w = base.I32_wrap_i64(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	x = d + -8
	y = d + -52
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if z != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	ab = Fn6978(m, l0, y, x, l2, g)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ab == 0 {
		goto e
	}
m:
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = f & -4294967296
	if o != -541165879296 {
		goto n
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
a:
	C = 1
	aq = e ^ C
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	l = C
	goto d
o:
	m.StepsLeft = c - 1
	ae = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, x, l2, g)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ae == 0 {
		goto e
	}
	goto m
k:
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != 0 {
		goto o
	}
	goto l
p:
	if f&-17179869184 == -532575944704 {
		e = 0
		goto a
	}
	if uint64(f) <= 18446743528248705023 {
		goto q
	}
	if o == -485331304448 {
		e = 1
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(g)))
	q = p & -4294967296
	if q != -493921239040 {
		goto r
	}
s:
	ap = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))+4))
	B = base.B2i32(ap != 0)
t:
	e = B
	goto a
n:
	if o != -515396075520 {
		goto p
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
q:
	E = base.F64_reinterpret_i64(f)
	F = float64(0)
	e = base.F64_gt(E, F) | base.F64_lt(E, F)
	goto a
u:
	i = base.I32_wrap_i64(p)
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ah&48 != 0 {
		k = j
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 25437567 {
		k = j
		goto f
	}
	m.StepsLeft = c - 1
	ak = Fn5119(m, i)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
f:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	B = base.B2i32(ao&64 == 0)
	goto t
r:
	if q == -489626271744 {
		goto s
	}
	if q == -498216206336 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6703(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var B, b, C, D, t, f, E, g, u, h, F, i, v, G, j, H int32
	var k, w, l, I, n, x, J, c, K, o, p, L, q, y, z, d int32
	var N, r, s, A, O, P, Q, R int32
	var S, T int64
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if 2 <= t {
		f = l0 + 1104
		E = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if f == E {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = g + 3936
			u = *(*int32)(unsafe.Add(a, uint32(g)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = u
			*(*int32)(unsafe.Add(a, uint32(u))) = f
			*(*int32)(unsafe.Add(a, uint32(g)+3940)) = f
		} else {
		}
		S = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
		h = l0 + 1128
		F = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if h == F {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = i + 3816
			v = *(*int32)(unsafe.Add(a, uint32(i)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = v
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			*(*int32)(unsafe.Add(a, uint32(i)+3820)) = h
		} else {
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	j = l0 + 1104
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if j == H {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = k + 3936
		w = *(*int32)(unsafe.Add(a, uint32(k)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = w
		*(*int32)(unsafe.Add(a, uint32(w))) = j
		*(*int32)(unsafe.Add(a, uint32(k)+3940)) = j
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	l = l0 + 1128
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == I {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = n + 3816
		x = *(*int32)(unsafe.Add(a, uint32(n)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = x
		*(*int32)(unsafe.Add(a, uint32(x))) = l
		*(*int32)(unsafe.Add(a, uint32(n)+3820)) = l
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	m.StepsLeft = e - 1
	J = Fn5173(m, l0, l1, 2)
	a = m.M
	e = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	if 1 < K {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if o == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+1100)) = o
			if o < 2 {
			} else {
				p = c + 1104
				L = *(*int32)(unsafe.Add(a, uint32(c)+1104))
				if p == L {
					*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
					q = *(*int32)(unsafe.Add(a, uint32(c)+112))
					*(*int32)(unsafe.Add(a, uint32(c)+1104)) = q + 3936
					y = *(*int32)(unsafe.Add(a, uint32(q)+3940))
					*(*int32)(unsafe.Add(a, uint32(c)+1108)) = y
					*(*int32)(unsafe.Add(a, uint32(y))) = p
					*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
				} else {
				}
				T = *(*int64)(unsafe.Add(a, uint32(b)+24))
				*(*int64)(unsafe.Add(a, uint32(c)+1120)) = T
				z = *(*int32)(unsafe.Add(a, uint32(b)+40))
				if z == 0 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(b)+8))
					N = *(*int32)(unsafe.Add(a, uint32(d)+1128))
					r = d + 1128
					if N == r {
						*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
						s = *(*int32)(unsafe.Add(a, uint32(d)+112))
						*(*int32)(unsafe.Add(a, uint32(d)+1128)) = s + 3816
						A = *(*int32)(unsafe.Add(a, uint32(s)+3820))
						*(*int32)(unsafe.Add(a, uint32(d)+1132)) = A
						*(*int32)(unsafe.Add(a, uint32(A))) = r
						*(*int32)(unsafe.Add(a, uint32(s)+3820)) = r
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(d)+1140)) = z
				}
			}
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	m.G0 = b + 48
	m.StepsLeft = e
	return J
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, q, V, w, W, f, x, X, y, Y, z, Z, aa, ab, A int32
	var B, C, ac, d, i, D, E, ad, k, r, F, s, ae, g, t, G int32
	var H, af, u, ag, I, ah, v, ai, J, K, aj, j, ak, al, h, am int32
	var L, an, ao, ap, N, O, aq, ar, as, at, au, P, Q, av, aw, ax int32
	var R, S, ay, az, aA, aB, l, aC, aD, n, aE, aF, e, aG, aH int32
	var T, o, p int64
	U = m.G0
	b = U - 112
	m.G0 = b
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	if T&-4294967296 != -498216206336 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 12
	w = base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f = 0
	if w == f {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	X = *(*int32)(unsafe.Add(a, uint32(x)+72))
	y = *(*int32)(unsafe.Add(a, uint32(X+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+656))
	if Y != 0 {
		goto j
	}
	z = x + 72
	m.StepsLeft = c - 1
	Z = Fn6632(m, l0, z, 82, 1)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		e = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	A = ab
k:
	B = *(*int32)(unsafe.Add(a, uint32(A)+660))
	if B == 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == C {
		goto l
	}
	h = b + 88
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32 | 4
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	L = b + 48
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if N != 0 {
		goto m
	}
n:
	m.StepsLeft = c - 1
	aq = Fn7007(m, l0, h, l2, L)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		goto e
	}
	n = 0
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	e = n
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	m.G0 = b + 112
	m.StepsLeft = c
	return e
i:
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, 1, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	e = 0
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto p
j:
	A = y
	goto k
l:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = i & 7
	if D == 0 {
		goto q
	}
	E = 1
	if i&E != 0 {
		o = base.I64_extend_i32_u(int32(uint32(i)>>(uint(E)%32))) | -541165879296
		goto c
	}
	if D != 4 {
		o = -523986010112
		goto c
	}
	o = base.I64_extend_i32_u(i&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = c - 1
	k = Fn6046(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	r = 0
	if k == r {
		j = r
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F&16 == 0 {
		goto r
	}
	g = k
	t = F
s:
	G = g + 8
	H = t & 64
	if t&1024 != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H != 0 {
		goto u
	}
	v = ah
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v + ai<<1
	J = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, J, l0, d+20)
	a = m.M
	c = m.StepsLeft
	K = J
w:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aj
f:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	m.G0 = d + 32
	if j == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c - 1
	Fn11038(m, l0, 9, b, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
q:
	o = base.I64_extend_i32_u(i) | -489626271744
	goto c
r:
	m.StepsLeft = c - 1
	s = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if s == 0 {
		j = r
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	g = s
	t = ae
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H != 0 {
		goto x
	}
	u = af
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u + ag
	I = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, I, l0, d+20)
	a = m.M
	c = m.StepsLeft
	K = I
	goto w
x:
	u = G
	goto y
u:
	v = G
	goto v
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if as == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 52
	au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(P) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -1
	Q = b + 104
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if R == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if S == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, h, l2, l3, Q, b+92)
	a = m.M
	c = m.StepsLeft
	if ay != 0 {
		goto h
	}
	l = 0
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	n = l
	goto b
A:
	m.StepsLeft = c - 1
	ar = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, l2, L)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		goto e
	}
	n = 0
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if O != 0 {
		goto A
	}
	goto n
z:
	m.StepsLeft = c - 1
	at = Fn6838(m, l0, h, l2, l3, 1)
	a = m.M
	c = m.StepsLeft
	n = at
	goto b
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		l = 1
		goto d
	}
	m.StepsLeft = c - 1
	aB = Fn1070(m, b+92, l0, h, l2)
	a = m.M
	c = m.StepsLeft
	l = aB
	goto d
g:
	m.StepsLeft = c - 1
	az = Fn7013(m, l0, h, l2, l3, Q, b+92)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		goto h
	}
	l = 0
	goto d
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, c, P, r, Q, aH, s, aI, R, aJ, aK, aL, S, aM, aN, e int32
	var T, U, V, aO, aP, W, t, X, aQ, Y, aR, aS, aT, aU, f, Z int32
	var aa, aV, aW, ab, ac, aX, aY, u, v, ad, ae, g, d, af, aZ, k int32
	var ag, w, ah, ai, x, aj, ak, y, h, z, a0, a1, A, l, al, a2 int32
	var n, am, o, an, p, B, ao, a3, a4, C, a5, a6, ap, aq, ar, as int32
	var D, at, E, a7, a8, au, a9, ba, F, av, i, bb, bc, G, bd, be int32
	var bf, bg, H, bh, bi, aw, ax, bj, bk, bl, ay, az, aA, bm, j, bn int32
	var bo, aB, I, bp, bq, q int32
	var J, aC, K, L, N, br, bs, bt, O, aD, aE, aF, bu int64
	aG = m.G0
	c = aG - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l1
	P = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = P
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(base.B2i32(J == -506806140923))
	if J&-4294967296 != -498216206336 {
		goto c
	}
	r = base.I32_wrap_i64(J)
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aI&48 == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if S == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if aM != 0 {
		goto d
	}
c:
	aN = m.G0
	e = aN - 32
	m.G0 = e
	T = *(*int32)(unsafe.Add(a, uint32(c+148)))
	U = T - 16
	aC = *(*int64)(unsafe.Add(a, uint32(U)))
	if aC&-4294967296 == -498216206336 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	t = Fn6416(m, l0, 1, U, 25355324)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = e + 32
	q = 0
f:
	m.G0 = c + 160
	m.StepsLeft = b
	return q
d:
	if 2 <= uint32(l1) {
		goto p
	}
q:
	m.StepsLeft = b - 1
	aV = Fn6757(m, l0, base.B2i32(l1 != 0), l2)
	a = m.M
	b = m.StepsLeft
	q = aV
	goto f
m:
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+132))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, R, r)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto c
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	X = Fn5683(m, l0, V, e+28)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto s
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	if Z == aa {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	V = base.I32_wrap_i64(aC)
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(W == 25515568)|base.B2i32(W == 25515592) != 0 {
		goto r
	}
	goto o
s:
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	K = *(*int64)(unsafe.Add(a, uint32(T-8)))
	if 18446743528248705024 <= uint64(K) {
		goto u
	}
	Y = 0
v:
	switch Y {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 10:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	m.StepsLeft = b - 1
	Fn1071(m, l0, 3, e)
	a = m.M
	b = m.StepsLeft
	goto t
y:
	f = 8477382
	goto a
z:
	f = 8534366
	goto a
A:
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	f = aU
	goto a
B:
	f = 8411591
	goto a
D:
	f = 8479425
	goto a
C:
	f = 8493787
	goto a
w:
	f = 8480040
	goto a
x:
	f = 8529440
	goto a
u:
	Y = base.I32_wrap_i64(int64(uint64(K)>>32)) & 15
	goto v
E:
	if L&-4294967296 != -498216206336 {
		goto F
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+144)) = uint32(L)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aW
	ab = 0
	ac = c + 144
	m.StepsLeft = b - 1
	aX = Fn1138(m, l0, ac, c+128)
	a = m.M
	b = m.StepsLeft
	if aX == ab {
		I = ab
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 28
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	v = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	N = *(*int64)(unsafe.Add(a, uint32(c)+128))
	if 500001 <= uint64(N) {
		goto G
	}
	ae = base.I32_wrap_i64(N)
	g = ae + 2
	if 7 <= uint64(N) {
		goto H
	}
	ap = v
	aq = u
I:
	ar = 3
	as = ap + aq<<(uint(ar)%32)
	D = as
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = -523986010112
	at = D + 8
	if uint32(at) < uint32(as+g<<(uint(ar)%32)) {
		D = at
		goto J
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7 + g
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = a8 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	ba = Fn1145(m, l0, ac, a9, au)
	a = m.M
	b = m.StepsLeft
	if ba == E {
		j = E
		goto g
	}
	F = 8
	av = l2 + F
	i = c + F
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(bb-16))) = bt
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bc-F))) = O
	if O&-4294967296 != -498216206336 {
		goto h
	}
	G = base.I32_wrap_i64(O)
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+6)))
	if bg&2 == 0 {
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(av)))
	if aD&-4294967296 != -498216206336 {
		goto b
	}
	H = base.I32_wrap_i64(aD)
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(aw != 25515568)&base.B2i32(aw != 25515592) != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(H+16)))
	if aE&96 != 0 {
		goto b
	}
	ax = base.I32_wrap_i64(aE)
	if ax&128|base.B2i32(ax&7 == 6) != 0 {
		goto b
	}
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(H+32))))
	if aF == 0 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aF))+8)))
	if bj&14 == 0 {
		goto h
	}
b:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(G+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(bl)+840))
	if ay != 0 {
		goto K
	}
	az = G
L:
	*(*int64)(unsafe.Add(a, uint32(bk-8))) = base.I64_extend_i32_u(az) | -498216206336
h:
	m.StepsLeft = b - 1
	aA = Fn5155(m, l0, i, 0, 2)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto M
	}
N:
	j = aA
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aB == v {
		I = j
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	I = j
i:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	q = I
	goto f
p:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if L&-17179869184 != -532575944704 {
		goto E
	}
	goto q
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8396884
	m.StepsLeft = b - 1
	Fn11038(m, l0, 114, c, 1)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto f
G:
	ad = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 118, ad, 1)
	a = m.M
	b = m.StepsLeft
	j = ad
	goto g
H:
	d = c + 40
	af = c + 64
	if g == 1 {
		goto O
	}
P:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 1
	if g == ag {
		goto Q
	}
	x = g + k
	if base.B2i32(uint32(x) < uint32(g))|base.B2i32(134217727 < uint32(x)) != 0 {
		y = 0
		goto j
	}
	aj = 1
	ak = 3
	y = int32(uint32(aj<<(uint(0-base.I32_clz(x<<(uint(ak)%32)-aj))%32)) >> (uint(ak) % 32))
j:
	h = y
k:
	if h == 0 {
		goto R
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 != af {
		goto S
	}
	A = h
T:
	m.StepsLeft = b - 1
	l = Fn163(m, d, A)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto U
	}
V:
	C = base.B2i32(l != 0)
l:
	if C == 0 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = a6
	aq = a5
	goto I
S:
	m.StepsLeft = b - 1
	o = Fn163(m, d, h)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto X
	}
Y:
	C = base.B2i32(o != 0)
	goto l
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ == af {
		A = 16
		goto T
	}
	goto P
Q:
	if k == 0 {
		y = ag
		goto j
	}
	if 134217727 < uint32(k) {
		h = 0
		goto k
	}
	w = 1
	ah = k << (uint(w) % 32)
	ai = ah << 3
	h = base.B2i32(7 < uint32(w<<(uint(0-base.I32_clz(ai-w))%32)-ai)) | ah
	goto k
R:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&1 != 0 {
		goto Z
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+74)) = uint8(a0)
aa:
	C = 0
	goto l
Z:
	m.StepsLeft = b - 1
	Fn6732(m, z&-2)
	a = m.M
	b = m.StepsLeft
	goto aa
U:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = n + al
	if !(uint32(am) < uint32(al+a2<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		goto V
	}
	br = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(n+l))) = br
	n = n + 8
	goto ab
X:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = 0
	B = an
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = p + an
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ao) < uint32(B+a3<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, B)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		goto Y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(p+o))) = bs
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = p + 8
	B = a4
	goto ac
W:
	j = 0
	goto g
K:
	az = ay
	goto L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int64)(unsafe.Add(a, uint32(bm-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bu
	goto N
}
func Fn6955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, n, o, E, F, G, H, I, p, e, f, J, K, g, q, h int32
	var r, s, i, Y, L, N, t, O, P, Z, u, c, j, aa, v, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, Q, ak, w, x, y, R, S, z int32
	var k, al, T, U, V, W, am, A, d, l, an, B, ao, ap, aq, ar int32
	var as, at, au, av, aw, X, C int32
	D = 1
	if l1 != D {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 4 {
		x = D
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		g = p
		q = 0
		h = 1
		goto d
	}
	if 268435455 < uint32(e) {
		goto j
	}
	f = 1
	J = 3
	K = e << (uint(J) % 32)
	g = p
	q = f
	h = e<<(uint(f)%32) | base.B2i32(uint32(J) < uint32(f<<(uint(0-base.I32_clz(K-f))%32)-K))
d:
	m.StepsLeft = b - 1
	r = Fn1061(m, h<<2)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto k
	}
	if q == 0 {
		w = g
		goto e
	}
	s = r
	i = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	L = 4
	N = i + L
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = t + O<<2
	if uint32(N) < uint32(P) {
		s = s + L
		i = N
		goto l
	}
	if O == 0 {
		goto m
	}
	Z = m.G1
	u = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
		goto a
	}
	j = c & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if ab == 0 {
		goto a
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ad == 1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, c, aj)
	a = m.M
	b = m.StepsLeft
a:
	Q = u + 4
	if uint32(Q) < uint32(P) {
		u = Q
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = ak
e:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
q:
	C = 1
f:
	m.StepsLeft = b
	return C
c:
	m.StepsLeft = b - 1
	y = Fn1061(m, x<<2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R == 0 {
		goto g
	}
	S = 4
	z = y
	k = S
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	T = 4
	U = k + T
	if uint32(U) < uint32(R<<2+S) {
		z = z + T
		k = U
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = m.G1
	A = W
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
		goto b
	}
	l = d & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if ao == 0 {
		goto b
	}
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ap)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if aq == 1 {
		goto u
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	Fn3508(m, au, d, aw)
	a = m.M
	b = m.StepsLeft
b:
	X = A + 4
	if uint32(X) < uint32(W+V<<2) {
		A = X
		goto t
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto q
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n + l1
	if base.B2i32(uint32(o) < uint32(n))|base.B2i32(268435455 < uint32(o)) != 0 {
		C = 0
		goto f
	}
	E = 0
	F = 2
	G = (E - base.I32_clz(o<<(uint(F)%32)-1)) & 31
	if uint32(G) < uint32(F) {
		C = E
		goto f
	}
	H = int32(uint32(int32(1)<<(uint(G)%32)) >> 2)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 4 {
		g = I
		q = n
		h = H
		goto d
	}
	x = H
	goto c
j:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
m:
	w = t
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if af != ag {
		goto a
	}
	goto p
r:
	m.StepsLeft = b
	return 0
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	at = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if as != at {
		goto b
	}
	goto h
	goto h
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, h, e, i, s, b, t, j, u, k, l, n, o, p, f, q int32
	var r, a int32
	_, _ = t, u
	if 268435454 <= uint32(l1) {
		goto c
	}
	if 1048574 <= uint32(l1) {
		goto d
	}
	g = 1
	h = 0
	e = 3
	i = int32(uint32(g<<(uint(h-base.I32_clz(l1<<(uint(e)%32)+15))%32)) >> (uint(e) % 32))
	s = base.I32_div_u_s(l2, e)
	if base.B2i32(uint32(i-2) <= uint32(s<<(uint(g)%32)))|base.B2i32(uint32(l2) < uint32(l1)) == h {
		goto e
	}
	f = i
f:
	q = 8
	if uint32(f) <= uint32(q) {
		goto g
	}
	r = f
h:
	*(*int32)(unsafe.Add(d, uint32(l3))) = r
b:
	m.StepsLeft = c
	return base.B2i32(uint32(l1) < 268435454)
c:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	d = m.M
	c = m.StepsLeft
	goto b
i:
	*(*int32)(unsafe.Add(d, uint32(l3))) = 268435455
	goto b
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	goto b
j:
	if uint32(l1) < 2097151 {
		a = 2097152
		goto a
	}
	if uint32(l1) < 3145727 {
		a = 3145728
		goto a
	}
	if uint32(l1) < 4194303 {
		a = 4194304
		goto a
	}
	if uint32(l1) < 5242879 {
		a = 5242880
		goto a
	}
	if uint32(l1) < 6291455 {
		a = 6291456
		goto a
	}
	if uint32(l1) < 7340031 {
		a = 7340032
		goto a
	}
	if uint32(l1) < 8388607 {
		a = 8388608
		goto a
	}
	if uint32(l1) < 9437183 {
		a = 9437184
		goto a
	}
	if uint32(l1) < 11534335 {
		a = 11534336
		goto a
	}
	if uint32(l1) < 13631487 {
		a = 13631488
		goto a
	}
	if uint32(l1) < 15728639 {
		a = 15728640
		goto a
	}
	if uint32(l1) < 17825791 {
		a = 17825792
		goto a
	}
	if uint32(l1) < 20971519 {
		a = 20971520
		goto a
	}
	if uint32(l1) < 24117247 {
		a = 24117248
		goto a
	}
	if uint32(l1) < 27262975 {
		a = 27262976
		goto a
	}
	if uint32(l1) < 31457279 {
		a = 31457280
		goto a
	}
	if uint32(l1) < 35651583 {
		a = 35651584
		goto a
	}
	if uint32(l1) < 40894463 {
		a = 40894464
		goto a
	}
	if uint32(l1) < 46137343 {
		a = 46137344
		goto a
	}
	if uint32(l1) < 52428799 {
		a = 52428800
		goto a
	}
	if uint32(l1) < 59768831 {
		a = 59768832
		goto a
	}
	if uint32(l1) < 68157439 {
		a = 68157440
		goto a
	}
	if uint32(l1) < 77594623 {
		a = 77594624
		goto a
	}
	if uint32(l1) < 88080383 {
		a = 88080384
		goto a
	}
	if uint32(l1) < 99614719 {
		a = 99614720
		goto a
	}
	if uint32(l1) < 112197631 {
		a = 112197632
		goto a
	}
	if uint32(l1) < 126877695 {
		a = 126877696
		goto a
	}
	if uint32(l1) < 143654911 {
		a = 143654912
		goto a
	}
	if uint32(l1) < 162529279 {
		a = 162529280
		goto a
	}
	if uint32(l1) < 183500799 {
		a = 183500800
		goto a
	}
	if uint32(l1) < 206569471 {
		a = 206569472
		goto a
	}
	if uint32(l1) < 232783871 {
		a = 232783872
		goto a
	}
	if 262143999 <= uint32(l1) {
		goto i
	}
	a = 262144000
	goto a
d:
	if l1 != 1048574 {
		goto j
	}
	a = 1048576
	goto a
e:
	b = l2<<3 + 16
	t = base.B2i32(uint32(b) < 4081)
	if uint32(b) < 4081 {
		goto k
	}
	j = 4088
l:
	u = base.B2i32(1044480 < uint32(b))
	if 1044480 < uint32(b) {
		goto m
	}
	k = j
n:
	l = 16
	if uint32(b) <= uint32(l) {
		goto o
	}
	n = b
p:
	if uint32(b) < 4081 {
		goto q
	}
	o = 2093056
r:
	if 1044480 < uint32(b) {
		goto s
	}
	p = o
t:
	f = int32(uint32((k+n)&p) >> 3)
	goto f
k:
	j = 8
	goto l
m:
	k = 1048568
	goto n
o:
	n = l
	goto p
q:
	o = 8176
	goto r
s:
	p = -1048576
	goto t
g:
	r = q
	goto h
}
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, h, J, i, K, L, as, at, N, O, au, av, p, q, aw, P int32
	var ax, ay, az, Q, R, S, T, t, aA, aB, u, b, U, f, v, aC int32
	var aD, V, aE, W, w, aF, aG, X, aH, x, l, r, aI, y, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, g, Y, aT, s, d, Z, j, aa int32
	var aU, aV, ab, z, A, B, ac, aW, aX, aY, aZ, a0, C, ad, ae, a1 int32
	var af, a2, D, a3, ag, ah, a4, a5, ai, aj, a6, a7, n, a8, e, ak int32
	var k, al, a9, ba, am, E, F, G, an, bb, bc, bd, be, bf, ao, bg int32
	var ap, bh, o int32
	var bi, aq, H, bj, I, bk int64
	ar = m.G0
	h = ar - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = 48
	if K&L == L {
		goto j
	}
	N = 1023
	O = int32(uint32(K)>>11) & N
	if O != N {
		u = i
		b = O
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if q == 0 {
		t = p
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = aw&15 - 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax&8 != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+P<<2)+44))
	Q = az
l:
	R = int32(uint32(Q) >> 8)
	if R == 16777215 {
		t = p
		goto h
	}
	S = R + 1
	if uint32(p) < uint32(S) {
		goto m
	}
	T = p
n:
	t = T
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	u = aB
	b = t
g:
	U = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f = *(*int32)(unsafe.Add(a, uint32(U)+76))
	if f != 16777215 {
		goto o
	}
	if 16777214 <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = int32(uint32(aT)>>6) & 31
	if uint32(b) < uint32(s) {
		goto q
	}
	D = b + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(a3-16)))
	if uint32(ag) <= uint32(b-s) {
		goto r
	}
	n = g
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -523986010112
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(a8+(b-s)<<3))) = I
	if uint64(I) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if e == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ak != n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(b) < uint32(k) {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+196))
	am = ba + k
	if uint32(am) < uint32(b) {
		goto e
	}
	E = b + 1
	F = am
u:
	if uint32(b) < uint32(k) {
		goto v
	}
	G = k
w:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = G
	if uint32(E) < uint32(F) {
		goto x
	}
	an = E
y:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = an - G
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = bg - 16
	bk = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if bk == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = D
i:
	o = 1
d:
	m.G0 = h + 16
	m.StepsLeft = c
	return o
j:
	as = *(*int32)(unsafe.Add(a, uint32(J)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as-12)))
	u = i
	b = at
	goto g
k:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(q+P<<1)+36)))
	Q = ay
	goto l
m:
	T = S
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	V = int32(uint32(aD)>>6) & 31
	if uint32(f) < uint32(V) {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	W = aE + (f-V)<<3
C:
	bi = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*uint32)(unsafe.Add(a, uint32(U)+76)) = uint32(bi)
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	X = int32(uint32(aG)>>6) & 31
	if uint32(f) < uint32(X) {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = aH + (f-X)<<3
E:
	aq = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(aq) < 18446743571198377984 {
		goto c
	}
	l = base.I32_wrap_i64(aq)
	r = l & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if aI != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aJ == 0 {
		goto c
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aK)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aL == 1 {
		goto F
	}
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	Fn3508(m, aQ, l, aS)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(x))) = -523986010112
	goto i
B:
	W = v + f<<3 + 16
	goto C
D:
	x = w + f<<3 + 16
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	if aN != aP {
		goto c
	}
	goto G
p:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	o = 0
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -523986010112
	H = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(g+b<<3+16))) = H
	if uint64(H) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H)&-1048576)))
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if Z != g {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(b) < uint32(j) {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ab = aV + j
	if uint32(ab) < uint32(b) {
		goto f
	}
	z = b + 1
	A = ab
I:
	if uint32(b) < uint32(j) {
		goto J
	}
	B = j
K:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	if uint32(z) < uint32(A) {
		goto L
	}
	ac = z
M:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ac - B
N:
	C = 1
	ad = b + C
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = a1 - 16
	bj = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if bj == 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	o = C
	goto d
P:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto N
f:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aW != 1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aX != 0 {
		goto b
	}
	if Z != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aZ) < uint32(a0) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
H:
	aa = b + 1
	if uint32(aa) < uint32(j) {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = aa
	A = aU + j
	goto I
J:
	B = b
	goto K
L:
	ac = A
	goto M
Q:
	m.StepsLeft = c - 1
	aY = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto P
	}
	goto R
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a2
	o = C
	goto d
r:
	ah = D - s
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 25358736 {
		goto S
	}
T:
	ai = 3
	aj = int32(uint32(int32(1)<<(uint(0-base.I32_clz(ah<<(uint(ai)%32)+15))%32))>>(uint(ai)%32)) - 2
U:
	m.StepsLeft = c - 1
	a6 = Fn6987(m, g, l0, ag, aj)
	a = m.M
	c = m.StepsLeft
	if a6 == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = a7
	goto s
S:
	if uint32(ah) < 7 {
		aj = 6
		goto U
	}
	goto T
V:
	o = 0
	goto d
W:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto z
e:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bb != 1 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if bc != 0 {
		goto a
	}
	if ak != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = n
	be = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(be) < uint32(bf) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto a
t:
	al = b + 1
	if uint32(al) < uint32(k) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	E = al
	F = a9 + k
	goto u
v:
	G = b
	goto w
x:
	an = F
	goto y
X:
	m.StepsLeft = c - 1
	bd = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto W
	}
	goto Y
A:
	bh = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bh
	goto i
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, e, cd, h, o, aC, aD, ce, cf, cg, aE, ch, ci, cj, ck, aF int32
	var W, cl, p, aG, aH, B, aI, C, X, aJ, aK, Y, cm, aL, aM, aN int32
	var aO, D, Z, aa, cn, aP, aQ, aR, aS, q, ab, aT, aU, aV, E, ac int32
	var aW, aX, aY, ad, F, G, aZ, f, a0, a1, r, a2, a3, co, cp, cq int32
	var a4, cr, cs, ct, cu, a5, ae, cv, s, a6, a7, H, a8, I, af, a9 int32
	var ba, ag, cw, bb, bc, bd, be, J, ah, ai, cx, bf, bg, bh, bi, t int32
	var aj, cy, cz, ak, cA, bj, bk, bl, bm, bn, al, bo, am, bp, an, K int32
	var bq, ao, br, g, bs, bt, u, bu, bv, cB, cC, cD, bw, cE, cF, cG int32
	var cH, bx, ap, cI, v, by, bz, L, bA, N, aq, bB, bC, ar, cJ, bD int32
	var bE, bF, bG, O, as, at, cK, bH, bI, bJ, bK, w, au, cL, cM, av int32
	var cN, bL, bM, aw, bN, ax, bO, d, c, k, cO, cP, cQ, cR, cS, cT int32
	var cU, bP, bQ, cV, cW, P, l, Q, cX, bR, R, ay, bS, cY, bT, bU int32
	var bV, bW, x, cZ, c0, c1, bX, c2, S, n, T, c3, bY, U, az, bZ int32
	var c4, b0, b1, b2, b3, y, c5, c6, c7, b4, b5, c8, c9, V, da, db int32
	var i, aA, dc, dd, j, aB, de, z, A int32
	var b6, df, b7, dg, b8, dh, b9, di, dj, ca, dk, cb, dl, dm int64
	_ = da
	cc = m.G0
	e = cc - 16
	m.G0 = e
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cd != 0 {
		goto y
	}
z:
	z = 0
	A = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ac != 0 {
		goto B
	}
	aX = 0
C:
	aY = 2
	ad = int32(uint32(E) >> (uint(aW) % 32))
	F = ac + aX<<(uint(aY)%32) + ad<<3
	G = ac + ad<<(uint(aY)%32)
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aZ == 0 {
		d = G
		c = F
		goto a
	}
	if aZ&-2 != E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == a0 {
		d = G
		c = F
		goto a
	}
	a1 = 0
	if base.B2i32(f == a1)|base.B2i32(a0 == a1) != 0 {
		goto h
	}
	r = 0
	a2 = f & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == r {
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f-8)))
	a4 = cq & 3
E:
	if a4 != 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if cs&16 == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(ct-8)))
	if 1 < uint64(b8) {
		b9 = b8
		goto l
	}
	aj = 0
m:
	if aj == 0 {
		goto h
	}
	di = *(*int64)(unsafe.Add(a, uint32(e)))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cz = Fn1423(m, cy, e+8)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto F
	}
	dj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if di == dj {
		d = G
		c = F
		goto a
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bj = 32 - cA
	if ak != 0 {
		goto G
	}
	bk = 0
H:
	bl = 2
	bm = -1
	bn = int32(int64(bm<<(uint(bj)%32)) ^ int64(bm))
	al = bn & (ad + 1)
	bo = ak + bk<<(uint(bl)%32) + al<<3
	am = ak + al<<(uint(bl)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if bp == 0 {
		d = am
		c = bo
		goto a
	}
	an = am
	K = bo
	bq = al
	ao = 2
	br = bp
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br&-2 != E {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == bs {
		d = an
		c = K
		goto a
	}
	bt = 0
	if base.B2i32(g == bt)|base.B2i32(bs == bt) != 0 {
		goto i
	}
	u = 0
	bu = g & -1048576
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == u {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g-8)))
	bw = cD & 3
K:
	if bw != 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+4)))
	if cF&16 == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(cG-8)))
	if 1 < uint64(ca) {
		cb = ca
		goto o
	}
	au = 0
p:
	if au == 0 {
		goto i
	}
	dl = *(*int64)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cM = Fn1423(m, cL, e+8)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		goto L
	}
	dm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if dl == dm {
		d = an
		c = K
		goto a
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if av != 0 {
		goto M
	}
	bL = 0
N:
	bM = 2
	aw = (bq + ao) & bn
	bN = av + bL<<(uint(bM)%32) + aw<<3
	ax = av + aw<<(uint(bM)%32)
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bO != 0 {
		an = ax
		K = bN
		bq = aw
		ao = ao + 1
		br = bO
		goto I
	}
	d = ax
	c = bN
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k == 0 {
		z = d
		A = c
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cO) < 2 {
		z = d
		A = c
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(cQ)
	if cP == 0 {
		goto O
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, k, c, 8487296)
	a = m.M
	b = m.StepsLeft
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(bP)
	if cU == bP {
		goto P
	}
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ == 0 {
		z = d
		A = c
		goto e
	}
	m.StepsLeft = b - 1
	Fn7025(m, bQ+16, k)
	a = m.M
	b = m.StepsLeft
	z = d
	A = c
	goto e
R:
	aT = -2
	dg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aU = base.I32_wrap_i64(dg) * -1640531527
	if uint32(aU) <= 1 {
		goto S
	}
	aV = aU & aT
T:
	E = aV
	goto j
y:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		E = -2
		goto j
	}
	o = 0
	aC = h & -1048576
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == o {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aE = cg & 3
V:
	if aE != 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if ci&16 == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(cj-8)))
	if 1 < uint64(b6) {
		b7 = b6
		goto r
	}
	ab = 0
s:
	if ab != 0 {
		goto R
	}
	goto z
b:
	ab = q
	goto s
r:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = b7
	q = 1
	goto b
q:
	if aD != 0 {
		goto W
	}
	aF = aC + 32
X:
	W = *(*int32)(unsafe.Add(a, uint32(aF)))
	cl = *(*int32)(unsafe.Add(a, uint32(W)+1724))
	if cl == 0 {
		goto Y
	}
	p = *(*int32)(unsafe.Add(a, uint32(W)+1720))
	aG = -2
	aH = h * -480352335
	if uint32(aH) <= 1 {
		goto Z
	}
	B = aH & aG
aa:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1712)))
	C = int32(uint32(B) >> (uint(aI) % 32))
	X = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	if X == 0 {
		q = o
		goto b
	}
	aJ = 32 - aI
	if p != 0 {
		goto ab
	}
	aK = 0
ac:
	Y = p + aK<<2
	if B == X&-2 {
		goto ad
	}
ae:
	aL = -1
	aM = int32(int64(aL<<(uint(aJ)%32)) ^ int64(aL))
	aN = aM & (C + 1)
	aO = *(*int32)(unsafe.Add(a, uint32(p+aN<<2)))
	if aO == 0 {
		q = o
		goto b
	}
	D = aN
	Z = aO
	aa = 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == Z&-2 {
		goto ag
	}
ah:
	aP = (D + aa) & aM
	aQ = *(*int32)(unsafe.Add(a, uint32(p+aP<<2)))
	if aQ != 0 {
		D = aP
		Z = aQ
		aa = aa + 1
		goto af
	}
	q = o
	goto b
U:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[51])))
	aE = cf
	goto V
W:
	ck = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aF = ck & -4
	goto X
Y:
	ab = 0
	goto s
Z:
	B = aG
	goto aa
ab:
	aK = int32(1) << (uint(aJ) % 32)
	goto ac
t:
	if uint32(aS) < 2 {
		q = o
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(Y+aR<<4)+8))
	b7 = df
	goto r
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(Y+C<<4)))
	if cm == h {
		aR = C
		aS = X
		goto t
	}
	goto ae
ag:
	cn = *(*int32)(unsafe.Add(a, uint32(Y+D<<4)))
	if cn == h {
		aR = D
		aS = Z
		goto t
	}
	goto ah
S:
	aV = aT
	goto T
B:
	aX = int32(1) << (uint(32-aW) % 32)
	goto C
L:
	dd = m.G0
	j = dd - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8524949
	aB = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, aB, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	de = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn973(m, de, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
F:
	db = m.G0
	i = db - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8524949
	aA = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, aA, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn973(m, dc, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = aA
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = t
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(e))) = b9
	t = 1
	goto c
k:
	if a3 != 0 {
		goto ai
	}
	a5 = a2 + 32
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(a5)))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+1724))
	if cv == 0 {
		goto ak
	}
	s = *(*int32)(unsafe.Add(a, uint32(ae)+1720))
	a6 = -2
	a7 = f * -480352335
	if uint32(a7) <= 1 {
		goto al
	}
	H = a7 & a6
am:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1712)))
	I = int32(uint32(H) >> (uint(a8) % 32))
	af = *(*int32)(unsafe.Add(a, uint32(s+I<<2)))
	if af == 0 {
		t = r
		goto c
	}
	a9 = 32 - a8
	if s != 0 {
		goto an
	}
	ba = 0
ao:
	ag = s + ba<<2
	if H == af&-2 {
		goto ap
	}
aq:
	bb = -1
	bc = int32(int64(bb<<(uint(a9)%32)) ^ int64(bb))
	bd = bc & (I + 1)
	be = *(*int32)(unsafe.Add(a, uint32(s+bd<<2)))
	if be == 0 {
		t = r
		goto c
	}
	J = bd
	ah = be
	ai = 2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == ah&-2 {
		goto as
	}
at:
	bf = (J + ai) & bc
	bg = *(*int32)(unsafe.Add(a, uint32(s+bf<<2)))
	if bg != 0 {
		J = bf
		ah = bg
		ai = ai + 1
		goto ar
	}
	t = r
	goto c
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[51])))
	a4 = cp
	goto E
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(f-8)))
	a5 = cu & -4
	goto aj
ak:
	aj = 0
	goto m
al:
	H = a6
	goto am
an:
	ba = int32(1) << (uint(a9) % 32)
	goto ao
u:
	if uint32(bi) < 2 {
		t = r
		goto c
	}
	dh = *(*int64)(unsafe.Add(a, uint32(ag+bh<<4)+8))
	b9 = dh
	goto l
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(ag+I<<4)))
	if cw == f {
		bh = I
		bi = af
		goto u
	}
	goto aq
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ag+J<<4)))
	if cx == f {
		bh = J
		bi = ah
		goto u
	}
	goto at
G:
	bk = int32(1) << (uint(bj) % 32)
	goto H
d:
	au = w
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = cb
	w = 1
	goto d
n:
	if bv != 0 {
		goto au
	}
	bx = bu + 32
av:
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	cI = *(*int32)(unsafe.Add(a, uint32(ap)+1724))
	if cI == 0 {
		goto aw
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+1720))
	by = -2
	bz = g * -480352335
	if uint32(bz) <= 1 {
		goto ax
	}
	L = bz & by
ay:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1712)))
	N = int32(uint32(L) >> (uint(bA) % 32))
	aq = *(*int32)(unsafe.Add(a, uint32(v+N<<2)))
	if aq == 0 {
		w = u
		goto d
	}
	bB = 32 - bA
	if v != 0 {
		goto az
	}
	bC = 0
aA:
	ar = v + bC<<2
	if L == aq&-2 {
		goto aB
	}
aC:
	bD = -1
	bE = int32(int64(bD<<(uint(bB)%32)) ^ int64(bD))
	bF = bE & (N + 1)
	bG = *(*int32)(unsafe.Add(a, uint32(v+bF<<2)))
	if bG == 0 {
		w = u
		goto d
	}
	O = bF
	as = bG
	at = 2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == as&-2 {
		goto aE
	}
aF:
	bH = (O + at) & bE
	bI = *(*int32)(unsafe.Add(a, uint32(v+bH<<2)))
	if bI != 0 {
		O = bH
		as = bI
		at = at + 1
		goto aD
	}
	w = u
	goto d
J:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[51])))
	bw = cC
	goto K
au:
	cH = *(*int32)(unsafe.Add(a, uint32(g-8)))
	bx = cH & -4
	goto av
aw:
	au = 0
	goto p
ax:
	L = by
	goto ay
az:
	bC = int32(1) << (uint(bB) % 32)
	goto aA
v:
	if uint32(bK) < 2 {
		w = u
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(ar+bJ<<4)+8))
	cb = dk
	goto o
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(ar+N<<4)))
	if cJ == g {
		bJ = N
		bK = aq
		goto v
	}
	goto aC
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(ar+O<<4)))
	if cK == g {
		bJ = O
		bK = as
		goto v
	}
	goto aF
M:
	bL = int32(1) << (uint(32-cN) % 32)
	goto N
P:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cV&1 != 0 {
		goto aG
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	c2 = m.G0
	S = c2 - 16
	m.G0 = S
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bX
	if n != 0 {
		goto aH
	}
aI:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b3 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b3&-1048576)))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if c5 != 1 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+156))
	if c == c6 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, y+128, S+12)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = S + 16
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b4 = 1
	b5 = c7 - b4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b5
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c9 != 0 {
		goto aL
	}
	V = 0
aM:
	if base.B2i32(uint32(V) < 5)|base.B2i32(uint32(int32(uint32(V)>>2)) < uint32(b5)) == 0 {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto A
O:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(cR)
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	cW = m.G0
	P = cW - 16
	m.G0 = P
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if l != 0 {
		goto aP
	}
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(bW&-1048576)))
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if cZ != 1 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if c == c0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, P+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = P + 16
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c1 + 1
	goto aK
aP:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Q != 0 {
		goto aS
	}
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if bV != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto aQ
aS:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	bR = int32(1) << (uint(32-cX) % 32)
	R = bR<<2 + Q + 16
	ay = Q
	bS = bR
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(cY) < 2 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R-12)))
	if R == bT {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
w:
	bU = bS - 1
	if bU != 0 {
		R = R + 32
		ay = ay + 4
		bS = bU
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto aV
aR:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto g
aH:
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T != 0 {
		goto aX
	}
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if b2 != 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto aI
aX:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bY = int32(1) << (uint(32-c3) % 32)
	U = bY<<2 + T + 16
	az = T
	bZ = bY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(c4) < 2 {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U-12)))
	if U == b0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
x:
	b1 = bZ - 1
	if b1 != 0 {
		U = U + 32
		az = az + 4
		bZ = b1
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	goto a0
aJ:
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = 0
	goto f
aL:
	V = b4 << (uint(32-c8) % 32)
	goto aM
aN:
	m.StepsLeft = b - 1
	da = Fn7026(m, l1+16, int32(uint32(V)>>1))
	a = m.M
	b = m.StepsLeft
	goto aO
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, j, c, l, r, k, i, s, t, u, v, w, q, x, y int32
	var z, n, al, A, am, an, ao, ap, g, B, aq, ar, as, C, at, d int32
	var D, au, E, F, G, H, I, J, K, L, av, aw, ax, h, N, ay int32
	var az, aA, O, aB, e, P, aC, Q, R, S, T, U, V, W, X, aD int32
	var aE, Y, aF, aG, aH, Z, aI, f, aa, aJ, ab, ac, ad, ae, af, ag int32
	var ah, ai, aK int32
	var o, aj int64
	_, _, _ = an, ao, ax
	p = 0
	ak = m.G0
	j = ak - 16
	m.G0 = j
	if uint32(l2) < 1000001 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8589976
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	c = Fn1061(m, l2*312+16)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return
m:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	Y = 1
	aF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(Y)))
	if aF != Y {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG == 1 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto p
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l2 == l {
		goto e
	}
	if l2 != 1 {
		goto t
	}
	x = p
u:
	y = x * 312
	z = 16
	n = y + (c + z)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = aj
	*(*int64)(unsafe.Add(a, uint32(n)+6)) = aj
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(n))) = y + z
e:
	A = 1
	am = 0
	an = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(A)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ao = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(A)))
	m.StepsLeft = b - 1
	ap = Fn7068(m, l1, j+12)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g == am {
		goto f
	}
	B = 1
	aq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(B)))
	if aq != B {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ar == 1 {
		goto v
	}
w:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != 0 {
		goto x
	}
y:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if at != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
f:
	if ap == 0 {
		goto m
	}
	aw = 0
	ax = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(int32(1))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if h == aw {
		goto g
	}
	N = 1
	ay = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(N)))
	if ay != N {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az == 1 {
		goto B
	}
C:
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != 0 {
		goto D
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aB != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto a
t:
	r = p
	k = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = c + k
	s = 16
	t = i + s
	o = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = o
	u = 328
	v = i + u
	*(*int64)(unsafe.Add(a, uint32(v))) = o
	*(*int64)(unsafe.Add(a, uint32(i+22))) = o
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(i+30))) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(i+334))) = o
	*(*uint16)(unsafe.Add(a, uint32(i+342))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(t))) = k + s
	*(*int32)(unsafe.Add(a, uint32(v))) = k + u
	q = r + 2
	if l2&1048574 != q {
		r = q
		k = k + 624
		goto H
	}
	if l2&1 == 0 {
		goto e
	}
	x = q
	goto u
v:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(as)
	m.StepsLeft = b - 1
	Fn3820(m, g)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto y
z:
	d = g + 16
	D = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	switch au - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
b:
	L = D + 1
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(L) < uint32(av) {
		d = d + 312
		D = L
		goto I
	}
	goto A
h:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto b
K:
	G = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if G != 4 {
		goto L
	}
M:
	H = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if H != d+60 {
		goto N
	}
O:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if I != d+40 {
		goto P
	}
Q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 16 {
		goto b
	}
	K = J
	goto h
J:
	E = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if E != d+176 {
		goto R
	}
S:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F != d+32 {
		K = F
		goto h
	}
	goto b
R:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto S
L:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto Q
B:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aA)
	m.StepsLeft = b - 1
	Fn3820(m, h)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto E
F:
	e = h + 16
	P = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	switch aC - 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
c:
	X = P + 1
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(X) < uint32(aD) {
		e = e + 312
		P = X
		goto T
	}
	goto G
i:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	S = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if S != 4 {
		goto W
	}
X:
	T = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if T != e+60 {
		goto Y
	}
Z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if U != e+40 {
		goto aa
	}
ab:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if V == 16 {
		goto c
	}
	W = V
	goto i
U:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if Q != e+176 {
		goto ac
	}
ad:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != e+32 {
		W = R
		goto i
	}
	goto c
ac:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ad
W:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto ab
n:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aH)
	m.StepsLeft = b - 1
	Fn3820(m, c)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto q
r:
	f = c + 16
	aa = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	switch aJ - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
d:
	ai = aa + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ai) < uint32(aK) {
		f = f + 312
		aa = ai
		goto ae
	}
	goto s
j:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto d
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ad != 4 {
		goto ah
	}
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ae != f+60 {
		goto aj
	}
ak:
	af = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if af != f+40 {
		goto al
	}
am:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ag == 16 {
		goto d
	}
	ah = ag
	goto j
af:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if ab != f+176 {
		goto an
	}
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ac != f+32 {
		ah = ac
		goto j
	}
	goto d
an:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto ao
ah:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto am
}
func Fn7306(m *base.Module, l0 int32) int32 {
	var c uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, i, J, K, aw, q, L, d, N, ax, ay, az, aA, O, aB int32
	var aC, e, r, aD, s, t, aE, P, Q, aF, R, S, T, u, aG, aH int32
	var aI, v, aJ, U, j, V, aK, W, X, aL, aM, f, w, aN, x, y int32
	var aO, Y, Z, aP, aa, ab, ac, z, aQ, ad, k, ae, aR, af, l, ag int32
	var aS, ah, g, ai, aT, aU, aV, aW, aX, n, A, aY, aZ, aj, a0, a1 int32
	var h, B, a2, C, D, a3, ak, al, a4, am, an, ao, E, a5, ap, a6 int32
	var aq, a7, a8, o, F, a9, ba, G, bb, ar, as, bc, bd, at, be, bf int32
	var au, bg, bh, bi, bj, H, bk, bl, av, bm int32
	_, _, _, _, _, _, _, _, _, _, _ = aA, aF, aI, aJ, aP, aQ, aW, a4, a5, bk, bm
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25520108
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 25520076
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25520008
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if I != 0 {
		goto l
	}
	q = p
m:
	if q != 4 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 0
	if L != 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if d == 0 {
		goto e
	}
	N = 1
	ax = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(N)))
	if ax != N {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	O = l0 + 280
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aC == 0 {
		goto a
	}
	e = l0 + 292
r:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(r), base.Ui32(r|-2147483648)))
	if r != aD {
		goto r
	}
	s = l0 + 288
s:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t), base.Ui32(t+1)))
	if t != aE {
		goto s
	}
	P = 2147483647
	Q = 0
	aF = base.AtomicNotify(m, s, Q, P)
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&P == Q {
		goto a
	}
	S = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, e, 0, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&2147483647 != 0 {
		S = T
		goto t
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if u != 0 {
		goto u
	}
v:
	v = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	aJ = base.B2i32(128 < v)
	if 128 < v {
		goto w
	}
	U = 0
x:
	if 128 < v {
		G = U
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if j == 0 {
		goto f
	}
	V = 1
	aK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(V)))
	if aK != V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if W != 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
f:
	X = l0 + 192
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if aL == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aM == 0 {
		goto c
	}
	f = l0 + 204
A:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(w), base.Ui32(w|-2147483648)))
	if w != aN {
		goto A
	}
	x = l0 + 200
B:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(y), base.Ui32(y+1)))
	if y != aO {
		goto B
	}
	Y = 2147483647
	Z = 0
	aP = base.AtomicNotify(m, x, Z, Y)
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa&Y == Z {
		goto c
	}
	ab = aa
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, f, 0, ab)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac&2147483647 != 0 {
		ab = ac
		goto C
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	aQ = base.B2i32(128 < z)
	if 128 < z {
		goto D
	}
	ad = 0
E:
	if 128 < z {
		G = ad
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if k == 0 {
		goto g
	}
	ae = 1
	aR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(ae)))
	if aR != ae {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af != 1 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l == 0 {
		goto h
	}
	ag = 1
	aS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(ag)))
	if aS != ag {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ah != 1 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if g == 0 {
		goto i
	}
	ai = 1
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+4)), base.Ui32(ai)))
	if aT != ai {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if aX != 0 {
		goto j
	}
	n = l0 + 124
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A == n {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(aY))) = A
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = n
j:
	aj = l0 + 68
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if a1 == 0 {
		goto d
	}
	h = l0 + 80
J:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(B), base.Ui32(B|-2147483648)))
	if B != a2 {
		goto J
	}
	C = l0 + 76
K:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(D+1)))
	if D != a3 {
		goto K
	}
	ak = 2147483647
	al = 0
	a4 = base.AtomicNotify(m, C, al, ak)
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am&ak == al {
		goto d
	}
	an = am
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, h, 0, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao&2147483647 != 0 {
		an = ao
		goto L
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	a5 = base.B2i32(128 < E)
	if 128 < E {
		goto M
	}
	ap = 0
N:
	if 128 < E {
		G = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a6 == 1 {
		goto O
	}
P:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if a8 != 0 {
		goto k
	}
	o = l0 + 12
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if F == o {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a9))) = F
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
k:
	m.StepsLeft = b
	return l0
l:
	i = p
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if J != 0 {
		goto R
	}
S:
	K = i + 4
	if uint32(K) < uint32(p+I<<2) {
		i = K
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	q = aw
	goto m
R:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto S
n:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto q
b:
	bb = m.G1
	ar = 40
	*(*int32)(unsafe.Add(a, uint32(bb+ar))) = G
	as = 8529987
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc+ar)))
	m.StepsLeft = b - 1
	at = Fn927(m, bd)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, _consts[43]))
	if be < 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bf = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	au = bf
U:
	bg = *(*int32)(unsafe.Add(a, _consts[44]))
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bi == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bj = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	bk = Fn985(m, as, bj, 1, H)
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
V:
	m.StepsLeft = b - 1
	bl = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	av = 25925896
	m.StepsLeft = b - 1
	bm = Fn985(m, at, bl, 1, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[45])) = bh
	*(*int32)(unsafe.Add(a, _consts[44])) = bg
	if base.B2i32(au == 0) == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	U = 28
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto z
D:
	ad = 28
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto I
M:
	ap = 28
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if a7 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, aq+88)
	a = m.M
	b = m.StepsLeft
	goto P
T:
	au = 0
	goto U
W:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn7331(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, z, c, A, au, av, B, C, aw, l, D, E, ax, F, n, G int32
	var H, d, I, ay, i, J, K, az, L, aA, N, aB, O, j, P, aC int32
	var Q, R, S, T, U, V, e, f, W, X, o, p, Y, q, Z, aa int32
	var ab, r, ac, ad, s, ae, af, t, u, ag, ah, ai, aj, h, g, ak int32
	var aD, aE, aF, aG, aH, v, w, al, am, an, aI, k, aJ, ao, ap, aK int32
	var x, aL, aM, aN int32
	var aO, aq, ar, as, aP, aQ, y int64
	_ = aN
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if at != 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aO + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	B = 32 - av
	C = int32(1) << (uint(B) % 32)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aw != 0 {
		goto d
	}
	l = 0
e:
	if uint32(A+au) < uint32(int32(uint32(l*3)>>2)) {
		goto a
	}
	D = 2
	if uint32(A) < uint32(int32(uint32(l)>>(uint(D)%32))) {
		goto f
	}
	E = C
g:
	m.StepsLeft = b - 1
	ax = Fn7206(m, c, E, 0)
	a = m.M
	b = m.StepsLeft
	if ax != 2 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq + 256
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == F {
		goto a
	}
	G = 32 - base.I32_wrap_i64(aq)&255
	H = int32(1) << (uint(G) % 32)
	if 2 <= uint32(G) {
		goto h
	}
	j = n
	P = H
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC & -2
	Q = P - 1
	if Q != 0 {
		j = j + 4
		P = Q
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = base.I32_wrap_i64(ar) & 255
	T = 32 - S
	U = T
	V = S
	e = R
	f = 0
	W = int32(1) << (uint(T) % 32)
	as = ar
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 2
	o = e + f<<(uint(X)%32)
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = 0
	if base.B2i32(uint32(X) <= uint32(p))&base.B2i32(p&1 == Y) == Y {
		goto l
	}
	q = int32(uint32(p) >> (uint(V) % 32))
	Z = e + q<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&1 != 0 {
		goto m
	}
	t = q
	u = Z
	ag = aa
n:
	if t == f {
		goto c
	}
	ah = 2
	ai = e + W<<(uint(ah)%32)
	aj = 3
	h = ai + t<<(uint(aj)%32)
	g = ai + f<<(uint(aj)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ah) <= uint32(ag) {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aE
c:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(u))) = aF | 1
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = aH
	w = f
	y = aQ
p:
	if v == 0 {
		goto a
	}
	al = base.I32_wrap_i64(y) & 255
	am = 32 - al
	an = int32(1) << (uint(am) % 32)
	if uint32(w) < uint32(an) {
		U = am
		V = al
		e = v
		f = w
		W = an
		as = y
		goto k
	}
a:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aI != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ao = aJ << 2
	if 12 <= uint32(ao) {
		goto q
	}
	x = 4
r:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aL == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if int32(uint32(x)>>(uint(32-aM)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aN = Fn7206(m, k, x, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
d:
	l = C
	goto e
f:
	E = D << (uint(B) % 32)
	goto g
h:
	d = n
	I = H & -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	i = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = ay & i
	J = 4
	K = d + J
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = az & i
	L = d + 8
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & i
	N = d + 12
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB & i
	O = I - J
	if O != 0 {
		d = d + 16
		I = O
		goto s
	}
	goto j
l:
	v = e
	w = f + 1
	y = as
	goto p
m:
	ab = -1
	r = 1
	ac = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	s = (r + ac) & int32(int64(ab<<(uint(U)%32))^int64(ab))
	ae = e + s<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af&ad != 0 {
		r = r + ad
		ac = s
		goto t
	}
	t = s
	u = ae
	ag = af
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	aP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	goto c
q:
	ap = 1
	aK = base.I32_div_u_s(ao|2, int32(3))
	x = ap << (uint(0-base.I32_clz(aK-ap)) % 32)
	goto r
}
func Fn7420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, at, c, h, q, au, av, aw, D, r, E, F, G, ax, ay, az int32
	var s, H, aA, t, I, J, K, L, aB, N, aC, aD, i, aE, f, O int32
	var u, aF, aG, n, P, Q, R, j, v, S, w, aH, aI, o, T, U int32
	var V, e, W, aJ, aK, x, X, aL, Y, y, Z, aa, ab, aM, aN, aO int32
	var ac, aP, ad, z, ae, af, ag, k, aQ, aR, aS, aT, aU, aV, ah, aW int32
	var ai, A, aj, ak, al, B, aX, aY, aZ, a0, a1, l, am, an, ao, d int32
	var p, ap, aq, a2, ar, as, C, a3, a4, a5 int64
	g = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == q {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ax == 64 {
		goto i
	}
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 510
	i = c + 72
	aE = m.G0
	f = aE - 32
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == u {
		goto k
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	S = u + j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	p = base.I64_extend_i32_u(v)
	switch v - 99 {
	case 0, 1:
		goto l
	default:
	case 6, 17:
		goto m
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto n
	case 12, 13:
		goto o
	case 25, 26, 27, 28:
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI + S - aH
	o = 0
	m.StepsLeft = b - 1
	T = Fn5132(m, 8452102, f+16)
	a = m.M
	b = m.StepsLeft
	if T == o {
		e = o
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if V == 0 {
		e = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	e = o
b:
	m.G0 = f + 32
	if e != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(c))) = av + h - au
	aw = m.G0
	D = 16
	r = aw - D
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	m.StepsLeft = b - 1
	E = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + D
	if E == 0 {
		d = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if G == 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
q:
	as = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if 238 <= uint64(as&510) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = as
	k = 0
	m.StepsLeft = b - 1
	aQ = Fn7421(m, l0, 1, l3)
	a = m.M
	b = m.StepsLeft
	if aQ == k {
		d = k
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aR != 0 {
		goto s
	}
	C = 4294967295
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if uint64(a3) <= uint64(C) {
		goto u
	}
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8433427
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU + aV - aT
	ah = c + 48
	aW = m.G0
	ai = 16
	A = aW - ai
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	m.StepsLeft = b - 1
	aj = Fn5133(m, 8452102, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + ai
	if aj == 0 {
		d = k
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if al == 0 {
		d = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	d = k
	goto a
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8578969
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aK + W - aJ
	x = 0
	X = c + 32
	aL = m.G0
	Y = 16
	y = aL - Y
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	m.StepsLeft = b - 1
	Z = Fn5133(m, 8452102, X)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + Y
	if Z == 0 {
		d = x
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if ab == 0 {
		d = x
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	d = x
	goto a
i:
	if l2 != 0 {
		goto v
	}
	L = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if L == q {
		W = q
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	N = h + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	if aB != 0 {
		W = N
		goto d
	}
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aC)
	goto j
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8441059
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + h - ay
	s = 16
	H = c + s
	aA = m.G0
	t = aA - s
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	m.StepsLeft = b - 1
	I = Fn5133(m, 8452102, H)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + s
	if I == 0 {
		d = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if K == 0 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
k:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + O - aF
	n = 0
	m.StepsLeft = b - 1
	P = Fn5132(m, 8452102, f)
	a = m.M
	b = m.StepsLeft
	if P == n {
		e = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if R == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	e = n
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(i))) = p << 1
	e = j
	goto b
n:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = p<<(uint(ar)%64) | ar
	e = j
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 510
	m.StepsLeft = b - 1
	w = Fn7080(m, l0, aD, base.B2i32(v == 99), f+24)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		e = w
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(i))) = a2
	e = w
	goto b
m:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = p<<(uint(aq)%64) | aq
	e = j
	goto b
o:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = p<<(uint(ap)%64) | ap
	e = j
	goto b
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN + aO - aM
	ac = c - -64
	aP = m.G0
	ad = 16
	z = aP - ad
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ac
	m.StepsLeft = b - 1
	ae = Fn5133(m, 8452102, ac)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + ad
	if ae == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if ag == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
e:
	d = 0
	goto a
f:
	B = 1
	if l2 != 0 {
		d = B
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	if base.I32_wrap_i64(a5&1) != 0 {
		d = B
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aX != 0 {
		d = B
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = m.G0
	l = a1 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8456734
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + aZ - a0
	m.StepsLeft = b - 1
	am = Fn5132(m, 8452102, l)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if ao == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = l + 16
	d = 0
	goto a
s:
	C = -1
	goto t
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if aS == 0 {
		goto f
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	if uint64(a4) <= uint64(C) {
		goto f
	}
	goto c
	goto c
}
func Fn7741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, L, N, aB, O, s, aC, e, t, w, P, q, aD, Q int32
	var y, aE, u, aF, R, aG, aH, aI, aJ, z, S, T, U, A, B, aK int32
	var aL, aM, V, aN, aO, aP, d, aQ, W, X, Y, C, aR, aS, aT, aU int32
	var aV, Z, v, aW, aX, aY, aZ, aa, f, ab, a0, g, ac, ad, p, a1 int32
	var a2, ae, a3, a4, a5, af, a6, i, a7, a8, a9, ba, ag, ah, bb, ai int32
	var aj, D, j, bc, bd, E, be, bf, bg, ak, al, bh, F, bi, bj, bk int32
	var am, x, bl, an, G, ao, H, ap, I, aq, bm, ar, as, at, au, h int32
	var bn, o, bo, bp, bq, br, bs, bt, bu, av, bv, bw, bx, by, bz, J int32
	var bA, bB, k int32
	var aw, l, r, K, bC, bD, ax, ay, n, bE int64
	_, _, _, _, _, _ = a7, a8, a9, bl, bv, bA
	az = m.G0
	c = az - 224
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(aA+56)))
	if aw&-4294967296 != -523986010112 {
		goto g
	}
h:
	N = 0
	m.StepsLeft = b - 1
	aB = Fn10925(m, l0, l1, 5, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		k = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(O+32)))
	if l&-4294967296 != -523986010112 {
		goto i
	}
j:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+163)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = s
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 6
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+195)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = K
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(s)
	aC = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+199)) = uint16(aC)
k:
	aP = m.G0
	d = aP - 112
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + W
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 | 1
	X = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 56
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(Y+W)))
	if ax&-4294967296 != -523986010112 {
		goto l
	}
	C = 0
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+316))
	if C != aT {
		goto n
	}
o:
	ay = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 24
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	if ay&-4294967296 != -523986010112 {
		goto p
	}
	Z = 0
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	m.StepsLeft = b - 1
	v = Fn7574(m, l0, d+16, d+32)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25524904
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	aa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if X != aa {
		goto r
	}
s:
	m.G0 = d + 112
	if v == 0 {
		k = N
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 6
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = n
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+151)) = n
	ab = c + 8
	m.StepsLeft = b - 1
	Fn7696(m, c+160, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn1018(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn909(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = v
	bE = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	ac = Fn2272(m, g, c, ab)
	a = m.M
	b = m.StepsLeft
	if ac&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a4+56))) = base.I64_extend_i32_u(g)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = a5 & -1048576
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a6 != 0 {
		k = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(af)+32))
	a7 = 48
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	a9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(19894))))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(ba) < uint32(ag) {
		k = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+968))
	if bb != 0 {
		k = g
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aj == -1 {
		goto u
	}
	D = aj
v:
	if uint32(ai) < uint32(D) {
		k = g
		goto a
	}
	j = ah + 832
	bc = 5
	bd = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	be = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+968))
	if bf != 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ak)
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(ai) | base.I64_extend_i32_u(D)<<32
	if bg == al {
		goto w
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(bx)
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if by != 99 {
		goto c
	}
x:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(bc))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(bz)+68))
	bA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J)+1260)), base.Ui32(int32(2))))
	bB = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+1276)), uint32(bB))
	m.StepsLeft = b - 1
	Fn7353(m, J)
	a = m.M
	b = m.StepsLeft
c:
	k = g
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return k
g:
	L = base.I32_wrap_i64(aw)
	if L != 0 {
		k = L
		goto a
	}
	goto h
y:
	e = c + 160
	t = base.I32_wrap_i64(l)
	w = 3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t & w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(t)>>5) & w
	P = 4
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = int32(uint32(t)>>(uint(P)%32)) & q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = int32(uint32(t)>>2) & w
	aD = base.I32_wrap_i64(int64(uint64(r)>>39)) & q
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(int64(uint64(r)>>37)) & w
	Q = 15
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.I32_wrap_i64(int64(uint64(r)>>33)) & Q
	y = 31
	aE = base.I32_wrap_i64(int64(uint64(r)>>28)) & y
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aE)
	u = base.I32_wrap_i64(r)
	aF = int32(uint32(u)>>23) & y
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aF)
	R = 127
	aG = int32(uint32(u)>>16)&R - q
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aG)
	aH = int32(uint32(u)>>9)&R - q
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aH)
	aI = int32(uint32(u)>>(uint(P)%32))&y + q
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(u&Q<<(uint(q)%32))+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aJ)
	z = base.I32_wrap_i64(int64(uint64(l) >> 7))
	S = 65535
	if z&S == S {
		goto z
	}
	A = 31
	B = 65
	aK = z&A + B
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(aK)
	aL = int32(uint32(z)>>10)&A + B
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aL)
	aM = int32(uint32(t)>>12)&A + B
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(aM)
A:
	bC = int64(uint64(l) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(bC)
	bD = int64(uint64(l) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = base.I32_wrap_i64(int64(uint64(l)>>44)) & 7
	V = 3
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = base.I32_wrap_i64(int64(uint64(l)>>42)) & V
	aN = base.I32_wrap_i64(int64(uint64(l)>>41)) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+45)) = uint8(aN)
	aO = base.I32_wrap_i64(int64(uint64(l)>>39)) & V
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(aO)
	goto k
i:
	r = *(*int64)(unsafe.Add(a, uint32(O+40)))
	if r&-4294967296 != -523986010112 {
		goto y
	}
	goto j
z:
	T = c + 196
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(U)
	goto A
l:
	C = base.I32_wrap_i64(ax)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	aU = 30062
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	goto o
p:
	Z = base.I32_wrap_i64(ay)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad != 0 {
		goto B
	}
C:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	switch ac & 254 {
	case 0:
		goto b
	default:
	case 2:
		goto F
	case 4:
		goto G
	case 6:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn9904(m, ad)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	if p == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1 != 1314014720 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9910(m, p+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if p == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
d:
	goto E
b:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto a
F:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
H:
	if l0 != 0 {
		goto I
	}
J:
	goto b
G:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a2 + ae
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a3 - ae
	goto J
u:
	D = ag
	goto v
w:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	if F != E {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+968))
	if bj&-2 == 2 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+112))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+3668)) = uint8(am)
	x = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(x)+944))
	if an == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+940))
	ao = an << 2
	H = ao - 4
	ap = 28
	if H&ap != ap {
		goto K
	}
	au = G
L:
	if uint32(H) < 28 {
		goto f
	}
	h = au
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(o)
	bo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(bo)+2316)) = uint8(o)
	bp = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(bp)+2316)) = uint8(o)
	bq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2316)) = uint8(o)
	br = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(br)+2316)) = uint8(o)
	bs = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(bs)+2316)) = uint8(o)
	bt = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(o)
	bu = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(o)
	av = h + 32
	if av != G+ao {
		h = av
		goto M
	}
f:
	bv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(int32(1))))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bw == 99 {
		goto x
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
K:
	I = G
	aq = 0 - (int32(uint32(H)>>2)+1)&7
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(ar)
	as = I + 4
	at = aq + ar
	if at != 0 {
		I = as
		aq = at
		goto N
	}
	au = as
	goto L
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, c, K, l, d, L, n, N, o, O, P, B, ay, Q, az int32
	var R, aA, aB, aC, S, C, aD, T, U, aE, aF, aG, aH, D, E, u int32
	var V, aI, W, X, aJ, aK, Y, p, aL, aM, F, v, Z, w, x, aN int32
	var g, aa, G, aO, y, H, ab, ac, ad, aP, aQ, ae, aR, aS, aT, aU int32
	var aV, aW, aX, af, ag, I, aY, aZ, a0, h, ah, i, ai, k, q, a1 int32
	var a2, a3, a4, aj, a5, a6, ak, al, a7, am, a8, a9, f int32
	var J, an, r, ao, s, t, ap, aq, ar, as, at, au, av, aw, e float64
	var z, A int64
	j = 0
	ax = m.G0
	c = ax - 80
	m.G0 = c
	if l1 == j {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(p)
	m.StepsLeft = b - 1
	aL = Fn7799(m, l0, l1, l2, c+24)
	a = m.M
	b = m.StepsLeft
	if aL == p {
		f = j
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	aM = Fn7800(m, l0, l1, l2, l3, c+16)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		f = j
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	F = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == F)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == F)|base.F64_ne(e, base.F64_trunc(e))) == F {
		goto f
	}
	v = 0
g:
	if 16 <= uint32(l1) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32((l1-1)&255<<2)+uint32(_consts[54])))
	if base.B2i32(0 < v)&base.B2i32(v <= Z) != 0 {
		af = v
		goto b
	}
	if l3 != 1 {
		af = Z
		goto b
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = A
	w = 0
	x = c + 48
	aN = m.G0
	g = aN - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == w)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == w)|base.F64_ne(e, base.F64_trunc(e))) == w {
		goto i
	}
	aS = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aS&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[55])) = 6
	*(*int64)(unsafe.Add(a, _consts[56])) = 94489280506
	aU = 101
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(aU)
	*(*int32)(unsafe.Add(a, _consts[58])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[59])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[60])) = 9
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	m.StepsLeft = b - 1
	Fn10886(m, e, g+4)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+aW))) = uint8(aX)
j:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 8399302
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	f = w
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
h:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = c + 48
	l = m.G0
	d = l + -64
	m.G0 = d
	J = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L&256 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	N = 1
	o = int32(uint32(n) >> (uint(N) % 32))
	O = n & N
	P = 0
	if base.B2i32(O == P)&base.B2i32(4294967283 < uint32(o-13)) == P {
		goto l
	}
	S = 0
	an = base.F64_convert_i32_u(o)
	if base.B2i32(L&128 == S)|base.F64_eq(an, J) == S {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(K))) = an
n:
	D = 1
d:
	m.G0 = d - -64
	if D == 0 {
		f = j
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	E = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(r)&9223372036854775807))|base.B2i32(base.F64_ge(r, float64(-2.147483648e+09)) == E)|base.B2i32(base.F64_le(r, float64(2.147483647e+09)) == E) == E {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = j
	goto a
k:
	*(*float64)(unsafe.Add(a, uint32(K))) = J
	goto n
l:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	ay = 77
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ay)
	if O != 0 {
		goto q
	}
	Q = B
r:
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(Q)
	az = base.I32_rem_u_s(o, int32(10))
	R = 48
	aA = az | R
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(aA)
	aB = base.I32_div_u_s(n, int32(20))
	aC = aB + R
	*(*uint8)(unsafe.Add(a, uint32(d)+33)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(d))) = l + -32
	m.StepsLeft = b - 1
	Fn1071(m, l0, 747, d)
	a = m.M
	b = m.StepsLeft
	D = B
	goto d
q:
	Q = 76
	goto r
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	C = 0
	m.StepsLeft = b - 1
	aD = Fn1788(m, l+-32, J, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(C)
	if uint32(n) < 20 {
		goto s
	}
	T = o + 246
t:
	U = 48
	aE = T | U
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(aE)
	aF = base.I32_div_u_s(n, int32(20))
	aG = aF + U
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aG)
	aH = 77
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l + -37
	m.StepsLeft = b - 1
	Fn1071(m, l0, 751, l+-48)
	a = m.M
	b = m.StepsLeft
	D = C
	goto d
s:
	T = o
	goto t
u:
	s = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	t = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if l3 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aK = Fn7798(m, l0, ao, t, s)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		f = j
		goto a
	}
	Y = base.I32_trunc_sat_f64_s(t)
	aw = s
w:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = base.I32_trunc_sat_f64_s(aw)
	f = 1
	goto a
o:
	u = base.I32_trunc_sat_f64_s(r)
	ao = base.F64_convert_i32_s(u)
	if base.F64_eq(r, ao) != 0 {
		goto u
	}
	goto p
v:
	ap = float64(1)
	aq = float64(12)
	if base.F64_gt(t, aq) != 0 {
		goto x
	}
	ar = t
y:
	if base.F64_lt(t, float64(1)) != 0 {
		goto z
	}
	as = ar
A:
	V = base.I32_trunc_sat_f64_s(as)
	aI = base.I32_rem_s(u, int32(100))
	if aI != 0 {
		goto B
	}
	W = 15
C:
	if W&u != 0 {
		goto D
	}
	X = 25534637
E:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V+X))))
	at = base.F64_convert_i32_u(aJ)
	if base.F64_gt(s, at) != 0 {
		goto F
	}
	au = s
G:
	if base.F64_lt(s, float64(1)) != 0 {
		goto H
	}
	av = au
I:
	Y = V
	aw = av
	goto w
x:
	ar = aq
	goto y
z:
	as = ap
	goto A
B:
	W = 3
	goto C
D:
	X = 25534624
	goto E
F:
	au = at
	goto G
H:
	av = ap
	goto I
f:
	v = base.I32_trunc_sat_f64_s(e)
	goto g
b:
	ag = 2
	I = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(ag)%32))+uint32(_consts[62])))
	aY = *(*int32)(unsafe.Add(a, uint32(I<<(uint(ag)%32))+uint32(_consts[63])))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[64]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[65]))))
	m.StepsLeft = b - 1
	h = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aa = c + 79
	G = base.I32_trunc_sat_f64_s(e)
	if 0 <= G {
		goto K
	}
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aO)
	y = 0 - G
	H = c + 49
L:
	ab = aa - H
	if ab <= 9 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	aQ = Fn622(m, H, y)
	a = m.M
	b = m.StepsLeft
	ae = aQ
O:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aR)
	goto j
K:
	y = G
	H = x
	goto L
M:
	ac = 1
	ad = int32(uint32((32-base.I32_clz(y|ac))*1233) >> 12)
	aP = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[66])))
	if ab < ad-base.B2i32(uint32(y) < uint32(aP))+ac {
		ae = aa
		goto O
	}
	goto N
P:
	m.StepsLeft = b - 1
	k = Fn7801(m, l0, l1, i, c+24, c+16, af, l2, l3)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto Q
	}
R:
	ak = 0
	al = base.B2i32(k != ak)
	if i == ak {
		f = al
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	am = 1
	a8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a7))), base.Ui32(am)))
	if a8 == am {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	f = al
	goto a
U:
	ai = 4
	m.StepsLeft = b - 1
	Fn193(m, ai, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	m.StepsLeft = b - 1
	i = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if i == ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto P
Q:
	m.StepsLeft = b - 1
	q = Fn366(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if q != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l4))) = a1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = 1
	a5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a4))), base.Ui32(aj)))
	if a5 == aj {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto R
V:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	Fn349(m, a6)
	a = m.M
	b = m.StepsLeft
	goto Y
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn349(m, a9)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, P, Q, s, R, t, S, u, l, e, v, w, x, y, n, o int64
	var z, p, q int64
	var T, b, A, B, f, U, C, D, g, E, F, V, G, W, H, I int32
	var J, K, X, Y, Z, aa, L, ab, h, i, ac, N, r, j, ad, ae int32
	var af, ag, ah, k, ai, aj, O int32
	d = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P != -506806140923 {
		goto h
	}
	A = l2 + 16
	if l1 != 0 {
		goto i
	}
	B = 8637704
j:
	m.StepsLeft = c - 1
	f = Fn5385(m, l0, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	if f == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(C) < 3 {
		goto a
	}
	if C != 3 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D != 0 {
		goto l
	}
	g = 4
m:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(E) < 468 {
		goto a
	}
	if E != 468 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(F) < 1612066641 {
		goto a
	}
	if F != 1612066641 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(V) < 1862270977 {
		goto a
	}
b:
	G = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, G, 1)
	a = m.M
	c = m.StepsLeft
	k = G
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	O = k
n:
	m.G0 = b + 48
	m.StepsLeft = c
	return O
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8414605
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	O = 0
	goto n
i:
	B = A
	goto j
k:
	k = 0
	goto c
a:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	J = b + 44
	K = *(*int32)(unsafe.Add(a, uint32(A+l1<<3)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K != X {
		goto o
	}
p:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25536296, J, b+20)
	a = m.M
	c = m.StepsLeft
	if h == L {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(N) < 3 {
		goto q
	}
	r = ac
r:
	if r != 0 {
		goto s
	}
	j = 4
t:
	switch N - 1 {
	case 0:
		t = d
		goto e
	case 1:
		s = d
		goto f
	case 2:
		goto u
	default:
		u = d
		l = d
	}
v:
	e = 1000000000
	v = base.I64_div_u_s(l, e)
	w = 32
	x = u | (l-v*e)<<(uint(w)%64)
	y = base.I64_div_u_s(x, e)
	n = y + v<<(uint(w)%64)
	o = x - y*e
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad&8 == 0 {
		p = n
		q = o
		goto g
	}
	if base.B2i32(o == 0) == 0 {
		goto w
	}
	z = 0
	p = z - n
	q = z
g:
	*(*float64)(unsafe.Add(a, uint32(h+16))) = base.F64_convert_i64_s(p)
	*(*int64)(unsafe.Add(a, uint32(h+24))) = q | -541165879296
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
	k = 1
	goto c
l:
	g = D
	goto m
w:
	p = n ^ -1
	q = 1000000000 - o
	goto g
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	k = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	m.StepsLeft = c - 1
	Y = Fn6852(m, l0, b+28, 89, J)
	a = m.M
	c = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if Y == 0 {
		goto d
	}
	goto p
q:
	r = i + 8
	goto r
s:
	j = r
	goto t
e:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	u = S
	l = t
	goto v
f:
	R = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	t = s | R
	goto e
u:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	s = Q << 32
	goto f
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, u, d, v, w, x, y, k, z, q, b, A, B, r, e, C int32
	var D, E, F, G, H, I, J, K, s, i, L, N, O, P, Q, t int32
	var n, l, f, R, S, T, U, V, W, g, X, Y, Z, aa, ab, ac int32
	var ad, ae, o, af, ag, p, j, ah, ai int32
	h = 0
	u = m.G0
	d = u - 32
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	y = Fn8046(m, l0, l1, x+1380, d+28)
	a = m.M
	c = m.StepsLeft
	if y == h {
		j = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z&16 == 0 {
		goto g
	}
	b = k
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch A - 3 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
a:
	m.StepsLeft = c - 1
	p = Fn5450(m, l0, b, 34)
	a = m.M
	c = m.StepsLeft
	if p == 0 {
		j = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 8423672
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, d, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	j = h
c:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = d + 32
	m.StepsLeft = c
	return j
e:
	j = 1
	goto c
g:
	m.StepsLeft = c - 1
	q = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		j = h
		goto c
	}
	b = q
	goto h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&64 != 0 {
		goto k
	}
	f = n
l:
	if l&1024 == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if ad^1869506409|(ae^25970) != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&64 != 0 {
		goto p
	}
	i = K
q:
	if s&1024 == 0 {
		goto r
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if P^29557|(Q^101) != 0 {
		goto a
	}
s:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	j = t
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&64 != 0 {
		goto t
	}
	e = B
u:
	if r&1024 == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if I^1717924464|(J^29285) != 0 {
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
t:
	e = b + 8
	goto u
v:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if C != 112 {
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if D != 114 {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if E != 101 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if F != 102 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if G != 101 {
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if H == 114 {
		goto w
	}
	goto b
p:
	i = b + 8
	goto q
r:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if L != 117 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if N != 115 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if O == 101 {
		goto s
	}
	goto a
k:
	f = b + 8
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto e
n:
	if l&64 != 0 {
		goto x
	}
	o = n
y:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if af^1701471602|(ag^29795) != 0 {
		goto a
	}
	goto f
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if R != 105 {
		goto d
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if S != 103 {
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if T != 110 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if U != 111 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if V != 114 {
		goto d
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if W == 101 {
		goto o
	}
d:
	if l&64 != 0 {
		goto z
	}
	g = n
A:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if X != 114 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if Y != 101 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if Z != 106 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if aa != 101 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if ab != 99 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if ac != 116 {
		goto a
	}
	goto f
z:
	g = b + 8
	goto A
x:
	o = b + 8
	goto y
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, b5, b, K, b6, b7, ak, aR, aS, x, b8, aT, y, L, z, al int32
	var b9, am, d, j, ca, N, A, B, f, C, aU, cb, an, cc, ao, r int32
	var aV, cd, aW, aX, aY, ce, aZ, a0, O, a1, ap, cf, k, aq, P, a2 int32
	var cg, a3, a4, a5, ch, a6, ar, a7, a8, ci, as, a9, ba, cj, ck, cl int32
	var bb, s, at, Q, bc, h, au, av, D, aw, bd, l, R, S, be, bf int32
	var bg, bh, T, E, cm, bi, U, bj, bk, bl, bm, bn, cn, co, F, ax int32
	var cp, ay, e, n, cq, V, G, H, g, I, bo, cr, az, cs, aA, t int32
	var bp, bq, br, bs, bt, bu, W, ct, X, aB, cu, o, aC, Y, bv, bw int32
	var bx, by, bz, bA, aD, bB, bC, cv, aE, bD, bE, bF, bG, cw, cx, cy int32
	var bH, u, aF, Z, bI, i, aG, aH, v, aI, bJ, aJ, w, aa, ab, bK int32
	var bL, bM, bN, bO, ac, J, cz, bP, ad, bQ, bR, bS, bT, bU, cA, cB int32
	var bV, p, q, bW, ae, af, aK, aL, aM, cC, bX, bY, bZ, aN, cD, cE int32
	var b0, b1, b2 int32
	var aO, aP, ag, cF, b3, aQ, ah, cG, b4, ai int64
	_ = ct
	aj = 0
	aO = 0
	b5 = m.G0
	b = b5 - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b6&16 != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	ak = Fn5955(m, K, l0)
	a = m.M
	c = m.StepsLeft
	aR = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	if ak != 0 {
		x = ak
		goto r
	}
	b0 = aR
	b1 = aS
	b2 = aj
E:
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	m.G0 = b + 48
	m.StepsLeft = c
	return b2
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT&64 != 0 {
		goto F
	}
	y = b8
G:
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aT&1024 != 0 {
		goto H
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if y != 0 {
		goto I
	}
	ax = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	if L == 0 {
		goto K
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	switch cp - 43 {
	case 0:
		ay = b + 32
		goto s
	default:
	case 2:
		goto L
	}
	ay = b + 34
s:
	e = b + 32
	if ay-e != 2 {
		goto M
	}
	bH = b + 32
	u = b + 20
	aQ = 0
	aF = 782
	Z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = Z + 1
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(i) < uint32(bI) {
		ad = aF
		ah = aQ
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = Z
	v = bI
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(i) <= uint32(aH) {
		goto g
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG+aH<<1))))
	if base.B2i32(base.B2i32(uint32((aI&65503-65)&65535) < 26)|base.B2i32(aI == 95) == 0)&base.B2i32(aI != 46) != 0 {
		ad = aF
		ah = aQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	bJ = v + 1
	if uint32(bJ) <= uint32(i) {
		goto O
	}
	bN = bJ
	bO = v
P:
	ac = bN
	J = bO
Q:
	if uint32(i) < uint32(ac) {
		goto t
	}
	if uint32(i) <= uint32(J) {
		goto g
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aG+J<<1))))
	if cz != 47 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	bP = J + 2
	if uint32(bP) <= uint32(i) {
		aH = ac
		v = bP
		goto N
	}
	ad = aF
	ah = aQ
f:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(bH))) = ah
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bQ != 0 {
		p = bQ
		q = F
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bR = 0
	bS = bR
	bT = aj
	b4 = cG
	bU = bR
R:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cA != cB {
		bV = F
		goto u
	}
	ae = 0
	af = bU
	aK = bS
	aL = bT
	ai = b4
v:
	if ae != 0 {
		goto S
	}
	if af != 0 {
		goto T
	}
	aM = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	bX = Fn5972(m, l0, cC, base.I32_wrap_i64(ai), base.I32_wrap_i64(int64(uint64(ai)>>32)), aM)
	a = m.M
	c = m.StepsLeft
	if bX == aM {
		aN = aM
		goto w
	}
	bY = bX
	bZ = 0
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	aN = 1
w:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = cD
	b1 = cE
	b2 = aN
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	x = K
	goto r
F:
	y = x + 8
	goto G
a:
	bW = 0
	ae = p
	af = q
	aK = bW
	aL = bW
	ai = aO
	goto v
u:
	p = 783
	q = bV
	goto a
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if y != 0 {
		goto V
	}
	al = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	if L == 0 {
		goto X
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch b9 - 43 {
	case 0:
		am = b + 32
		goto x
	default:
	case 2:
		goto Y
	}
	am = b + 34
x:
	d = b + 32
	if am-d != 2 {
		goto Z
	}
	bb = b + 32
	s = b + 20
	aP = 0
	at = 782
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bc = Q + 1
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(h) < uint32(bc) {
		U = at
		ag = aP
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = Q
	D = bc
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) <= uint32(av) {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+au))))
	if base.B2i32(base.B2i32(uint32((aw&223-65)&255) < 26)|base.B2i32(aw == 95) == 0)&base.B2i32(aw != 46) != 0 {
		U = at
		ag = aP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	bd = D + 1
	if uint32(bd) <= uint32(h) {
		goto ab
	}
	bg = bd
	bh = D
ac:
	T = bg
	E = bh
ad:
	if uint32(h) < uint32(T) {
		goto y
	}
	if uint32(h) <= uint32(E) {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(E+au))))
	if cm != 47 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = T
	bi = E + 2
	if uint32(bi) <= uint32(h) {
		av = T
		D = bi
		goto aa
	}
	U = at
	ag = aP
h:
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(bb))) = ag
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bj != 0 {
		p = bj
		q = z
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bk = 0
	bl = bk
	bm = aj
	b3 = cF
	bn = bk
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cn != co {
		bV = z
		goto u
	}
	ae = 0
	af = bn
	aK = bl
	aL = bm
	ai = b3
	goto v
V:
	al = y
	goto W
X:
	p = 806
	q = z
	goto a
Y:
	am = b + 33
	goto x
Z:
	j = b + 20
	ca = m.G0
	N = ca - 16
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = A + 1
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(B) <= uint32(f) {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 3315714752512
d:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		p = ba
		q = z
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = cj
	bm = ck
	b3 = aO
	bn = cl
	goto ae
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	ao = 769
	r = A + 3
	if uint32(f) < uint32(r) {
		O = ao
		goto j
	}
	if uint32(f) <= uint32(B) {
		goto b
	}
	aV = B + C
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	aW = cd - 48
	if 9 < uint32(aW&255) {
		O = ao
		goto j
	}
	aX = f - B
	if uint32(aX) <= uint32(f) {
		goto ai
	}
	aY = 0
aj:
	if aY == 1 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	aZ = ce - 48
	if 9 < uint32(aZ&255) {
		O = ao
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	a0 = aZ + aW*10
	if uint32(a0&255) < 24 {
		goto ak
	}
	O = 775
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	goto d
af:
	if uint32(f) <= uint32(A) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = C + A
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	switch cb - 43 {
	case 0:
		an = N + 14
		goto z
	default:
	case 2:
		goto al
	}
	an = N + 16
z:
	if an-(N+14) != 2 {
		goto ah
	}
	goto ag
al:
	an = N + 15
	goto z
ak:
	a1 = 0
	ap = A + 4
	if uint32(f) < uint32(ap) {
		k = r
		aq = a1
		goto A
	}
	if uint32(f) <= uint32(r) {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(r+C))))
	if cf != 58 {
		k = r
		aq = a1
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	k = ap
	aq = 1
A:
	P = k + 2
	if uint32(f) < uint32(P) {
		goto k
	}
	if uint32(f) <= uint32(k) {
		goto b
	}
	a2 = k + C
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = cg - 48
	if 9 < uint32(a3&255) {
		goto k
	}
	a4 = f - k
	if uint32(a4) <= uint32(f) {
		goto am
	}
	a5 = 0
an:
	if a5 == 1 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	a6 = ch - 48
	if 9 < uint32(a6&255) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	ar = a6 + a3*10
	if uint32(ar&255) < 60 {
		goto ao
	}
	a8 = 776
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	goto d
ai:
	aY = aX
	goto aj
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0 & 255
	if cc == 43 {
		goto aq
	}
	a9 = -1
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as & 255
	goto d
ao:
	if uint32(f) < uint32(k+3) {
		as = ar
		goto l
	}
	if uint32(f) <= uint32(P) {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(P+C))))
	if ci != 58 {
		as = ar
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 3448858738688
	goto d
k:
	a7 = 0
	if aq == a7 {
		as = a7
		goto l
	}
	a8 = 770
	goto ap
am:
	a5 = a4
	goto an
aq:
	a9 = 1
	goto ar
i:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
as:
	U = 0
	ag = base.I64_extend_i32_u(Q) | base.I64_extend_i32_u(E-Q)<<32
	goto h
ab:
	l = D
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l) < uint32(h) {
		goto au
	}
	goto i
av:
	bg = l + 2
	bh = R
	goto ac
m:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	if uint32(l+2) <= uint32(h) {
		l = R
		goto at
	}
	goto av
aw:
	if S == 95 {
		goto m
	}
	T = R
	E = l
	goto ad
au:
	R = l + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+au))))
	be = 255
	if base.B2i32(uint32((S-48)&be) < 10)|base.B2i32(uint32((S&223-65)&be) < 26) != 0 {
		goto m
	}
	bf = S - 43
	if base.B2i32(3 < uint32(bf))|base.B2i32(bf == 1) != 0 {
		goto aw
	}
	goto m
y:
	goto as
I:
	ax = y
	goto J
K:
	p = 806
	q = F
	goto a
L:
	ay = b + 33
	goto s
M:
	n = b + 20
	cq = m.G0
	V = cq - 16
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	H = G + 1
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(H) <= uint32(g) {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 3315714752512
e:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bG != 0 {
		p = bG
		q = F
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = cw
	bT = cx
	b4 = aO
	bU = cy
	goto R
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	aA = 769
	t = G + 3
	if uint32(g) < uint32(t) {
		X = aA
		goto n
	}
	if uint32(g) <= uint32(H) {
		goto c
	}
	bp = I + H<<1
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if 9 < uint32((bq-48)&65535) {
		X = aA
		goto n
	}
	br = g - H
	if uint32(br) <= uint32(g) {
		goto aA
	}
	bs = 0
aB:
	if bs == 1 {
		goto c
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bp+2))))
	if 9 < uint32((bt-48)&65535) {
		X = aA
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	bu = 15
	W = bq&bu*10 + bt&bu
	ct = base.B2i32(uint32(W) < 24)
	if uint32(W) < 24 {
		goto aC
	}
	X = 775
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	goto e
ax:
	if uint32(g) <= uint32(G) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bo = I + G<<1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	switch cr - 43 {
	case 0:
		az = V + 14
		goto B
	default:
	case 2:
		goto aD
	}
	az = V + 16
B:
	if az-(V+14) != 2 {
		goto az
	}
	goto ay
aD:
	az = V + 15
	goto B
aC:
	aB = G + 4
	if uint32(g) < uint32(aB) {
		o = t
		aC = 0
		goto C
	}
	if uint32(g) <= uint32(t) {
		goto c
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(I+t<<1))))
	if cu != 58 {
		o = t
		aC = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aB
	o = aB
	aC = 1
C:
	Y = o + 2
	if uint32(g) < uint32(Y) {
		goto o
	}
	if uint32(g) <= uint32(o) {
		goto c
	}
	bv = I + o<<1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if 9 < uint32((bw-48)&65535) {
		goto o
	}
	bx = g - o
	if uint32(bx) <= uint32(g) {
		goto aE
	}
	by = 0
aF:
	if by == 1 {
		goto c
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bv+2))))
	if 9 < uint32((bz-48)&65535) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	bA = 15
	aD = bw&bA*10 + bz&bA
	if uint32(aD) < 60 {
		goto aG
	}
	bC = 776
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	goto e
aA:
	bs = br
	goto aB
p:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	if uint32(W) < 24 {
		goto aI
	}
	bE = bD
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bE
	if cs == 43 {
		goto aK
	}
	bF = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	goto e
aG:
	if uint32(g) < uint32(o+3) {
		aE = aD
		goto p
	}
	if uint32(g) <= uint32(Y) {
		goto c
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(I+Y<<1))))
	if cv != 58 {
		aE = aD
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 3448858738688
	goto e
o:
	bB = 0
	if aC == bB {
		aE = bB
		goto p
	}
	bC = 770
	goto aH
aE:
	by = bx
	goto aF
aI:
	bE = W
	goto aJ
aK:
	bF = 1
	goto aL
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ad = 0
	ah = base.I64_extend_i32_u(Z) | base.I64_extend_i32_u(J-Z)<<32
	goto f
O:
	aJ = aG + v<<1
	w = v
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(w) < uint32(i) {
		goto aO
	}
	goto g
aP:
	bN = w + 2
	bO = aa
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aa
	bM = 2
	if uint32(w+bM) <= uint32(i) {
		aJ = aJ + bM
		w = aa
		goto aN
	}
	goto aP
aQ:
	if ab == 95 {
		goto q
	}
	ac = aa
	J = w
	goto Q
aO:
	aa = w + 1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bK = 65535
	if base.B2i32(uint32((ab-48)&bK) < 10)|base.B2i32(uint32((ab&65503-65)&bK) < 26) != 0 {
		goto q
	}
	bL = ab - 43
	if base.B2i32(3 < uint32(bL))|base.B2i32(bL == 1) != 0 {
		goto aQ
	}
	goto q
t:
	goto aM
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8460966
	m.StepsLeft = c - 1
	Fn11038(m, l0, ae, b, 1)
	a = m.M
	c = m.StepsLeft
	aN = 0
	goto w
T:
	bY = 0
	bZ = (aL*60 + aK) * af
	goto U
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var Q, q, r, u, s, b, j, R, h, S, T, U, v, w, x, V int32
	var n, y, o, e, f, z, A, B, c, W, C, D, g, X, Y, Z int32
	var E, F, G, aa, k, l, t, H, I, p, J, i, K, ab, L, N int32
	var O, P int32
	if l2 != 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = Q
	r = l1 + 1
e:
	u = q + 1
	if 5 <= q {
		goto f
	}
	z = u
	A = r
g:
	B = z + 1
	c = A
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == l3 {
		goto i
	}
	I = c + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(p) < 162 {
		i = I
		goto c
	}
	if uint32(p) <= 215 {
		i = c + 3
		goto c
	}
	if uint32(p) <= 251 {
		i = c + 4
		goto c
	}
	J = 1
	i = I + int32(uint32(p)>>(uint(J)%32))&J + 3
c:
	K = B - 1
	if 2 < K {
		B = K
		c = i
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab == l3 {
		goto j
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = O
k:
	m.StepsLeft = d
	return P
d:
	q = l2
	r = l1
	goto e
f:
	s = u
	b = r
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = int32(uint32(s) >> 1)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l3 < R {
		goto m
	}
	n = s - j
	y = b + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(o) < 192 {
		e = n
		f = y
		goto a
	}
	if uint32(o) <= 239 {
		e = n
		f = b + 3
		goto a
	}
	if uint32(o) <= 253 {
		e = n
		f = b + 4
		goto a
	}
	e = n
	f = y + o&1 + 3
a:
	if 5 < e {
		s = e
		b = f
		goto l
	}
	z = e
	A = f
	goto g
m:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h) < 192 {
		goto n
	}
	if uint32(h) <= 239 {
		goto o
	}
	if uint32(h) <= 253 {
		goto p
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if h == 254 {
		e = j
		f = b + 5 + (v | (w<<8 | x<<16))
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	e = j
	f = b + 6 + (V | (w<<16 | x<<24 | v<<8))
	goto a
n:
	e = j
	f = b + 2 + h
	goto a
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = j
	f = S | h<<8 + b - 49149
	goto a
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = j
	f = T | (h<<16 | U<<8) + b - 15728636
	goto a
i:
	C = 1
	D = c + C
	g = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if g&C != 0 {
		goto q
	}
	if uint32(g) <= 161 {
		goto r
	}
	if uint32(g) <= 215 {
		goto s
	}
	if uint32(g) <= 251 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if g == 252 {
		goto u
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	k = aa | (F<<16 | G<<24 | E<<8)
	l = c + 6
b:
	t = k + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(H) < 32 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = d
	return H&1 ^ 3
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	m.StepsLeft = d
	return 2
r:
	k = int32(uint32(g)>>1) - 16
	l = c + 2
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	k = X + g<<7 - 20736
	l = c + 3
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	k = Y | (g<<15 + Z<<8) - 7077888
	l = c + 4
	goto b
u:
	k = F<<8 | G<<16 | E
	l = c + 5
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	m.StepsLeft = d
	return 1
j:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32(N) < 32 {
		P = L
		goto k
	}
	m.StepsLeft = d
	return N&1 ^ 3
}
func Fn8547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, p, w, q, S, f, T, g, U, x, y, r, k, l int32
	var z, V, A, W, X, Y, n, o, B, C, Z, s, D, d, t, E int32
	var F, aa, h, ab, u, i, ac, G, H, I, ad, ae, v, j, af, J int32
	var K, L, ag, e, ah, ai, N, aj, O, ak, P int32
	_, _, _, _ = Y, aa, ad, ag
	Q = m.G0
	c = Q - 80
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < R {
		goto a
	}
	p = 0
	if base.B2i32(l1 == p)&base.B2i32(l2 != p)|base.B2i32(l2 < p) != 0 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	q = base.I32_extend16_s(w)
	if w&17 != 0 {
		f = 0
		goto d
	}
	if q&2 != 0 {
		f = l0 + 10
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 0 {
		goto i
	}
	g = q >> 5
j:
	if g == 0 {
		goto k
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(l2) < uint32(x) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(y)
	if base.B2i32(x == 0)|base.B2i32(g < y) != 0 {
		goto e
	}
	r = -1
	k = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f+k<<1))))
	if uint32(l) <= 255 {
		goto n
	}
	n = r
	o = l + k - 255
f:
	if o < g {
		r = n
		k = o
		goto m
	}
	if 0 <= n {
		goto o
	}
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if B&1 != 0 {
		goto p
	}
	C = B & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(C)
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(g < 2)|base.B2i32(0 < Z) != 0 {
		goto g
	}
	s = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	d = s + D
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f+s<<(uint(D)%32)))))
	if 256 <= uint32(t) {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+t<<2)))
	if h == 0 {
		goto t
	}
	if h != l3 {
		goto u
	}
	if d != 2 {
		goto v
	}
	e = 2
b:
	if e < g {
		s = e
		goto r
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ah&4 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aj - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = ak - 4
	if P == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
i:
	g = T
	goto j
k:
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
c:
	n = r
	o = z
	goto f
n:
	z = k + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1+l<<2)))
	if V != l3 {
		goto c
	}
	A = 2
	if z == A {
		n = l
		o = A
		goto f
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if 31 < uint32(W) {
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if uint32(X) < 32 {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn8750(m, c+16, l3, 0)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	C = 2
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto g
s:
	E = f + d<<1
	F = t - 256
	m.StepsLeft = b - 1
	aa = Fn8749(m, l3, E, 0, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	e = d + F
	goto b
u:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if u < 0 {
		goto w
	}
	i = u >> 5
x:
	if i == 0 {
		e = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if u&2 != 0 {
		goto y
	}
	G = ac
z:
	H = 0
	if H < i {
		goto A
	}
	I = H
B:
	m.StepsLeft = b - 1
	ad = Fn8749(m, l3, G, i>>31&i, I)
	a = m.M
	b = m.StepsLeft
	e = d
	goto b
w:
	i = ab
	goto x
y:
	G = h + 6
	goto z
A:
	I = i
	goto B
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if v < 0 {
		goto C
	}
	j = v >> 5
D:
	if j == 0 {
		e = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v&2 != 0 {
		goto E
	}
	J = af
F:
	K = 0
	if K < j {
		goto G
	}
	L = K
H:
	m.StepsLeft = b - 1
	ag = Fn8749(m, l3, J, j>>31&j, L)
	a = m.M
	b = m.StepsLeft
	e = d
	goto b
C:
	j = ae
	goto D
E:
	J = c + 22
	goto F
G:
	L = j
	goto H
}
func Fn8589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c1, c2, eo, c, ai, aj, c3, ak, al, F, c4, am, ep, eq, an, c5 int32
	var er, es, d, ao, ap, c6, aq, ar, G, c7, as, et, eu, at, c8, ev int32
	var ew, e, au, av, c9, aw, ax, H, da, ay, ex, ey, az, db, ez, eA int32
	var f, aA, aB, dc, aC, aD, I, dd, aE, eB, eC, aF, de, eD, eE, g int32
	var aG, aH, df, aI, aJ, J, dg, aK, eF, eG, aL, dh, eH, eI, h, aM int32
	var aN, di, aO, aP, K, dj, aQ, eJ, eK, aR, dk, eL, eM, i, aS, aT int32
	var dl, aU, aV, L, dm, aW, eN, eO, aX, dn, eP, eQ, j, aY, aZ, do int32
	var a0, a1, N, dp, a2, eR, eS, a3, dq, eT, eU, k, a4, a5, dr, a6 int32
	var a7, O, ds, a8, eV, eW, a9, dt, eX, eY, l, ba, bb, du, bc, bd int32
	var P, dv, be, eZ, e0, bf, dw, e1, e2, n, bg, bh, dx, bi, bj, Q int32
	var dy, bk, e3, e4, bl, dz, e5, e6, o, bm, bn, dA, bo, bp, R, dB int32
	var bq, e7, e8, br, dC, e9, fa, p, bs, bt, dD, bu, bv, S, dE, bw int32
	var fb, fc, bx, dF, fd, fe, q, by, bz, dG, bA, bB, T, dH, bC, ff int32
	var fg, bD, dI, fh, fi, r, bE, bF, dJ, bG, bH, U, dK, bI, fj, fk int32
	var bJ, dL, fl, fm, s, bK, bL, dM, bM, bN, V, dN, bO, fn, fo, bP int32
	var dO, fp, fq, t, bQ, bR, dP, bS, bT, W, dQ, bU, fr, fs, bV, dR int32
	var ft, fu, u, bW, bX, dS, bY, bZ, X, dT, b0, fv, fw, b1, dU, fx int32
	var fy, v, b2, b3, dV, b4, b5, Y, dW, b6, fz, fA, b7, dX, fB, fC int32
	var w, b8, b9, dY, ca, cb, Z, dZ, cc, fD, fE, cd, d0, fF, fG, x int32
	var ce, cf, d1, cg, ch, aa, d2, ci, fH, fI, cj, d3, fJ, fK, y, ck int32
	var cl, d4, cm, cn, ab, d5, co, fL, fM, cp, d6, fN, fO, z, cq, cr int32
	var d7, cs, ct, ac, d8, cu, fP, fQ, cv, d9, fR, fS, A, cw, cx, ea int32
	var cy, cz, ad, eb, cA, fT, fU, cB, ec, fV, fW, B, cC, cD, ed, cE int32
	var cF, ae, ee, cG, fX, fY, cH, ef, fZ, f0, C, cI, cJ, eg, cK, cL int32
	var af, eh, cM, f1, f2, cN, ei, f3, f4, D, cO, cP, ej, cQ, cR, ag int32
	var ek, cS, f5, f6, cT, el, cU, f7, E, cV, cW, em, cX, cY, ah, en int32
	var cZ, f8, f9, c0 int32
	if l0 < 8 {
		goto ae
	}
	if uint32(l0) < 14 {
		goto af
	}
	if uint32(l0) < 32 {
		goto ag
	}
	if uint32(l0) < 62 {
		goto ah
	}
	if uint32(l0) < 128 {
		goto ai
	}
	if uint32(l0) < 252 {
		goto aj
	}
	if uint32(l0) < 510 {
		goto ak
	}
	if uint32(l0) < 1022 {
		goto al
	}
	if uint32(l0) < 2040 {
		goto am
	}
	if uint32(l0) < 4094 {
		goto an
	}
	if uint32(l0) < 8192 {
		goto ao
	}
	if uint32(l0) < 16382 {
		goto ap
	}
	if uint32(l0) < 32750 {
		goto aq
	}
	if uint32(l0) < 65522 {
		goto ar
	}
	if uint32(l0) < 131072 {
		goto as
	}
	if uint32(l0) < 262140 {
		goto at
	}
	if uint32(l0) < 524288 {
		goto au
	}
	if uint32(l0) < 1048574 {
		goto av
	}
	if uint32(l0) < 2097144 {
		goto aw
	}
	if uint32(l0) < 4194302 {
		goto ax
	}
	if uint32(l0) < 8388594 {
		goto ay
	}
	if uint32(l0) < 16777214 {
		goto az
	}
	if uint32(l0) < 33554394 {
		goto aA
	}
	if uint32(l0) < 67108860 {
		goto aB
	}
	if uint32(l0) < 134217690 {
		goto aC
	}
	if uint32(l0) < 268435400 {
		goto aD
	}
	if uint32(l0) < 536870910 {
		goto aE
	}
	el = 4738
	if 1073741789 < uint32(l0) {
		goto aF
	}
	cU = 27
aG:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f7 <= 0 {
		goto aH
	}
aI:
	c0 = 0
a:
	m.StepsLeft = b
	return c0
ae:
	c1 = 4738
	c2 = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eo <= c2 {
		goto aJ
	}
aK:
	an = 0
b:
	m.StepsLeft = b
	return an
aJ:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(c2)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	ai = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	aj = ai * 12
	if aj == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	ak = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		goto aN
	}
	al = ak
aO:
	F = al
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 0
	c4 = F + 12
	if uint32(c4) < uint32(aj+al) {
		F = c4
		goto aP
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ai), float32(0.5)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am < eq {
		goto c
	}
	an = c
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	an = 0
	goto b
c:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto aK
aN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
aM:
	c3 = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	al = c3
	goto aO
af:
	c5 = 4738
	er = 1
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	if es <= 0 {
		goto aQ
	}
aR:
	at = 0
d:
	m.StepsLeft = b
	return at
aQ:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(er)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	ap = ao * 12
	if ap == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	aq = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		goto aU
	}
	ar = aq
aV:
	G = ar
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 0
	c7 = G + 12
	if uint32(c7) < uint32(ap+ar) {
		G = c7
		goto aW
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ao), float32(0.5)))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as < eu {
		goto e
	}
	at = d
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	at = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aR
aU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
aT:
	c6 = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	ar = c6
	goto aV
ag:
	c8 = 4738
	ev = 2
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ew <= 0 {
		goto aX
	}
aY:
	az = 0
f:
	m.StepsLeft = b
	return az
aX:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ev)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = au
	av = au * 12
	if av == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	aw = Fn1061(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		goto a1
	}
	ax = aw
a2:
	H = ax
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(H+8))) = 0
	da = H + 12
	if uint32(da) < uint32(av+ax) {
		H = da
		goto a3
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(au), float32(0.5)))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay < ey {
		goto g
	}
	az = e
	goto f
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	az = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto aY
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto g
a0:
	c9 = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = c9
	ax = c9
	goto a2
ah:
	db = 4738
	ez = 3
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eA <= 0 {
		goto a4
	}
a5:
	aF = 0
h:
	m.StepsLeft = b
	return aF
a4:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ez)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aA
	aB = aA * 12
	if aB == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC == 0 {
		goto a8
	}
	aD = aC
a9:
	I = aD
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 0
	dd = I + 12
	if uint32(dd) < uint32(aB+aD) {
		I = dd
		goto ba
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aE
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aA), float32(0.5)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE < eC {
		goto i
	}
	aF = f
	goto h
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aF = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto a5
a8:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto i
a7:
	dc = 25542640
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	aD = dc
	goto a9
ai:
	de = 4738
	eD = 4
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eE <= 0 {
		goto bb
	}
bc:
	aL = 0
j:
	m.StepsLeft = b
	return aL
bb:
	m.StepsLeft = b - 1
	g = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(eD)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1056964608
	aG = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aG
	aH = aG * 12
	if aH == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	aI = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI == 0 {
		goto bf
	}
	aJ = aI
bg:
	J = aJ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 0
	dg = J + 12
	if uint32(dg) < uint32(aH+aJ) {
		J = dg
		goto bh
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aK
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aG), float32(0.5)))
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK < eG {
		goto k
	}
	aL = g
	goto j
bd:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aL = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto k
be:
	df = 25542640
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	aJ = df
	goto bg
aj:
	dh = 4738
	eH = 5
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eI <= 0 {
		goto bi
	}
bj:
	aR = 0
l:
	m.StepsLeft = b
	return aR
bi:
	m.StepsLeft = b - 1
	h = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1056964608
	aM = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	aN = aM * 12
	if aN == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	aO = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO == 0 {
		goto bm
	}
	aP = aO
bn:
	K = aP
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 0
	dj = K + 12
	if uint32(dj) < uint32(aN+aP) {
		K = dj
		goto bo
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aQ
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+49)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aM), float32(0.5)))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ < eK {
		goto m
	}
	aR = h
	goto l
bk:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aR = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto m
bl:
	di = 25542640
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	aP = di
	goto bn
ak:
	dk = 4738
	eL = 6
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eM <= 0 {
		goto bp
	}
bq:
	aX = 0
n:
	m.StepsLeft = b
	return aX
bp:
	m.StepsLeft = b - 1
	i = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(eL)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1056964608
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aS
	aT = aS * 12
	if aT == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	aU = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU == 0 {
		goto bt
	}
	aV = aU
bu:
	L = aV
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(L+8))) = 0
	dm = L + 12
	if uint32(dm) < uint32(aT+aV) {
		L = dm
		goto bv
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aW
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aS), float32(0.5)))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW < eO {
		goto o
	}
	aX = i
	goto n
br:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aX = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto bq
bt:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto o
bs:
	dl = 25542640
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	aV = dl
	goto bu
al:
	dn = 4738
	eP = 7
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eQ <= 0 {
		goto bw
	}
bx:
	a3 = 0
p:
	m.StepsLeft = b
	return a3
bw:
	m.StepsLeft = b - 1
	j = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1056964608
	aY = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aY
	aZ = aY * 12
	if aZ == 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	a0 = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 == 0 {
		goto bA
	}
	a1 = a0
bB:
	N = a1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(N+8))) = 0
	dp = N + 12
	if uint32(dp) < uint32(aZ+a1) {
		N = dp
		goto bC
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a2
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aY), float32(0.5)))
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 < eS {
		goto q
	}
	a3 = j
	goto p
by:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	a3 = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto bx
bA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto q
bz:
	do = 25542640
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	a1 = do
	goto bB
am:
	dq = 4738
	eT = 8
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU <= 0 {
		goto bD
	}
bE:
	a9 = 0
r:
	m.StepsLeft = b
	return a9
bD:
	m.StepsLeft = b - 1
	k = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(eT)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1056964608
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a4
	a5 = a4 * 12
	if a5 == 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	a6 = Fn1061(m, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 == 0 {
		goto bH
	}
	a7 = a6
bI:
	O = a7
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 0
	ds = O + 12
	if uint32(ds) < uint32(a5+a7) {
		O = ds
		goto bJ
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a8
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+49)) = uint8(eV)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(a4), float32(0.5)))
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 < eW {
		goto s
	}
	a9 = k
	goto r
bF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	a9 = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto bE
bH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto s
bG:
	dr = 25542640
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	a7 = dr
	goto bI
an:
	dt = 4738
	eX = 9
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eY <= 0 {
		goto bK
	}
bL:
	bf = 0
t:
	m.StepsLeft = b
	return bf
bK:
	m.StepsLeft = b - 1
	l = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(l)+48)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1056964608
	ba = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ba
	bb = ba * 12
	if bb == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	bc = Fn1061(m, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc == 0 {
		goto bO
	}
	bd = bc
bP:
	P = bd
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 0
	dv = P + 12
	if uint32(dv) < uint32(bb+bd) {
		P = dv
		goto bQ
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = be
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+49)) = uint8(eZ)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ba), float32(0.5)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if be < e0 {
		goto u
	}
	bf = l
	goto t
bM:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bf = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto bL
bO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto u
bN:
	du = 25542640
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	bd = du
	goto bP
ao:
	dw = 4738
	e1 = 10
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e2 <= 0 {
		goto bR
	}
bS:
	bl = 0
v:
	m.StepsLeft = b
	return bl
bR:
	m.StepsLeft = b - 1
	n = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(e1)
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1056964608
	bg = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bg
	bh = bg * 12
	if bh == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	bi = Fn1061(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi == 0 {
		goto bV
	}
	bj = bi
bW:
	Q = bj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 0
	dy = Q + 12
	if uint32(dy) < uint32(bh+bj) {
		Q = dy
		goto bX
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bk
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+49)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bg), float32(0.5)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk < e4 {
		goto w
	}
	bl = n
	goto v
bT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bl = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto bS
bV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto w
bU:
	dx = 25542640
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	bj = dx
	goto bW
ap:
	dz = 4738
	e5 = 11
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e6 <= 0 {
		goto bY
	}
bZ:
	br = 0
x:
	m.StepsLeft = b
	return br
bY:
	m.StepsLeft = b - 1
	o = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(o)+48)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1056964608
	bm = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bm
	bn = bm * 12
	if bn == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	bo = Fn1061(m, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo == 0 {
		goto b2
	}
	bp = bo
b3:
	R = bp
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 0
	dB = R + 12
	if uint32(dB) < uint32(bn+bp) {
		R = dB
		goto b4
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bq
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+49)) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bm), float32(0.5)))
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bq < e8 {
		goto y
	}
	br = o
	goto x
b0:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	br = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto bZ
b2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto y
b1:
	dA = 25542640
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	bp = dA
	goto b3
aq:
	dC = 4738
	e9 = 12
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fa <= 0 {
		goto b5
	}
b6:
	bx = 0
z:
	m.StepsLeft = b
	return bx
b5:
	m.StepsLeft = b - 1
	p = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(p)+48)) = uint8(e9)
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1056964608
	bs = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bs
	bt = bs * 12
	if bt == 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	bu = Fn1061(m, bt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu == 0 {
		goto b9
	}
	bv = bu
ca:
	S = bv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 0
	dE = S + 12
	if uint32(dE) < uint32(bt+bv) {
		S = dE
		goto cb
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bw
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+49)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bs), float32(0.5)))
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bw < fc {
		goto A
	}
	bx = p
	goto z
b7:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bx = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto b6
b9:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto A
b8:
	dD = 25542640
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	bv = dD
	goto ca
ar:
	dF = 4738
	fd = 13
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fe <= 0 {
		goto cc
	}
cd:
	bD = 0
B:
	m.StepsLeft = b
	return bD
cc:
	m.StepsLeft = b - 1
	q = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(q)+48)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1056964608
	by = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = by
	bz = by * 12
	if bz == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	bA = Fn1061(m, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA == 0 {
		goto cg
	}
	bB = bA
ch:
	T = bB
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(T))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 0
	dH = T + 12
	if uint32(dH) < uint32(bz+bB) {
		T = dH
		goto ci
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bC
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+49)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(by), float32(0.5)))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bC < fg {
		goto C
	}
	bD = q
	goto B
ce:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bD = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto cd
cg:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto C
cf:
	dG = 25542640
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	bB = dG
	goto ch
as:
	dI = 4738
	fh = 14
	fi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fi <= 0 {
		goto cj
	}
ck:
	bJ = 0
D:
	m.StepsLeft = b
	return bJ
cj:
	m.StepsLeft = b - 1
	r = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(r)+48)) = uint8(fh)
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 1056964608
	bE = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bE
	bF = bE * 12
	if bF == 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	bG = Fn1061(m, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG == 0 {
		goto cn
	}
	bH = bG
co:
	U = bH
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 0
	dK = U + 12
	if uint32(dK) < uint32(bF+bH) {
		U = dK
		goto cp
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bI
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+49)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bE), float32(0.5)))
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bI < fk {
		goto E
	}
	bJ = r
	goto D
cl:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bJ = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto ck
cn:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto E
cm:
	dJ = 25542640
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	bH = dJ
	goto co
at:
	dL = 4738
	fl = 15
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fm <= 0 {
		goto cq
	}
cr:
	bP = 0
F:
	m.StepsLeft = b
	return bP
cq:
	m.StepsLeft = b - 1
	s = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(s)+48)) = uint8(fl)
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 1056964608
	bK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = bK
	bL = bK * 12
	if bL == 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	bM = Fn1061(m, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM == 0 {
		goto cu
	}
	bN = bM
cv:
	V = bN
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 0
	dN = V + 12
	if uint32(dN) < uint32(bL+bN) {
		V = dN
		goto cw
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = bO
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bO
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+49)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bK), float32(0.5)))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bO < fo {
		goto G
	}
	bP = s
	goto F
cs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bP = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto cr
cu:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto G
ct:
	dM = 25542640
	*(*int32)(unsafe.Add(a, uint32(s))) = dM
	bN = dM
	goto cv
au:
	dO = 4738
	fp = 16
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fq <= 0 {
		goto cx
	}
cy:
	bV = 0
H:
	m.StepsLeft = b
	return bV
cx:
	m.StepsLeft = b - 1
	t = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(t)+48)) = uint8(fp)
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 1056964608
	bQ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bQ
	bR = bQ * 12
	if bR == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	bS = Fn1061(m, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS == 0 {
		goto cB
	}
	bT = bS
cC:
	W = bT
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(W))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 0
	dQ = W + 12
	if uint32(dQ) < uint32(bR+bT) {
		W = dQ
		goto cD
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bU
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+49)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bQ), float32(0.5)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bU < fs {
		goto I
	}
	bV = t
	goto H
cz:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bV = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto cy
cB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto I
cA:
	dP = 25542640
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	bT = dP
	goto cC
av:
	dR = 4738
	ft = 17
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fu <= 0 {
		goto cE
	}
cF:
	b1 = 0
J:
	m.StepsLeft = b
	return b1
cE:
	m.StepsLeft = b - 1
	u = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(u)+48)) = uint8(ft)
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 1056964608
	bW = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bW
	bX = bW * 12
	if bX == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	bY = Fn1061(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY == 0 {
		goto cI
	}
	bZ = bY
cJ:
	X = bZ
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(X+8))) = 0
	dT = X + 12
	if uint32(dT) < uint32(bX+bZ) {
		X = dT
		goto cK
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b0
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+49)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(bW), float32(0.5)))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b0 < fw {
		goto K
	}
	b1 = u
	goto J
cG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b1 = 0
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto cF
cI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto K
cH:
	dS = 25542640
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	bZ = dS
	goto cJ
aw:
	dU = 4738
	fx = 18
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fy <= 0 {
		goto cL
	}
cM:
	b7 = 0
L:
	m.StepsLeft = b
	return b7
cL:
	m.StepsLeft = b - 1
	v = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(v)+48)) = uint8(fx)
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 1056964608
	b2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = b2
	b3 = b2 * 12
	if b3 == 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	b4 = Fn1061(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 == 0 {
		goto cP
	}
	b5 = b4
cQ:
	Y = b5
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = 0
	dW = Y + 12
	if uint32(dW) < uint32(b3+b5) {
		Y = dW
		goto cR
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = b6
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = b6
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+49)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(b2), float32(0.5)))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b6 < fA {
		goto M
	}
	b7 = v
	goto L
cN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b7 = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto cM
cP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto M
cO:
	dV = 25542640
	*(*int32)(unsafe.Add(a, uint32(v))) = dV
	b5 = dV
	goto cQ
ax:
	dX = 4738
	fB = 19
	fC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fC <= 0 {
		goto cS
	}
cT:
	cd = 0
N:
	m.StepsLeft = b
	return cd
cS:
	m.StepsLeft = b - 1
	w = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(w)+48)) = uint8(fB)
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 1056964608
	b8 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = b8
	b9 = b8 * 12
	if b9 == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	ca = Fn1061(m, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca == 0 {
		goto cW
	}
	cb = ca
cX:
	Z = cb
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Z))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = 0
	dZ = Z + 12
	if uint32(dZ) < uint32(b9+cb) {
		Z = dZ
		goto cY
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = cc
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+49)) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(b8), float32(0.5)))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cc < fE {
		goto O
	}
	cd = w
	goto N
cU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cd = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto cT
cW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto O
cV:
	dY = 25542640
	*(*int32)(unsafe.Add(a, uint32(w))) = dY
	cb = dY
	goto cX
ay:
	d0 = 4738
	fF = 20
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fG <= 0 {
		goto cZ
	}
c0:
	cj = 0
P:
	m.StepsLeft = b
	return cj
cZ:
	m.StepsLeft = b - 1
	x = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto c1
	}
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(x)+48)) = uint8(fF)
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = 1056964608
	ce = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = ce
	cf = ce * 12
	if cf == 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	cg = Fn1061(m, cf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg == 0 {
		goto c3
	}
	ch = cg
c4:
	aa = ch
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = 0
	d2 = aa + 12
	if uint32(d2) < uint32(cf+ch) {
		aa = d2
		goto c5
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = ci
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ci
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+49)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ce), float32(0.5)))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ci < fI {
		goto Q
	}
	cj = x
	goto P
c1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cj = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto c0
c3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto Q
c2:
	d1 = 25542640
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	ch = d1
	goto c4
az:
	d3 = 4738
	fJ = 21
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fK <= 0 {
		goto c6
	}
c7:
	cp = 0
R:
	m.StepsLeft = b
	return cp
c6:
	m.StepsLeft = b - 1
	y = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(y)+48)) = uint8(fJ)
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1056964608
	ck = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ck
	cl = ck * 12
	if cl == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	cm = Fn1061(m, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm == 0 {
		goto da
	}
	cn = cm
db:
	ab = cn
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = 0
	d5 = ab + 12
	if uint32(d5) < uint32(cl+cn) {
		ab = d5
		goto dc
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = co
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+49)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ck), float32(0.5)))
	fM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if co < fM {
		goto S
	}
	cp = y
	goto R
c8:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cp = 0
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto c7
da:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto S
c9:
	d4 = 25542640
	*(*int32)(unsafe.Add(a, uint32(y))) = d4
	cn = d4
	goto db
aA:
	d6 = 4738
	fN = 22
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fO <= 0 {
		goto dd
	}
de:
	cv = 0
T:
	m.StepsLeft = b
	return cv
dd:
	m.StepsLeft = b - 1
	z = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto df
	}
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(z)+48)) = uint8(fN)
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1056964608
	cq = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = cq
	cr = cq * 12
	if cr == 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	cs = Fn1061(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs == 0 {
		goto dh
	}
	ct = cs
di:
	ac = ct
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ac))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = 0
	d8 = ac + 12
	if uint32(d8) < uint32(cr+ct) {
		ac = d8
		goto dj
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cu
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+49)) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cq), float32(0.5)))
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cu < fQ {
		goto U
	}
	cv = z
	goto T
df:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cv = 0
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto de
dh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto U
dg:
	d7 = 25542640
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	ct = d7
	goto di
aB:
	d9 = 4738
	fR = 23
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fS <= 0 {
		goto dk
	}
dl:
	cB = 0
V:
	m.StepsLeft = b
	return cB
dk:
	m.StepsLeft = b - 1
	A = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(A)+48)) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1056964608
	cw = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = cw
	cx = cw * 12
	if cx == 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	cy = Fn1061(m, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy == 0 {
		goto do
	}
	cz = cy
dp:
	ad = cz
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = 0
	eb = ad + 12
	if uint32(eb) < uint32(cx+cz) {
		ad = eb
		goto dq
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = cA
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+49)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cw), float32(0.5)))
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cA < fU {
		goto W
	}
	cB = A
	goto V
dm:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cB = 0
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto dl
do:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto W
dn:
	ea = 25542640
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	cz = ea
	goto dp
aC:
	ec = 4738
	fV = 24
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fW <= 0 {
		goto dr
	}
ds:
	cH = 0
X:
	m.StepsLeft = b
	return cH
dr:
	m.StepsLeft = b - 1
	B = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(B)+48)) = uint8(fV)
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = 1056964608
	cC = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = cC
	cD = cC * 12
	if cD == 0 {
		goto du
	}
	m.StepsLeft = b - 1
	cE = Fn1061(m, cD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE == 0 {
		goto dv
	}
	cF = cE
dw:
	ae = cF
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ae))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = 0
	ee = ae + 12
	if uint32(ee) < uint32(cD+cF) {
		ae = ee
		goto dx
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = cG
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cG
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+49)) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cC), float32(0.5)))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cG < fY {
		goto Y
	}
	cH = B
	goto X
dt:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cH = 0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto ds
dv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto Y
du:
	ed = 25542640
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	cF = ed
	goto dw
aD:
	ef = 4738
	fZ = 25
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f0 <= 0 {
		goto dy
	}
dz:
	cN = 0
Z:
	m.StepsLeft = b
	return cN
dy:
	m.StepsLeft = b - 1
	C = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ef
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(C)+48)) = uint8(fZ)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 1056964608
	cI = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = cI
	cJ = cI * 12
	if cJ == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	cK = Fn1061(m, cJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C))) = cK
	if cK == 0 {
		goto dC
	}
	cL = cK
dD:
	af = cL
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 0
	eh = af + 12
	if uint32(eh) < uint32(cJ+cL) {
		af = eh
		goto dE
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = cM
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+49)) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cI), float32(0.5)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cM < f2 {
		goto aa
	}
	cN = C
	goto Z
dA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cN = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto dz
dC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto aa
dB:
	eg = 25542640
	*(*int32)(unsafe.Add(a, uint32(C))) = eg
	cL = eg
	goto dD
aE:
	ei = 4738
	f3 = 26
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f4 <= 0 {
		goto dF
	}
dG:
	cT = 0
ab:
	m.StepsLeft = b
	return cT
dF:
	m.StepsLeft = b - 1
	D = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto dH
	}
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(D)+48)) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = 1056964608
	cO = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = cO
	cP = cO * 12
	if cP == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	cQ = Fn1061(m, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ == 0 {
		goto dJ
	}
	cR = cQ
dK:
	ag = cR
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = 0
	ek = ag + 12
	if uint32(ek) < uint32(cP+cR) {
		ag = ek
		goto dL
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cS
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+49)) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cO), float32(0.5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cS < f6 {
		goto ac
	}
	cT = D
	goto ab
dH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cT = 0
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto dG
dJ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto ac
dI:
	ej = 25542640
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	cR = ej
	goto dK
aF:
	cU = 28
	goto aG
aH:
	m.StepsLeft = b - 1
	E = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto dM
	}
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(E)+48)) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1056964608
	cV = *(*int32)(unsafe.Add(a, uint32(cU<<2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = cV
	cW = cV * 12
	if cW == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	cX = Fn1061(m, cW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX == 0 {
		goto dO
	}
	cY = cX
dP:
	ah = cY
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = 0
	en = ah + 12
	if uint32(en) < uint32(cW+cY) {
		ah = en
		goto dQ
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = cZ
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = cZ
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+49)) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(cV), float32(0.5)))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cZ < f9 {
		goto ad
	}
	c0 = E
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	c0 = 0
	goto a
ad:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto aI
dO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto ad
dN:
	em = 25542640
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	cY = em
	goto dP
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, P, w, d, x, j, Q, y, k, l, g, n, af, R, i int32
	var S, h, T, z, A, B, C, D, U, E, V, F, o, p, q, G int32
	var ag, H, W, X, I, J, ah, r, s, K, Y, L, Z, ai, M, N int32
	var aa, O, ab, t, ac, aj, ad, ae, e, f, u, v int32
	_ = af
	b = l1
	c = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c <= b+9 {
		goto g
	}
	I = 0
	J = base.B2i32(l3 == I)
	if J == I {
		goto h
	}
i:
	r = b
	s = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = l0
	Y = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = Y + 1
	Z = l3 + K
	m.StepsLeft = a - 1
	ai = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, K+l3*r, l6)
	a = m.StepsLeft
	if ai < 0 {
		K = Z
		Y = L
		goto k
	}
	M = 1
	N = L - M
	aa = Z + l3*(r-M)
	O = l0
	ab = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = ab - 1
	ac = O + (0 - l3)
	m.StepsLeft = a - 1
	aj = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, l6, O+l3*(s-M))
	a = m.StepsLeft
	if aj < 0 {
		O = ac
		ab = t
		goto l
	}
	ad = t + 1
	if ad <= N {
		goto m
	}
	if t <= N {
		goto a
	}
	if J == 0 {
		goto n
	}
o:
	ae = ac + l3*s
	if J == 0 {
		goto p
	}
q:
	if l3 == I {
		goto a
	}
	base.MemoryCopy(m, ae, l7, l3)
a:
	e = L
	f = t
r:
	if e < f {
		r = e
		s = f
		goto j
	}
	if f-b < c-e {
		goto s
	}
	if e < c-1 {
		goto t
	}
u:
	u = b
	v = f
b:
	if u < v-1 {
		b = u
		c = v
		goto f
	}
c:
	m.StepsLeft = a
	return
g:
	P = c - b
	if P < 2 {
		goto c
	}
	w = l0 + b*l3
	d = 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w + l3*d
	j = 0
	if 9 <= uint32(d) {
		goto w
	}
	T = j
	z = j
	A = d
x:
	B = T
	C = z
	D = l0 + l3*(b+z)
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, x, D)
	a = m.StepsLeft
	if U == 0 {
		goto z
	}
	if U < 0 {
		F = B
		o = C
		goto d
	}
	E = B
A:
	V = C + 1
	if A != V {
		B = E
		C = V
		D = l3 + D
		goto y
	}
	F = E
	o = A
d:
	if F&255 != 0 {
		goto B
	}
	p = o ^ -1
C:
	if p < 0 {
		goto D
	}
	q = p + 1
E:
	if d <= q {
		goto e
	}
	G = 0
	ag = base.B2i32(l3 == G)
	if ag == G {
		goto F
	}
G:
	H = w + l3*q
	W = (d - q) * l3
	if W != 0 {
		goto H
	}
I:
	if l3 == G {
		goto e
	}
	base.MemoryCopy(m, H, l6, l3)
e:
	X = d + 1
	if X != P {
		d = X
		goto v
	}
	goto c
w:
	Q = j
	y = j
	k = d
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_div_s(y+k, int32(2))
	m.StepsLeft = a - 1
	g = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, x, w+l*l3)
	a = m.StepsLeft
	if g != 0 {
		goto K
	}
	n = 1
L:
	af = base.B2i32(g < 0)
	if g < 0 {
		goto M
	}
	R = k
N:
	if g != 0 {
		goto O
	}
	i = k
P:
	if g < 0 {
		goto Q
	}
	S = l
R:
	if g != 0 {
		goto S
	}
	h = l + 1
T:
	if 8 < i-h {
		Q = n
		y = h
		k = i
		goto J
	}
	if i <= h {
		F = n
		o = h
		goto d
	}
	T = n
	z = h
	A = i
	goto x
K:
	n = Q
	goto L
M:
	R = l
	goto N
O:
	i = R
	goto P
Q:
	S = y
	goto R
S:
	h = S
	goto T
z:
	E = 1
	goto A
B:
	p = o - 1
	goto C
D:
	q = p ^ -1
	goto E
F:
	base.MemoryCopy(m, l6, x, l3)
	goto G
H:
	base.MemoryCopy(m, H+l3, H, W)
	goto I
h:
	ah = base.I32_div_s(b+c, int32(2))
	base.MemoryCopy(m, l6, l0+ah*l3, l3)
	goto i
m:
	e = N
	f = ad
	goto r
n:
	base.MemoryCopy(m, l7, aa, l3)
	goto o
p:
	base.MemoryCopy(m, aa, ae, l3)
	goto q
s:
	if !(f-1 <= b) {
		m.StepsLeft = a - 1
		Fn8608(m, l0, b, f, l3, l4, l5, l6, l7)
		a = m.StepsLeft
		u = e
		v = c
		goto b
	}
	u = e
	v = c
	goto b
t:
	m.StepsLeft = a - 1
	Fn8608(m, l0, e, c, l3, l4, l5, l6, l7)
	a = m.StepsLeft
	goto u
}
func Fn9062(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, aq, ar, I, as, J, at, K, au, L, c, av, N, O, d, P int32
	var Q, e, aw, f, v, i, R, ax, S, T, w, x, U, j, ay, V int32
	var W, k, g, X, l, Y, y, n, Z, aa, z, o, ab, az, ac, ad int32
	var p, A, q, B, r, aA, C, D, aB, ae, af, ag, s, aC, aD, aE int32
	var ah, aF, ai, t, h, E, aG, F, G, aH, aj, ak, al, u, aI, am int32
	var an, aJ, aK, ao, aL, ap int32
	H = 0
	if l0 == H {
		goto f
	}
	L = 0
	m.StepsLeft = a - 1
	c = Fn8750(m, l1, l0, L)
	b = m.M
	a = m.StepsLeft
	av = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	O = base.I32_extend16_s(N)
	if O < L {
		goto g
	}
	d = O >> 5
h:
	P = d & (d >> 31)
	Q = d - P
	e = c + 6
	aw = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N&2 != 0 {
		goto i
	}
	f = aw
j:
	v = f + P<<1
	if d <= 0 {
		goto k
	}
	i = v
	R = d << 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if ax == 64 {
		w = i
		goto m
	}
	S = 2
	T = R - S
	if T != 0 {
		i = i + S
		R = T
		goto l
	}
	w = 0
m:
	if w != 0 {
		goto n
	}
	x = -1
o:
	U = d << 1
	j = v
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if ay == 46 {
		k = j
		g = x
		goto d
	}
	V = 2
	W = U - V
	if W != 0 {
		U = W
		j = j + V
		goto p
	}
	k = 0
	g = x
d:
	X = 0
	if k != 0 {
		goto q
	}
	l = -1
r:
	if l < g {
		goto s
	}
	Y = g
t:
	if l < 0 {
		goto u
	}
	y = Y
v:
	if y < 0 {
		goto w
	}
	n = y
x:
	if d < Q {
		goto y
	}
	Z = Q
z:
	aa = 0
	if aa <= d {
		goto A
	}
	z = aa
B:
	if z <= 0 {
		p = 0
		goto e
	}
	o = v
	ab = z << 1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if az == 95 {
		p = o
		goto e
	}
	ac = 2
	ad = ab - ac
	if ad != 0 {
		o = o + ac
		ab = ad
		goto C
	}
	p = 0
e:
	if p != 0 {
		goto D
	}
	A = -1
E:
	if A < 0 {
		goto F
	}
	q = A
G:
	if 0 < q {
		goto H
	}
	t = X
I:
	if t < n {
		goto J
	}
K:
	m.StepsLeft = a
	return
f:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if aq&4 == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	I = ar - 4
	as = *(*int32)(unsafe.Add(b, uint32(I)))
	J = as - 1
	*(*int32)(unsafe.Add(b, uint32(I))) = J
	if J != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	K = at - 4
	if K == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, K)
	b = m.M
	a = m.StepsLeft
a:
	au = 1
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(au)
	*(*int64)(unsafe.Add(b, uint32(l1)+12)) = 0
	m.StepsLeft = a
	return
g:
	d = av
	goto h
i:
	f = e
	goto j
k:
	k = H
	g = -1
	goto d
n:
	x = (w - f) >> 1
	goto o
q:
	l = (k - f) >> 1
	goto r
s:
	Y = l
	goto t
u:
	y = g
	goto v
w:
	n = d
	goto x
y:
	Z = d
	goto z
A:
	z = Z
	goto B
D:
	A = (p - f) >> 1
	goto E
F:
	q = n
	goto G
H:
	B = X
	r = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if C < 0 {
		goto M
	}
	D = C >> 5
N:
	if uint32(D) <= uint32(B) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if C&2 != 0 {
		goto O
	}
	ae = aB
P:
	af = int32(*(*uint16)(unsafe.Add(b, uint32(ae+r))))
	if 25 < uint32((af-65)&65535) {
		goto b
	}
	ag = -1
	s = 0
	m.StepsLeft = a - 1
	aC = Fn8754(m, c, ag, ag, 1, s, s)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(aC == s)|base.B2i32(D <= s) != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	if aE&2 != 0 {
		goto Q
	}
	ah = aD
R:
	aF = af | 32
	*(*uint16)(unsafe.Add(b, uint32(ah+r))) = uint16(aF)
b:
	ai = B + 1
	if q != ai {
		B = ai
		r = r + 2
		goto L
	}
	t = q
	goto I
M:
	D = aA
	goto N
O:
	ae = e
	goto P
Q:
	ah = e
	goto R
J:
	h = t
	E = t << 1
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if F < 0 {
		goto T
	}
	G = F >> 5
U:
	if uint32(G) <= uint32(h) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if F&2 != 0 {
		goto V
	}
	aj = aH
W:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(aj+E))))
	if 25 < uint32((ak-97)&65535) {
		goto c
	}
	al = -1
	u = 0
	m.StepsLeft = a - 1
	aI = Fn8754(m, c, al, al, 1, u, u)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(aI == u)|base.B2i32(G <= u) != 0 {
		goto c
	}
	am = 0
	if am < h {
		goto X
	}
	an = am
Y:
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	if aK&2 != 0 {
		goto Z
	}
	ao = aJ
aa:
	aL = ak - 32
	*(*uint16)(unsafe.Add(b, uint32(an<<1+ao))) = uint16(aL)
c:
	ap = h + 1
	if n != ap {
		h = ap
		E = E + 2
		goto S
	}
	goto K
T:
	G = aG
	goto U
V:
	aj = e
	goto W
X:
	an = h
	goto Y
Z:
	ao = e
	goto aa
}
func Fn9149(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, d, f, L, c, N, g, k, q, l, r, O, P, h, Q int32
	var R, S, s, t, T, n, U, V, u, W, v, X, Y, Z, w, x int32
	var y, o, z, aa, ab, ac, A, B, C, D, ad, ae, E, af, ag, ah int32
	var ai, i, aj int32
	var F, G, H, ak, al, am int64
	var I, j, J, p, an float64
	_, _ = Q, aj
	e = 0
	K = m.G0
	d = K - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = e
	m.StepsLeft = b - 1
	f = Fn8485(m, d, 8505253, e, e, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn10589(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8957(m, d+40, L, f, d+284)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25864104
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N != 2 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = 0
	if base.B2i32(k == q)|base.B2i32(k == 25542640) == q {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = 0
	if base.B2i32(l == r)|base.B2i32(l == 25542640) == r {
		goto h
	}
i:
	if g == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if O <= 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	aj = Fn8959(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 288
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	P = m.G0
	h = P - 16
	m.G0 = h
	if d != 0 {
		goto l
	}
m:
	m.G0 = h + 16
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = base.I64_div_s(ak, int64(1000))
	S = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < S {
		goto a
	}
	I = float64(1.838821689216e+17)
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	j = base.F64_convert_i64_s(al + am*1000)
	if base.F64_gt(j, I) != 0 {
		goto n
	}
	J = float64(-1.84303902528e+17)
	if base.F64_lt(j, J) != 0 {
		goto o
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	n = T
	p = j
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = p
	U = n&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(U)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(V)
a:
	u = d + 284
	m.StepsLeft = b - 1
	Fn8980(m, c, 1, -80, u)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < W {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if v&1 == 0 {
		goto q
	}
	o = v
r:
	z = 0
	an = *(*float64)(unsafe.Add(a, uint32(c)+128))
	*(*float64)(unsafe.Add(a, _consts[94])) = an
	if o&1 == z {
		goto s
	}
	D = o
t:
	if D&2 == 0 {
		goto u
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ai
c:
	*(*int32)(unsafe.Add(a, _consts[95])) = i
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Q = Fn918(m, 0, 1000, h+8)
	a = m.M
	b = m.StepsLeft
	F = *(*int64)(unsafe.Add(a, uint32(h)+8))
	G = 1000000000
	H = base.I64_div_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	R = base.I32_div_u_s(base.I32_wrap_i64(F-H*G), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(R)
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
n:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if s&16 != 0 {
		n = s
		p = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if t&16 != 0 {
		n = t
		p = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
e:
	*(*int64)(unsafe.Add(a, _consts[94])) = 0
	i = 0
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+124))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, u)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < Z {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if w&20 == 4 {
		goto w
	}
	x = -12
x:
	y = x&w | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(y)
	o = y
	goto r
w:
	x = -10
	goto x
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+124))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ac {
		i = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if A&20 == 4 {
		goto y
	}
	B = -12
z:
	C = B&A | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	D = C
	goto t
y:
	B = -10
	goto z
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	E = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if E < af {
		i = E
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ah = ag | 6
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ah)
	goto v
}
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, T, k, U, V, W, b, n, t, X, Y, Z, o, aa, ab, ac int32
	var u, ad, ae, v, af, w, x, y, z, ag, p, ah, ai, A, aj, ak int32
	var B, C, al, q, h, am, an, D, ao, E, F, G, ap, r, aq, ar int32
	var H, as, at, I, au, s, i, av, aw, J, ax, K, L, N, O, ay int32
	var P, az, aA, Q, aB, aC, aD, R, aE, aF, e, f, g, aG, aH, aI int32
	var aJ, aK, S, aL, l, aM, aN, aO, j int32
	var aP int64
	d = 0
	T = m.G0
	k = T - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < U {
		j = d
		goto b
	}
	if l1 == 5 {
		goto g
	}
	m.StepsLeft = c - 1
	aO = Fn9007(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	j = aO
b:
	m.G0 = k + 16
	m.StepsLeft = c
	return j
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	j = d
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = c - 1
	b = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	n = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = base.B2i32(t <= n)
	if base.B2i32(b == n)&X != 0 {
		goto h
	}
	if t <= n {
		goto i
	}
	if b == 0 {
		j = d
		goto b
	}
	l = d
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	j = l
	goto b
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	Z = Y | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(Z)
	o = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+148))
	m.StepsLeft = c - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, b, 5, o, l2)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < ac {
		e = d
		f = d
		g = o
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if u&1 == 0 {
		goto j
	}
	p = u
k:
	if p&2 == 0 {
		goto l
	}
	q = p
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q&1 != 0 {
		r = q
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+124))
	m.StepsLeft = c - 1
	m.T0[an].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	D = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < ao {
		e = h
		f = d
		g = D
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if E&20 == 4 {
		goto n
	}
	F = -12
o:
	G = F&E | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(G)
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap <= 0 {
		r = G
		goto d
	}
	e = h
	f = d
	g = 0
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+232))
	m.StepsLeft = c - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, k+4, l0, l2)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aI {
		l = d
		goto c
	}
	m.StepsLeft = c - 1
	aP = Fn9134(m, l0, e, f, g, l2)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		l = d
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = base.I32_wrap_i64(aP)
	m.StepsLeft = c - 1
	aL = Fn9135(m, aK, base.F64_convert_i32_s(S-2440562), 1, l2)
	a = m.M
	c = m.StepsLeft
	l = aL - S + 2440587
	goto c
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+124))
	m.StepsLeft = c - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	v = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < af {
		e = d
		f = d
		g = v
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if w&20 == 4 {
		goto p
	}
	x = -12
q:
	y = x&w | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(y)
	z = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < ag {
		e = d
		f = d
		g = z
		goto a
	}
	p = y
	goto k
p:
	x = -10
	goto q
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	m.StepsLeft = c - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	A = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < aj {
		e = d
		f = d
		g = A
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	B = ak | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(B)
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < al {
		e = d
		f = d
		g = C
		goto a
	}
	q = B
	goto m
d:
	if r&2 != 0 {
		s = r
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	m.StepsLeft = c - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	H = 0
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < as {
		e = h
		f = d
		g = H
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	I = at | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(I)
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au <= 0 {
		s = I
		goto e
	}
	e = h
	f = d
	g = 0
	goto a
n:
	F = -10
	goto o
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s&1 == 0 {
		goto r
	}
	P = s
s:
	if P&2 == 0 {
		goto t
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = h
	f = i
	g = base.B2i32(aF != 0)
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+124))
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	J = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < ax {
		e = h
		f = i
		g = J
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if K&20 == 4 {
		goto u
	}
	L = -12
v:
	N = L&K | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	O = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O < ay {
		e = h
		f = i
		g = O
		goto a
	}
	P = N
	goto s
u:
	L = -10
	goto v
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+128))
	m.StepsLeft = c - 1
	m.T0[aA].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	Q = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < aB {
		e = h
		f = i
		g = Q
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aD = aC | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aD)
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < aE {
		e = h
		f = i
		g = R
		goto a
	}
	goto f
	goto f
}
func Fn9573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, z, an, e, h, A, B, C, ao, ap, L, r, s, D, t int32
	var E, F, N, l, u, v, n, aq, O, P, Q, R, i, S, G, T int32
	var U, ar, V, o, W, j, f, w, x, as, at, au, X, Y, Z, av int32
	var k, aa, H, d, ab, g, aw, p, ax, ac, ad, q, ae, I, ay, af int32
	var ag, ah, J, ai, aj, K, az, aA int32
	var ak, al int64
	var y float64
	am = m.G0
	c = am - 48
	m.G0 = c
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = z
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	e = l1 + 12
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = z
	B = z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao <= C {
		H = A
		d = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*int8)(unsafe.Add(a, uint32(ap+C))))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == 0 {
		goto l
	}
	s = r + 1
	D = int32(uint32(L)>>23)&256 + L
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= E {
		goto m
	}
	if 16 <= uint32(t) {
		goto n
	}
	T = t
	U = s
o:
	m.StepsLeft = b - 1
	ar = Fn8530(m, e, U, T, D)
	a = m.M
	b = m.StepsLeft
	j = ar
d:
	if j == 1 {
		goto g
	}
	if j == 0 {
		H = A
		d = B
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	x = int32(uint32(w) >> 1)
	if uint32(w) <= 161 {
		k = x - 16
		goto c
	}
	if uint32(w) <= 215 {
		goto p
	}
	if uint32(w) <= 251 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if x == 126 {
		k = X | (Y<<8 | Z<<16)
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	k = av | (Y<<16 | Z<<24 | X<<8)
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 2 {
		A = aa
		B = k
		goto g
	}
	H = aa
	d = k
h:
	if 0 <= d {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g <= h {
		q = g
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+p))))
	if ax == 45 {
		goto t
	}
	ac = p + 1
	if g != ac {
		p = ac
		goto s
	}
	q = g
i:
	if q <= h {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(I)
	af = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	if h < g {
		goto v
	}
	ag = g
w:
	ah = 0
	if ah <= h {
		goto x
	}
	J = ah
y:
	ai = q - h
	aj = g - J
	if ai < aj {
		goto z
	}
	K = aj
A:
	m.StepsLeft = b - 1
	y = Fn10893(m, c+8, ay+J, K, c+4)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(az != K)|base.F64_gt(y, float64(9.223372036854776e+18))|base.F64_lt(y, float64(1)) != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aA {
		goto j
	}
	al = base.I64_trunc_sat_f64_u(y)
	if base.F64_gt(base.F64_abs(base.F64_sub(y, base.F64_convert_i64_u(al))), float64(1e-09)) == 0 {
		goto B
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
l:
	j = 0
	goto d
k:
	j = W&1 ^ 3
	goto d
b:
	j = o
	goto d
e:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	o = V
	goto b
m:
	if t != D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E - F
	if E != 0 {
		o = F
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(N) < 32 {
		o = F
		goto b
	}
	W = N
	goto k
n:
	l = t
	u = r
	v = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l & 255
	if uint32(n) <= 31 {
		goto D
	}
	if l&1 != 0 {
		goto e
	}
	if uint32(n) < 162 {
		i = v
		goto f
	}
	if uint32(n) <= 215 {
		i = u + 2
		goto f
	}
	if uint32(n) <= 251 {
		i = u + 3
		goto f
	}
	R = 1
	i = v + int32(uint32(l)>>(uint(R)%32))&R + 3
f:
	S = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 16 <= uint32(G) {
		l = G
		u = i
		v = S
		goto C
	}
	T = G
	U = S
	goto o
D:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if D != aq {
		goto e
	}
	O = u + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l - 17
	P = 1
	if n != 16 {
		o = P
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(Q) < 32 {
		o = P
		goto b
	}
	W = Q
	goto k
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	k = as | x<<8 - 20736
	goto c
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	k = at | (x<<16 | au<<8) - 7077888
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(d)
	if uint32(d) < 128 {
		goto E
	}
	if uint32(d) < 192 {
		goto F
	}
	if uint32(d) < 256 {
		goto G
	}
	if uint32(d) < 512 {
		goto H
	}
	if uint32(d) < 51200 {
		goto I
	}
	ab = 7
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto a
I:
	ab = 5
	goto J
t:
	if p == -1 {
		goto K
	}
	ad = p
L:
	q = ad
	goto i
K:
	ad = g
	goto L
u:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_s(d)
	goto a
v:
	ag = h
	goto w
x:
	J = ag
	goto y
z:
	K = ai
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto a
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, ax, ay, E, F, G, az, j, k, H, aA, aB, I, o, aC int32
	var J, K, aD, g, L, p, h, N, q, O, l, P, Q, i, R, r int32
	var s, t, S, u, T, U, n, V, W, X, aE, e, v, Y, Z, aa int32
	var w, ab, ac, aF, x, ad, aG, y, ae, aH, af, f, ag, d, ah, ai int32
	var aI, z, aj, ak, aJ, aK, al, A, am, an, ao, B, ap, aq, aL, C int32
	var ar, aM, D, as, aN, at, aO, au, av int32
	var aP, aQ, aR, aS int64
	aw = m.G0
	c = aw - 176
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ax {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, _consts[96]))
	if ay != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l2)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[97])) = F
	if F <= 0 {
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = 25883410
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 53
	H = c + 104
	m.StepsLeft = b - 1
	Fn9570(m, H, c+16, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9563(m, H, l2)
	a = m.M
	b = m.StepsLeft
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aA)
	aB = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	I = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if I != 0 {
		goto l
	}
	o = 8637602
m:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = o
	m.StepsLeft = b - 1
	aC = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aC
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	J = c + 8
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 5 {
		f = 6
		goto a
	}
	L = 2
	p = *(*int32)(unsafe.Add(a, uint32(g<<(uint(L)%32))+uint32(_consts[98])))
	h = g + 1
	N = *(*int32)(unsafe.Add(a, uint32(h<<(uint(L)%32))+uint32(_consts[98])))
	if N <= p {
		f = h
		goto a
	}
	q = N
	O = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = l + q
	Q = 2
	i = base.I32_div_s(P, Q)
	R = *(*int32)(unsafe.Add(a, uint32(i<<(uint(Q)%32))+uint32(_consts[99])))
	m.StepsLeft = b - 1
	r = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	if r <= 0 {
		goto q
	}
	s = R
	t = K
	S = r
	u = aD
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto d
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if T < U {
		goto s
	}
	if U < T {
		goto d
	}
	n = 1
	V = S - n
	if V != 0 {
		s = s + n
		t = t - n
		S = V
		u = u + n
		goto r
	}
	W = r
t:
	if K <= W {
		goto u
	}
s:
	X = i + 1
	if X < q {
		l = X
		goto p
	}
	f = h
a:
	if f != 24 {
		g = f
		goto n
	}
	ag = 0
v:
	if ag == 0 {
		goto w
	}
x:
	A = *(*int32)(unsafe.Add(a, uint32(c)+156))
	am = 0
	if base.B2i32(A == am)|base.B2i32(A == 25542640) == am {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < an {
		goto A
	}
B:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aN == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if at == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if aO == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if au == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if av != 25542640 {
		goto C
	}
D:
	m.G0 = c + 176
	m.StepsLeft = b
	return
i:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = 25883410
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aP
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	az = *(*int32)(unsafe.Add(a, _consts[100]))
	j = az
	goto c
j:
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	if E <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto k
l:
	o = I
	goto m
u:
	if P < -1 {
		f = h
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(g)
	aE = i - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aE)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto E
	}
F:
	ag = 1
	goto v
G:
	if l < i {
		q = i
		O = l
		goto o
	}
	f = h
	goto a
d:
	goto G
q:
	W = 0
	goto t
E:
	v = *(*int32)(unsafe.Add(a, uint32(e)+52))
	Y = 0
	if base.B2i32(v == Y)|base.B2i32(v == 25542640) == Y {
		goto H
	}
I:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < Z {
		goto J
	}
K:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aH == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
g:
	if e != 25542640 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto F
H:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	aa = 0
	w = aa
	ab = aa
	ac = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aF+w)))
	ad = 0
	if base.B2i32(x == ad)|base.B2i32(x == 25542640) == ad {
		goto O
	}
	y = ac
P:
	ae = ab + 1
	if ae < y {
		w = w + 4
		ab = ae
		ac = y
		goto N
	}
	goto K
O:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aG
	goto P
L:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto M
w:
	m.StepsLeft = b - 1
	d = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto x
Q:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	ah = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	z = c + 124
	if ah == z {
		goto S
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = z
h:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aK
	aS = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aS
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = al
	goto R
S:
	aj = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = ai << 2
	if ak == 0 {
		goto h
	}
	base.MemoryCopy(m, aj, z, ak)
	goto h
y:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	ao = 0
	B = ao
	ap = an
	aq = ao
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	C = *(*int32)(unsafe.Add(a, uint32(aL+B)))
	ar = 0
	if base.B2i32(C == ar)|base.B2i32(C == 25542640) == ar {
		goto U
	}
	D = ap
V:
	as = aq + 1
	if as < D {
		B = B + 4
		ap = D
		aq = as
		goto T
	}
	goto B
U:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	D = aM
	goto V
C:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aX, c, O, aY, d, P, Q, R, S, aZ, s, T, a0, a1, a2 int32
	var U, V, W, a3, l, n, a4, X, Y, a5, Z, t, aa, ab, o, ac int32
	var g, ad, a6, ae, p, a7, a8, af, a9, ba, ag, ah, bb, bc, ai, bd int32
	var u, aj, v, ak, be, al, bf, am, bg, bh, an, w, bi, ao, bj, i int32
	var ap, x, j, aq, y, ar, q, as, at, k, au, z, A, B, av, C int32
	var aw, ax, r, ay, az, aA, bk, f, D, aB, aC, aD, E, aE, aF, bl int32
	var F, aG, bm, G, aH, bn, aI, h, aJ, e, aK, aL, bo, H, aM, aN int32
	var bp, bq, aO, I, aP, aQ, aR, aS, J, aT, br, K, aU, bs, L, aV int32
	var bt, aW int32
	var bu, bv, bw, bx int64
	N = 0
	aX = m.G0
	c = aX - 80
	m.G0 = c
	O = c + 8
	aY = m.G0
	d = aY - 96
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 0 {
		goto m
	}
	Q = -1
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if R < 0 {
		s = Q
		goto b
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if S < 0 {
		s = Q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[98])))
	s = aZ + S
b:
	T = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[99])))
	m.StepsLeft = b - 1
	a0 = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[96]))
	if a2 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l2)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[97])) = V
	if V <= 0 {
		goto c
	}
p:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 25883410
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 45
	m.StepsLeft = b - 1
	Fn9570(m, O, d+8, l2)
	a = m.M
	b = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if a4 == n {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if X == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = d + 96
	bu = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if base.B2i32(bu == 0) == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aa = 0
	if base.B2i32(t == aa)|base.B2i32(t == 25542640) == aa {
		goto r
	}
s:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o <= ab {
		goto g
	}
	ac = o & 3
	if 4 <= uint32(o) {
		goto t
	}
	aj = N
u:
	v = aj << 2
	ak = ac
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(be+v)))
	bf = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0 - bf
	am = ak - 1
	if am != 0 {
		v = v + 4
		ak = am
		goto v
	}
g:
	m.StepsLeft = b - 1
	Fn9563(m, c+8, l2)
	a = m.M
	b = m.StepsLeft
	bg = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(bg)
	bh = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if an != 0 {
		goto w
	}
	w = 8637602
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	m.StepsLeft = b - 1
	bi = Fn1018(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bi
	bv = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = bv
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 5 {
		h = 6
		goto a
	}
	ap = 2
	x = *(*int32)(unsafe.Add(a, uint32(i<<(uint(ap)%32))+uint32(_consts[98])))
	j = i + 1
	aq = *(*int32)(unsafe.Add(a, uint32(j<<(uint(ap)%32))+uint32(_consts[98])))
	if aq <= x {
		h = j
		goto a
	}
	y = aq
	ar = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = q + y
	at = 2
	k = base.I32_div_s(as, at)
	au = *(*int32)(unsafe.Add(a, uint32(k<<(uint(at)%32))+uint32(_consts[99])))
	m.StepsLeft = b - 1
	z = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	if z <= 0 {
		goto B
	}
	A = au
	B = ao
	av = z
	C = bj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto h
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if aw < ax {
		goto D
	}
	if ax < aw {
		goto h
	}
	r = 1
	ay = av - r
	if ay != 0 {
		A = A + r
		B = B - r
		av = ay
		C = C + r
		goto C
	}
	az = z
E:
	if ao <= az {
		goto F
	}
D:
	aA = k + 1
	if aA < y {
		q = aA
		goto A
	}
	h = j
a:
	if h != 24 {
		i = h
		goto y
	}
	aJ = 0
G:
	if aJ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aP = 0
	if base.B2i32(I == aP)|base.B2i32(I == 25542640) == aP {
		goto J
	}
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aQ {
		goto L
	}
M:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bt == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aW == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 80
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn9505(m, O, P, l2)
	a = m.M
	b = m.StepsLeft
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 25883410
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	a3 = *(*int32)(unsafe.Add(a, _consts[100]))
	l = a3
	goto d
o:
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	if U <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	goto p
q:
	a5 = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(a5)
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
r:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	g = 12
	ad = N
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+g-12)))
	p = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = p - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(a8+g-8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = p - a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = 4
	ah = *(*int32)(unsafe.Add(a, uint32(ba+g-ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = p - bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(bc+g)))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = p - bd
	u = ad + ag
	if o&2147483644 != u {
		g = g + 16
		ad = u
		goto N
	}
	if ac == 0 {
		goto g
	}
	aj = u
	goto u
w:
	w = an
	goto x
F:
	if as < -1 {
		h = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(i)
	bk = k - x
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bk)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto O
	}
P:
	aJ = 1
	goto G
Q:
	if q < k {
		y = k
		ar = q
		goto z
	}
	h = j
	goto a
h:
	goto Q
B:
	az = 0
	goto E
O:
	D = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aB = 0
	if base.B2i32(D == aB)|base.B2i32(D == 25542640) == aB {
		goto R
	}
S:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < aC {
		goto T
	}
U:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bn == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
k:
	if f != 25542640 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto P
R:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	aD = 0
	E = aD
	aE = aD
	aF = aC
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(bl+E)))
	aG = 0
	if base.B2i32(F == aG)|base.B2i32(F == 25542640) == aG {
		goto Y
	}
	G = aF
Z:
	aH = aE + 1
	if aH < G {
		E = E + 4
		aE = aH
		aF = G
		goto X
	}
	goto U
Y:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = bm
	goto Z
V:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto W
H:
	bw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = bw
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bo)
	H = c + 28
	if aK == H {
		goto aa
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
l:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bq
	bx = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bx
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aO
	goto I
aa:
	aM = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	aN = aL << 2
	if aN == 0 {
		goto l
	}
	base.MemoryCopy(m, aM, H, aN)
	goto l
J:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	aR = 0
	aS = aQ
	J = aR
	aT = aR
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(br+J)))
	aU = 0
	if base.B2i32(K == aU)|base.B2i32(K == 25542640) == aU {
		goto ac
	}
	L = aS
ad:
	aV = aT + 1
	if aV < L {
		aS = L
		J = J + 4
		aT = aV
		goto ab
	}
	goto M
ac:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = bs
	goto ad
}
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, c, ap, s, T, t, u, v, n, U, w, x, y, V, z int32
	var A, B, o, W, C, D, aq, ar, as, at, e, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, d, E, aM int32
	var F, aN, aO, G, aP, aQ, X, Y, aR, Z, aS, aa, H, ab, I, J int32
	var K, p, ac, L, N, aT, aU, j, aV, aW, k, g, O, ad, aX, ae int32
	var aY, h, af, P, q, Q, r, i, R, ag, ah, aZ, f, a0, a1, ai int32
	var a2, aj, a3, ak, al, S, a4, am int32
	var an int64
	l = 0
	ao = m.G0
	c = ao - 128
	m.G0 = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ap - 100 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	case 12:
		goto q
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < at {
		goto c
	}
	e = l1 + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch au - 48 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 13:
		goto t
	case 54:
		goto u
	case 61:
		goto v
	case 63:
		goto w
	case 68:
		goto x
	case 74:
		goto y
	}
a:
	d = -1
b:
	if 0 <= d {
		F = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+F<<6)+4)))
	if aO&1 == 0 {
		goto c
	}
	G = c + 100
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, G, l2, l4)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = X
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = an
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aR == X {
		goto h
	}
	Z = c + 72
	m.StepsLeft = b - 1
	aS = Fn9665(m, l0, G, Y, Z, l2, l4)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if base.B2i32(H == 0)|base.B2i32(H != ab) != 0 {
		L = H
		N = ab
		goto j
	}
	I = aa + 1
	J = 8457173
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if p == 0 {
		L = p
		N = K
		goto j
	}
	ac = 1
	if p == K {
		I = I + ac
		J = J + ac
		goto z
	}
	L = p
	N = K
j:
	if L-N == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aT = Fn9665(m, l0, G, 8457172, Z, l2, l4)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aU = Fn9665(m, l0, c+100, 8539362, c+72, l2, l4)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto c
	}
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = j
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.StepsLeft = b - 1
	k = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+124, l4)
	a = m.M
	b = m.StepsLeft
	if k == j {
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if g < -1 {
		goto B
	}
	if g == -1 {
		goto C
	}
	ae = 1
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(k+g<<(uint(ae)%32)))))
	if aY == 0 {
		h = g
		goto k
	}
	P = ae
	q = j
	Q = g
	r = l
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	i = P
	R = q
	ag = Q
	ah = r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = aZ + F<<6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a0&4 == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = a1 - 4
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = a3 - 4
	if ak == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(i)
	if i&2 == 0 {
		goto E
	}
	al = base.I32_extend16_s(i) >> 5 << 1
	if al != 0 {
		goto F
	}
G:
	if i&4 == 0 {
		goto c
	}
	S = R - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	am = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = am
	if am != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aM {
		goto c
	}
	F = E
	goto g
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aq != 101 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ar != 114 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if as != 0 {
		goto d
	}
	E = 9
	goto f
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if base.B2i32(y == 0)|base.B2i32(y != V) != 0 {
		C = y
		D = V
		goto m
	}
	z = l1 + 2
	A = 8463375
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if o == 0 {
		C = o
		D = B
		goto m
	}
	W = 1
	if o == B {
		z = z + W
		A = A + W
		goto H
	}
	C = o
	D = B
m:
	if C-D != 0 {
		goto d
	}
	E = 10
	goto f
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if base.B2i32(s == 0)|base.B2i32(s != T) != 0 {
		w = s
		x = T
		goto n
	}
	t = l1 + 2
	u = 8478609
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n == 0 {
		w = n
		x = v
		goto n
	}
	U = 1
	if n == v {
		t = t + U
		u = u + U
		goto I
	}
	w = n
	x = v
n:
	if w-x != 0 {
		goto d
	}
	E = 8
	goto f
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 0 {
		goto a
	}
	d = 7
	goto b
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aK != 0 {
		goto a
	}
	d = 6
	goto b
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aH - 48 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto a
	}
y:
	m.StepsLeft = b - 1
	aG = Fn1015(m, e, 8468815)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto a
	}
	d = 0
	goto b
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aD != 119 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aE != 111 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aF != 0 {
		goto a
	}
	d = 2
	goto b
w:
	m.StepsLeft = b - 1
	az = Fn1015(m, e, 8461303)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto L
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aA != 110 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aB != 101 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aC != 0 {
		goto a
	}
	d = 1
	goto b
v:
	m.StepsLeft = b - 1
	ay = Fn1015(m, e, 8396718)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto a
	}
	d = 4
	goto b
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 101 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aw != 119 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ax != 0 {
		goto a
	}
	d = 3
	goto b
L:
	d = 5
	goto b
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aJ != 0 {
		goto a
	}
	d = 7
	goto b
J:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aI != 0 {
		goto a
	}
	d = 6
	goto b
A:
	i = 2
	R = j
	ag = l
	ah = l
	goto D
B:
	P = 1
	q = j
	Q = g
	r = l
	goto l
k:
	if h <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	af = 65512
N:
	P = af
	q = k
	Q = h
	r = h + 1
	goto l
C:
	O = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = O + 2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(O+k))))
	if aX != 0 {
		O = ad
		goto O
	}
	h = (ad - 2) >> 1
	goto k
M:
	af = h<<5 | 8
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	if 0 <= base.I32_extend16_s(i) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	goto c
F:
	base.MemoryCopy(m, f+6, c+14, al)
	goto G
}
func Fn9704(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, j, V, k, W, l, X, Y, n, Z, o, aa, p, ab, ac int32
	var q, ad, r, ae, s, af, ag, t, ah, u, ai, v, aj, ak, w, al int32
	var x, am, y, an, ao, z, ap, A, aq, B, ar, as, C, at, D, au int32
	var E, av, aw, F, ax, G, ay, H, az, aA, I, aB, J, aC, K, d int32
	var aD, aE, e, c, f, L, N, g, O, P, aF, h, Q, aG, i, R int32
	var aH, S int32
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 25837860
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+652)))
	if T&4 == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+664))
		j = U - 4
		V = *(*int32)(unsafe.Add(a, uint32(j)))
		k = V - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = k
		if k != 0 {
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(l0)+664))
			l = W - 4
			if l == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 25837860
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+588)))
	if X&4 == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+600))
		n = Y - 4
		Z = *(*int32)(unsafe.Add(a, uint32(n)))
		o = Z - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		if o != 0 {
		} else {
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			p = aa - 4
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = 25837860
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+524)))
	if ab&4 == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+536))
		q = ac - 4
		ad = *(*int32)(unsafe.Add(a, uint32(q)))
		r = ad - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+536))
			s = ae - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = 25837860
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	if af&4 == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+472))
		t = ag - 4
		ah = *(*int32)(unsafe.Add(a, uint32(t)))
		u = ah - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+472))
			v = ai - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = 25837860
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+376)))
	if aj&4 == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+388))
		w = ak - 4
		al = *(*int32)(unsafe.Add(a, uint32(w)))
		x = al - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(l0)+388))
			y = am - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 25837860
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if an&4 == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+316))
		z = ao - 4
		ap = *(*int32)(unsafe.Add(a, uint32(z)))
		A = ap - 1
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		if A != 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(l0)+316))
			B = aq - 4
			if B == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 25837860
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if ar&4 == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+252))
		C = as - 4
		at = *(*int32)(unsafe.Add(a, uint32(C)))
		D = at - 1
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		if D != 0 {
		} else {
			au = *(*int32)(unsafe.Add(a, uint32(l0)+252))
			E = au - 4
			if E == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 25837860
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if av&4 == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		F = aw - 4
		ax = *(*int32)(unsafe.Add(a, uint32(F)))
		G = ax - 1
		*(*int32)(unsafe.Add(a, uint32(F))) = G
		if G != 0 {
		} else {
			ay = *(*int32)(unsafe.Add(a, uint32(l0)+188))
			H = ay - 4
			if H == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25837860
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if az&4 == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		I = aA - 4
		aB = *(*int32)(unsafe.Add(a, uint32(I)))
		J = aB - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			aC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			K = aC - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(d)))
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
		m.StepsLeft = b - 1
		m.T0[aE].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+52))
		L = 0
		if base.B2i32(f == L)|base.B2i32(f == 25542640) == L {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		N = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < N {
			g = 0
			O = N
			P = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
				h = *(*int32)(unsafe.Add(a, uint32(aF+g)))
				Q = 0
				if base.B2i32(h == Q)|base.B2i32(h == 25542640) == Q {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
					aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
					i = aG
				} else {
					i = O
				}
				R = P + 1
				if R < i {
					g = g + 4
					O = i
					P = R
					continue
				}
				break
				break
			}
		} else {
		}
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if aH == 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if S == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, S)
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
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, d, U, w, k, x, l, y, f, g, z, n, A, o, V int32
	var p, B, e, C, D, E, c, W, q, F, G, X, Y, H, Z, aa int32
	var ab, r, ac, ad, I, J, ae, K, af, ag, ah, s, ai, aj, L, N int32
	var ak, O, t, u, P, i, h, Q, R, v, S, al, am int32
	_, _, _, _, _, _, _, _, _ = X, Y, Z, ab, ae, af, ah, ak, am
	j = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < j {
		goto j
	}
	x = k >> 5
k:
	if x <= 0 {
		goto c
	}
	l = k
	y = w
	f = j
	g = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = d + 12
	n = 0
	A = base.I32_extend16_s(l)
	if A < n {
		goto m
	}
	o = A >> 5
n:
	if uint32(g) < uint32(o) {
		goto o
	}
	if f == 2 {
		goto p
	}
	r = 65535
q:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(r)
	I = r
	J = 1
r:
	m.StepsLeft = b - 1
	ae = Fn8749(m, l0, z, n, J)
	a = m.M
	b = m.StepsLeft
	t = I
	u = f
d:
	if uint32(t) < 65536 {
		goto s
	}
	P = 2
t:
	i = P
	h = u
b:
	Q = i + g
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if v < 0 {
		goto u
	}
	S = v >> 5
v:
	if Q < S {
		l = v
		y = R
		f = h
		g = Q
		goto l
	}
	if h == 0 {
		goto c
	}
	al = 39
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(al)
	m.StepsLeft = b - 1
	am = Fn8749(m, l0, d+12, 0, 1)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	x = w
	goto k
e:
	t = O
	u = 0
	goto d
f:
	m.StepsLeft = b - 1
	ak = Fn8749(m, l0, z, n, N)
	a = m.M
	b = m.StepsLeft
	O = L
	goto e
w:
	if 1114111 < uint32(c) {
		O = c
		goto e
	}
	ai = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ai)
	aj = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aj)
	L = c
	N = 2
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(s)
	L = s
	N = 1
	goto f
x:
	ag = 39
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ag)
	m.StepsLeft = b - 1
	ah = Fn8749(m, l0, d+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	if 65535 < uint32(c) {
		goto w
	}
	s = c
	goto g
y:
	K = 25886458
	m.StepsLeft = b - 1
	af = Fn8749(m, l0, K, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	i = 1
	h = f
	goto b
z:
	if 1114111 < uint32(c) {
		t = c
		u = f
		goto d
	}
	ac = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(ac)
	ad = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ad)
	I = c
	J = 2
	goto r
h:
	if f == 2 {
		goto x
	}
	if 65535 < uint32(c) {
		goto z
	}
	r = c
	goto q
m:
	o = y
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto A
	}
	p = V
B:
	B = p + g<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if e&63488 != 55296 {
		c = e
		goto a
	}
	if e&1024 == 0 {
		goto C
	}
	if g == 0 {
		c = e
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	if E&64512 != 55296 {
		c = e
		goto a
	}
	c = e + E<<10 - 56613888
a:
	switch c - 37 {
	case 0, 6, 8:
		goto i
	case 1, 3, 4, 5, 7:
		goto h
	case 2:
		goto y
	default:
	}
	if c == 164 {
		goto i
	}
	if c != 8240 {
		goto h
	}
i:
	if f == 0 {
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(c)
	H = 1
	m.StepsLeft = b - 1
	Z = Fn8749(m, l0, d+12, 0, H)
	a = m.M
	b = m.StepsLeft
	i = H
	h = f
	goto b
A:
	p = l1 + 6
	goto B
C:
	C = g + 1
	if o == C {
		c = e
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p+C<<1))))
	if D&64512 != 56320 {
		c = e
		goto a
	}
	c = e<<10 + D - 56613888
	goto a
D:
	W = 39
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(W)
	q = 1
	F = d + 12
	G = 0
	m.StepsLeft = b - 1
	X = Fn8749(m, l0, F, G, q)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(c)
	m.StepsLeft = b - 1
	Y = Fn8749(m, l0, F, G, q)
	a = m.M
	b = m.StepsLeft
	i = q
	h = 2
	goto b
p:
	aa = 39
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aa)
	m.StepsLeft = b - 1
	ab = Fn8749(m, l0, d+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	s = 65535
	goto g
s:
	P = 1
	goto t
u:
	S = R
	goto v
}
func Fn9953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, aB, aC, f, U, V, W, z, X, Y, A int64
	var e, Z, aa, aD, aE, ab, aF, g, aG, c, aH, ac, aI, B, ad, aJ int32
	var aK, ae, C, aL, aM, aN, af, ag, j, D, ah, E, aO, aP, aQ, F int32
	var aR, k, l, ai, aS, n, aj, ak, G, aT, o, p, al, q, H, h int32
	var aU, aV, d, aW, am, aX, I, an, aY, aZ, ao, J, a0, a1, a2, ap int32
	var aq, r, K, ar, L, a3, a4, a5, N, a6, s, t, as, a7, u, at int32
	var au, O, a8, v, w, av, x, aw, P, ax, a9, ba, ay, Q, y, i int32
	var az, aA, bb int32
	_, _, _, _, _, _, _, _ = aK, aL, aN, aT, aZ, a0, a2, a8
	R = base.I64_extend_i32_s(l1) - 1948320
	S = R * 33
	T = 12053
	aB = base.I64_div_u_s(S+3, T)
	aC = base.I64_div_u_s(-4-S, T)
	if 1948320 <= l1 {
		goto e
	}
	f = aC ^ -1
f:
	U = f + 1
	e = base.I32_wrap_i64(U)
	Z = e << 3
	aa = Z + 21
	if 0 <= aa {
		goto g
	}
	aE = base.I32_div_u_s(-22-Z, int32(33))
	ab = aE ^ -1
h:
	V = f*365 + base.I64_extend_i32_u(ab)
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if aF != 0 {
		goto i
	}
	W = 0
j:
	if W <= f {
		goto k
	}
	X = V
l:
	h = base.I32_wrap_i64(R - X)
	if h == 365 {
		goto m
	}
	if 215 < h {
		goto a
	}
	P = h
	ax = e
n:
	a9 = base.I32_div_s(P, int32(31))
	ay = P
	Q = ax
	y = a9
o:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Q
	az = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = y
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(az)
	aA = ay + i
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aA
	bb = int32(*(*int16)(unsafe.Add(a, uint32(y<<(uint(i)%32))+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA - bb
	m.StepsLeft = b
	return
e:
	f = aB
	goto f
g:
	aD = base.I32_div_u_s(aa, int32(33))
	ab = aD
	goto h
a:
	ba = base.I32_div_u_s(h-6, int32(30))
	ay = h
	Q = e
	y = ba
	goto o
i:
	W = 1502
	goto j
k:
	g = base.I32_wrap_i64(f)
	aG = m.G0
	c = aG - 160
	m.G0 = c
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if aH == 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, _consts[107]))
	m.G0 = c + 160
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if ag == 0 {
		goto r
	}
	E = ag
s:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	b = m.StepsLeft
	H = aQ
d:
	X = V - base.I64_extend_i32_u(base.B2i32(H != 0))
	goto l
t:
	if 1114111 < f {
		H = 0
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if g < aR {
		q = 0
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = k - 1
	ai = 2
	if base.B2i32(k == ai)|base.B2i32(k < ai) != 0 {
		q = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F+k<<2-8)))
	if aS <= g {
		q = l
		goto b
	}
	n = int32(uint32(l) >> 1)
	aj = 0
	ak = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	aT = base.B2i32(g < G)
	if g < G {
		goto v
	}
	o = n
w:
	if g < G {
		goto x
	}
	p = ak
y:
	al = int32(uint32(o+p) >> 1)
	if o != al {
		n = al
		aj = o
		ak = p
		goto u
	}
	q = p
b:
	H = q & 1
	goto d
p:
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(ac)
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(ac)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4785074604081152
	B = -156
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = c + 8
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(B)+uint32(_consts[108]))))
	m.StepsLeft = b - 1
	aK = Fn8669(m, ad, aJ)
	a = m.M
	b = m.StepsLeft
	ae = B + 2
	if ae != 0 {
		B = ae
		goto z
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	aM = Fn8705(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[109])) = 1363
	*(*int32)(unsafe.Add(a, _consts[107])) = aM
	*(*int32)(unsafe.Add(a, _consts[110])) = 5798
	m.StepsLeft = b - 1
	aN = Fn8674(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto q
A:
	m.StepsLeft = b - 1
	aL = Fn8671(m, C, ad)
	a = m.M
	b = m.StepsLeft
	goto B
r:
	j = af
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if D == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if ah == 0 {
		j = D + 4
		goto C
	}
	E = ah
	goto s
v:
	o = aj
	goto w
x:
	p = n
	goto y
m:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if aU != 0 {
		goto D
	}
	Y = 0
E:
	if U < Y {
		goto a
	}
	aV = m.G0
	d = aV - 160
	m.G0 = d
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if aW == 0 {
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, _consts[107]))
	m.G0 = d + 160
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq == 0 {
		goto H
	}
	L = aq
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, L, e)
	a = m.M
	b = m.StepsLeft
	aw = a5
J:
	if aw == 0 {
		goto a
	}
	P = 0
	ax = base.I32_wrap_i64(f) + 2
	goto n
D:
	Y = 1502
	goto E
K:
	if 1114110 < f {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e < a6 {
		x = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = s - 1
	as = 2
	if base.B2i32(s == as)|base.B2i32(s < as) != 0 {
		x = t
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(N+s<<2-8)))
	if a7 <= e {
		x = t
		goto c
	}
	u = int32(uint32(t) >> 1)
	at = 0
	au = t
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+u<<2)))
	a8 = base.B2i32(e < O)
	if e < O {
		goto M
	}
	v = u
N:
	if e < O {
		goto O
	}
	w = au
P:
	av = int32(uint32(v+w) >> 1)
	if v != av {
		u = av
		at = v
		au = w
		goto L
	}
	x = w
c:
	aw = x & 1
	goto J
F:
	am = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(am)
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(am)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4785074604081152
	I = -156
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = d + 8
	aY = int32(*(*int16)(unsafe.Add(a, uint32(I)+uint32(_consts[108]))))
	m.StepsLeft = b - 1
	aZ = Fn8669(m, an, aY)
	a = m.M
	b = m.StepsLeft
	ao = I + 2
	if ao != 0 {
		I = ao
		goto Q
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	a1 = Fn8705(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[109])) = 1363
	*(*int32)(unsafe.Add(a, _consts[107])) = a1
	*(*int32)(unsafe.Add(a, _consts[110])) = 5798
	m.StepsLeft = b - 1
	a2 = Fn8674(m, d+8)
	a = m.M
	b = m.StepsLeft
	goto G
R:
	m.StepsLeft = b - 1
	a0 = Fn8671(m, J, an)
	a = m.M
	b = m.StepsLeft
	goto S
H:
	r = ap
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if K == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if ar == 0 {
		r = K + 4
		goto T
	}
	L = ar
	goto I
M:
	v = at
	goto N
O:
	w = u
	goto P
}
func Fn10127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, e, aJ, aK, c, aL, k, aM, d, l, n, P, Q, aN, R, aO int32
	var aP, aQ, aR, aS, f, o, S, T, p, U, V, aT, q, W, aU, r int32
	var X, aV, Y, Z, aa, ab, ac, ad, ae, aW, s, aX, t, af, ag, ah int32
	var ai, aj, ak, aY, u, aZ, v, w, al, am, x, y, z, j, an, A int32
	var B, g, C, ao, ap, D, aq, ar, a0, E, as, a1, F, at, a2, au int32
	var a3, av, aw, a4, a5, a6, G, ax, a7, H, I, ay, az, a8, i, a9 int32
	var ba, bb, bc, bd, be, aA, J, bf, bg, bh, bi, h, K, aB, aC, L int32
	var aD, aE, bj, N, aF, bk, O, aG, bl, aH int32
	_, _ = a7, bc
	aI = m.G0
	e = aI - 48
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aK == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	m.StepsLeft = b - 1
	c = Fn9558(m, e+28, e+24, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aL {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25879776
	m.StepsLeft = b - 1
	d = Fn9504(m, e+4, k+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882852
	l = k + 32
	n = d + 12
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(P)
	Q = 2
	if P != 0 {
		l = l + Q
		n = n + Q
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	R = 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN-R)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ-R)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aP != aS {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != 0 {
		goto p
	}
	ac = -1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	if ad < 0 {
		s = ac
		goto d
	}
	ae = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if ae < 0 {
		s = ac
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[98])))
	s = aW + ae
d:
	aX = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[99])))
	t = aX
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 0 {
		goto r
	}
	ai = -1
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if aj < 0 {
		u = ai
		goto e
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if ak < 0 {
		u = ai
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[98])))
	u = aY + ak
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[99])))
	v = aZ
s:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(w == 0)|base.B2i32(w != al) != 0 {
		A = w
		B = al
		goto f
	}
	am = 1
	x = t + am
	y = v + am
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if j == 0 {
		A = j
		B = z
		goto f
	}
	an = 1
	if j == z {
		x = x + an
		y = y + an
		goto t
	}
	A = j
	B = z
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto u
	}
v:
	if A-B == 0 {
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a3 {
		goto g
	}
	if l1 != 0 {
		goto w
	}
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(a6)
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ax = G + 20
	if c != ax {
		goto x
	}
y:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(a8)
	m.StepsLeft = b - 1
	i = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
h:
	m.StepsLeft = b - 1
	Fn9309(m, i, c+12, l2)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if be <= 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	Fn10059(m, l0, l2)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25879776
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto C
	}
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879776
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		goto D
	}
E:
	goto c
D:
	o = *(*int32)(unsafe.Add(a, uint32(f)+52))
	S = 0
	if base.B2i32(o == S)|base.B2i32(o == 25542640) == S {
		goto F
	}
G:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < T {
		goto H
	}
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aV == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
i:
	if f != 25542640 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	p = 0
	U = T
	V = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aT+p)))
	W = 0
	if base.B2i32(q == W)|base.B2i32(q == 25542640) == W {
		goto M
	}
	r = U
N:
	X = V + 1
	if X < r {
		p = p + 4
		U = r
		V = X
		goto L
	}
	goto I
M:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aU
	goto N
J:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto K
p:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aa != 0 {
		goto O
	}
	ab = 8637602
P:
	t = ab
	goto q
O:
	ab = aa
	goto P
r:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if ag != 0 {
		goto Q
	}
	ah = 8637602
R:
	v = ah
	goto s
Q:
	ah = ag
	goto R
u:
	C = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ao = 0
	if base.B2i32(C == ao)|base.B2i32(C == 25542640) == ao {
		goto S
	}
T:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < ap {
		goto U
	}
V:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if a2 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if au == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
j:
	if g != 25542640 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto v
S:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	D = 0
	aq = ap
	ar = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(a0+D)))
	as = 0
	if base.B2i32(E == as)|base.B2i32(E == 25542640) == as {
		goto Z
	}
	F = aq
aa:
	at = ar + 1
	if at < F {
		D = D + 4
		aq = F
		ar = at
		goto Y
	}
	goto V
Z:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = a1
	goto aa
W:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto X
w:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(av)
	if av == 0 {
		goto k
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(aw)
	if aw == 0 {
		goto k
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+102)) = uint16(a4)
k:
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(a5)
	goto g
x:
	m.StepsLeft = b - 1
	a7 = Fn9504(m, ax, c)
	a = m.M
	b = m.StepsLeft
	H = c + 12
	I = G + 32
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ay)
	az = 2
	if ay != 0 {
		H = H + az
		I = I + az
		goto ab
	}
	goto y
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+156))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn9313(m, i, bb)
	a = m.M
	b = m.StepsLeft
	goto h
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = *(*int32)(unsafe.Add(a, uint32(aA)+744))
	if J != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(aA)+744)) = i
	goto B
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	goto ad
C:
	K = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aB = 0
	if base.B2i32(K == aB)|base.B2i32(K == 25542640) == aB {
		goto ae
	}
af:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < aC {
		goto ag
	}
ah:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bl == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aH == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
l:
	if h != 25542640 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto a
ae:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	L = 0
	aD = aC
	aE = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(bj+L)))
	aF = 0
	if base.B2i32(N == aF)|base.B2i32(N == 25542640) == aF {
		goto al
	}
	O = aD
am:
	aG = aE + 1
	if aG < O {
		L = L + 4
		aD = O
		aE = aG
		goto ak
	}
	goto ah
al:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = bk
	goto am
ai:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aj
}
func Fn10312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N int64
	var O, P, i, Q, j, R, k, c, l, n, o, S, T, U, V, W int32
	var X, p, Y, q, Z, r, d, s, t, u, aa, ab, ac, ad, v, w int32
	var ae, x, y, z, af, A, B, C, ag, D, e, f, E, g, h, ah int32
	var F, ai, G, aj, H, ak, I, J, al int32
	K = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = K
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		i = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		j = Q - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			k = R - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	l = base.I32_extend16_s(c)
	if c&2 != 0 {
		if l0 == l1 {
		} else {
			n = l >> 5 << 1
			if n == 0 {
			} else {
				o = 18
				base.MemoryCopy(m, l0+o, l1+o, n)
			}
		}
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
		T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
		if l < 0 {
			U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
		} else {
		}
		V = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(V)
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		p = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(p)))
		q = Y - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			r = Z - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+80)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(d)
	s = base.I32_extend16_s(d)
	if d&2 != 0 {
		if l0 == l1 {
		} else {
			t = s >> 5 << 1
			if t == 0 {
			} else {
				u = 82
				base.MemoryCopy(m, l0+u, l1+u, t)
			}
		}
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ab
		if s < 0 {
			ac = *(*int32)(unsafe.Add(a, uint32(l1)+84))
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
		} else {
		}
		ad = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+80)) = uint16(ad)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = N
	v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if v == 0 {
	} else {
		m.StepsLeft = b - 1
		w = Fn8674(m, v)
		a = m.M
		b = m.StepsLeft
		if w == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		}
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ae
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if y == x {
	} else {
		m.StepsLeft = b - 1
		z = Fn8674(m, y)
		a = m.M
		b = m.StepsLeft
		if z == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, z)
			a = m.M
			b = m.StepsLeft
		}
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = af
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if B == A {
	} else {
		m.StepsLeft = b - 1
		C = Fn8674(m, B)
		a = m.M
		b = m.StepsLeft
		if C == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
		}
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ag
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if e == D {
	} else {
		f = e - 4
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if E != 0 {
			g = E << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = g + e
				*(*int32)(unsafe.Add(a, uint32(h+-64))) = 25837860
				ah = int32(*(*uint8)(unsafe.Add(a, uint32(h-60))))
				if ah&4 == 0 {
				} else {
					F = h - 48
					ai = *(*int32)(unsafe.Add(a, uint32(F)))
					G = ai - 4
					aj = *(*int32)(unsafe.Add(a, uint32(G)))
					H = aj - 1
					*(*int32)(unsafe.Add(a, uint32(G))) = H
					if H != 0 {
					} else {
						ak = *(*int32)(unsafe.Add(a, uint32(F)))
						I = ak - 4
						if I == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, I)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				J = g + -64
				if J != 0 {
					g = J
					continue
				}
				break
				break
			}
		} else {
		}
		if f == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	m.StepsLeft = b
	return l0
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aS, d, aT, e, aU, f, w, aV, x, aW, y, I, z, A, J int32
	var aX, K, L, N, O, P, Q, R, g, h, S, aY, T, aZ, U, a0 int32
	var V, a1, s, a2, a3, a4, a5, W, X, Y, a6, a7, a8, Z, a9, aa int32
	var ba, ab, bb, bc, ac, c, i, j, ad, q, ae, af, bd, ag, be, B int32
	var bf, ah, ai, aj, bg, ak, o, C, t, bh, k, D, bi, E, bj, F int32
	var al, G, H, am, bk, an, ao, ap, aq, ar, as, at, l, n, au, bl int32
	var av, bm, aw, bn, ax, bo, u, bp, bq, br, bs, ay, az, aA, bt, bu int32
	var bv, aB, bw, aC, bx, aD, by, bz, aE, bA, aF, bB, aG, aH, bC, aI int32
	var bD, aJ, bE, aK, bF, bG, bH, aL, bI, aM, bJ, aN, aO, bK, p, bL int32
	var bM, aP, bN, aQ, bO, aR, r int32
	_ = bA
	v = 0
	aS = m.G0
	d = aS - 128
	m.G0 = d
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < aT {
		r = v
		goto a
	}
	e = d - -64
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if l1 != 0 {
		goto j
	}
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	ac = Fn8593(m, bc, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	m.StepsLeft = b - 1
	c = Fn1061(m, 644)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	p = v
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bL&4 == 0 {
		r = p
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = bM - 4
	bN = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		r = p
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = bO - 4
	if aR == 25542640 {
		r = p
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	r = p
a:
	m.G0 = d + 128
	m.StepsLeft = b
	return r
j:
	m.StepsLeft = b - 1
	f = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	w = 0
	m.StepsLeft = b - 1
	aV = Fn8754(m, e, f, f, w, w, w)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aV != 0 {
		goto l
	}
	if x&4 == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = a8 - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = ba - 4
	if ab == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
c:
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto b
l:
	if 0 < f {
		goto m
	}
	Y = x
n:
	a6 = Y&31 | f<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a6)
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	a7 = X | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a7)
	goto b
m:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x&2 != 0 {
		goto p
	}
	y = aW
q:
	I = f & 7
	if I == 0 {
		goto r
	}
	z = l1
	A = y
	J = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aX)
	K = A + 2
	L = 1
	N = z + L
	O = J - L
	if O != 0 {
		z = N
		A = K
		J = O
		goto s
	}
	P = N
	Q = K
	R = f & -8
t:
	if 8 <= uint32(f) {
		goto u
	}
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(f) {
		goto o
	}
	Y = X
	goto n
p:
	y = e + 6
	goto q
r:
	P = l1
	Q = y
	R = f
	goto t
u:
	g = P
	h = Q
	S = R + 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aY)
	T = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+T))) = uint16(aZ)
	U = 4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+T))))
	*(*uint16)(unsafe.Add(a, uint32(h+U))) = uint16(a0)
	V = 6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+V))) = uint16(a1)
	s = 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+U))))
	*(*uint16)(unsafe.Add(a, uint32(h+s))) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+V))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(a5)
	W = S - s
	if s < W {
		g = g + s
		h = h + 16
		S = W
		goto w
	}
	goto v
x:
	ak = 0
	o = c + 16
	C = 25902496
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(C)))
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if t != 0 {
		goto z
	}
d:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	aE = Fn8593(m, bz, d)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto A
	}
	aF = o - 8
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bB&4 == 0 {
		goto e
	}
	aG = 4
	aH = o + aG
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bC - aG
	bD = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bD - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	aK = bE - 4
	if aK == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
e:
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bG&4 == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bI - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = bJ - 4
	if aN == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
f:
	aO = ak + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO < bK {
		ak = aO
		o = o - -64
		C = C + 4
		goto y
	}
	p = ad
	goto h
k:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+456)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+392)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	ad = c + 4
	if ac != 0 {
		goto x
	}
	q = c + 16
	ae = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = q - 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bd&4 == 0 {
		goto i
	}
	ag = 4
	be = *(*int32)(unsafe.Add(a, uint32(q+ag)))
	B = be - ag
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = bf - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	if ah != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
i:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	aj = ae + ai
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj < bg {
		q = q - -64
		ae = aj
		goto C
	}
	p = ad
	goto h
z:
	m.StepsLeft = b - 1
	k = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	D = 0
	m.StepsLeft = b - 1
	bi = Fn8754(m, d, k, k, D, D, D)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bi != 0 {
		goto D
	}
	if E&4 == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = bv - 4
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bw - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = bx - 4
	if aD == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
g:
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
D:
	if 0 < k {
		goto E
	}
	aA = E
F:
	bt = aA&31 | k<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bt)
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	bu = az | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bu)
	goto d
E:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E&2 != 0 {
		goto H
	}
	F = bj
I:
	al = k & 7
	if al == 0 {
		goto J
	}
	G = t
	H = F
	am = al
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bk)
	an = H + 2
	ao = 1
	ap = G + ao
	aq = am - ao
	if aq != 0 {
		G = ap
		H = an
		am = aq
		goto K
	}
	ar = ap
	as = an
	at = k & -8
L:
	if 8 <= uint32(k) {
		goto M
	}
N:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(k) {
		goto G
	}
	aA = az
	goto F
H:
	F = d + 6
	goto I
J:
	ar = t
	as = F
	at = k
	goto L
M:
	l = ar
	n = as
	au = at + 8
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bl)
	av = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+av))) = uint16(bm)
	aw = 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+av))))
	*(*uint16)(unsafe.Add(a, uint32(n+aw))) = uint16(bn)
	ax = 6
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+ax))) = uint16(bo)
	u = 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l+aw))))
	*(*uint16)(unsafe.Add(a, uint32(n+u))) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+ax))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(bs)
	ay = au - u
	if u < ay {
		l = l + u
		n = n + 16
		au = ay
		goto O
	}
	goto N
A:
	m.StepsLeft = b - 1
	bA = Fn8750(m, o-12, aE, 1)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b2, b, F, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, at, ce int32
	var G, n, au, q, cf, av, cg, aw, r, ax, s, ch, ci, ay, cj, az int32
	var aA, H, aB, aC, I, J, K, L, ck, aD, aE, N, e, f, O, P int32
	var cl, cm, aF, Q, t, u, aG, aH, aI, R, aJ, aK, aL, j, aM, aN int32
	var cn, aO, aP, aQ, aR, aS, aT, d, S, co, aU, v, aV, cp, cq, aW int32
	var aX, aY, cr, aZ, a0, cs, a1, w, a2, a3, T, a4, a5, a6, a7, ct int32
	var k, a8, a9, cu, ba, cv, U, V, cw, W, bb, cx, bc, cy, bd, cz int32
	var X, be, bf, bg, cA, bh, cB, Y, Z, cC, aa, bi, cD, bj, cE, bk int32
	var cF, x, g, bl, bm, cG, bn, cH, ab, ac, cI, ad, bo, cJ, bp, cK int32
	var bq, cL, y, br, bs, cM, bt, cN, ae, af, cO, ag, bu, cP, bv, cQ int32
	var bw, cR, ah, bx, z, by, cS, ai, h, bz, bA, bB, bC, l, aj, cT int32
	var ak, al, cU, bD, bE, bF, am, an, bG, bH, bI, bJ, bK, o, bL, cV int32
	var A, ao, cW, cX, B, bM, bN, cY, bO, cZ, ap, aq, c0, ar, bP, c1 int32
	var bQ, c2, bR, c3, as, bS, C, D, c4, c5, bT, c6, bU, c7, bV, E int32
	var c8, c9, bW, da, bX, db, bY, p, dc, dd, bZ, de, b0, df, b1, i int32
	_, _, _, _ = cd, cf, ct, cX
	b2 = m.G0
	b = b2 - 160
	m.G0 = b
	F = 3
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b3 {
		i = F
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	m.StepsLeft = c - 1
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	c = m.StepsLeft
	if b6 != 3 {
		i = F
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	m.StepsLeft = c - 1
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+156, l3)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ca {
		i = F
		goto a
	}
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 25837860
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	cd = Fn8749(m, b+92, b9, 0, cc)
	a = m.M
	c = m.StepsLeft
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if at&1 != 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+100))
	G = base.I32_extend16_s(at)
	if G < 0 {
		goto o
	}
	n = G >> 5
p:
	au = n & (n >> 31)
	q = n - au
	cf = base.B2i32(q < 17)
	if q < 17 {
		goto d
	}
	av = b + 98
	cg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G&2 != 0 {
		goto q
	}
	aw = cg
r:
	r = au<<1 + aw
	if r != 25902304 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25902304
	if n < 18 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	aA = base.I32_extend16_s(az)
	if aA < 0 {
		goto u
	}
	H = aA >> 5
v:
	if H < 18 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = az & 2
	if aC != 0 {
		goto w
	}
	I = aB
x:
	if aC != 0 {
		goto y
	}
	J = aB + 34
z:
	K = J - I
	L = J
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ck != 47 {
		goto B
	}
	N = K >> 1
	if N < 18 {
		goto b
	}
	e = b + 28
	f = b + 92
	O = 17
	P = N - O
	cl = m.G0
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Q = base.I32_extend16_s(aF)
	if Q < 0 {
		goto C
	}
	t = Q >> 5
D:
	if O < t {
		goto E
	}
	u = t
F:
	if aF&17 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	aM = b + 32
	aN = f + u<<1 + 6
I:
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cn)
	aO = 0
	aQ = aO
	aR = aO
	aS = aN
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(cl-16)+12)) = aS
	aT = 0
	d = l0 + 376
	S = N + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+96)))
	if aU < aT {
		goto K
	}
	v = aU >> 5
L:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aV&1 != 0 {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = base.I32_extend16_s(aV)
	if aW < 0 {
		goto N
	}
	aX = aW >> 5
O:
	aY = aX
P:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aZ&2 != 0 {
		goto Q
	}
	a0 = cr
R:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = base.I32_extend16_s(aZ)
	if a1 < 0 {
		goto S
	}
	w = a1 >> 5
T:
	if S < w {
		goto U
	}
	a2 = w
V:
	a3 = 0
	if a3 <= S {
		goto W
	}
	T = a3
X:
	a4 = w - T
	if v < a4 {
		goto Y
	}
	a5 = a4
Z:
	a6 = 0
	if a6 <= v {
		goto aa
	}
	a7 = a6
ab:
	m.StepsLeft = c - 1
	ct = Fn8759(m, d, 0, aY, a0, T, a7)
	a = m.M
	c = m.StepsLeft
	k = l0 + 244
	a8 = 0
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if a9&1 != 0 {
		goto ac
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ba&1 != 0 {
		X = a8
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = base.I32_extend16_s(a9)
	if U < 0 {
		goto ad
	}
	V = U >> 5
ae:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = base.I32_extend16_s(ba)
	if W < 0 {
		goto af
	}
	bb = W >> 5
ag:
	if V != bb {
		X = a8
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U&2 != 0 {
		goto ah
	}
	bc = cx
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W&2 != 0 {
		goto aj
	}
	bd = cy
ak:
	m.StepsLeft = c - 1
	cz = Fn1011(m, bc, bd, V<<1)
	a = m.M
	c = m.StepsLeft
	X = base.B2i32(cz == 0)
k:
	be = X
al:
	if be != 0 {
		goto am
	}
an:
	g = b + 28
	bl = 0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bm&1 != 0 {
		goto ao
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bn&1 != 0 {
		y = bl
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = base.I32_extend16_s(bm)
	if ab < 0 {
		goto ap
	}
	ac = ab >> 5
aq:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = base.I32_extend16_s(bn)
	if ad < 0 {
		goto ar
	}
	bo = ad >> 5
as:
	if ac != bo {
		y = bl
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ab&2 != 0 {
		goto at
	}
	bp = cJ
au:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad&2 != 0 {
		goto av
	}
	bq = cK
aw:
	m.StepsLeft = c - 1
	cL = Fn1011(m, bp, bq, ac<<1)
	a = m.M
	c = m.StepsLeft
	y = base.B2i32(cL == 0)
e:
	if base.B2i32(y == 0) == 0 {
		goto f
	}
	br = 0
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bs&1 != 0 {
		goto ax
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bt&1 != 0 {
		ah = br
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = base.I32_extend16_s(bs)
	if ae < 0 {
		goto ay
	}
	af = ae >> 5
az:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = base.I32_extend16_s(bt)
	if ag < 0 {
		goto aA
	}
	bu = ag >> 5
aB:
	if af != bu {
		ah = br
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae&2 != 0 {
		goto aC
	}
	bv = cP
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag&2 != 0 {
		goto aE
	}
	bw = cQ
aF:
	m.StepsLeft = c - 1
	cR = Fn1011(m, bv, bw, af<<1)
	a = m.M
	c = m.StepsLeft
	ah = base.B2i32(cR == 0)
l:
	bx = ah
aG:
	if bx == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25901536
	z = 9
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if by&1 != 0 {
		o = 255
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = base.I32_extend16_s(by)
	if ai < 0 {
		goto aH
	}
	h = ai >> 5
aI:
	bz = h & (h >> 31)
	bA = h - bz
	if h < bA {
		goto aJ
	}
	bB = bA
aK:
	bC = 0
	if bC <= h {
		goto aL
	}
	l = bC
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aj == 0 {
		goto aN
	}
	cT = base.B2i32(l < z)
	ak = base.B2i32(z < l) - cT
	if l < z {
		goto aO
	}
	al = z
aP:
	if al <= 0 {
		o = ak
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ai&2 != 0 {
		goto aQ
	}
	bD = cU
aR:
	bE = bz<<1 + bD
	if bE == aj {
		o = ak
		goto c
	}
	bF = al + 1
	am = bE
	an = aj
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bG == bH {
		goto aT
	}
	o = int32(uint32(bG-bH)>>15) | 1
c:
	bL = base.I32_extend8_s(o)
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	if bL == 0 {
		goto aV
	}
	A = l0 + 308
	ao = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if cW&ao != 0 {
		goto aW
	}
	B = b + 28
	bM = 0
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if bN&1 != 0 {
		goto aX
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if bO&1 != 0 {
		as = bM
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = base.I32_extend16_s(bN)
	if ap < 0 {
		goto aY
	}
	aq = ap >> 5
aZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = base.I32_extend16_s(bO)
	if ar < 0 {
		goto a0
	}
	bP = ar >> 5
a1:
	if aq != bP {
		as = bM
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if ap&2 != 0 {
		goto a2
	}
	bQ = c1
a3:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ar&2 != 0 {
		goto a4
	}
	bR = c2
a5:
	m.StepsLeft = c - 1
	c3 = Fn1011(m, bQ, bR, aq<<1)
	a = m.M
	c = m.StepsLeft
	as = base.B2i32(c3 == 0)
m:
	bS = as
a6:
	if bS == 0 {
		goto f
	}
	C = ao
g:
	D = b + 28
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if c4&4 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bT = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bV = c7 - 4
	if bV == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bV)
	a = m.M
	c = m.StepsLeft
h:
	p = C
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 25837860
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if dc&4 == 0 {
		i = p
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = dd - 4
	de = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = de - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		i = p
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = df - 4
	if b1 == 25542640 {
		i = p
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, b1)
	a = m.M
	c = m.StepsLeft
	i = p
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	p = 3
	goto a7
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25902304
	goto b
o:
	n = ce
	goto p
q:
	aw = av
	goto r
s:
	if q < 17 {
		goto a8
	}
	ax = 17
a9:
	s = 0
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(s+r))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))))
	if ch != ci {
		goto d
	}
	ay = s + 2
	if uint32(r+ay) < uint32(r+ax<<1) {
		s = ay
		goto ba
	}
	goto t
a8:
	ax = q
	goto a9
u:
	H = cj
	goto v
w:
	I = av
	goto x
y:
	J = b + 132
	goto z
B:
	aD = 2
	aE = L + aD
	if aE != I+H<<1 {
		K = K + aD
		L = aE
		goto A
	}
	goto b
C:
	t = cm
	goto D
E:
	u = O
	goto F
bb:
	if uint32(j) <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aP = 65512
bd:
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(aP)
	aQ = j
	aR = R
	aS = R
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	aI = b + 32
	R = aH + u<<1
	aJ = t - u
	if P < aJ {
		goto be
	}
	aK = aJ
bf:
	aL = 0
	if aL <= P {
		goto bg
	}
	j = aL
bh:
	if 0 <= j {
		goto bb
	}
	aM = aI
	aN = R
	goto I
G:
	if Q&2 != 0 {
		goto bi
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aG != 0 {
		aH = aG
		goto n
	}
	goto H
bi:
	aH = b + 98
	goto n
be:
	aK = P
	goto bf
bg:
	j = aK
	goto bh
bc:
	aP = j<<5 | 8
	goto bd
K:
	v = co
	goto L
M:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cp)
	aY = 0
	goto P
N:
	aX = cq
	goto O
Q:
	a0 = b + 98
	goto R
S:
	w = cs
	goto T
U:
	a2 = S
	goto V
W:
	T = a2
	goto X
Y:
	a5 = v
	goto Z
aa:
	a7 = a5
	goto ab
f:
	E = b + 28
	*(*int32)(unsafe.Add(a, uint32(E))) = 25837860
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if c8&4 == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bW = c9 - 4
	da = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = da - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bY = db - 4
	if bY == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, bY)
	a = m.M
	c = m.StepsLeft
i:
	goto b
ac:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	be = cu & 1
	goto al
ad:
	V = cv
	goto ae
af:
	bb = cw
	goto ag
ah:
	bc = l0 + 250
	goto ai
aj:
	bd = b + 34
	goto ak
am:
	bf = 0
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bg&1 != 0 {
		goto bj
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bh&1 != 0 {
		x = bf
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.I32_extend16_s(bg)
	if Y < 0 {
		goto bk
	}
	Z = Y >> 5
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = base.I32_extend16_s(bh)
	if aa < 0 {
		goto bm
	}
	bi = aa >> 5
bn:
	if Z != bi {
		x = bf
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Y&2 != 0 {
		goto bo
	}
	bj = cD
bp:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa&2 != 0 {
		goto bq
	}
	bk = cE
br:
	m.StepsLeft = c - 1
	cF = Fn1011(m, bj, bk, Z<<1)
	a = m.M
	c = m.StepsLeft
	x = base.B2i32(cF == 0)
j:
	if x == 0 {
		C = aT
		goto g
	}
	goto an
bj:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = cA & 1
	goto j
bk:
	Z = cB
	goto bl
bm:
	bi = cC
	goto bn
bo:
	bj = l1 + 6
	goto bp
bq:
	bk = l0 + 382
	goto br
ao:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	y = cG & 1
	goto e
ap:
	ac = cH
	goto aq
ar:
	bo = cI
	goto as
at:
	bp = l0 + 250
	goto au
av:
	bq = b + 34
	goto aw
ax:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bx = cM & 1
	goto aG
ay:
	af = cN
	goto az
aA:
	bu = cO
	goto aB
aC:
	bv = l1 + 6
	goto aD
aE:
	bw = l0 + 382
	goto aF
aH:
	h = cS
	goto aI
aJ:
	bB = h
	goto aK
aL:
	l = bB
	goto aM
aN:
	bL = base.I32_extend8_s(base.B2i32(l != 0))
	goto aU
aO:
	al = l
	goto aP
aQ:
	bD = b + 34
	goto aR
aT:
	bI = 2
	bJ = 1
	bK = bF - bJ
	if bJ < bK {
		bF = bK
		am = am + bI
		an = an + bI
		goto aS
	}
	o = ak
	goto c
aV:
	C = 2
	goto g
aW:
	m.StepsLeft = c - 1
	cX = Fn8750(m, A, b+28, 0)
	a = m.M
	c = m.StepsLeft
	C = ao
	goto g
aX:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bS = cY & 1
	goto a6
aY:
	aq = cZ
	goto aZ
a0:
	bP = c0
	goto a1
a2:
	bQ = l0 + 314
	goto a3
a4:
	bR = b + 34
	goto a5
}
func Fn10615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, e, f, O, P, g, Q, R, h, S, T, s, U, c, i, t int32
	var j, u, V, W, v, X, Y, Z, k, aa, ab, ac, w, d, ad, x int32
	var ae, y, af, z, ag, l, ah, ai, A, B, aj, n, ak, al, C, D int32
	var am, o, an, ao, E, F, ap, p, aq, ar, G, H, as, q, at, au int32
	var I, J, av, r, aw, ax, K, L, ay, az int32
	var aA, aB, aC, aD, aE int64
	_, _, _, _, _, _, _, _, _, _ = ad, ae, af, ag, aj, am, ap, as, av, ay
	N = m.G0
	e = N - 16
	m.G0 = e
	if l0 != l1 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if f != 0 {
			O = *(*int32)(unsafe.Add(a, uint32(f)))
			P = *(*int32)(unsafe.Add(a, uint32(O)+4))
			m.StepsLeft = b - 1
			m.T0[P].(func(*base.Module, int32))(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		if g != 0 {
			Q = *(*int32)(unsafe.Add(a, uint32(g)))
			R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
			m.StepsLeft = b - 1
			m.T0[R].(func(*base.Module, int32))(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
		h = *(*int32)(unsafe.Add(a, uint32(l0)+836))
		if h != 0 {
			S = *(*int32)(unsafe.Add(a, uint32(h)))
			T = *(*int32)(unsafe.Add(a, uint32(S)+4))
			m.StepsLeft = b - 1
			m.T0[T].(func(*base.Module, int32))(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+836)) = 0
		s = 80
		U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		if U != 2 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			if c == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+8))
				t = 0
				if base.B2i32(i == t)|base.B2i32(i == 25542640) == t {
					m.StepsLeft = b - 1
					Fn1062(m, i)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = 0
				if base.B2i32(j == u)|base.B2i32(j == 25542640) == u {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if c == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(V)
		m.StepsLeft = b - 1
		Fn8478(m, l0+s, l1+s)
		a = m.M
		b = m.StepsLeft
		W = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = W
		v = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		X = *(*int32)(unsafe.Add(a, uint32(v)))
		Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
		m.StepsLeft = b - 1
		Z = m.T0[Y].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Z
		k = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		if k != 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(k)))
			ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
			m.StepsLeft = b - 1
			ac = m.T0[ab].(func(*base.Module, int32) int32)(m, k)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ac
		} else {
		}
		w = 124
		d = 0
		m.StepsLeft = b - 1
		ad = Fn8750(m, l0+w, l1+w, d)
		a = m.M
		b = m.StepsLeft
		x = 680
		m.StepsLeft = b - 1
		ae = Fn8750(m, l0+x, l1+x, d)
		a = m.M
		b = m.StepsLeft
		y = 744
		m.StepsLeft = b - 1
		af = Fn8750(m, l0+y, l1+y, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		z = 188
		m.StepsLeft = b - 1
		ag = Fn8750(m, l0+z, l1+z, d)
		a = m.M
		b = m.StepsLeft
		l = *(*int32)(unsafe.Add(a, uint32(l0)+808))
		if l != 0 {
			ah = *(*int32)(unsafe.Add(a, uint32(l)))
			ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
			m.StepsLeft = b - 1
			m.T0[ai].(func(*base.Module, int32))(m, l)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+808)) = A
		B = 252
		m.StepsLeft = b - 1
		aj = Fn8750(m, l0+B, l1+B, A)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(l0)+812))
		if n != 0 {
			ak = *(*int32)(unsafe.Add(a, uint32(n)))
			al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
			m.StepsLeft = b - 1
			m.T0[al].(func(*base.Module, int32))(m, n)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		C = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+812)) = C
		D = 316
		m.StepsLeft = b - 1
		am = Fn8750(m, l0+D, l1+D, C)
		a = m.M
		b = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(l0)+816))
		if o != 0 {
			an = *(*int32)(unsafe.Add(a, uint32(o)))
			ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
			m.StepsLeft = b - 1
			m.T0[ao].(func(*base.Module, int32))(m, o)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		E = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+816)) = E
		F = 380
		m.StepsLeft = b - 1
		ap = Fn8750(m, l0+F, l1+F, E)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(l0)+820))
		if p != 0 {
			aq = *(*int32)(unsafe.Add(a, uint32(p)))
			ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
			m.StepsLeft = b - 1
			m.T0[ar].(func(*base.Module, int32))(m, p)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		G = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+820)) = G
		H = 444
		m.StepsLeft = b - 1
		as = Fn8750(m, l0+H, l1+H, G)
		a = m.M
		b = m.StepsLeft
		q = *(*int32)(unsafe.Add(a, uint32(l0)+824))
		if q != 0 {
			at = *(*int32)(unsafe.Add(a, uint32(q)))
			au = *(*int32)(unsafe.Add(a, uint32(at)+4))
			m.StepsLeft = b - 1
			m.T0[au].(func(*base.Module, int32))(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		I = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+824)) = I
		J = 508
		m.StepsLeft = b - 1
		av = Fn8750(m, l0+J, l1+J, I)
		a = m.M
		b = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(l0)+828))
		if r != 0 {
			aw = *(*int32)(unsafe.Add(a, uint32(r)))
			ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
			m.StepsLeft = b - 1
			m.T0[ax].(func(*base.Module, int32))(m, r)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		K = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+828)) = K
		m.StepsLeft = b - 1
		Fn10613(m, l0, e+12)
		a = m.M
		b = m.StepsLeft
		L = 612
		m.StepsLeft = b - 1
		ay = Fn8750(m, l0+L, l1+L, K)
		a = m.M
		b = m.StepsLeft
		aA = *(*int64)(unsafe.Add(a, uint32(l1)+604))
		*(*int64)(unsafe.Add(a, uint32(l0)+604)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(l1)+596))
		*(*int64)(unsafe.Add(a, uint32(l0)+596)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(l1)+588))
		*(*int64)(unsafe.Add(a, uint32(l0)+588)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(l1)+580))
		*(*int64)(unsafe.Add(a, uint32(l0)+580)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(l1)+572))
		*(*int64)(unsafe.Add(a, uint32(l0)+572)) = aE
		az = *(*int32)(unsafe.Add(a, uint32(l1)+676))
		*(*int32)(unsafe.Add(a, uint32(l0)+676)) = az
	} else {
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn10889(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d8, c, bp, bq, d9, ea, eb, br, bs, U, ay, ec, ed, ee, az, bt int32
	var g, bu, bv, aA, ef, aB, bw, bx, aC, by, bz, bA, bB, bC, eg, aD int32
	var eh, bD, bE, bF, bG, ei, D, ej, ek, V, s, aE, aF, aG, bH, bI int32
	var el, em, bJ, en, bK, bL, eo, ep, bM, E, W, bN, eq, bO, er, bP int32
	var bQ, bR, bS, es, et, X, eu, aH, Y, bT, bU, bV, bW, ev, ew, ex int32
	var ey, bX, aI, ez, bY, F, t, h, aJ, i, eA, aK, eB, bZ, b0, b1 int32
	var aL, eC, G, b2, b3, H, aM, aN, b4, aO, b5, eD, eE, b6, Z, aP int32
	var aa, b7, b8, aQ, b9, ab, aR, aS, ca, cb, aT, cc, eF, ac, aU, cd int32
	var aV, ce, cf, ad, ae, cg, ch, ci, eG, cj, ck, aW, cl, af, eH, cm int32
	var eI, cn, co, eJ, cp, eK, cq, cr, ag, cs, eL, ah, ct, eM, cu, cv int32
	var eN, cw, eO, ai, cx, eP, eQ, eR, k, eS, eT, cy, cz, eU, I, cA int32
	var cB, cC, eV, eW, cD, eX, eY, cE, eZ, aX, aj, e0, w, e1, cF, e2 int32
	var aY, e3, e4, e5, aZ, e6, e7, e8, e9, cG, cH, fa, fb, a0, fc, fd int32
	var fe, cI, J, ff, fg, cJ, fh, fi, cK, fj, cL, fk, fl, fm, fn, cM int32
	var cN, ak, a1, a2, cO, fo, al, a3, cP, cQ, x, cR, a4, cS, a5, K int32
	var fp, fq, fr, L int32
	var cT, cU, fs, am, N, cV, ft, an, cW, cX, cY, a6, cZ, c0, a7, ao int64
	var c1, a8, a9, c2, c3, c4, n, y, d, ba, c5, c6, u, c7, c8, c9 int64
	var da, db, bb, bc, dc, z, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var ap, bd, dn, do, dp, dq, be, dr, ds, dt, du, bf, aq, bg, dv, O int64
	var j, dw, P, dx, ar, dy, bh, dz, as, o, e, dA, at, Q, au, av int64
	var R, dB, l, dC, A, v, dD, f, dE, aw, bi, bj, bk, dF, dG, dH int64
	var p, dI, fu, fv, bl, bm, dJ, dK, dL, dM, dN, dO, B, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, S, C, dX, bn, bo, dY, dZ, d0, q, r, d1 int64
	var d2, ax, T, d3, d4, d5, fw int64
	var d6, d7 float64
	_, _ = ef, en
	d8 = m.G0
	c = d8 - 192
	m.G0 = c
	cT = base.I64_reinterpret_f64(l1)
	cU = 9218868437227405312
	if cT&cU == cU {
		goto u
	}
	if uint32(l2-121) < 4294967174 {
		goto v
	}
	if l2 == -1 {
		goto w
	}
	bY = 1
	F = l2 + bY
	if base.F64_ne(l1, float64(0)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 1
	eT = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(eT)
	I = bY
h:
	if l2 < I {
		goto i
	}
	cA = F - I
	if cA == 0 {
		goto i
	}
	cB = 48
	base.MemoryFill(m, c+cB+I, cB, cA)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
e:
	if 0 <= cT {
		goto j
	}
	if base.F64_eq(l1, float64(0)) != 0 {
		goto y
	}
z:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cD + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l3)))
	eY = 45
	*(*uint8)(unsafe.Add(a, uint32(cD+eX))) = uint8(eY)
j:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aX = 1
	aj = eZ - aX
	e0 = m.G0
	w = e0 - 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+48))))
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cF + aX
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cF+e2))) = uint8(e1)
	if cE == aX {
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cG + cH
	fa = *(*int32)(unsafe.Add(a, uint32(l3)))
	fb = 46
	*(*uint8)(unsafe.Add(a, uint32(cG+fa))) = uint8(fb)
	a0 = cE - cH
	if a0 != 0 {
		goto B
	}
C:
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cI = fe + a0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cI
	J = cI
f:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 1
	fg = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(fg+J))) = uint8(ff)
	if aj < 0 {
		goto D
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if fj&1 != 0 {
		goto E
	}
F:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(fm)
	if aj != 0 {
		cM = aj
		goto k
	}
	fn = 48
	*(*uint8)(unsafe.Add(a, uint32(w)+14)) = uint8(fn)
	al = 4
G:
	a3 = 5
	cP = a3 - al
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a3 <= cQ {
		goto H
	}
	x = cQ
I:
	if x <= cP {
		goto J
	}
	cR = 5
	a4 = cR - x
	cS = al + x - cR
	if cS == 0 {
		a5 = a4
		K = x
		goto l
	}
	base.MemoryFill(m, w+10+a4, int32(48), cS)
	a5 = a4
	K = x
l:
	if K != 0 {
		goto K
	}
L:
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fr + K
M:
	L = 1
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return L
u:
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	br = 0
	if base.F64_eq(l1, l1) != 0 {
		L = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bs == 0 {
		L = br
		goto b
	}
	U = bs
m:
	m.StepsLeft = b - 1
	ay = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto O
	}
P:
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ee + ay
	goto M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bp == 0 {
		goto Q
	}
	if base.F64_lt(l1, float64(0)) == 0 {
		U = bp
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bq + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ea = 45
	*(*uint8)(unsafe.Add(a, uint32(bq+d9))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = eb
	goto m
Q:
	L = 0
	goto b
O:
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, ec+ed, U, ay)
	goto P
v:
	L = 0
	goto b
R:
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cC
	eV = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cC
	goto e
w:
	if base.F64_eq(l1, float64(0)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 122
	az = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = az
	fs = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fs
	d6 = base.F64_abs(l1)
	bt = c + 16
	g = c + 44
	bu = c + 172
	am = base.I64_reinterpret_f64(d6)
	N = am & 4503599627370495
	cV = N | 4503599627370496
	bv = base.I32_wrap_i64(int64(uint64(am)>>52))&2047 - 1075
	ft = *(*int64)(unsafe.Add(a, uint32(bt)))
	an = am & 9218868437227405312
	if an == 0 {
		goto S
	}
	aA = bv
	cX = cV
T:
	cY = cX << 11
	ef = base.B2i32(an == 0)
	if an == 0 {
		goto U
	}
	a6 = cV
V:
	cZ = 1
	c0 = a6 << (uint(cZ) % 64)
	if an == 0 {
		goto W
	}
	aB = bv
X:
	bw = aB - 1
	bx = bw
	a7 = c0 | cZ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bx - 10
	ao = a7 << 10
	if uint64(a7) < 17592186044416 {
		bx = aC
		a7 = ao
		goto Y
	}
	if 0 <= ao {
		goto Z
	}
	bA = aC
	a9 = ao
aa:
	c2 = 0
	bB = base.B2i32(N == c2) & base.B2i32(am&9214364837600034816 != c2)
	if bB != 0 {
		goto ab
	}
	c3 = c0
ac:
	if bB != 0 {
		goto ad
	}
	bC = bw
ae:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	eg = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-aA), float64(0.30102999566398114))))+347, int32(8))
	aD = eg << 4
	c4 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[112])))
	n = 4294967295
	y = c4 & n
	d = 32
	ba = int64(uint64(a9) >> (uint(d) % 64))
	c5 = y * ba
	c6 = int64(uint64(c5) >> (uint(d) % 64))
	u = int64(uint64(c4) >> (uint(d) % 64))
	c7 = a9 & n
	c8 = u * c7
	c9 = int64(uint64(c8) >> (uint(d) % 64))
	da = c6 + c9
	db = u * ba
	bb = 2147483648
	bc = int64(uint64(c5&n+int64(uint64(c7*y)>>(uint(d)%64))+c8&n+bb) >> (uint(d) % 64))
	dc = da + db + bc
	z = 1
	dd = (c3 - z) << (uint(base.I64_extend_i32_u(bC-bA)) % 64)
	de = int64(uint64(dd) >> (uint(d) % 64))
	df = y * de
	dg = dd & n
	dh = u * dg
	di = int64(uint64(df)>>(uint(d)%64)) + int64(uint64(dh)>>(uint(d)%64))
	dj = de * u
	dk = int64(uint64(df&n+int64(uint64(dg*y)>>(uint(d)%64))+dh&n+bb) >> (uint(d) % 64))
	dl = dc - (di + dj + dk)
	dm = 2
	ap = dl + dm
	bd = dc + z
	dn = 4294965248
	do = cY & dn
	dp = u * do
	dq = int64(uint64(dp) >> (uint(d) % 64))
	be = int64(uint64(cY) >> (uint(d) % 64))
	dr = y * be
	ds = int64(uint64(dr) >> (uint(d) % 64))
	dt = be * u
	du = int64(uint64(dp&dn+int64(uint64(do*y)>>(uint(d)%64))+dr&n+bb) >> (uint(d) % 64))
	bf = bd - (dq + (ds + dt) + du)
	aq = bf + z
	bg = bf - z
	dv = ds + dq + du
	eh = int32(*(*int16)(unsafe.Add(a, uint32(aD)+uint32(_consts[113]))))
	bD = aA + eh
	O = base.I64_extend_i32_u(-53 - bD)
	j = z << (uint(O) % 64)
	dw = j - z
	P = bd & dw
	bE = (bD*1233 + 145494) >> 12
	bF = bE + 1
	bG = base.I32_wrap_i64(int64(uint64(bd) >> (uint(O) % 64)))
	ei = *(*int32)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[114])))
	if uint32(bG) < uint32(ei) {
		goto af
	}
	D = bF
ag:
	ej = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[114])))
	ek = int32(*(*int16)(unsafe.Add(a, uint32(aD)+uint32(_consts[115]))))
	V = base.I32_wrap_i64(ft)
	s = ej
	aE = D
	aF = 0
	aG = bG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE <= 0 {
		goto ai
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = base.I32_div_u_s(aG, s)
	er = bO + 48
	*(*uint8)(unsafe.Add(a, uint32(V+eq))) = uint8(er)
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
	bQ = aG - s*bO
	A = base.I64_extend_i32_u(bQ) << (uint(O) % 64)
	v = A + P
	if uint64(v) < uint64(ap) {
		goto aj
	}
	eu = base.I32_div_u_s(s, int32(10))
	aH = eu
	Y = aF
n:
	bT = aE - 1
	if uint64(ap) <= uint64(v) {
		s = aH
		aE = bT
		aF = Y
		aG = bQ
		goto ah
	}
	bU = bT
	bV = Y
ak:
	bW = 0
	if bV&1 == bW {
		bX = bW
		goto al
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bt)))
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bU - ek + ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+ex))) = uint8(ey)
	bX = 1
al:
	if bX != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 122
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = az
	fu = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fu
	aI = 0
	m.StepsLeft = b - 1
	Fn10875(m, d6, aI, aI, c+8, g, bu)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*uint8)(unsafe.Add(a, uint32(az+ez))) = uint8(aI)
	goto e
S:
	cW = base.I64_clz(N)
	aA = -1063 - base.I32_wrap_i64(cW)
	cX = N << (uint(52-(cW^63)) % 64)
	goto T
U:
	a6 = N
	goto V
W:
	aB = -1074
	goto X
Z:
	by = aC
	c1 = ao
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = by - 1
	a8 = c1 << 1
	if 0 <= a8 {
		by = bz
		c1 = a8
		goto am
	}
	bA = bz
	a9 = a8
	goto aa
ab:
	c3 = a6 << 2
	goto ac
ad:
	bC = aB - 2
	goto ae
af:
	D = bE
	goto ag
ai:
	dx = P
	ar = 1
	dy = ap
	bH = D >> 31 & D
	bI = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = 10
	dz = dx * bh
	em = base.I32_wrap_i64(int64(uint64(dz)>>(uint(O)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(V+el))) = uint8(em)
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + 1
	as = ar * bh
	o = dy * bh
	e = dz & dw
	en = base.B2i32(uint64(o) <= uint64(e))
	if uint64(o) <= uint64(e) {
		W = bI
		goto o
	}
	dA = as * bf
	at = dA + as
	bK = base.B2i32(uint64(o-e) < uint64(j))
	if uint64(o-e) < uint64(j) {
		goto ao
	}
	Q = dA - as
	if uint64(Q) <= uint64(e) {
		E = bK
		l = e
		goto c
	}
	bL = bJ + V
	au = e
	av = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = au + j
	if base.B2i32(uint64(R) < uint64(Q))|base.B2i32(uint64(au+(j-Q)) <= uint64(av+(Q-e))) == 0 {
		goto aq
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	ep = eo - 1
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(ep)
	dB = av + (o - (e + j))
	bM = base.B2i32(uint64(dB) < uint64(j))
	if uint64(Q) <= uint64(R) {
		E = bM
		l = R
		goto c
	}
	if uint64(j) <= uint64(dB) {
		au = R
		av = av - j
		goto ap
	}
	E = bM
	l = R
c:
	if base.B2i32(uint64(at) <= uint64(l))|E == 0 {
		goto ar
	}
as:
	W = base.B2i32(uint64(ar*20) <= uint64(l)) & base.B2i32(uint64(l) <= uint64(ar*-40+o))
o:
	bN = bH - 1
	if uint64(o) <= uint64(e) {
		dx = e
		ar = as
		dy = o
		bH = bN
		bI = W
		goto an
	}
	bU = bN
	bV = W
	goto ak
ao:
	E = bK
	l = e
	goto c
aq:
	E = 0
	l = au
	goto c
ar:
	dC = l + j
	if base.B2i32(uint64(dC) < uint64(at))|base.B2i32(uint64(dC-at) < uint64(at-l)) != 0 {
		W = 0
		goto o
	}
	goto as
aj:
	dD = ap - v
	f = base.I64_extend_i32_u(s) << (uint(O) % 64)
	bR = base.B2i32(uint64(dD) < uint64(f))
	if uint64(bg) <= uint64(v) {
		X = bR
		p = v
		goto g
	}
	if uint64(dD) < uint64(f) {
		X = bR
		p = v
		goto g
	}
	bS = bP + V
	dE = P + f
	aw = da + bc + db
	bi = dE
	bj = P
	bk = f + (dv + P + u*(be-ba) - c6 - c9 - bc)
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bi + A
	if base.B2i32(uint64(aw+(0-(dv+dt)-v)) < uint64(A+bk))&base.B2i32(uint64(bg) <= uint64(dF)) != 0 {
		goto au
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	et = es - 1
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(et)
	dG = bj + f
	dH = aw + (2 - (dk + di + dj) - (dE + A))
	if uint64(dF) < uint64(bg) {
		goto av
	}
aw:
	X = base.B2i32(uint64(dH) < uint64(f))
	p = dG + A
g:
	if base.B2i32(uint64(aq) <= uint64(p))|X == 0 {
		goto ax
	}
ay:
	aH = s
	Y = base.B2i32(uint64(p) <= uint64(dl-dm)) & base.B2i32(1 < uint64(p))
	goto n
au:
	X = 0
	p = bj + A
	goto g
av:
	if uint64(f) <= uint64(dH) {
		aw = aw - f
		bi = bi + f
		bj = dG
		bk = f + bk
		goto at
	}
	goto aw
ax:
	dI = p + f
	if base.B2i32(uint64(dI) < uint64(aq))|base.B2i32(uint64(dI-aq) < uint64(aq-p)) != 0 {
		aH = s
		Y = 0
		goto n
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 122
	cy = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cy
	fw = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fw
	m.StepsLeft = b - 1
	Fn10875(m, d7, 3, F, c+24, c+44, c+172)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+cz))) = uint8(eU)
	I = cz
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 122
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c + 48
	fv = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fv
	d7 = base.F64_abs(l1)
	t = c + 44
	h = 0
	bl = base.I64_reinterpret_f64(d7)
	bm = bl & 4503599627370495
	if bl&9218868437227405312 == 0 {
		goto aA
	}
	aJ = base.I32_wrap_i64(int64(uint64(bl)>>52))&2047 - 1075
	dK = bm | 4503599627370496
aB:
	i = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	eA = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-aJ), float64(0.30102999566398114))))+347, int32(8))
	aK = eA << 4
	dL = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[112])))
	dM = 4294967295
	dN = dL & dM
	dO = dK << 11
	B = 32
	dP = int64(uint64(dO) >> (uint(B) % 64))
	dQ = dN * dP
	dR = int64(uint64(dL) >> (uint(B) % 64))
	dS = 4294965248
	dT = dO & dS
	dU = dR * dT
	dV = int64(uint64(dQ)>>(uint(B)%64)) + dP*dR + int64(uint64(dU)>>(uint(B)%64)) + int64(uint64(dQ&dM+int64(uint64(dT*dN)>>(uint(B)%64))+dU&dS+2147483648)>>(uint(B)%64))
	dW = 1
	eB = int32(*(*int16)(unsafe.Add(a, uint32(aK)+uint32(_consts[113]))))
	bZ = aJ + eB
	S = base.I64_extend_i32_u(-53 - bZ)
	C = dW << (uint(S) % 64)
	dX = C - dW
	bn = dV & dX
	b0 = (bZ*1233 + 145494) >> 12
	b1 = b0 + 1
	aL = base.I32_wrap_i64(int64(uint64(dV) >> (uint(S) % 64)))
	eC = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[114])))
	if uint32(aL) < uint32(eC) {
		goto aC
	}
	G = b1
aD:
	b2 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[114])))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(aK)+uint32(_consts[115]))))
	if 0 < G {
		goto aE
	}
	b9 = b2
	ab = F
	aR = G
	aS = h
	ca = aL
aF:
	if ab == 0 {
		cf = b9
		ad = aR
		ae = aS
		cg = ca
		goto p
	}
	if base.B2i32(ab <= 0)|base.B2i32(uint64(bn) < 2) != 0 {
		k = h
		goto a
	}
	cb = 0 - aR
	aT = ab
	bo = 1
	dY = bn
	cc = aS
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 10
	d0 = dY * dZ
	eF = base.I32_wrap_i64(int64(uint64(d0)>>(uint(S)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(cc+i))) = uint8(eF)
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = 1
	cd = ac + aU
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	aV = cb + aU
	ce = aT - aU
	q = bo * dZ
	r = d0 & dX
	if uint32(aT) < 2 {
		goto aH
	}
	if uint64(q) < uint64(r) {
		cb = aV
		aT = ce
		bo = q
		dY = r
		cc = cd
		goto aG
	}
aH:
	if ce|base.B2i32(uint64(C) <= uint64(q))|base.B2i32(uint64(C-q) <= uint64(q)) != 0 {
		k = h
		goto a
	}
	if uint64(C-r) <= uint64(r) {
		goto aI
	}
	d1 = C - r<<1
	d2 = bo * 20
	if base.B2i32(uint64(d1) < uint64(d2))&base.B2i32(uint64(q) < uint64(r)) != 0 {
		goto q
	}
	if uint64(d1) < uint64(d2) {
		k = h
		goto a
	}
	cx = 0 - (aV + b3)
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c+172))) = cx + eP
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(i+eQ))) = uint8(eR)
	k = 1
a:
	if k == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	I = eS
	goto h
aA:
	dJ = base.I64_clz(bm)
	aJ = -1063 - base.I32_wrap_i64(dJ)
	dK = bm << (uint(52-(dJ^63)) % 64)
	goto aB
aC:
	G = b0
	goto aD
d:
	cx = ai - b3
	goto aJ
r:
	eO = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eO)
	ai = cw + 1
	goto d
q:
	d5 = r - q
	if uint64(d5) < uint64(C-d5) {
		k = h
		goto a
	}
	cp = ac + i
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	cq = eK + 1
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(cq)
	if ac <= 0 {
		goto s
	}
	cr = cq
	ag = ac
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr&255 != 58 {
		goto s
	}
	cs = ag + i
	eL = 48
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(eL)
	ah = 1
	ct = cs - ah
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cu = eM + ah
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	if ah < ag {
		cr = cu
		ag = ag - ah
		goto aK
	}
s:
	cv = 0 - aV
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eN != 58 {
		ai = cv
		goto d
	}
	cw = cv
	goto r
aI:
	if uint64(r) <= uint64(q) {
		k = h
		goto a
	}
	goto q
p:
	ax = base.I64_extend_i32_u(cf) << (uint(S) % 64)
	if uint64(ax) < 3 {
		k = h
		goto a
	}
	T = base.I64_extend_i32_u(cg)<<(uint(S)%64) + bn
	d3 = 1
	if base.B2i32(uint64(T) < uint64(ax-T))&base.B2i32(uint64(d3) < uint64(ax-T<<(uint(d3)%64))) != 0 {
		ai = ad
		goto d
	}
	if uint64(T) < 2 {
		k = h
		goto a
	}
	d4 = T - 1
	if uint64(d4) < uint64(ax-d4) {
		k = h
		goto a
	}
	ch = 1
	ci = ae + i - ch
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	cj = eG + ch
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(cj)
	if ae < 2 {
		goto t
	}
	ck = cj
	aW = ae
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck&255 != 58 {
		goto t
	}
	cl = aW + i
	af = 1
	eH = 48
	*(*uint8)(unsafe.Add(a, uint32(cl-af))) = uint8(eH)
	cm = cl - 2
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	cn = eI + af
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cn)
	co = aW - af
	if af < co {
		ck = cn
		aW = co
		goto aL
	}
t:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eJ == 58 {
		cw = ad
		goto r
	}
	ai = ad
	goto d
aM:
	cf = H
	ad = aN - 1
	ae = Z
	cg = aP
	goto p
aE:
	H = b2
	aM = F
	aN = G
	b4 = h
	aO = aL
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = base.I32_div_u_s(aO, H)
	eD = b5 + 48
	*(*uint8)(unsafe.Add(a, uint32(b4+i))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = 1
	Z = eE + b6
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	aP = aO - H*b5
	if aM == b6 {
		goto aM
	}
	aa = 1
	b7 = aM - aa
	b8 = base.I32_div_u_s(H, int32(10))
	aQ = aN - aa
	if uint32(aa) < uint32(aQ+aa) {
		H = b8
		aM = b7
		aN = aQ
		b4 = Z
		aO = aP
		goto aN
	}
	b9 = b8
	ab = b7
	aR = aQ
	aS = Z
	ca = aP
	goto aF
y:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eW&8 != 0 {
		goto j
	}
	goto z
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e3&32 == 0 {
		J = aY
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aY + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e5 = 46
	*(*uint8)(unsafe.Add(a, uint32(e4+aY))) = uint8(e5)
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e6&64 == 0 {
		J = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aZ + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e8 = 48
	*(*uint8)(unsafe.Add(a, uint32(e7+aZ))) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = e9
	goto f
B:
	fc = *(*int32)(unsafe.Add(a, uint32(l3)))
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, fc+fd, c+49, a0)
	goto C
k:
	cN = 5
	ak = cM
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = cN - 1
	a2 = 10
	cO = base.I32_div_u_s(ak, a2)
	fo = ak - cO*a2 | 48
	*(*uint8)(unsafe.Add(a, uint32(a1+(w+a2)))) = uint8(fo)
	if 9 < uint32(ak) {
		cN = a1
		ak = cO
		goto aO
	}
	al = a1
	goto G
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cJ + 1
	fh = *(*int32)(unsafe.Add(a, uint32(l3)))
	fi = 45
	*(*uint8)(unsafe.Add(a, uint32(cJ+fh))) = uint8(fi)
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(cK)
	cM = cK - aj
	goto k
E:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cL + 1
	fk = *(*int32)(unsafe.Add(a, uint32(l3)))
	fl = 43
	*(*uint8)(unsafe.Add(a, uint32(cL+fk))) = uint8(fl)
	goto F
H:
	x = a3
	goto I
J:
	a5 = al
	K = cP
	goto l
K:
	fp = *(*int32)(unsafe.Add(a, uint32(l3)))
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, fp+fq, w+10+a5, K)
	goto L
}
func Fn10890(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dr, c, aS, aT, ds, dt, du, aU, B, ai, dv, dw, dx, aj, j int32
	var aV, g, ak, h, dy, al, dz, aW, aX, aY, am, dA, r, aZ, a0, s int32
	var an, ao, a1, ap, a2, dB, dC, a3, C, aq, D, a4, a5, ar, a6, E int32
	var as, at, a7, a8, au, a9, dD, F, av, ba, aw, bb, bc, G, H, bd int32
	var be, bf, dE, bg, bh, ax, bi, I, dF, bj, dG, bk, bl, dH, bm, dI int32
	var bn, bo, J, bp, dJ, K, bq, dK, br, bs, dL, bt, dM, L, bu, dN int32
	var dO, dP, i, dQ, dR, bv, dS, bw, bx, by, dT, dU, dV, N, bz, dW int32
	var d, ay, az, dX, aA, bA, bB, dY, bC, bD, O, bE, P, Q, bF, R int32
	var dZ, bG, t, aB, bH, e, S, bI, bJ, f, bK, d0, d1, bL, d2, d3 int32
	var bM, bN, bO, bP, T, d4, U, bQ, d5, bR, d6, bS, d7, bT, bU, bV int32
	var bW, d8, d9, bX, ea, eb, ec, aC, bY, bZ, b0, V, ed, W, b1, ee int32
	var b2, ef, b3, eg, b4, b5, b6, b7, eh, ei, b8, ej, ek, b9, el, aD int32
	var ca, cb, cc, X, em, Y, cd, en, ce, eo, cf, ep, cg, ch, ci, cj int32
	var eq, er, ck, cl, es, et, cm, cn, co, Z, eu, aa, cp, ev, cq, ew int32
	var cr, ex, cs, ct, cu, cv, ey, ez, cw, eA, cx, eB, eC, ab, eD, eE int32
	var eF, aE, cy, cz, cA, ac, eG, ad, cB, eH, cC, eI, cD, eJ, cE, cF int32
	var cG, cH, eK, eL, cI, cJ, cK, eM, eN, eO, cL, cM, eP, eQ, u, aF int32
	var ae, eR, n, eS, cN, eT, aG, eU, eV, eW, aH, eX, eY, eZ, e0, cO int32
	var cP, e1, e2, aI, e3, e4, e5, cQ, v, e6, e7, cR, e8, e9, cS, fa int32
	var cT, fb, fc, fd, fe, cU, cV, af, aJ, aK, cW, ff, ag, aL, cX, cY int32
	var o, cZ, aM, c0, aN, w, fg, fh, fi, x int32
	var c1, c2, fj, aO, aP, c3, c4, c5, c6, c7, c8, p, c9, da, db, dc int64
	var dd, de, df, dg, y, q, dh, aQ, aR, di, dj, dk, k, l, dl, dm int64
	var ah, z, dn, do, dp, fk int64
	var dq float64
	A = 0
	dr = m.G0
	c = dr - 176
	m.G0 = c
	c1 = base.I64_reinterpret_f64(l1)
	c2 = 9218868437227405312
	if c1&c2 == c2 {
		goto w
	}
	if uint32(l2-121) < 4294967176 {
		x = A
		goto c
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto x
	}
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	dS = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(dS)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bv
h:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bw&8 != 0 {
		goto y
	}
	bx = 0
z:
	if base.B2i32(0 <= c1)|bx == 0 {
		goto A
	}
	N = bw
B:
	bz = 1
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bz-d <= dW {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N&16 != 0 {
		P = bD
		Q = 1
		bF = bz
		goto i
	}
	O = bD
D:
	if l2 <= O {
		u = l2
		goto f
	}
	bE = l2 - O
	if bE == 0 {
		u = l2
		goto f
	}
	base.MemoryFill(m, c+32+O, int32(48), bE)
	u = l2
f:
	aF = 1
	ae = d - aF
	eR = m.G0
	n = eR - 16
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cN + aF
	eT = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cN+eT))) = uint8(eS)
	if u == aF {
		goto E
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cO + cP
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e2 = 46
	*(*uint8)(unsafe.Add(a, uint32(cO+e1))) = uint8(e2)
	aI = u - cP
	if aI != 0 {
		goto F
	}
G:
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cQ = e5 + aI
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cQ
	v = cQ
g:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(e7+v))) = uint8(e6)
	if ae < 0 {
		goto H
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if fa&1 != 0 {
		goto I
	}
J:
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(fd)
	if ae != 0 {
		cU = ae
		goto j
	}
	fe = 48
	*(*uint8)(unsafe.Add(a, uint32(n)+14)) = uint8(fe)
	ag = 4
K:
	aL = 5
	cX = aL - ag
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aL <= cY {
		goto L
	}
	o = cY
M:
	if o <= cX {
		goto N
	}
	cZ = 5
	aM = cZ - o
	c0 = ag + o - cZ
	if c0 == 0 {
		aN = aM
		w = o
		goto k
	}
	base.MemoryFill(m, n+10+aM, int32(48), c0)
	aN = aM
	w = o
k:
	if w != 0 {
		goto O
	}
P:
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fi + w
l:
	x = 1
c:
	m.G0 = c + 176
	m.StepsLeft = b
	return x
w:
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	if base.F64_eq(l1, l1) != 0 {
		x = A
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aU == 0 {
		x = A
		goto c
	}
	B = aU
m:
	m.StepsLeft = b - 1
	ai = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto R
	}
S:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dx + ai
	goto l
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS == 0 {
		x = A
		goto c
	}
	if base.F64_lt(l1, float64(0)) == 0 {
		B = aS
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aT + 1
	ds = *(*int32)(unsafe.Add(a, uint32(l3)))
	dt = 45
	*(*uint8)(unsafe.Add(a, uint32(aT+ds))) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = du
	goto m
R:
	dv = *(*int32)(unsafe.Add(a, uint32(l3)))
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, dv+dw, B, ai)
	goto S
x:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 121
	aj = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aj
	fj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fj
	dq = base.F64_abs(l1)
	j = c + 28
	aV = c + 156
	g = 0
	aO = base.I64_reinterpret_f64(dq)
	aP = aO & 4503599627370495
	if aO&9218868437227405312 == 0 {
		goto T
	}
	ak = base.I32_wrap_i64(int64(uint64(aO)>>52))&2047 - 1075
	c4 = aP | 4503599627370496
U:
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	dy = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-ak), float64(0.30102999566398114))))+347, int32(8))
	al = dy << 4
	c5 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[112])))
	c6 = 4294967295
	c7 = c5 & c6
	c8 = c4 << 11
	p = 32
	c9 = int64(uint64(c8) >> (uint(p) % 64))
	da = c7 * c9
	db = int64(uint64(c5) >> (uint(p) % 64))
	dc = 4294965248
	dd = c8 & dc
	de = db * dd
	df = int64(uint64(da)>>(uint(p)%64)) + c9*db + int64(uint64(de)>>(uint(p)%64)) + int64(uint64(da&c6+int64(uint64(dd*c7)>>(uint(p)%64))+de&dc+2147483648)>>(uint(p)%64))
	dg = 1
	dz = int32(*(*int16)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))))
	aW = ak + dz
	y = base.I64_extend_i32_u(-53 - aW)
	q = dg << (uint(y) % 64)
	dh = q - dg
	aQ = df & dh
	aX = (aW*1233 + 145494) >> 12
	aY = aX + 1
	am = base.I32_wrap_i64(int64(uint64(df) >> (uint(y) % 64)))
	dA = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[114])))
	if uint32(am) < uint32(dA) {
		goto V
	}
	r = aY
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[114])))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(al)+uint32(_consts[115]))))
	if 0 < r {
		goto X
	}
	a6 = aZ
	E = l2
	as = r
	at = g
	a7 = am
Y:
	if E == 0 {
		bc = a6
		G = as
		H = at
		bd = a7
		goto n
	}
	if base.B2i32(E <= 0)|base.B2i32(uint64(aQ) < 2) != 0 {
		i = g
		goto a
	}
	a8 = 0 - as
	au = E
	aR = 1
	di = aQ
	a9 = at
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = 10
	dk = di * dj
	dD = base.I32_wrap_i64(int64(uint64(dk)>>(uint(y)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(a9+h))) = uint8(dD)
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	av = 1
	ba = F + av
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	aw = a8 + av
	bb = au - av
	k = aR * dj
	l = dk & dh
	if uint32(au) < 2 {
		goto aa
	}
	if uint64(k) < uint64(l) {
		a8 = aw
		au = bb
		aR = k
		di = l
		a9 = ba
		goto Z
	}
aa:
	if bb|base.B2i32(uint64(q) <= uint64(k))|base.B2i32(uint64(q-k) <= uint64(k)) != 0 {
		i = g
		goto a
	}
	if uint64(q-l) <= uint64(l) {
		goto ab
	}
	dl = q - l<<1
	dm = aR * 20
	if base.B2i32(uint64(dl) < uint64(dm))&base.B2i32(uint64(k) < uint64(l)) != 0 {
		goto o
	}
	if uint64(dl) < uint64(dm) {
		i = g
		goto a
	}
	bu = 0 - (aw + a0)
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + dN
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(h+dO))) = uint8(dP)
	i = 1
a:
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 121
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aj
	fk = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	m.StepsLeft = b - 1
	Fn10875(m, dq, 3, l2, c+8, j, aV)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+dQ))) = uint8(dR)
	goto h
T:
	c3 = base.I64_clz(aP)
	ak = -1063 - base.I32_wrap_i64(c3)
	c4 = aP << (uint(52-(c3^63)) % 64)
	goto U
V:
	r = aX
	goto W
d:
	bu = L - a0
	goto ac
p:
	dM = 49
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dM)
	L = bt + 1
	goto d
o:
	dp = l - k
	if uint64(dp) < uint64(q-dp) {
		i = g
		goto a
	}
	bm = F + h
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bn = dI + 1
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
	if F <= 0 {
		goto q
	}
	bo = bn
	J = F
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo&255 != 58 {
		goto q
	}
	bp = J + h
	dJ = 48
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dJ)
	K = 1
	bq = bp - K
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	br = dK + K
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(br)
	if K < J {
		bo = br
		J = J - K
		goto ad
	}
q:
	bs = 0 - aw
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dL != 58 {
		L = bs
		goto d
	}
	bt = bs
	goto p
ab:
	if uint64(l) <= uint64(k) {
		i = g
		goto a
	}
	goto o
n:
	ah = base.I64_extend_i32_u(bc) << (uint(y) % 64)
	if uint64(ah) < 3 {
		i = g
		goto a
	}
	z = base.I64_extend_i32_u(bd)<<(uint(y)%64) + aQ
	dn = 1
	if base.B2i32(uint64(z) < uint64(ah-z))&base.B2i32(uint64(dn) < uint64(ah-z<<(uint(dn)%64))) != 0 {
		L = G
		goto d
	}
	if uint64(z) < 2 {
		i = g
		goto a
	}
	do = z - 1
	if uint64(do) < uint64(ah-do) {
		i = g
		goto a
	}
	be = 1
	bf = H + h - be
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = dE + be
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(bg)
	if H < 2 {
		goto r
	}
	bh = bg
	ax = H
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh&255 != 58 {
		goto r
	}
	bi = ax + h
	I = 1
	dF = 48
	*(*uint8)(unsafe.Add(a, uint32(bi-I))) = uint8(dF)
	bj = bi - 2
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = dG + I
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bk)
	bl = ax - I
	if I < bl {
		bh = bk
		ax = bl
		goto ae
	}
r:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dH == 58 {
		bt = G
		goto p
	}
	L = G
	goto d
af:
	bc = s
	G = ao - 1
	H = C
	bd = aq
	goto n
X:
	s = aZ
	an = l2
	ao = r
	a1 = g
	ap = am
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.I32_div_u_s(ap, s)
	dB = a2 + 48
	*(*uint8)(unsafe.Add(a, uint32(a1+h))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = 1
	C = dC + a3
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	aq = ap - s*a2
	if an == a3 {
		goto af
	}
	D = 1
	a4 = an - D
	a5 = base.I32_div_u_s(s, int32(10))
	ar = ao - D
	if uint32(D) < uint32(ar+D) {
		s = a5
		an = a4
		ao = ar
		a1 = C
		ap = aq
		goto ag
	}
	a6 = a5
	E = a4
	as = ar
	at = C
	a7 = aq
	goto Y
y:
	bx = base.F64_eq(l1, float64(0))
	goto z
A:
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = by + 1
	dT = *(*int32)(unsafe.Add(a, uint32(l3)))
	dU = 45
	*(*uint8)(unsafe.Add(a, uint32(by+dT))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = dV
	goto B
s:
	S = c + 32
	bI = bH - d
	bJ = 0
	if bJ < bI {
		goto ah
	}
	f = bJ
ai:
	if d <= 0 {
		goto aj
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l3)))
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b9 = ej + ek
	if e <= d {
		goto ak
	}
	if d != 0 {
		goto al
	}
am:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cx = eA + d
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cx + 1
	eB = *(*int32)(unsafe.Add(a, uint32(l3)))
	eC = 46
	*(*uint8)(unsafe.Add(a, uint32(eB+cx))) = uint8(eC)
	ab = e - d
	if ab != 0 {
		goto an
	}
ao:
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eF + ab
	aE = f - ab
	if aE <= 0 {
		goto e
	}
	cy = aE & 3
	if uint32(e-(d+f)) <= 4294967292 {
		goto ap
	}
aq:
	cF = cy
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cG + cH
	eK = *(*int32)(unsafe.Add(a, uint32(l3)))
	eL = 48
	*(*uint8)(unsafe.Add(a, uint32(cG+eK))) = uint8(eL)
	cI = cF - cH
	if cI != 0 {
		cF = cI
		goto ar
	}
e:
	if f != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ&2 != 0 {
		goto as
	}
	cL = cJ
at:
	if cL&4 == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cM + 1
	eP = *(*int32)(unsafe.Add(a, uint32(l3)))
	eQ = 48
	*(*uint8)(unsafe.Add(a, uint32(cM+eP))) = uint8(eQ)
b:
	goto l
i:
	if P <= Q {
		t = P
		goto t
	}
	R = P
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(R+(c+31)))))
	if dZ != 48 {
		t = R
		goto t
	}
	bG = R - 1
	if Q < bG {
		R = bG
		goto au
	}
	t = Q
t:
	if t < l2 {
		goto av
	}
	aB = l2
aw:
	if bF != 0 {
		u = aB
		goto f
	}
	bH = aB
	e = t
	goto s
C:
	ay = d - l2 + int32(uint32(N)>>2)&1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N&16 != 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay <= az {
		bH = l2
		e = bC
		goto s
	}
	O = bC
	goto D
ax:
	dX = base.B2i32(az < ay)
	aA = 1
	if d <= aA {
		goto ay
	}
	bA = d
az:
	if az < ay {
		goto aA
	}
	bB = bA
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = dY
	Q = bB
	bF = dX
	goto i
ay:
	bA = aA
	goto az
aA:
	bB = aA
	goto aB
av:
	aB = t
	goto aw
ah:
	f = bI
	goto ai
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bK + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d1 = 48
	*(*uint8)(unsafe.Add(a, uint32(bK+d0))) = uint8(d1)
	if f <= 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bL + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d3 = 46
	*(*uint8)(unsafe.Add(a, uint32(bL+d2))) = uint8(d3)
	if d == 0 {
		goto u
	}
	bM = 0 - d
	bN = bM & 3
	if uint32(d) <= 4294967292 {
		goto aC
	}
aD:
	bU = bN
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bV + bW
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d9 = 48
	*(*uint8)(unsafe.Add(a, uint32(bV+d8))) = uint8(d9)
	bX = bU - bW
	if bX != 0 {
		bU = bX
		goto aE
	}
u:
	if e != 0 {
		goto aF
	}
aG:
	ec = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ec + e
	aC = d - e + f
	if aC <= 0 {
		goto b
	}
	bY = aC & 3
	if uint32(e-(d+f)) <= 4294967292 {
		goto aH
	}
aI:
	b5 = bY
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b6 + b7
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	ei = 48
	*(*uint8)(unsafe.Add(a, uint32(b6+eh))) = uint8(ei)
	b8 = b5 - b7
	if b8 != 0 {
		b5 = b8
		goto aJ
	}
	goto b
aC:
	bO = bM & -4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bP + T
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(bP+d4))) = uint8(U)
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bQ + T
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(bQ+d5))) = uint8(U)
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bR + T
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(bR+d6))) = uint8(U)
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bS + T
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(bS+d7))) = uint8(U)
	bT = bO - 4
	if bT != 0 {
		bO = bT
		goto aK
	}
	if bN == 0 {
		goto u
	}
	goto aD
aF:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, ea+eb, S, e)
	goto aG
aH:
	bZ = aC & 2147483644
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b0 + V
	ed = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = 48
	*(*uint8)(unsafe.Add(a, uint32(b0+ed))) = uint8(W)
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b1 + V
	ee = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(b1+ee))) = uint8(W)
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b2 + V
	ef = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(b2+ef))) = uint8(W)
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b3 + V
	eg = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(b3+eg))) = uint8(W)
	b4 = bZ - 4
	if b4 != 0 {
		bZ = b4
		goto aL
	}
	if bY == 0 {
		goto b
	}
	goto aI
ak:
	if e != 0 {
		goto aM
	}
aN:
	el = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = el + e
	aD = d - e
	if aD <= 0 {
		goto v
	}
	ca = aD & 3
	if uint32(e-d) <= 4294967292 {
		goto aO
	}
aP:
	ch = ca
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ci + cj
	eq = *(*int32)(unsafe.Add(a, uint32(l3)))
	er = 48
	*(*uint8)(unsafe.Add(a, uint32(ci+eq))) = uint8(er)
	ck = ch - cj
	if ck != 0 {
		ch = ck
		goto aQ
	}
v:
	if f <= 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cl + 1
	es = *(*int32)(unsafe.Add(a, uint32(l3)))
	et = 46
	*(*uint8)(unsafe.Add(a, uint32(cl+es))) = uint8(et)
	cm = f & 3
	if 4 <= uint32(f) {
		goto aR
	}
aS:
	ct = cm
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cu + cv
	ey = *(*int32)(unsafe.Add(a, uint32(l3)))
	ez = 48
	*(*uint8)(unsafe.Add(a, uint32(cu+ey))) = uint8(ez)
	cw = ct - cv
	if cw != 0 {
		ct = cw
		goto aT
	}
	goto b
aM:
	base.MemoryCopy(m, b9, S, e)
	goto aN
aO:
	cb = aD & 2147483644
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cc + X
	em = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = 48
	*(*uint8)(unsafe.Add(a, uint32(cc+em))) = uint8(Y)
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cd + X
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cd+en))) = uint8(Y)
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ce + X
	eo = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(ce+eo))) = uint8(Y)
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cf + X
	ep = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cf+ep))) = uint8(Y)
	cg = cb - 4
	if cg != 0 {
		cb = cg
		goto aU
	}
	if ca == 0 {
		goto v
	}
	goto aP
aR:
	cn = f & 2147483644
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = co + Z
	eu = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = 48
	*(*uint8)(unsafe.Add(a, uint32(co+eu))) = uint8(aa)
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cp + Z
	ev = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cp+ev))) = uint8(aa)
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cq + Z
	ew = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cq+ew))) = uint8(aa)
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cr + Z
	ex = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cr+ex))) = uint8(aa)
	cs = cn - 4
	if cs != 0 {
		cn = cs
		goto aV
	}
	if cm == 0 {
		goto b
	}
	goto aS
al:
	base.MemoryCopy(m, b9, S, d)
	goto am
an:
	eD = *(*int32)(unsafe.Add(a, uint32(l3)))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, eD+eE, S+d, ab)
	goto ao
ap:
	cz = aE & 2147483644
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cA + ac
	eG = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = 48
	*(*uint8)(unsafe.Add(a, uint32(cA+eG))) = uint8(ad)
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cB + ac
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cB+eH))) = uint8(ad)
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cC + ac
	eI = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cC+eI))) = uint8(ad)
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cD + ac
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(cD+eJ))) = uint8(ad)
	cE = cz - 4
	if cE != 0 {
		cz = cE
		goto aW
	}
	if cy == 0 {
		goto e
	}
	goto aq
as:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(l3)))
	eN = 46
	*(*uint8)(unsafe.Add(a, uint32(cK+eM))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = eO
	goto at
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eU&32 == 0 {
		v = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aG + 1
	eV = *(*int32)(unsafe.Add(a, uint32(l3)))
	eW = 46
	*(*uint8)(unsafe.Add(a, uint32(eV+aG))) = uint8(eW)
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eX&64 == 0 {
		v = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aH + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l3)))
	eZ = 48
	*(*uint8)(unsafe.Add(a, uint32(eY+aH))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = e0
	goto g
F:
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, e3+e4, c+33, aI)
	goto G
j:
	cV = 5
	af = cU
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cV - 1
	aK = 10
	cW = base.I32_div_u_s(af, aK)
	ff = af - cW*aK | 48
	*(*uint8)(unsafe.Add(a, uint32(aJ+(n+aK)))) = uint8(ff)
	if 9 < uint32(af) {
		cV = aJ
		af = cW
		goto aX
	}
	ag = aJ
	goto K
H:
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cR + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e9 = 45
	*(*uint8)(unsafe.Add(a, uint32(cR+e8))) = uint8(e9)
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(cS)
	cU = cS - ae
	goto j
I:
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cT + 1
	fb = *(*int32)(unsafe.Add(a, uint32(l3)))
	fc = 43
	*(*uint8)(unsafe.Add(a, uint32(cT+fb))) = uint8(fc)
	goto J
L:
	o = aL
	goto M
N:
	aN = ag
	w = cX
	goto k
O:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, fg+fh, n+10+aN, w)
	goto P
}
func Fn11163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, L, b, N, h, O, P, d, s, Q, R, t, S, T, u, i int32
	var j, v, U, V, w, W, X, x, k, l, y, Y, Z, z, aa, ab int32
	var A, n, o, ac, ad, B, ae, af, C, ag, ah, D, p, q, E, ai int32
	var aj, F, ak, G, al, am, an, c, f, r, H, I, J, K int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax int64
	g = 0
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	d = b + 48
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch s {
	case 0:
		S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if T != 0 {
			u = l0 + 28
		} else {
			u = S
		}
		i = 0
		j = u
	default:
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if R != 0 {
			t = l0 + 28
		} else {
			t = Q
		}
		i = 1
		j = t
	case 2:
		i = s
		j = g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	switch v {
	case 0:
		W = *(*int32)(unsafe.Add(a, uint32(l0)+228))
		X = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if X != 0 {
			x = l0 + 228
		} else {
			x = W
		}
		k = 0
		l = x
	default:
		U = *(*int32)(unsafe.Add(a, uint32(l0)+228))
		V = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if V != 0 {
			w = l0 + 228
		} else {
			w = U
		}
		k = 1
		l = w
	case 2:
		k = v
		l = g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	switch y {
	case 0:
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+428))
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+424))
		if ab != 0 {
			A = l0 + 428
		} else {
			A = aa
		}
		n = 0
		o = A
	default:
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+428))
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+424))
		if Z != 0 {
			z = l0 + 428
		} else {
			z = Y
		}
		n = 1
		o = z
	case 2:
		n = y
		o = g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	switch B {
	case 0:
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+628))
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+624))
		if ah != 0 {
			D = l0 + 628
		} else {
			D = ag
		}
		p = 0
		q = D
	default:
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+628))
		af = *(*int32)(unsafe.Add(a, uint32(l0)+624))
		if af != 0 {
			C = l0 + 628
		} else {
			C = ae
		}
		p = 1
		q = C
	case 2:
		p = B
		q = g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if ad != 0 {
		E = l0 + 824
	} else {
		E = ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj != 0 {
		F = l0 + 8
	} else {
		F = ai
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 0 {
		G = F
	} else {
		G = 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	al = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	m.StepsLeft = e - 1
	c = Fn1061(m, 96)
	a = m.M
	e = m.StepsLeft
	if c == 0 {
		m.StepsLeft = e - 1
		Fn193(m, 4, 96)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		at = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = ax
		*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+52)) = 17179869184
		if h != 0 {
			r = N
		} else {
			r = f
		}
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
		if P != 0 {
			H = l0 + 964
		} else {
			H = O
		}
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
		if h != 0 {
			I = h
		} else {
			I = l2
		}
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
		if am != 0 {
			J = l0 + 912
		} else {
			J = al
		}
		if an != 0 {
			K = J
		} else {
			K = 0
		}
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = K
		m.G0 = b + 96
		m.StepsLeft = e
		return c
	}
}
