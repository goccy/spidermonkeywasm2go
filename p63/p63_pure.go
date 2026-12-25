//go:build !arm64 && !amd64

package p63

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p62"
	"sync/atomic"
	"unsafe"
)

func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, aM, O, aN, aO, aP, P, aQ, Q, d, aR, aS, F, aT, R int32
	var aU, aV, aW, aX, G, aY, S, T, aZ, a0, a1, a2, A, a3, a4, B int32
	var a5, H, a6, U, a7, V, W, a8, a9, ba, bb, X, Y, Z, aa, ab int32
	var ac, bc, ad, ae, af, ag, h, e, I, n, bd, be, bf, bg, bh, ah int32
	var k, o, ai, bi, bj, bk, bl, aj, bm, J, ak, p, q, al, bn, bo int32
	var bp, bq, br, K, bs, r, bt, bu, am, bv, bw, bx, by, f, g, bz int32
	var bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM, i, bN int32
	var an, ao, ap, bO, aq, ar, bP, as, at, L, bQ, bR, bS, bT, bU, bV int32
	var bW, au, av, bX, bY, aw, ax, bZ, b0, b1, b2, b3, b4, C, b5, b6 int32
	var D, b7, N, b8, ay, b9, az, v, ca, aA, aB, aC, cb, cc, j, w int32
	var cd, ce, cf, cg, ch, ci, t, aD, cj, ck, cl, cm, aE, cn, aF, l int32
	var E, aG, co, cp, cq, cr, cs, aH, ct, cu, cv, u, aI, cw, cx, cy int32
	var cz, aJ, x, cA, cB, cC, cD, cE, cF, y, cG, cH, cI, cJ, cK, z int32
	var cL, cM, cN, aK int32
	var cO int64
	_, _, _, _, _ = aM, a5, by, b7, cz
	aL = m.G0
	c = aL - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	m.StepsLeft = b - 1
	aM = Fn805(m, c+16, l3+28)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if aO != -1 {
		goto p
	}
q:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aP - 1
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32((aQ-Q)>>2) <= uint32(P) {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(Q+P<<2)))
	if d == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn806(m, c+16)
	a = m.M
	b = m.StepsLeft
	switch l6 - 37 {
	case 0:
		goto r
	default:
	case 28, 60:
		goto s
	case 29, 61, 67:
		goto t
	case 31:
		goto u
	case 33:
		goto v
	case 35:
		goto w
	case 36:
		goto x
	case 40:
		goto y
	case 45:
		goto z
	case 46:
		goto A
	case 47:
		goto B
	case 51:
		goto C
	case 52:
		goto D
	case 62:
		goto E
	case 63, 64:
		goto F
	case 69:
		goto G
	case 72:
		goto H
	case 73, 79:
		goto I
	case 75:
		goto J
	case 77:
		goto K
	case 82:
		goto L
	case 83:
		goto M
	case 84:
		goto N
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cM | 4
a:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = cN
O:
	m.G0 = c + 32
	m.StepsLeft = b
	return aK
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto q
i:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j = c + 20
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		t = 1
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cd != ce {
		t = 0
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	if ch != -1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	t = 1
e:
	if l2 == 0 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cj != ck {
		goto R
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+36))
	m.StepsLeft = b - 1
	aE = m.T0[cm].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	cn = base.B2i32(aE == -1)
	if t == cn {
		goto S
	}
	if aE == -1 {
		goto T
	}
	aF = l2
U:
	l = aF
j:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	co = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if aG == co {
		goto V
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = cs
W:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+36))
	m.StepsLeft = b - 1
	cv = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, d, base.I32_extend8_s(aH), 0)
	a = m.M
	b = m.StepsLeft
	if cv != 37 {
		z = 4
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aI != cw {
		goto X
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+40))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ == 0 {
		goto Y
	}
	x = aJ
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cA != cB {
		y = 0
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	if cE != -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
Y:
	y = 1
k:
	if l == 0 {
		goto ab
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cG != cH {
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	if y^base.B2i32(cK == -1) != 0 {
		goto d
	}
l:
	z = 2
c:
	cL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = z | cL
d:
	goto a
D:
	aC = 4
	m.StepsLeft = b - 1
	cb = Fn765(m, c+20, l2, l4, d, aC)
	a = m.M
	b = m.StepsLeft
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cc&aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = cb - 1900
	goto a
N:
	az = 4
	m.StepsLeft = b - 1
	v = Fn765(m, c+20, l2, l4, d, az)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ca&az != 0 {
		goto a
	}
	if uint32(v) < 100 {
		goto ad
	}
	aA = v
ae:
	if v < 69 {
		goto af
	}
	aB = aA
ag:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aB - 1900
	goto a
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+24))
	m.StepsLeft = b - 1
	C = m.T0[b4].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	b7 = base.B2i32(D < 0)
	if D < 0 {
		goto ah
	}
	N = C
ai:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D < 0 {
		goto aj
	}
	ay = D
ak:
	m.StepsLeft = b - 1
	b9 = Fn758(m, l0, b5, l2, l3, l4, l5, N, N+ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9
	goto a
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, bZ, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	aK = b2
	goto O
L:
	m.StepsLeft = b - 1
	aw = Fn765(m, c+20, l2, l4, d, 1)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax&4|base.B2i32(6 < aw) == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax | 4
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = 5991258982297782309
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	bY = Fn758(m, l0, bX, l2, l3, l4, l5, c, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bY
	goto a
A:
	m.StepsLeft = b - 1
	au = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if av&4|base.B2i32(60 < au) == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = av | 4
	goto a
z:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	bW = Fn758(m, l0, bV, l2, l3, l4, l5, c, c+5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bW
	goto a
K:
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+7)) = bQ
	cO = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(c))) = cO
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	bS = Fn758(m, l0, bR, l2, l3, l4, l5, c, c+11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS
	goto a
J:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	m.StepsLeft = b - 1
	i = m.T0[bM].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(i)+11)))
	if an < 0 {
		goto an
	}
	ao = an
ao:
	ap = 0
	bO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(i)+23)))
	if aq < ap {
		goto ap
	}
	ar = aq
aq:
	if ao == ap-ar {
		goto ar
	}
	as = 0
	m.StepsLeft = b - 1
	at = Fn697(m, c+20, l2, i, i+24, d, l4, as)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(at != i)|base.B2i32(L != 12) == as {
		goto as
	}
	if base.B2i32(at-i != 12)|base.B2i32(11 < L) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = L + 12
	goto a
I:
	h = c + 20
	e = l2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == I {
		k = I
		o = 1
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bd != be {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if bh != -1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	k = I
	o = 1
f:
	if e == 0 {
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bi != bj {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+36))
	m.StepsLeft = b - 1
	aj = m.T0[bl].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bm = base.B2i32(aj == -1)
	if aj == -1 {
		goto ax
	}
	J = e
ay:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if bm == o {
		f = J
		g = ak
		goto b
	}
	p = J
	q = ak
n:
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if al == bn {
		goto az
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	K = br
aA:
	if base.I32_extend8_s(K) < 0 {
		goto aB
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+K&255<<2))))
	if bu&1 == 0 {
		f = p
		g = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if am == bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am + 1
	e = p
	goto m
y:
	m.StepsLeft = b - 1
	af = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag&4|base.B2i32(59 < af) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag | 4
	goto a
H:
	m.StepsLeft = b - 1
	bc = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	ae = bc - 1
	if ad&4|base.B2i32(11 < uint32(ae)) == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad | 4
	goto a
G:
	m.StepsLeft = b - 1
	ab = Fn765(m, c+20, l2, l4, d, 3)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ac&4|base.B2i32(365 < ab) == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac | 4
	goto a
x:
	m.StepsLeft = b - 1
	Z = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aa&4|base.B2i32(11 < uint32(Z-1)) == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa | 4
	goto a
w:
	m.StepsLeft = b - 1
	X = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y&4|base.B2i32(23 < X) == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y | 4
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = 7216223924729501989
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	bb = Fn758(m, l0, ba, l2, l3, l4, l5, c, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bb
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = 8729435559894674725
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	a9 = Fn758(m, l0, a8, l2, l3, l4, l5, c, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9
	goto a
F:
	m.StepsLeft = b - 1
	V = Fn765(m, c+20, l2, l4, d, 2)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W&4|base.B2i32(30 < uint32(V-1)) == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = W | 4
	goto a
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	m.StepsLeft = b - 1
	A = m.T0[a2].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	a5 = base.B2i32(B < 0)
	if B < 0 {
		goto aJ
	}
	H = A
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B < 0 {
		goto aL
	}
	U = B
aM:
	m.StepsLeft = b - 1
	a7 = Fn758(m, l0, a3, l2, l3, l4, l5, H, H+U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	goto a
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	G = m.T0[aX].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn697(m, c+20, l2, G, G+288, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	S = aY - G
	if 287 < S {
		goto a
	}
	T = 12
	aZ = base.I32_div_s(S, T)
	a0 = base.I32_rem_s(aZ, T)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = a0
	goto a
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	F = m.T0[aS].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn697(m, c+20, l2, F, F+168, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	R = aT - F
	if 167 < R {
		goto a
	}
	aU = base.I32_div_s(R, int32(12))
	aV = base.I32_rem_s(aU, int32(7))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aV
	goto a
aJ:
	H = a4
	goto aK
aL:
	U = a6
	goto aM
aI:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = V
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = X
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = Z
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = ab
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ae
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = af
	goto a
aN:
	if g == 0 {
		s = 1
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bz != bA {
		s = 0
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+36))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	if bD != -1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	s = 1
g:
	if f == 0 {
		goto aP
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bF != bG {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+36))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if s^base.B2i32(bJ == -1) != 0 {
		goto h
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bK | 2
h:
	goto a
at:
	k = n
	o = 0
	goto f
au:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	k = ah
	o = base.B2i32(ah == 0)
	goto f
b:
	goto aN
av:
	ai = 0
	if o != 0 {
		f = ai
		g = k
		goto b
	}
	p = ai
	q = k
	goto n
aw:
	if o != 0 {
		p = e
		q = k
		goto n
	}
	f = e
	g = k
	goto b
ax:
	J = 0
	goto ay
az:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+36))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	K = bq
	goto aA
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	f = p
	g = bs
	goto b
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	e = p
	goto m
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	s = base.B2i32(bE == 0)
	goto g
aP:
	if s != 0 {
		goto o
	}
	goto h
aQ:
	if s == 0 {
		goto o
	}
	goto h
an:
	ao = bN
	goto ao
ap:
	ar = bO
	goto aq
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bP | 4
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l5))) = au
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aw
	goto a
ah:
	N = b6
	goto ai
aj:
	ay = b8
	goto ak
ad:
	aA = v + 1900
	goto ae
af:
	aB = v + 2000
	goto ag
P:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	t = base.B2i32(ci == 0)
	goto e
S:
	z = 6
	goto c
Q:
	aD = 0
	if t == aD {
		l = aD
		goto j
	}
	z = 6
	goto c
R:
	if t != 0 {
		l = l2
		goto j
	}
	z = 6
	goto c
T:
	aF = 0
	goto U
V:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+36))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	aH = cr
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aI + 1
	x = u
	goto Z
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	y = base.B2i32(cF == 0)
	goto k
ab:
	if y != 0 {
		goto l
	}
	goto d
ac:
	if y == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cU, c, l, cV, cW, cX, be, cY, cZ, c0, H, c1, c2, c3, c4, c5 int32
	var bf, c6, c7, x, bg, bh, j, c8, c9, da, db, bi, dc, dd, I, bj int32
	var as, de, df, at, bk, dg, dh, di, bl, bm, bn, dj, dk, dl, dm, dn int32
	var O, k, bo, r, P, bp, bq, d, do, dp, dq, dr, ds, br, bs, au int32
	var bt, av, dt, aw, du, ax, bu, ay, dv, bv, bw, bx, Q, dw, dx, by int32
	var dy, dz, R, dA, S, dB, dC, dD, dE, az, dF, dG, dH, dI, dJ, aA int32
	var bz, dK, dL, bA, aB, bB, bC, T, bD, U, bE, dM, dN, aC, bF, bG int32
	var bH, bI, V, aD, s, dO, dP, dQ, dR, bJ, aE, bK, dS, dT, dU, dV int32
	var W, X, bL, bM, bN, dW, bO, aF, Y, e, bP, dX, t, aG, bQ, aH int32
	var y, bR, dY, dZ, bS, aI, aJ, aK, bT, d0, d1, d2, d3, d4, bU, bV int32
	var bW, d5, d6, bX, Z, bY, aa, ab, ac, ad, z, A, B, d7, d8, bZ int32
	var d9, b0, J, ae, ea, aL, eb, ec, ed, ee, ef, eg, eh, ei, ej, f int32
	var af, u, b1, aM, C, b2, ek, el, b3, aN, aO, aP, b4, em, en, eo int32
	var ep, eq, er, b5, es, et, b6, K, ag, eu, aQ, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, g, aR, b7, eG, eH, eI, b8, aS, b9, eJ int32
	var eK, ca, eL, eM, ah, eN, eO, aT, eP, eQ, ai, cb, cc, eR, eS, eT int32
	var cd, ce, cf, aj, ak, cg, eU, ch, L, al, eV, aU, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, h, am, v, ci, aV, D, cj, e5, e6, ck, aW int32
	var aX, aY, cl, e7, e8, e9, fa, fb, fc, cm, fd, fe, cn, N, an, ff int32
	var aZ, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, i, a0, co, fr int32
	var fs, ft, cp, a1, cq, fu, fv, cr, fw, fx, ao, fy, fz, a2, fA, fB int32
	var ap, cs, ct, fC, fD, fE, cu, cv, cw, aq, a3, cx, cy, cz, cA, cB int32
	var fF, fG, fH, fI, E, cC, fJ, a4, a5, fK, fL, fM, fN, a6, a7, fO int32
	var fP, cD, fQ, fR, cE, fS, fT, cF, fU, fV, fW, fX, ar, fY, fZ, a8 int32
	var a9, ba, bb, f0, f1, f2 int32
	var bc, cG, cH, f3, n, bd, f4, f5, cI, cJ, f6, o, cK, cL, f7, p int64
	var cM, w, cN, cO, f8, q, cP, f9, cQ, cR, F, G, cS, cT, ga int64
	_, _, _ = cZ, c2, f0
	cU = m.G0
	c = cU - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	if l != 0 {
		goto N
	}
O:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cG = bc & -4294967296
	if cG == -498216206336 {
		goto P
	}
	if bc&-17179869184 == -532575944704 {
		goto Q
	}
	m.StepsLeft = b - 1
	c7 = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	x = c7
R:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	bg = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	if x == 0 {
		goto S
	}
	j = c + 40
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == 25358736 {
		goto T
	}
	bi = 0
	m.StepsLeft = b - 1
	dc = Fn1138(m, l0, j, c+24)
	a = m.M
	b = m.StepsLeft
	if dc == bi {
		ar = bi
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = dd
	n = f3
U:
	if uint64(n) <= 1 {
		goto V
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	as = *(*int32)(unsafe.Add(a, uint32(bj)))
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if de != 25358736 {
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(I)+12))
	at = df - 16
	bk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if base.B2i32(bk != dg)|base.B2i32(n != base.I64_extend_i32_u(bk)) == 0 {
		goto W
	}
X:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if di&4 != 0 {
		goto n
	}
	bl = 1
	bm = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bm == 0 {
		O = bl
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+56)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+36))
	if bm != dl {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bn)+1152))
	if dm == 0 {
		O = bl
		goto o
	}
n:
	m.StepsLeft = b - 1
	dn = Fn1136(m, I)
	a = m.M
	b = m.StepsLeft
	O = dn ^ 1
o:
	if base.B2i32(O == 0)|base.B2i32(4294967295 < uint64(n)) != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = bo - 16
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if P == 0 {
		goto Y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if bq&2 != 0 {
		goto g
	}
	d = base.I32_wrap_i64(n)
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp != 25358736 {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if P != dq {
		goto z
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dr&128 == 0 {
		V = bo
		aD = r
		s = k
		goto A
	}
z:
	ds = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ds) < uint32(d) {
		goto Z
	}
	if uint32(d) <= uint32(P) {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dH | 128
	dI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = dI + P<<3
aa:
	aB = bA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aB))) = -506806140927
	bB = aB + 8
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bB != bC+d<<3 {
		aB = bB
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bC-12))) = d
B:
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bD - 16
	bE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(d) <= uint32(bE) {
		V = bD
		aD = U
		s = T
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dM | 128
	dN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aC = dN + bE<<3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aC))) = -506806140927
	bF = aC + 8
	bG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bF != bG+d<<3 {
		aC = bF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bG-12))) = d
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	V = bI
	aD = bI - 16
	s = bH
A:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if dO&1 == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+96))
	bK = bJ + 92
	if aE == bK {
		goto C
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if dS != bK {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if dT == s {
		goto p
	}
C:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dU)+8))))
	if dV != 0 {
		goto p
	}
	W = V + d<<3 - 8
	X = V
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(X)))
	f5 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = f5
	*(*int64)(unsafe.Add(a, uint32(W))) = f4
	bL = 8
	bM = X + bL
	bN = W - bL
	if uint32(bM) < uint32(bN) {
		W = bN
		X = bM
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if dW != 0 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = bO
	Y = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int64)(unsafe.Add(a, uint32(aF)))
	if uint64(cI) < 18446743571198377984 {
		goto D
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cI)&-1048576)))
	if e == 0 {
		goto D
	}
	bP = 1
	dX = *(*int32)(unsafe.Add(a, uint32(bO-16)))
	t = int32(uint32(dX)>>21) + Y
	aG = d - Y
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+188))
	aH = s | bP
	if bQ != aH {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(t) < uint32(y) {
		goto ag
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bS = dZ + y
	if uint32(bS) < uint32(t) {
		goto q
	}
	aI = t + aG
	aJ = bS
ah:
	if uint32(t) < uint32(y) {
		goto ai
	}
	aK = y
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aK
	if uint32(aI) < uint32(aJ) {
		goto ak
	}
	bT = aI
al:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bT - aK
am:
	E = bP
b:
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f9 | -498216206336
	ar = E
m:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = ar
	a9 = fZ
	ba = fY
E:
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bb != 0 {
		goto an
	}
ao:
	m.G0 = c + 80
	m.StepsLeft = b
	return a8
N:
	cV = 8506399
	cW = 8504574
	cX = c + 44
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cY) <= uint32(be) {
		goto ap
	}
aq:
	cZ = 4
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+4))))
	H = c0 + be*40
	c1 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H))), uint32(cV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+4)), uint32(cW))
	c2 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+8)), uint32(cX))
	c3 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+32)), uint32(c3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+24)), uint32(c1))
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	c5 = c4 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(c5))
	goto O
ap:
	m.StepsLeft = b - 1
	Fn5250(m, l)
	a = m.M
	b = m.StepsLeft
	goto aq
P:
	x = base.I32_wrap_i64(bc)
	goto R
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if cG == -532575944704 {
		goto ar
	}
	bf = 8529440
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	a8 = 0
	a9 = c6
	ba = l0 + 12
	goto E
ar:
	bf = 8480040
	goto as
S:
	a8 = 0
	a9 = bh
	ba = bg
	goto E
T:
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(db-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cH
	I = x
	n = cH
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(I) | -498216206336
	ar = 1
	goto m
W:
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if dh&128 == 0 {
		O = 1
		goto o
	}
	goto X
g:
	cQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cQ
	cC = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cC
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	a4 = c + 56
	a5 = c + 72
	F = 0
	G = n - cR
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if fK != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	fM = Fn1139(m, l0, j, j, F, c+23, a5)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fN = Fn1139(m, l0, j, j, G, c+22, a4)
	a = m.M
	b = m.StepsLeft
	if fN == 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if a6|a7&1 == 0 {
		goto aw
	}
	cD = 0
	if base.B2i32(a6 == cD)|a7&1 == cD {
		goto ax
	}
	cE = 1
	if (a6^cE)&a7 != cE {
		goto h
	}
	m.StepsLeft = b - 1
	fS = Fn1164(m, l0, j, F)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fT = Fn1170(m, l0, j, G, a5)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		goto h
	}
a:
	cF = 0
ay:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	ar = cF
	goto m
Y:
	E = 1
	goto b
az:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = dJ - 16
	bz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if uint32(d) <= uint32(bz) {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dK | 128
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = dL + bz<<3
	goto aa
Z:
	if bq&4 != 0 {
		goto g
	}
	if 1001 <= uint64(n) {
		goto aA
	}
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(dw-8)))
	if dx != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(by)+9)))
	if dy&64 == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(by)))
	R = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(R)+72))
	S = *(*int32)(unsafe.Add(a, uint32(dA+56)))
	dB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dB != k {
		goto aC
	}
	az = R + 1140
F:
	dF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if dF != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, k)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	dG = Fn6989(m, k, l0, d)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		goto az
	}
	E = 0
	goto b
aA:
	br = 0
	if 268435453 < uint32(d) {
		goto j
	}
	bs = int32(uint32(d) >> 3)
	if uint32(bs) <= uint32(br) {
		goto aD
	}
	au = bs - br
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = bt - 16
	dt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(dt) < uint32(au) {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if du&128 == 0 {
		goto aE
	}
	if aw == 0 {
		goto j
	}
	ax = bt
	bu = aw
	ay = au
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int64)(unsafe.Add(a, uint32(ax)))
	dv = base.B2i32(bd&-4294967296 == -506806140928)
	if dv&base.B2i32(base.I32_wrap_i64(bd) != 1) != 0 {
		goto aG
	}
	if bd&-4294967296 == -506806140928 {
		bw = ay
		goto G
	}
	bv = ay - 1
	if bv != 0 {
		bw = bv
		goto G
	}
	Q = 0
r:
	if Q != 0 {
		goto g
	}
	goto aB
aG:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Q = base.B2i32(uint32(aw) < uint32(au))
	goto r
j:
	Q = 1
	goto r
aD:
	Q = 0
	goto r
G:
	bx = bu - 1
	if bx != 0 {
		ax = ax + 8
		bu = bx
		ay = bw
		goto aF
	}
	goto j
aH:
	az = R + 1148
	goto F
aC:
	dC = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if dC != 0 {
		goto aI
	}
aJ:
	dE = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if k != dE {
		goto i
	}
	az = R + 1156
	goto F
aI:
	dD = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if k == dD {
		goto aH
	}
	goto aJ
p:
	cJ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cJ
	bW = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bW
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	d6 = m.G1
	bX = d6 + 172
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	bY = 0
	aa = d<<3 - 8
	ab = bY
	ac = bY
	ad = d - Z
	z = d<<(uint(Z)%32) - Z
	A = Z
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f6 = *(*int64)(unsafe.Add(a, uint32(d7+ab)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f6
	d8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = *(*int64)(unsafe.Add(a, uint32(d8+aa)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = o
	cK = o & -4294967296
	if base.B2i32(base.I32_wrap_i64(o) != 1)&base.B2i32(cK == -506806140928) == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	E = 1
	goto b
aM:
	E = bU
	goto b
D:
	bU = 1
	bV = Y + bU
	if d != bV {
		aF = aF + 8
		Y = bV
		goto af
	}
	goto aM
q:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if d0 != 1 {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if d1 != 0 {
		goto s
	}
	if bQ != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aH
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(d3) < uint32(d4) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
s:
	goto am
ag:
	bR = t + aG
	if uint32(bR) < uint32(y) {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aI = bR
	aJ = dY + y
	goto ah
ai:
	aK = t
	goto aj
ak:
	bT = aJ
	goto al
aP:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	d2 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto aP
	}
	goto aO
aQ:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	E = cB
	goto b
H:
	goto aQ
k:
	a3 = 1
	cx = 8
	cy = 2
	cz = ac + a3
	cA = ad - a3
	if uint32(cz) < uint32(cA) {
		aa = aa - cx
		ab = ab + cx
		ac = cz
		ad = cA
		z = z - cy
		A = A + cy
		goto aK
	}
	cB = a3
	goto H
I:
	cB = 0
	goto H
l:
	w = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cN = w & -4294967296
	if base.B2i32(base.I32_wrap_i64(w) == 1)|base.B2i32(cN != -506806140928) == 0 {
		goto aR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cN != -506806140928 {
		goto aS
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cm = fc - 16
	fd = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fd | 128
	fe = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cn = fe + ad<<3
	cP = *(*int64)(unsafe.Add(a, uint32(cn)))
	if uint64(cP) < 18446743571198377984 {
		goto c
	}
	N = base.I32_wrap_i64(cP)
	an = N & -1048576
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if ff != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+32))
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if fg == 0 {
		goto c
	}
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(fh)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto c
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if fi == 1 {
		goto aT
	}
aU:
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, fn, N, fp)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(cn))) = -506806140927
	fq = m.G0
	i = fq - 16
	m.G0 = i
	a0 = 1
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	fr = *(*int32)(unsafe.Add(a, uint32(co)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ft)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)+96))
	cq = cp + 92
	if a1 == cq {
		aq = a0
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cq == fu {
		goto aV
	}
aW:
	cr = z & 7
	if cr == 4 {
		aq = a0
		goto t
	}
	if cr == 0 {
		ap = z
		goto J
	}
	if z&1 != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fx
	m.StepsLeft = b - 1
	ao = Fn5996(m, l0, i+8)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto aY
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fy&16 != 0 {
		a2 = ao
		goto K
	}
	m.StepsLeft = b - 1
	fz = Fn5955(m, ao, l0)
	a = m.M
	b = m.StepsLeft
	a2 = fz
K:
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	fB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	ap = a2
J:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	cs = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ct
	if ap == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	fC = Fn6705(m, l0, j, i+8)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(i)))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = fE
	cv = fD
	cw = fC
a0:
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu
	aq = cw
t:
	m.G0 = i + 16
	if aq != 0 {
		goto k
	}
	goto I
aL:
	if cK != -506806140928 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b5 = er - 16
	es = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = es | 128
	et = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = et + ac<<3
	cM = *(*int64)(unsafe.Add(a, uint32(b6)))
	if uint64(cM) < 18446743571198377984 {
		goto d
	}
	K = base.I32_wrap_i64(cM)
	ag = K & -1048576
	eu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eu != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if ev == 0 {
		goto d
	}
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(ew)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto d
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if ex == 1 {
		goto a2
	}
a3:
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eC, K, eE)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(b6))) = -506806140927
	eF = m.G0
	g = eF - 16
	m.G0 = g
	aR = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	eG = *(*int32)(unsafe.Add(a, uint32(b7)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+96))
	b9 = b8 + 92
	if aS == b9 {
		aj = aR
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b9 == eJ {
		goto a4
	}
a5:
	ca = A & 7
	if ca == 4 {
		aj = aR
		goto u
	}
	if ca == 0 {
		ai = A
		goto L
	}
	if A&1 != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM
	m.StepsLeft = b - 1
	ah = Fn5996(m, l0, g+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto a7
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eN&16 != 0 {
		aT = ah
		goto M
	}
	m.StepsLeft = b - 1
	eO = Fn5955(m, ah, l0)
	a = m.M
	b = m.StepsLeft
	aT = eO
M:
	eP = *(*int32)(unsafe.Add(a, uint32(g)))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	ai = aT
L:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	cb = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cc
	if ai == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	eR = Fn6705(m, l0, j, g+8)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = eT
	ce = eS
	cf = eR
a9:
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd
	aj = cf
u:
	m.G0 = g + 16
	if aj != 0 {
		goto l
	}
	goto I
a1:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ-16)))
	b0 = ab + bZ
	cL = *(*int64)(unsafe.Add(a, uint32(b0)))
	if uint64(cL) < 18446743571198377984 {
		p = o
		goto e
	}
	J = base.I32_wrap_i64(cL)
	ae = J & -1048576
	ea = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ea != 0 {
		p = o
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	if eb == 0 {
		p = o
		goto e
	}
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(ec)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		p = o
		goto e
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if ed == 1 {
		goto ba
	}
bb:
	eh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eh, J, ej)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	p = f7
e:
	*(*int64)(unsafe.Add(a, uint32(b0))) = p
	if uint64(p) < 18446743571198377984 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if f == 0 {
		goto l
	}
	af = 1
	u = ac + int32(uint32(d9)>>21)
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	aM = B | af
	if b1 != aM {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(C) {
		goto bc
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+196))
	b3 = el + C
	if uint32(b3) < uint32(u) {
		goto v
	}
	aN = u + af
	aO = b3
bd:
	if uint32(u) < uint32(C) {
		goto be
	}
	aP = C
bf:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aP
	if uint32(aN) < uint32(aO) {
		goto bg
	}
	b4 = aN
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = b4 - aP
bi:
	goto l
ba:
	ee = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+68))
	eg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ef != eg {
		p = o
		goto e
	}
	goto bb
v:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if em != 1 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(aM&-1048576)))
	if en != 0 {
		goto w
	}
	if b1 != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aM
	ep = *(*int32)(unsafe.Add(a, uint32(f)+172))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ep) < uint32(eq) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
w:
	goto bi
bc:
	b2 = u + af
	if uint32(b2) < uint32(C) {
		goto v
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aN = b2
	aO = ek + C
	goto bd
be:
	aP = u
	goto bf
bg:
	b4 = aO
	goto bh
bl:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	eo = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto bl
	}
	goto bk
a2:
	ey = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+68))
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA+172)))
	if ez != eB {
		goto d
	}
	goto a3
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if eK != b7 {
		aj = aR
		goto u
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	eL = Fn1778(m, l0, int32(uint32(A)>>1), 0)
	a = m.M
	b = m.StepsLeft
	ai = eL
	goto L
a7:
	aT = 0
	goto M
a8:
	cd = cc
	ce = cb
	cf = 0
	goto a9
aR:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cg-16)))
	ch = cg + aa
	cO = *(*int64)(unsafe.Add(a, uint32(ch)))
	if uint64(cO) < 18446743571198377984 {
		q = w
		goto f
	}
	L = base.I32_wrap_i64(cO)
	al = L & -1048576
	eV = *(*int32)(unsafe.Add(a, uint32(al)))
	if eV != 0 {
		q = w
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(al)+32))
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	if eW == 0 {
		q = w
		goto f
	}
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(eX)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		q = w
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	if eY == 1 {
		goto bm
	}
bn:
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, e2, L, e4)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	q = f8
f:
	*(*int64)(unsafe.Add(a, uint32(ch))) = q
	if uint64(q) < 18446743571198377984 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(q)&-1048576)))
	if h == 0 {
		goto k
	}
	am = 1
	v = ad + int32(uint32(eU)>>21)
	ci = *(*int32)(unsafe.Add(a, uint32(h)+188))
	aV = ak | am
	if ci != aV {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(v) < uint32(D) {
		goto bo
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ck = e6 + D
	if uint32(ck) < uint32(v) {
		goto x
	}
	aW = v + am
	aX = ck
bp:
	if uint32(v) < uint32(D) {
		goto bq
	}
	aY = D
br:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aY
	if uint32(aW) < uint32(aX) {
		goto bs
	}
	cl = aW
bt:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cl - aY
bu:
	goto k
bm:
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+68))
	e1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if e0 != e1 {
		q = w
		goto f
	}
	goto bn
x:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if e7 != 1 {
		goto y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV&-1048576)))
	if e8 != 0 {
		goto y
	}
	if ci != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aV
	fa = *(*int32)(unsafe.Add(a, uint32(h)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(fa) < uint32(fb) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
y:
	goto bu
bo:
	cj = v + am
	if uint32(cj) < uint32(D) {
		goto x
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aW = cj
	aX = e5 + D
	goto bp
bq:
	aY = v
	goto br
bs:
	cl = aX
	goto bt
bx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	e9 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		goto bx
	}
	goto bw
aT:
	fj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+68))
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl+172)))
	if fk != fm {
		goto c
	}
	goto aU
aV:
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if fv != co {
		aq = a0
		goto t
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	fw = Fn1778(m, l0, int32(uint32(z)>>1), 0)
	a = m.M
	b = m.StepsLeft
	ap = fw
	goto J
aY:
	a2 = 0
	goto K
aZ:
	cu = ct
	cv = cs
	cw = 0
	goto a0
by:
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ga | -498216206336
	cF = 1
	goto ay
h:
	cS = 1
	cT = F + cS
	if int64(uint64(n)>>(uint(cR)%64)) != cT {
		F = cT
		G = G - cS
		goto at
	}
	goto by
au:
	m.StepsLeft = b - 1
	fL = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	fO = Fn1170(m, l0, j, F, a4)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fP = Fn1170(m, l0, j, G, a5)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto a
	}
	goto h
ax:
	m.StepsLeft = b - 1
	fQ = Fn1170(m, l0, j, F, a4)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fR = Fn1164(m, l0, j, G)
	a = m.M
	b = m.StepsLeft
	if fR != 0 {
		goto h
	}
	goto a
an:
	f0 = 8
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+8))))
	f2 = f1 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bb)+8)), uint32(f2))
	goto ao
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwXchgLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwSubLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwSubLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwSubLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwSubLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwAndLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwOrLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fG, c, fH, bL, bM, bN, G, T, fI, aE, fJ, fK, fL, aY, H int32
	var bO, fM, fN, aZ, aF, a0, aG, a1, fO, fP, bP, fQ, bQ, fR, bR, bS int32
	var fS, a2, bT, bU, bV, bW, bX, bY, U, a3, fT, aH, A, bZ, fU, aI int32
	var fV, fW, b0, fX, fY, fZ, f0, f1, f2, f3, f4, f5, V, b1, f6, b2 int32
	var b3, aJ, B, f7, f8, a4, b4, b5, b6, f9, b7, aK, ga, aL, gb, W int32
	var a5, b8, b9, ca, cb, a6, cc, cd, ce, gc, gd, f, cf, cg, I, ge int32
	var gf, ch, gg, gh, gi, gj, o, ci, a7, gk, gl, cj, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, X, ck, cl, cm, a8, gw, cn, gx, co, Y, cp int32
	var gy, cq, aM, gz, aN, gA, Z, a9, cr, cs, ct, cu, ba, cv, cw, cx int32
	var gB, gC, g, cy, cz, J, gD, gE, cA, gF, gG, gH, gI, p, cB, bb int32
	var gJ, gK, cC, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aa, cD, cE, cF int32
	var bc, gU, cG, gV, cH, ab, cI, gW, cJ, aO, gX, aP, gY, ac, bd, cK int32
	var cL, cM, cN, be, cO, cP, cQ, gZ, g0, h, cR, cS, K, g1, g2, cT int32
	var g3, g4, g5, g6, q, cU, bf, g7, g8, cV, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, ad, cW, cX, cY, bg, hi, cZ, hj, c0, ae, c1, c2, hk int32
	var c3, aQ, hl, aR, hm, af, bh, c4, c5, c6, c7, bi, c8, c9, da, hn int32
	var ho, i, db, dc, L, hp, hq, dd, hr, hs, ht, hu, r, de, bj, hv int32
	var hw, df, hx, hy, hz, hA, hB, hC, hD, hE, hF, ag, dg, dh, di, bk int32
	var hG, dj, hH, dk, ah, dl, dm, hI, dn, aS, hJ, aT, hK, ai, bl, do int32
	var dp, dq, dr, bm, ds, dt, du, hL, hM, j, dv, dw, N, hN, hO, dx int32
	var hP, hQ, hR, hS, s, dy, bn, hT, hU, dz, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, aj, dA, dB, dC, bo, h4, dD, h5, dE, ak, dF, h6, dG int32
	var aU, h7, aV, h8, al, bp, dH, dI, dJ, dK, bq, dL, dM, dN, h9, ia int32
	var k, dO, dP, O, ib, ic, dQ, id, ie, ig, ih, t, dR, br, ii, ij int32
	var dS, ik, il, im, in, io, ip, iq, ir, is, am, dT, dU, dV, bs, it int32
	var dW, iu, dX, an, dY, iv, dZ, d0, ao, bt, iw, bu, ix, l, d1, P int32
	var iy, iz, d2, iA, iB, iC, iD, u, d3, bv, iE, iF, d4, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, ap, d5, d6, d7, bw, iP, d8, iQ, d9, aq int32
	var ea, bx, ar, iR, by, as, iS, bz, eb, ec, iT, ed, ee, iU, iV, iW int32
	var v, ef, iX, eg, eh, w, ei, iY, iZ, ej, i0, i1, ek, el, em, en int32
	var eo, C, ep, i2, i3, eq, er, at, bA, i4, bB, i5, n, es, Q, i6 int32
	var i7, et, i8, i9, ja, jb, x, eu, bC, jc, jd, ev, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, au, ew, ex, ey, bD, jn, ez, jo, eA, av, eB int32
	var bE, aw, jp, bF, ax, jq, bG, eC, eD, jr, eE, eF, js, jt, ju, y int32
	var eG, jv, eH, eI, z, eJ, jw, jx, eK, jy, jz, eL, eM, eN, eO, eP int32
	var aW, d, jA, jB int32
	var eQ, eR, D, bH, aX, eS, eT, jC, ay, eU, eV, eW, eX, eY, eZ, jD int64
	var az, e0, e1, e2, e3, e4, e5, jE, aA, e6, e7, e8, e9, fa, fb, jF int64
	var aB, fc, fd, fe, ff, fg, fh, jG, aC, fi, fj, fk, fl, fm, fn, jH int64
	var aD, fo, fp, fq, fr, fs, jI, bI, ft, fu, fv, fw, fx, bJ, fy, R int64
	var fz, jJ, bK, fA, fB, fC, fD, fE, S int64
	var jK, E, fF, F float64
	_, _ = iX, jv
	e = 0
	fG = m.G0
	c = fG - 32
	m.G0 = c
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	if l1 != 0 {
		goto G
	}
	bM = 8637704
H:
	eQ = *(*int64)(unsafe.Add(a, uint32(bM)))
	bN = c + 24
	if eQ&-4294967296 != -498216206336 {
		goto w
	}
	G = base.I32_wrap_i64(eQ)
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(fI)))
	if base.B2i32(25493792 <= uint32(aE))&base.B2i32(uint32(aE) < 25494656) != 0 {
		aG = G
		a1 = T
		goto B
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if fJ&48 != 0 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL != 25437567 {
		aZ = G
		aF = aE
		a0 = T
		goto C
	}
	aY = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	H = Fn5120(m, aY)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto J
	}
K:
	if H == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aZ = H
	aF = fN
	a0 = bO
C:
	if uint32(aF) < 25493792 {
		goto w
	}
	if uint32(aF) < 25494656 {
		aG = aZ
		a1 = a0
		goto B
	}
w:
	bY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, bY)
	a = m.M
	b = m.StepsLeft
	U = bY
k:
	if U == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	a3 = l2 + 24
N:
	fT = m.G0
	aH = fT - 16
	m.G0 = aH
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if bZ != 0 {
		V = bZ
		goto l
	}
	m.StepsLeft = b - 1
	fU = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto O
	}
	aI = 0
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV-16))))
	if fW&8 == aI {
		V = aI
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ != 25489056 {
		V = aI
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if f0 == 0 {
		V = aI
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1)+8))))
	f3 = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	f4 = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	f5 = base.I32_div_u_s(f2-f3, f4)
	V = f5
l:
	D = *(*int64)(unsafe.Add(a, uint32(a3)))
	if D&-2147483648 == -541165879296 {
		goto P
	}
	bH = D & -4294967296
	if bH == -523986010112 {
		aX = 0
		goto x
	}
	if bH == -541165879296 {
		F = base.F64_convert_i32_s(base.I32_wrap_i64(D))
		goto m
	}
	if uint64(D) < 18446743528248705024 {
		goto Q
	}
	if bH != -489626271744 {
		goto D
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if b1&2048 == 0 {
		goto D
	}
	F = base.F64_convert_i32_u(int32(uint32(b1) >> 16))
m:
	if base.F64_lt(F, float64(0))|base.F64_ge(F, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aJ = 0
y:
	m.G0 = aH + 16
	if aJ == 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	b4 = 25494368
	if uint32(a4) < uint32(b4) {
		goto T
	}
	b5 = b4
U:
	if uint32(a4) < 25494080 {
		goto V
	}
	b6 = b5
W:
	f9 = base.I32_div_s(a4-b6, int32(24))
	switch f9 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	bM = l2 + bL
	goto H
L:
	bX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, bX)
	a = m.M
	b = m.StepsLeft
	U = bX
	goto k
B:
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO-16))))
	if fP&8 != 0 {
		goto n
	}
	eR = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	if eR&-4294967296 == -515396075520 {
		goto n
	}
	bP = base.I32_wrap_i64(eR)
	if bP == 0 {
		goto n
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+40))))
	if fQ&8 == 0 {
		goto n
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, bQ)
	a = m.M
	b = m.StepsLeft
	U = bQ
	goto k
J:
	if aY != H {
		aY = H
		goto I
	}
	goto K
n:
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	bR = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(bR) < 25494080)|base.B2i32(25494368 <= uint32(bR)) == 0 {
		bS = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, bS)
		a = m.M
		b = m.StepsLeft
		U = bS
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	bT = 25494368
	if uint32(a2) < uint32(bT) {
		goto af
	}
	bU = bT
ag:
	if uint32(a2) < 25494080 {
		goto ah
	}
	bV = bU
ai:
	bW = base.I32_div_s(a2-bV, int32(24))
	if base.B2i32(uint32(bW) < 6)|base.B2i32(uint32(bW-9) < 2) != 0 {
		goto aj
	}
	goto w
af:
	bU = 25494080
	goto ag
ah:
	bV = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bN))) = aG
	U = 1
	goto k
M:
	a3 = 8637704
	goto N
O:
	b3 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, b3)
	a = m.M
	b = m.StepsLeft
	aJ = b3
	goto y
x:
	if uint64(base.I64_extend_i32_u(V)) <= uint64(aX) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+12))) = uint32(aX)
	aJ = 1
	goto y
P:
	aX = D & 2147483647
	goto x
R:
	aX = base.I64_trunc_sat_f64_u(F)
	goto x
Q:
	E = base.F64_reinterpret_i64(D)
al:
	if base.F64_eq(E, float64(0)) != 0 {
		F = float64(0)
		goto m
	}
	if base.F64_eq(E, E) != 0 {
		goto am
	}
	fF = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		F = fF
		goto m
	}
	F = base.F64_add(base.F64_trunc(E), float64(0))
	goto m
D:
	m.StepsLeft = b - 1
	f6 = Fn1672(m, l0, a3, aH+8)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto S
	}
	jK = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	E = jK
	goto al
am:
	fF = E
	goto an
ak:
	b2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, b2)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto y
j:
	d = 1
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto ao
	}
	er = l2 + 32
ap:
	m.StepsLeft = b - 1
	at = Fn5385(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		d = e
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bA == 0 {
		goto aq
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(bA) < 3 {
		goto ar
	}
	bB = i4
as:
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(bB))))
	if bA != 1 {
		goto at
	}
	bK = fz
au:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if i5&8 != 0 {
		goto av
	}
	fA = bK
aw:
	fB = fA
ax:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if es != 0 {
		goto ay
	}
	Q = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		x = Q
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if fC&-4294967296 == -515396075520 {
		x = Q
		goto b
	}
	et = base.I32_wrap_i64(fC)
	if et == 0 {
		x = Q
		goto b
	}
	fD = *(*int64)(unsafe.Add(a, uint32(et+40)))
	if base.B2i32(fD&8 == 0) == 0 {
		goto az
	}
	if fD&16 == 0 {
		x = Q
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if i8 != 0 {
		x = Q
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if i9 != 0 {
		x = Q
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if ja != 0 {
		x = 1
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	x = base.B2i32(jb != 0)
b:
	eu = x
aA:
	if eu != 0 {
		goto aB
	}
	bC = 596
	jc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		av = bC
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n+16)))
	je = *(*int32)(unsafe.Add(a, uint32(ev)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		av = bC
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if jh == 0 {
		av = bC
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ev+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(n+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	au = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aC
	}
	ew = 25494368
	if uint32(au) < uint32(ew) {
		goto aD
	}
	ex = ew
aE:
	if uint32(au) < 25494080 {
		goto aF
	}
	ey = ex
aG:
	bD = base.I32_div_s(au-ey, int32(24))
	if base.B2i32(14 < uint32(bD))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bD)%32))&1 == 0) != 0 {
		goto aH
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[8])))
	ez = jn
aI:
	jo = base.I32_div_u_s(jj-jk, ez)
	eA = jo
aJ:
	if uint32(eq) < uint32(eA) {
		goto aK
	}
	av = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, av, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto aL
	}
	d0 = l2 + 32
aM:
	m.StepsLeft = b - 1
	ao = Fn5385(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		d = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bt == 0 {
		goto aN
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bt) < 3 {
		goto aO
	}
	bu = iw
aP:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto aQ
	}
	bI = fs
aR:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ix&8 != 0 {
		goto aS
	}
	ft = bI
aT:
	fu = ft
aU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if d1 != 0 {
		goto aV
	}
	P = 0
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy-16))))
	if iz&8 != 0 {
		u = P
		goto c
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if fv&-4294967296 == -515396075520 {
		u = P
		goto c
	}
	d2 = base.I32_wrap_i64(fv)
	if d2 == 0 {
		u = P
		goto c
	}
	fw = *(*int64)(unsafe.Add(a, uint32(d2+40)))
	if base.B2i32(fw&8 == 0) == 0 {
		goto aW
	}
	if fw&16 == 0 {
		u = P
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if iA != 0 {
		u = P
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if iB != 0 {
		u = P
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if iC != 0 {
		u = 1
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	u = base.B2i32(iD != 0)
c:
	d3 = u
aX:
	if d3 != 0 {
		goto aY
	}
	bv = 596
	iE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		aq = bv
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI != 25489056 {
		aq = bv
		goto p
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if iJ == 0 {
		aq = bv
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	iL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iK)+8))))
	iM = *(*int32)(unsafe.Add(a, uint32(l+32)))
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ap = *(*int32)(unsafe.Add(a, uint32(iO)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto aZ
	}
	d5 = 25494368
	if uint32(ap) < uint32(d5) {
		goto a0
	}
	d6 = d5
a1:
	if uint32(ap) < 25494080 {
		goto a2
	}
	d7 = d6
a3:
	bw = base.I32_div_s(ap-d7, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[8])))
	d8 = iP
a5:
	iQ = base.I32_div_u_s(iL-iM, d8)
	d9 = iQ
a6:
	if uint32(dZ) < uint32(d9) {
		goto a7
	}
	aq = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto a8
	}
	aU = l2 + 32
a9:
	fm = *(*int64)(unsafe.Add(a, uint32(aU)))
	if fm&-4294967296 == -541165879296 {
		goto ba
	}
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	fn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 18446743528248705024 <= uint64(fn) {
		goto bb
	}
	aD = fn
bc:
	al = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(al) < 1023)|base.B2i32(1106 < uint32(al)) != 0 {
		goto bd
	}
	bp = (al - 1023) & 65535
	dH = 52
	if 1076 <= uint32(al) {
		goto be
	}
	fo = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dH-bp)) % 64))
bf:
	dI = base.I32_wrap_i64(fo)
	dJ = 1
	dK = dJ << (uint(bp) % 32)
	if uint32(al) < 1055 {
		goto bg
	}
	bq = dI
bh:
	if aD < 0 {
		goto bi
	}
	dL = bq
bj:
	dM = dL
bk:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dM
	dN = 1
bl:
	m.G0 = aV + 16
	if dN == 0 {
		d = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = h9
	dO = ia
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if dP != 0 {
		goto bn
	}
	O = 0
	ib = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib-16))))
	if ic&8 != 0 {
		t = O
		goto d
	}
	fp = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if fp&-4294967296 == -515396075520 {
		t = O
		goto d
	}
	dQ = base.I32_wrap_i64(fp)
	if dQ == 0 {
		t = O
		goto d
	}
	fq = *(*int64)(unsafe.Add(a, uint32(dQ+40)))
	if base.B2i32(fq&8 == 0) == 0 {
		goto bo
	}
	if fq&16 == 0 {
		t = O
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if id != 0 {
		t = O
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ie != 0 {
		t = O
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if ig != 0 {
		t = 1
		goto d
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(ih != 0)
d:
	dR = t
bp:
	if dR != 0 {
		goto bq
	}
	br = 596
	ii = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 == 0 {
		an = br
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ik = *(*int32)(unsafe.Add(a, uint32(dS)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im != 25489056 {
		an = br
		goto q
	}
	in = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if in == 0 {
		an = br
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(dS+16)))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	iq = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	am = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(uint32(am) < 25493792)|base.B2i32(25494656 <= uint32(am)) != 0 {
		goto br
	}
	dT = 25494368
	if uint32(am) < uint32(dT) {
		goto bs
	}
	dU = dT
bt:
	if uint32(am) < 25494080 {
		goto bu
	}
	dV = dU
bv:
	bs = base.I32_div_s(am-dV, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto bw
	}
	it = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[8])))
	dW = it
bx:
	iu = base.I32_div_u_s(ip-iq, dW)
	dX = iu
by:
	if uint32(dG) < uint32(dX) {
		goto bz
	}
	an = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto bA
	}
	aS = l2 + 32
bB:
	fg = *(*int64)(unsafe.Add(a, uint32(aS)))
	if fg&-4294967296 == -541165879296 {
		goto bC
	}
	hJ = m.G0
	aT = hJ - 16
	m.G0 = aT
	fh = *(*int64)(unsafe.Add(a, uint32(aS)))
	if 18446743528248705024 <= uint64(fh) {
		goto bD
	}
	aC = fh
bE:
	ai = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1106 < uint32(ai)) != 0 {
		goto bF
	}
	bl = (ai - 1023) & 65535
	do = 52
	if 1076 <= uint32(ai) {
		goto bG
	}
	fi = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(do-bl)) % 64))
bH:
	dp = base.I32_wrap_i64(fi)
	dq = 1
	dr = dq << (uint(bl) % 32)
	if uint32(ai) < 1055 {
		goto bI
	}
	bm = dp
bJ:
	if aC < 0 {
		goto bK
	}
	ds = bm
bL:
	dt = ds
bM:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dt
	du = 1
bN:
	m.G0 = aT + 16
	if du == 0 {
		d = e
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = hL
	dv = hM
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dw != 0 {
		goto bP
	}
	N = 0
	hN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN-16))))
	if hO&8 != 0 {
		s = N
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if fj&-4294967296 == -515396075520 {
		s = N
		goto e
	}
	dx = base.I32_wrap_i64(fj)
	if dx == 0 {
		s = N
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(fk&8 == 0) == 0 {
		goto bQ
	}
	if fk&16 == 0 {
		s = N
		goto e
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if hP != 0 {
		s = N
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if hQ != 0 {
		s = N
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if hR != 0 {
		s = 1
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(hS != 0)
e:
	dy = s
bR:
	if dy != 0 {
		goto bS
	}
	bn = 596
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT-16))))
	if hU&8 == 0 {
		ak = bn
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hV = *(*int32)(unsafe.Add(a, uint32(dz)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX != 25489056 {
		ak = bn
		goto r
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if hY == 0 {
		ak = bn
		goto r
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	aj = *(*int32)(unsafe.Add(a, uint32(h3)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bT
	}
	dA = 25494368
	if uint32(aj) < uint32(dA) {
		goto bU
	}
	dB = dA
bV:
	if uint32(aj) < 25494080 {
		goto bW
	}
	dC = dB
bX:
	bo = base.I32_div_s(aj-dC, int32(24))
	if base.B2i32(14 < uint32(bo))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bo)%32))&1 == 0) != 0 {
		goto bY
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[8])))
	dD = h4
bZ:
	h5 = base.I32_div_u_s(h0-h1, dD)
	dE = h5
b0:
	if uint32(dn) < uint32(dE) {
		goto b1
	}
	ak = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto b2
	}
	aQ = l2 + 32
b3:
	fa = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if fa&-4294967296 == -541165879296 {
		goto b4
	}
	hl = m.G0
	aR = hl - 16
	m.G0 = aR
	fb = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if 18446743528248705024 <= uint64(fb) {
		goto b5
	}
	aB = fb
b6:
	af = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto b7
	}
	bh = (af - 1023) & 65535
	c4 = 52
	if 1076 <= uint32(af) {
		goto b8
	}
	fc = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c4-bh)) % 64))
b9:
	c5 = base.I32_wrap_i64(fc)
	c6 = 1
	c7 = c6 << (uint(bh) % 32)
	if uint32(af) < 1055 {
		goto ca
	}
	bi = c5
cb:
	if aB < 0 {
		goto cc
	}
	c8 = bi
cd:
	c9 = c8
ce:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c9
	da = 1
cf:
	m.G0 = aR + 16
	if da == 0 {
		d = e
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = hn
	db = ho
cg:
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dc != 0 {
		goto ch
	}
	L = 0
	hp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp-16))))
	if hq&8 != 0 {
		r = L
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if fd&-4294967296 == -515396075520 {
		r = L
		goto f
	}
	dd = base.I32_wrap_i64(fd)
	if dd == 0 {
		r = L
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(dd+40)))
	if base.B2i32(fe&8 == 0) == 0 {
		goto ci
	}
	if fe&16 == 0 {
		r = L
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if hr != 0 {
		r = L
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if hs != 0 {
		r = L
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if ht != 0 {
		r = 1
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(hu != 0)
f:
	de = r
cj:
	if de != 0 {
		goto ck
	}
	bj = 596
	hv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == 0 {
		ah = bj
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(i+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(df)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		ah = bj
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if hA == 0 {
		ah = bj
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(df+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(i+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	ag = *(*int32)(unsafe.Add(a, uint32(hF)))
	if base.B2i32(uint32(ag) < 25493792)|base.B2i32(25494656 <= uint32(ag)) != 0 {
		goto cl
	}
	dg = 25494368
	if uint32(ag) < uint32(dg) {
		goto cm
	}
	dh = dg
cn:
	if uint32(ag) < 25494080 {
		goto co
	}
	di = dh
cp:
	bk = base.I32_div_s(ag-di, int32(24))
	if base.B2i32(14 < uint32(bk))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bk)%32))&1 == 0) != 0 {
		goto cq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[8])))
	dj = hG
cr:
	hH = base.I32_div_u_s(hC-hD, dj)
	dk = hH
cs:
	if uint32(c3) < uint32(dk) {
		goto ct
	}
	ah = 596
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ah, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cu
	}
	aO = l2 + 32
cv:
	e4 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if e4&-4294967296 == -541165879296 {
		goto cw
	}
	gX = m.G0
	aP = gX - 16
	m.G0 = aP
	e5 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(e5) {
		goto cx
	}
	aA = e5
cy:
	ac = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto cz
	}
	bd = (ac - 1023) & 65535
	cK = 52
	if 1076 <= uint32(ac) {
		goto cA
	}
	e6 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cK-bd)) % 64))
cB:
	cL = base.I32_wrap_i64(e6)
	cM = 1
	cN = cM << (uint(bd) % 32)
	if uint32(ac) < 1055 {
		goto cC
	}
	be = cL
cD:
	if aA < 0 {
		goto cE
	}
	cO = be
cF:
	cP = cO
cG:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cP
	cQ = 1
cH:
	m.G0 = aP + 16
	if cQ == 0 {
		d = e
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = gZ
	cR = g0
cI:
	cS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cS != 0 {
		goto cJ
	}
	K = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1-16))))
	if g2&8 != 0 {
		q = K
		goto g
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if e7&-4294967296 == -515396075520 {
		q = K
		goto g
	}
	cT = base.I32_wrap_i64(e7)
	if cT == 0 {
		q = K
		goto g
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(cT+40)))
	if base.B2i32(e8&8 == 0) == 0 {
		goto cK
	}
	if e8&16 == 0 {
		q = K
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if g3 != 0 {
		q = K
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if g4 != 0 {
		q = K
		goto g
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if g5 != 0 {
		q = 1
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(g6 != 0)
g:
	cU = q
cL:
	if cU != 0 {
		goto cM
	}
	bf = 596
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 == 0 {
		ae = bf
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb != 25489056 {
		ae = bf
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if hc == 0 {
		ae = bf
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hd)+8))))
	hf = *(*int32)(unsafe.Add(a, uint32(h+32)))
	hg = *(*int32)(unsafe.Add(a, uint32(h)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	ad = *(*int32)(unsafe.Add(a, uint32(hh)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto cN
	}
	cW = 25494368
	if uint32(ad) < uint32(cW) {
		goto cO
	}
	cX = cW
cP:
	if uint32(ad) < 25494080 {
		goto cQ
	}
	cY = cX
cR:
	bg = base.I32_div_s(ad-cY, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto cS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	cZ = hi
cT:
	hj = base.I32_div_u_s(he-hf, cZ)
	c0 = hj
cU:
	if uint32(cJ) < uint32(c0) {
		goto cV
	}
	ae = 596
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto cW
	}
	aM = l2 + 32
cX:
	eY = *(*int64)(unsafe.Add(a, uint32(aM)))
	if eY&-4294967296 == -541165879296 {
		goto cY
	}
	gz = m.G0
	aN = gz - 16
	m.G0 = aN
	eZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(eZ) {
		goto cZ
	}
	az = eZ
c0:
	Z = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(Z) < 1023)|base.B2i32(1106 < uint32(Z)) != 0 {
		goto c1
	}
	a9 = (Z - 1023) & 65535
	cr = 52
	if 1076 <= uint32(Z) {
		goto c2
	}
	e0 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cr-a9)) % 64))
c3:
	cs = base.I32_wrap_i64(e0)
	ct = 1
	cu = ct << (uint(a9) % 32)
	if uint32(Z) < 1055 {
		goto c4
	}
	ba = cs
c5:
	if az < 0 {
		goto c6
	}
	cv = ba
c7:
	cw = cv
c8:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cw
	cx = 1
c9:
	m.G0 = aN + 16
	if cx == 0 {
		d = e
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = gB
	cy = gC
da:
	cz = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cz != 0 {
		goto db
	}
	J = 0
	gD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD-16))))
	if gE&8 != 0 {
		p = J
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if e1&-4294967296 == -515396075520 {
		p = J
		goto h
	}
	cA = base.I32_wrap_i64(e1)
	if cA == 0 {
		p = J
		goto h
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(e2&8 == 0) == 0 {
		goto dc
	}
	if e2&16 == 0 {
		p = J
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if gF != 0 {
		p = J
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if gG != 0 {
		p = J
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if gH != 0 {
		p = 1
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(gI != 0)
h:
	cB = p
dd:
	if cB != 0 {
		goto de
	}
	bb = 596
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ-16))))
	if gK&8 == 0 {
		ab = bb
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(cC)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	if gN != 25489056 {
		ab = bb
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gO == 0 {
		ab = bb
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gP)+8))))
	gR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	if base.B2i32(uint32(aa) < 25493792)|base.B2i32(25494656 <= uint32(aa)) != 0 {
		goto df
	}
	cD = 25494368
	if uint32(aa) < uint32(cD) {
		goto dg
	}
	cE = cD
dh:
	if uint32(aa) < 25494080 {
		goto di
	}
	cF = cE
dj:
	bc = base.I32_div_s(aa-cF, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto dk
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[8])))
	cG = gU
dl:
	gV = base.I32_div_u_s(gQ-gR, cG)
	cH = gV
dm:
	if uint32(cq) < uint32(cH) {
		goto dn
	}
	ab = 596
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ab, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 2 {
		goto do
	}
	aK = l2 + 32
dp:
	eS = *(*int64)(unsafe.Add(a, uint32(aK)))
	if eS&-4294967296 == -541165879296 {
		goto dq
	}
	ga = m.G0
	aL = ga - 16
	m.G0 = aL
	eT = *(*int64)(unsafe.Add(a, uint32(aK)))
	if 18446743528248705024 <= uint64(eT) {
		goto dr
	}
	ay = eT
ds:
	W = base.I32_wrap_i64(int64(uint64(ay)>>52)) & 2047
	if base.B2i32(uint32(W) < 1023)|base.B2i32(1106 < uint32(W)) != 0 {
		goto dt
	}
	a5 = (W - 1023) & 65535
	b8 = 52
	if 1076 <= uint32(W) {
		goto du
	}
	eU = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(b8-a5)) % 64))
dv:
	b9 = base.I32_wrap_i64(eU)
	ca = 1
	cb = ca << (uint(a5) % 32)
	if uint32(W) < 1055 {
		goto dw
	}
	a6 = b9
dx:
	if ay < 0 {
		goto dy
	}
	cc = a6
dz:
	cd = cc
dA:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	ce = 1
dB:
	m.G0 = aL + 16
	if ce == 0 {
		d = e
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = gc
	cf = gd
dC:
	cg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cg != 0 {
		goto dD
	}
	I = 0
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge-16))))
	if gf&8 != 0 {
		o = I
		goto i
	}
	eV = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eV&-4294967296 == -515396075520 {
		o = I
		goto i
	}
	ch = base.I32_wrap_i64(eV)
	if ch == 0 {
		o = I
		goto i
	}
	eW = *(*int64)(unsafe.Add(a, uint32(ch+40)))
	if base.B2i32(eW&8 == 0) == 0 {
		goto dE
	}
	if eW&16 == 0 {
		o = I
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gg != 0 {
		o = I
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gh != 0 {
		o = I
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gi != 0 {
		o = 1
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(gj != 0)
i:
	ci = o
dF:
	if ci != 0 {
		goto dG
	}
	a7 = 596
	gk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk-16))))
	if gl&8 == 0 {
		Y = a7
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != 25489056 {
		Y = a7
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gq == 0 {
		Y = a7
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gr)+8))))
	gt = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	X = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto dH
	}
	ck = 25494368
	if uint32(X) < uint32(ck) {
		goto dI
	}
	cl = ck
dJ:
	if uint32(X) < 25494080 {
		goto dK
	}
	cm = cl
dL:
	a8 = base.I32_div_s(X-cm, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[8])))
	cn = gw
dN:
	gx = base.I32_div_u_s(gs-gt, cn)
	co = gx
dO:
	if uint32(b7) < uint32(co) {
		goto dP
	}
	Y = 596
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Y, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	b5 = 25494080
	goto U
V:
	b6 = 25493792
	goto W
do:
	aK = 8637704
	goto dp
dq:
	f = B
	cf = base.I32_wrap_i64(eS)
	goto dC
dr:
	m.StepsLeft = b - 1
	gb = Fn1672(m, l0, aK, aL+8)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		ce = 0
		goto dB
	}
	jC = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ay = jC
	goto ds
dt:
	cd = 0
	goto dA
du:
	eU = ay << (uint(base.I64_extend_i32_u(a5-b8)) % 64)
	goto dv
dw:
	a6 = int32(int64(b9&(cb-ca)) + int64(cb))
	goto dx
dy:
	cc = 0 - a6
	goto dz
dP:
	eX = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if eX&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cp = base.I32_wrap_i64(eX)
	if cp == 0 {
		d = e
		goto a
	}
	gy = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint32(cp+b7)), 255, base.Ui32(cf)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(gy))&4294967295 | -541165879296
	goto j
dD:
	co = cg
	goto dO
dE:
	ci = 1
	goto dF
dG:
	Y = 602
	goto v
dM:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	cn = 1
	goto dN
dI:
	cl = 25494080
	goto dJ
dK:
	cm = 25493792
	goto dL
cW:
	aM = 8637704
	goto cX
cY:
	g = B
	cy = base.I32_wrap_i64(eY)
	goto da
cZ:
	m.StepsLeft = b - 1
	gA = Fn1672(m, l0, aM, aN+8)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		cx = 0
		goto c9
	}
	jD = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	az = jD
	goto c0
c1:
	cw = 0
	goto c8
c2:
	e0 = az << (uint(base.I64_extend_i32_u(a9-cr)) % 64)
	goto c3
c4:
	ba = int32(int64(cs&(cu-ct)) + int64(cu))
	goto c5
c6:
	cv = 0 - ba
	goto c7
dn:
	e3 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e3&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	cI = base.I32_wrap_i64(e3)
	if cI == 0 {
		d = e
		goto a
	}
	gW = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint32(cI+cq)), 255, base.Ui32(cy)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gW) | -541165879296
	goto j
db:
	cH = cz
	goto dm
dc:
	cB = 1
	goto dd
de:
	ab = 602
	goto u
dk:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
df:
	cG = 1
	goto dl
dg:
	cE = 25494080
	goto dh
di:
	cF = 25493792
	goto dj
cu:
	aO = 8637704
	goto cv
cw:
	h = B
	cR = base.I32_wrap_i64(e4)
	goto cI
cx:
	m.StepsLeft = b - 1
	gY = Fn1672(m, l0, aO, aP+8)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		cQ = 0
		goto cH
	}
	jE = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aA = jE
	goto cy
cz:
	cP = 0
	goto cG
cA:
	e6 = aA << (uint(base.I64_extend_i32_u(bd-cK)) % 64)
	goto cB
cC:
	be = int32(int64(cL&(cN-cM)) + int64(cN))
	goto cD
cE:
	cO = 0 - be
	goto cF
cV:
	e9 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if e9&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c1 = base.I32_wrap_i64(e9)
	if c1 == 0 {
		d = e
		goto a
	}
	c2 = 1
	hk = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint32(c1+cJ<<(uint(c2)%32))), 65535, base.Ui32(cR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(hk))&4294967295 | -541165879296
	d = c2
	goto a
cJ:
	c0 = cS
	goto cU
cK:
	cU = 1
	goto cL
cM:
	ae = 602
	goto t
cS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	cZ = 1
	goto cT
cO:
	cX = 25494080
	goto cP
cQ:
	cY = 25493792
	goto cR
b2:
	aQ = 8637704
	goto b3
b4:
	i = B
	db = base.I32_wrap_i64(fa)
	goto cg
b5:
	m.StepsLeft = b - 1
	hm = Fn1672(m, l0, aQ, aR+8)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		da = 0
		goto cf
	}
	jF = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aB = jF
	goto b6
b7:
	c9 = 0
	goto ce
b8:
	fc = aB << (uint(base.I64_extend_i32_u(bh-c4)) % 64)
	goto b9
ca:
	bi = int32(int64(c5&(c7-c6)) + int64(c7))
	goto cb
cc:
	c8 = 0 - bi
	goto cd
ct:
	ff = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if ff&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dl = base.I32_wrap_i64(ff)
	if dl == 0 {
		d = e
		goto a
	}
	dm = 1
	hI = int32(base.AtomicRmwXorLane(unsafe.Add(a, uint32(dl+c3<<(uint(dm)%32))), 65535, base.Ui32(db)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(hI) | -541165879296
	d = dm
	goto a
ch:
	dk = dc
	goto cs
ci:
	de = 1
	goto cj
ck:
	ah = 602
	goto s
cq:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dj = 1
	goto cr
cm:
	dh = 25494080
	goto cn
co:
	di = 25493792
	goto cp
bA:
	aS = 8637704
	goto bB
bC:
	j = B
	dv = base.I32_wrap_i64(fg)
	goto bO
bD:
	m.StepsLeft = b - 1
	hK = Fn1672(m, l0, aS, aT+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		du = 0
		goto bN
	}
	jG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	aC = jG
	goto bE
bF:
	dt = 0
	goto bM
bG:
	fi = aC << (uint(base.I64_extend_i32_u(bl-do)) % 64)
	goto bH
bI:
	bm = int32(int64(dp&(dr-dq)) + int64(dr))
	goto bJ
bK:
	ds = 0 - bm
	goto bL
b1:
	fl = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if fl&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dF = base.I32_wrap_i64(fl)
	if dF == 0 {
		d = e
		goto a
	}
	h6 = int32(base.AtomicRmwXorU32((*uint32)(unsafe.Add(a, uint32(dF+dn<<2))), base.Ui32(dv)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h6) | -541165879296
	goto j
bP:
	dE = dw
	goto b0
bQ:
	dy = 1
	goto bR
bS:
	ak = 602
	goto r
bY:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dD = 1
	goto bZ
bU:
	dB = 25494080
	goto bV
bW:
	dC = 25493792
	goto bX
a8:
	aU = 8637704
	goto a9
ba:
	k = B
	dO = base.I32_wrap_i64(fm)
	goto bm
bb:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, aU, aV+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		dN = 0
		goto bl
	}
	jH = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	aD = jH
	goto bc
bd:
	dM = 0
	goto bk
be:
	fo = aD << (uint(base.I64_extend_i32_u(bp-dH)) % 64)
	goto bf
bg:
	bq = int32(int64(dI&(dK-dJ)) + int64(dK))
	goto bh
bi:
	dL = 0 - bq
	goto bj
bz:
	fr = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fr&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dY = base.I32_wrap_i64(fr)
	if dY == 0 {
		d = e
		goto a
	}
	iv = int32(base.AtomicRmwXorU32((*uint32)(unsafe.Add(a, uint32(dY+dG<<2))), base.Ui32(dO)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(iv)
	goto j
bn:
	dX = dP
	goto by
bo:
	dR = 1
	goto bp
bq:
	an = 602
	goto q
bw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dW = 1
	goto bx
bs:
	dU = 25494080
	goto bt
bu:
	dV = 25493792
	goto bv
aL:
	d0 = 8637704
	goto aM
aN:
	fu = 0
	goto aU
aO:
	bu = ao + 8
	goto aP
aQ:
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bI = jI<<32 | fs
	goto aR
aS:
	ft = 0 - bI
	goto aT
a7:
	fx = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if fx&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	ea = base.I32_wrap_i64(fx)
	if ea == 0 {
		d = e
		goto a
	}
	bx = 0
	bJ = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint32(ea+dZ<<3))), base.Ui64(fu)))
	fy = bJ >> 63
	R = bJ ^ fy - fy
	if R == 0 {
		goto dQ
	}
	iX = base.B2i32(uint64(R) < 4294967296)
	if uint64(R) < 4294967296 {
		goto dR
	}
	eg = 2
dS:
	eh = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, eg, eh, bx)
	a = m.M
	b = m.StepsLeft
	if w == eh {
		eo = bx
		goto dT
	}
	ei = w + 8
	iY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(iZ) < 3 {
		goto dU
	}
	ej = iY
dV:
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(R)
	if uint64(R) < 4294967296 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(i1) < 3 {
		goto dX
	}
	ek = i0
dY:
	el = ek
	em = base.I32_wrap_i64(int64(uint64(R) >> 32))
	en = w
dZ:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
	eo = en
dT:
	C = eo
E:
	ep = 0
	if base.B2i32(C == ep)|base.B2i32(0 <= bJ) == ep {
		goto d0
	}
	if C == 0 {
		d = e
		goto a
	}
d1:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(C) | -493921239040
	goto j
aV:
	d9 = d1
	goto a6
aW:
	d3 = 1
	goto aX
aY:
	aq = 602
	goto p
a4:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d8 = 1
	goto a5
a0:
	d6 = 25494080
	goto a1
a2:
	d7 = 25493792
	goto a3
dQ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1313)))
	if uint32(bx) < uint32(iR) {
		goto d2
	}
	m.StepsLeft = b - 1
	iW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = iW
z:
	if v == 0 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	ef = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ef))
	el = v
	em = ef
	en = v
	goto dZ
d2:
	by = ar + 1424
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	iS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = bz + 24
	if !(uint32(eb) <= uint32(iS)) {
		m.StepsLeft = b - 1
		iV = Fn3395(m, l0, 1, 42, 16, by)
		a = m.M
		b = m.StepsLeft
		v = iV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = by | ec
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+1440))
	ed = iT + ec
	*(*int32)(unsafe.Add(a, uint32(ar)+1440)) = ed
	ee = bz + 8
	if ed != 200 {
		v = ee
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(ar)+1432)) = iU
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = by
	v = ee
	goto z
d3:
	C = 0
	goto E
dR:
	eg = 1
	goto dS
dU:
	ej = ei
	goto dV
dW:
	C = w
	goto E
dX:
	ek = ei
	goto dY
d0:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	i3 = i2 | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(i3))
	goto d1
ao:
	er = 8637704
	goto ap
aq:
	fB = 0
	goto ax
ar:
	bB = at + 8
	goto as
at:
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(bB)+4)))
	bK = jJ<<32 | fz
	goto au
av:
	fA = 0 - bK
	goto aw
aK:
	fE = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if fE&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eB = base.I32_wrap_i64(fE)
	if eB == 0 {
		d = e
		goto a
	}
	bE = 0
	S = int64(base.AtomicRmwXorU64((*uint64)(unsafe.Add(a, uint32(eB+eq<<3))), base.Ui64(fB)))
	if S == 0 {
		goto d4
	}
	jv = base.B2i32(uint64(S) < 4294967296)
	if uint64(S) < 4294967296 {
		goto d5
	}
	eH = 2
d6:
	eI = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, eH, eI, bE)
	a = m.M
	b = m.StepsLeft
	if z == eI {
		eP = bE
		goto d7
	}
	eJ = z + 8
	jw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jx) < 3 {
		goto d8
	}
	eK = jw
d9:
	*(*uint32)(unsafe.Add(a, uint32(eK))) = uint32(S)
	if uint64(S) < 4294967296 {
		goto ea
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(jz) < 3 {
		goto eb
	}
	eL = jy
ec:
	eM = eL
	eN = base.I32_wrap_i64(int64(uint64(S) >> 32))
	eO = z
ed:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eP = eO
d7:
	aW = eP
F:
	if aW == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aW) | -493921239040
	goto j
ay:
	eA = es
	goto aJ
az:
	eu = 1
	goto aA
aB:
	av = 602
	goto o
aH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ez = 1
	goto aI
aD:
	ex = 25494080
	goto aE
aF:
	ey = 25493792
	goto aG
d4:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1313)))
	if uint32(bE) < uint32(jp) {
		goto ee
	}
	m.StepsLeft = b - 1
	ju = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = ju
A:
	if y == 0 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(eG))
	eM = y
	eN = eG
	eO = y
	goto ed
ee:
	bF = aw + 1424
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	eC = bG + 24
	if !(uint32(eC) <= uint32(jq)) {
		m.StepsLeft = b - 1
		jt = Fn3395(m, l0, 1, 42, 16, bF)
		a = m.M
		b = m.StepsLeft
		y = jt
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | eD
	jr = *(*int32)(unsafe.Add(a, uint32(aw)+1440))
	eE = jr + eD
	*(*int32)(unsafe.Add(a, uint32(aw)+1440)) = eE
	eF = bG + 8
	if eE != 200 {
		y = eF
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	*(*int32)(unsafe.Add(a, uint32(aw)+1432)) = js
	*(*int32)(unsafe.Add(a, uint32(ax)+156)) = bF
	y = eF
	goto A
ef:
	aW = 0
	goto F
d5:
	eH = 1
	goto d6
d8:
	eK = eJ
	goto d9
ea:
	aW = z
	goto F
eb:
	eL = eJ
	goto ec
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	var T uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e2, b, e3, e4, e5, p, e6, g, aO, aP, e7, e8, U, G, aQ, e9 int32
	var aR, aS, H, fa, aT, aU, aV, aW, V, W, X, Y, Z, fb, aa, I int32
	var fc, ab, ac, J, aX, aY, fd, aZ, fe, ff, fg, fh, fi, h, a0, a1 int32
	var fj, fk, fl, ad, K, a2, fm, a3, a4, L, fn, a5, a6, a7, a8, ae int32
	var af, ag, ah, ai, fo, aj, N, fp, ak, al, a9, fq, fr, fs, ba, ft int32
	var bb, fu, fv, i, bc, q, r, O, bd, u, be, bf, fw, bg, fx, fy int32
	var fz, am, an, bh, bi, ao, bj, bk, fA, bl, bm, bn, P, fB, bo, bp int32
	var bq, br, bs, bt, fC, fD, bu, fE, bv, fF, fG, ap, fH, fI, fJ, fK int32
	var aq, bw, s, ar, bx, as, by, bz, bA, fL, fM, bB, bC, bD, bE, at int32
	var fN, bF, bG, fO, bH, bI, fP, fQ, fR, bJ, bK, bL, bM, fS, fT, d int32
	var au, bN, fU, k, bO, bP, fV, av, bQ, bR, bS, fW, bT, bU, bV, fX int32
	var bW, bX, v, fY, bY, C, bZ, b0, b1, fZ, b2, b3, b4, b5, b6, f0 int32
	var b7, b8, b9, ca, f1, cb, cc, cd, ce, f2, cf, f3, cg, ch, ci, aw int32
	var cj, ck, cl, ax, f4, cm, cn, co, cp, f5, cq, f6, cr, l, f7, cs int32
	var ct, w, cu, x, f8, cv, f9, cw, cx, cy, cz, cA, cB, ga, cC, gb int32
	var cD, cE, cF, cG, gc, cH, gd, ge, cI, cJ, cK, Q, cL, cM, cN, cO int32
	var cP, R, gf, cQ, cR, cS, cT, gg, cU, cV, cW, cX, gh, cY, gi, ay int32
	var cZ, az, c0, c1, c2, gj, gk, c3, c4, c5, c6, aA, gl, c7, c8, gm int32
	var c9, da, gn, gp, gq, db, dc, dd, de, gr, gs, e, aB, df, gt, n int32
	var dg, dh, gu, aC, di, dj, dk, gv, dl, dm, dn, gw, do, dp, y, gx int32
	var dq, D, dr, ds, dt, gy, du, dv, dw, dx, dy, gz, dz, dA, dB, dC int32
	var gA, dD, dE, dF, dG, gB, dH, gC, dI, dJ, dK, aD, dL, dM, dN, aE int32
	var gD, dO, dP, dQ, dR, gE, dS, gF, dT, dU, dV, dW, dX, dY, dZ, j int32
	var gG, d0, d1, d2, gH, d3, d4, o, d5, gI, d6, d7, gJ, d8, d9, gK int32
	var ea, eb, gL, gM, gN, gO, gP, aF, S, gQ, E, ec, ed, aG, ee, ef int32
	var eg, eh, ei, gR, ej, ek, gS, el, gT, aH, F, gU, em, gV, en, aI int32
	var aJ, gW, gX, eo, gY, gZ, ep, eq, g0, g1, er, g2, g3, es, g4, g5 int32
	var g6, g7, aK, g8, g9, et, ha, eu, hb, hc, ev, hd, he, ew, hf, hg int32
	var hh, hi, aL, hj, hk, ex, hl int32
	var hm, t, ey, ez, aM, eA, eB, hn, ho, eC, eD, aN, eE, eF, hp, hq int64
	var f, z, eG, hr, hs, ht, eH, eI, hu, hv, A, eJ, eK, hw, hx, eL int64
	var eM, eN, hy, hz, eO, eP, eQ, hA, eR, eS, eT, B, eU, eV, eW, eX int64
	var eY, eZ, e0, e1 int64
	_, _, _, _, _, _ = fc, fp, g8, ha, hj, hl
	e2 = m.G0
	b = e2 - 288
	m.G0 = b
	if base.F64_ne(l3, l3) != 0 {
		goto t
	}
	t = base.I64_trunc_sat_f64_s(l3)
	if l1 != 0 {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aO = Fn1044(m, g)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		goto v
	}
	aP = g + 24
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if e7 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 658
	ho = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ho
	eC = 1000
	eD = base.I64_div_s(t, eC)
	aN = (t-eD*eC)>>63 + eD
	if aN < -8640000000000 {
		goto y
	}
	eE = aN
z:
	if 8640000000000 < aN {
		goto A
	}
	eF = eE
B:
	m.StepsLeft = c - 1
	e8 = Fn6465(m, aP, g+112, eF, b+40)
	a = m.M
	c = m.StepsLeft
	U = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = G & 128
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = G & 15
	if aR == U {
		W = U
		X = U
		goto c
	}
	aS = m.G1
	H = aS + 52
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fa != aT&1073741823 {
		ab = 63
		goto d
	}
	if G&3 != 1 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aU == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aU - 1
	ac = 0
C:
	if ac != 0 {
		goto D
	}
	J = e8
E:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	if l4&1 != 0 {
		s = aX
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2621472
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 429496729602
	aZ = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	fe = base.I32_div_s(J, int32(60000))
	ff = base.I32_rem_s(fe, int32(60))
	fg = base.I32_div_s(J, int32(3600000))
	if l1 != 0 {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	a0 = Fn1044(m, h)
	a = m.M
	c = m.StepsLeft
	if a0 != 0 {
		goto H
	}
	a1 = h + 24
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if fj != 0 {
		goto I
	}
J:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(fk)
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq
	m.StepsLeft = c - 1
	fl = Fn6469(m, a1, b+72, t, b+8)
	a = m.M
	c = m.StepsLeft
	ad = 0
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = K & 128
	fm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = K & 15
	if a3 == ad {
		af = ad
		ag = ad
		goto e
	}
	a4 = m.G1
	L = a4 + 52
	fn = *(*int32)(unsafe.Add(a, uint32(L)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fn != a5&1073741823 {
		ak = 63
		goto f
	}
	if K&3 != 1 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a6 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a6 - 1
	al = 0
K:
	if al != 0 {
		goto L
	}
	if fl == 0 {
		goto g
	}
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a9 == fq {
		goto N
	}
	ba = a9
O:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb = 1
	fu = 41
	*(*uint16)(unsafe.Add(a, uint32(ft+ba<<(uint(bb)%32)))) = uint16(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = fv + bb
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bc != 0 {
		goto P
	}
	q = 2
Q:
	r = 0
	if q != 0 {
		goto R
	}
	O = 2
S:
	if uint32(i) <= 15 {
		goto T
	}
	m.StepsLeft = c - 1
	fC = Fn330(m, O, i)
	a = m.M
	c = m.StepsLeft
	if fC != 0 {
		goto h
	}
	if uint32(i) < 1073741823 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fD + bu
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fE - bu
	bv = r
U:
	ap = bv
l:
	aq = ap
V:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ != bw {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq == 0 {
		goto Y
	}
	s = fg*100 + ff
F:
	f = base.I64_extend_i32_s(J) + t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	switch l4 - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	ar = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 83
	eG = 86400000
	hr = base.I64_div_s(f, eG)
	hs = base.I64_rem_s(f, eG)
	bx = 7
	as = base.I32_rem_s(base.I32_wrap_i64(hr+hs>>63)+4, bx)
	if as < 0 {
		goto ab
	}
	by = as
ac:
	bz = 2
	bA = by << (uint(bz) % 32)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(fL)
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(fM)
	ht = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	bB = 3
	bC = base.I32_wrap_i64(ht)<<(uint(bz)%32) | bB
	bD = 146097
	bE = base.I32_div_u_s(bC, bD)
	eH = base.I64_extend_i32_u(bC-bE*bD|bB) * 2939745
	at = base.I32_wrap_i64(eH)
	fN = base.I32_div_u_s(at, int32(11758980))
	bF = fN*2141 + 132377
	bG = int32(uint32(bF) >> 16)
	fO = base.B2i32(3598247879 < uint32(at))
	if 3598247879 < uint32(at) {
		goto ad
	}
	bH = bG
ae:
	bI = bH << 2
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fP)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(fQ)
	fR = base.I32_div_u_s(bF&65535, int32(2141))
	bJ = fR + 1
	bK = 10
	bL = base.I32_div_u_s(bJ, bK)
	bM = 48
	fS = bL | bM
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(fS)
	fT = bJ - bL*bK | bM
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(fT)
	d = b + 72
	au = base.I32_wrap_i64(int64(uint64(eH)>>32)) + bE*100 + fO - 1468000
	if au < 0 {
		goto af
	}
	k = au
ag:
	if uint32(k) <= 9999 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = av + 1
	if uint32(k) <= 99999 {
		goto ai
	}
	bW = 100000
	bX = base.I32_div_u_s(k, bW)
	v = 48
	fY = bX + v
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(fY)
	bY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bY + C
	bZ = k - bX*bW
	b0 = 10000
	b1 = base.I32_div_u_s(bZ, b0)
	fZ = b1 | v
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(fZ)
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b2 + C
	b3 = bZ - b1*b0
	b4 = 65535
	b5 = 1000
	b6 = base.I32_div_u_s(b3&b4, b5)
	f0 = b6 + v
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(f0)
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7 + C
	b8 = b3 - b6*b5
	b9 = 100
	ca = base.I32_div_u_s(b8&b4, b9)
	f1 = ca | v
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(f1)
	cb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cb + C
	cc = b8 - ca*b9
	cd = 10
	ce = base.I32_div_u_s(cc&255, cd)
	f2 = ce | v
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(f2)
	cf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cf + C
	f3 = cc - ce*cd | v
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(f3)
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr + l
	f7 = 32
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(f7)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs + l
	eI = 3600000
	hu = base.I64_div_s(f, eI)
	hv = base.I64_rem_s(f, eI)
	A = 63
	eJ = base.I64_rem_s(hu+hv>>(uint(A)%64), int64(24))
	ct = base.I32_wrap_i64(eJ>>(uint(A)%64))&24 + base.I32_wrap_i64(eJ)
	w = 10
	cu = base.I32_div_u_s(ct, w)
	x = 48
	f8 = cu + x
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(f8)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv + l
	f9 = ct - cu*w | x
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(f9)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw + l
	cx = 58
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy + l
	eK = 60000
	hw = base.I64_div_s(f, eK)
	hx = base.I64_rem_s(f, eK)
	eL = 60
	eM = base.I64_rem_s(hw+hx>>(uint(A)%64), eL)
	cz = 60
	cA = base.I32_wrap_i64(eM>>(uint(A)%64))&cz + base.I32_wrap_i64(eM)
	cB = base.I32_div_u_s(cA, w)
	ga = cB + x
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(ga)
	cC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cC + l
	gb = cA - cB*w | x
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(gb)
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD + l
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(cx)
	cE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE + l
	eN = 1000
	hy = base.I64_div_s(f, eN)
	hz = base.I64_rem_s(f, eN)
	eO = base.I64_rem_s(hy+hz>>(uint(A)%64), eL)
	cF = base.I32_wrap_i64(eO>>(uint(A)%64))&cz + base.I32_wrap_i64(eO)
	cG = base.I32_div_u_s(cF, w)
	gc = cG + x
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(gc)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH + l
	gd = cF - cG*w | x
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 1414350624
	cI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI + 5
	if s < 0 {
		goto ak
	}
	cJ = 43
al:
	*(*uint8)(unsafe.Add(a, uint32(cI)+4)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK + Q
	cL = s >> 31
	cM = s ^ cL - cL
	cN = 65535
	cO = 1000
	cP = base.I32_div_u_s(cM&cN, cO)
	R = 48
	gf = cP + R
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(gf)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ + Q
	cR = cM - cP*cO
	cS = 100
	cT = base.I32_div_u_s(cR&cN, cS)
	gg = cT | R
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(gg)
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU + Q
	cV = cR - cT*cS
	cW = 10
	cX = base.I32_div_u_s(cV&255, cW)
	gh = cX | R
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(gh)
	cY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY + Q
	gi = cV - cX*cW | R
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(gi)
m:
	aF = 0
	S = b + 72
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	E = gQ - S
	if uint32(E) <= 2 {
		goto am
	}
	if uint32(E) < 1073741823 {
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gR + ej
	ek = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, ek)
	a = m.M
	c = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gS - ej
	F = ek
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gU
	if F == 0 {
		aJ = aF
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if em == 0 {
		aI = F
		goto o
	}
	gV = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if gV == 0 {
		aI = F
		goto o
	}
	m.StepsLeft = c - 1
	en = Fn5956(m, l0, b+56, b+68)
	a = m.M
	c = m.StepsLeft
	if en == 0 {
		aJ = aF
		goto n
	}
	aI = en
o:
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_extend_i32_u(aI) | -489626271744
	aJ = 1
n:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	eo = aJ
ao:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	ep = eo
ap:
	m.G0 = b + 288
	m.StepsLeft = c
	return ep
p:
	eu = 8530192
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb+40)))
	m.StepsLeft = c - 1
	ev = Fn927(m, hc)
	a = m.M
	c = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, _consts[15]))
	if hd < 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	he = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	ew = he
ar:
	hf = *(*int32)(unsafe.Add(a, _consts[16]))
	hg = *(*int32)(unsafe.Add(a, _consts[17]))
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if hh == 0 {
		goto as
	}
	m.StepsLeft = c - 1
	hi = Fn1018(m, eu)
	a = m.M
	c = m.StepsLeft
	aL = 25925896
	m.StepsLeft = c - 1
	hj = Fn985(m, eu, hi, 1, aL)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, aL)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, aL)
	a = m.M
	c = m.StepsLeft
as:
	m.StepsLeft = c - 1
	hk = Fn1018(m, ev)
	a = m.M
	c = m.StepsLeft
	ex = 25925896
	m.StepsLeft = c - 1
	hl = Fn985(m, ev, hk, 1, ex)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, ex)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = hg
	*(*int32)(unsafe.Add(a, _consts[16])) = hf
	if base.B2i32(ew == 0) == 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eq = 8530256
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+40)))
	m.StepsLeft = c - 1
	er = Fn927(m, g1)
	a = m.M
	c = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if g2 < 0 {
		goto av
	}
	m.StepsLeft = c - 1
	g3 = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	es = g3
aw:
	g4 = *(*int32)(unsafe.Add(a, _consts[16]))
	g5 = *(*int32)(unsafe.Add(a, _consts[17]))
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if g6 == 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	g7 = Fn1018(m, eq)
	a = m.M
	c = m.StepsLeft
	aK = 25925896
	m.StepsLeft = c - 1
	g8 = Fn985(m, eq, g7, 1, aK)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, aK)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, aK)
	a = m.M
	c = m.StepsLeft
ax:
	m.StepsLeft = c - 1
	g9 = Fn1018(m, er)
	a = m.M
	c = m.StepsLeft
	et = 25925896
	m.StepsLeft = c - 1
	ha = Fn985(m, er, g9, 1, et)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, et)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = g5
	*(*int32)(unsafe.Add(a, _consts[16])) = g4
	if base.B2i32(es == 0) == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[9])))
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(e4)+892)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hm | -489626271744
	ep = 1
	goto ap
Y:
	eo = 0
	goto ao
g:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	aq = 0
	goto V
L:
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(fK+40))) = al
	goto p
H:
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fJ+40))) = a0
	goto q
D:
	fI = m.G1
	*(*int32)(unsafe.Add(a, uint32(fI+40))) = ac
	goto p
v:
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(fH+40))) = aO
	goto q
u:
	e5 = m.G0
	p = e5 - 32
	m.G0 = p
	ey = 1000
	ez = base.I64_div_s(t, ey)
	aM = (t-ez*ey)>>63 + ez
	if aM < -8640000000000 {
		goto aA
	}
	eA = aM
aB:
	if 8640000000000 < aM {
		goto aC
	}
	eB = eA
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 658
	hn = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hn
	m.StepsLeft = c - 1
	e6 = Fn6465(m, l1, l1+88, eB, p+8)
	a = m.M
	c = m.StepsLeft
	m.G0 = p + 32
	J = e6
	goto E
aA:
	eA = -8639999913600
	goto aB
aC:
	eB = 8640000000000
	goto aD
w:
	m.StepsLeft = c - 1
	Fn6461(m, aP)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	eE = -8639999913600
	goto z
A:
	eF = 8640000000000
	goto B
d:
	ac = ab
	goto C
c:
	Y = g + 4
aE:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	fb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Y))), base.Ui32(Z), base.Ui32(W)))
	if Z != fb {
		goto aE
	}
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(aQ == aa) == aa {
		goto aF
	}
aG:
	I = 0
	if base.B2i32(e9 == I)&base.B2i32(I <= Z) != 0 {
		ab = I
		goto d
	}
	fc = base.AtomicNotify(m, Y, int32(0), int32(1))
	ab = I
	goto d
j:
	if aQ != 0 {
		goto aH
	}
aI:
	aV = aT << 1 & (G << 29) >> 31 & 2147483647
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	if V == aS+124 {
		W = aV
		X = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V-4))) = aW
	W = aV
	X = H
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = g + 16
	goto aI
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = 0
	goto aG
G:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(fh)
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hp
	m.StepsLeft = c - 1
	fi = Fn6469(m, l1, b+72, t, b+24)
	a = m.M
	c = m.StepsLeft
	if fi != 0 {
		goto M
	}
	goto g
I:
	m.StepsLeft = c - 1
	Fn6461(m, a1)
	a = m.M
	c = m.StepsLeft
	goto J
f:
	al = ak
	goto K
e:
	ah = h + 4
aJ:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	fo = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(ai), base.Ui32(af)))
	if ai != fo {
		goto aJ
	}
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(a2 == aj) == aj {
		goto aK
	}
aL:
	N = 0
	if base.B2i32(fm == N)&base.B2i32(N <= ai) != 0 {
		ak = N
		goto f
	}
	fp = base.AtomicNotify(m, ah, int32(0), int32(1))
	ak = N
	goto f
k:
	if a2 != 0 {
		goto aM
	}
aN:
	a7 = a5 << 1 & (K << 29) >> 31 & 2147483647
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	if ae == a4+124 {
		af = a7
		ag = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ae-4))) = a8
	af = a7
	ag = L
	goto e
aM:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = h + 16
	goto aN
aK:
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = 0
	goto aL
N:
	m.StepsLeft = c - 1
	fr = Fn11068(m, b+72, 1, 128)
	a = m.M
	c = m.StepsLeft
	if fr == 0 {
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = fs
	goto O
P:
	q = bc
	goto Q
R:
	O = q
	goto S
h:
	m.StepsLeft = c - 1
	fG = Fn5975(m, l0, q, i, r)
	a = m.M
	c = m.StepsLeft
	ap = fG
	goto l
a:
	m.StepsLeft = c - 1
	fF = Fn5976(m, l0, q, i, r)
	a = m.M
	c = m.StepsLeft
	ap = fF
	goto l
T:
	if i == 0 {
		goto h
	}
	bd = i & 3
	if 4 <= uint32(i) {
		goto aO
	}
	bh = r
	bi = r
aP:
	ao = O + bi<<1
	bj = bh
	bk = bd
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bl = fA | bj
	bm = bk - 1
	if bm != 0 {
		ao = ao + 2
		bj = bl
		bk = bm
		goto aQ
	}
	bn = bl
aR:
	if uint32(bn&65535) <= 255 {
		goto h
	}
	if 2 < uint32(i) {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[20])))
	if i == 1 {
		goto aS
	}
	if 127 < uint32(P) {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[21]))))
	if bp == 255 {
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if 127 < uint32(bq) {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[21]))))
	if br == 255 {
		goto a
	}
	bs = bo + bp<<8 + br<<2
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 0 {
		bv = bt
		goto U
	}
	goto a
aO:
	u = O
	be = r
	bf = r
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(u+6))))
	bg = 4
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(u+bg))))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	am = fw | (fx | (fy | (fz | be)))
	an = bf + bg
	if i&12 != an {
		u = u + 8
		be = am
		bf = an
		goto aU
	}
	if bd == 0 {
		bn = am
		goto aR
	}
	bh = am
	bi = an
	goto aP
aS:
	if 255 < uint32(P) {
		goto a
	}
	bs = bo + P<<2 + 16384
	goto aT
W:
	m.StepsLeft = c - 1
	Fn1062(m, bw)
	a = m.M
	c = m.StepsLeft
	goto X
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1414350624
	dT = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 89
	if s < 0 {
		goto aV
	}
	dU = 43
aW:
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(dU)
	dV = s >> 31
	dW = s ^ dV - dV
	dX = 65535
	dY = 1000
	dZ = base.I32_div_u_s(dW&dX, dY)
	j = 48
	gG = dZ + j
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(gG)
	d0 = dW - dZ*dY
	d1 = 100
	d2 = base.I32_div_u_s(d0&dX, d1)
	gH = d2 | j
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(gH)
	eS = 1000
	eT = base.I64_div_s(f, eS)
	B = 63
	eU = 60
	eV = base.I64_rem_s((f-eT*eS)>>(uint(B)%64)+eT, eU)
	d3 = 60
	d4 = base.I32_wrap_i64(eV>>(uint(B)%64))&d3 + base.I32_wrap_i64(eV)
	o = 10
	d5 = base.I32_div_u_s(d4, o)
	gI = d5 + j
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(gI)
	eW = 60000
	eX = base.I64_div_s(f, eW)
	eY = base.I64_rem_s((f-eX*eW)>>(uint(B)%64)+eX, eU)
	d6 = base.I32_wrap_i64(eY>>(uint(B)%64))&d3 + base.I32_wrap_i64(eY)
	d7 = base.I32_div_u_s(d6, o)
	gJ = d7 + j
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(gJ)
	eZ = 3600000
	e0 = base.I64_div_s(f, eZ)
	e1 = base.I64_rem_s((f-e0*eZ)>>(uint(B)%64)+e0, int64(24))
	d8 = base.I32_wrap_i64(e1>>(uint(B)%64))&24 + base.I32_wrap_i64(e1)
	d9 = base.I32_div_u_s(d8, o)
	gK = d9 + j
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(gK)
	ea = d0 - d2*d1
	eb = base.I32_div_u_s(ea&255, o)
	gL = eb | j
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(gL)
	gM = d4 - d5*o | j
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(gM)
	gN = d6 - d7*o | j
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(gN)
	gO = d8 - d9*o | j
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(gO)
	gP = ea - eb*o | j
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(gP)
	goto m
Z:
	ay = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 83
	eP = 86400000
	eQ = base.I64_div_s(f, eP)
	cZ = 7
	az = base.I32_rem_s(base.I32_wrap_i64((f-eQ*eP)>>63+eQ)+4, cZ)
	if az < 0 {
		goto aX
	}
	c0 = az
aY:
	c1 = 2
	c2 = c0 << (uint(c1) % 32)
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(gj)
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(gk)
	hA = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	c3 = 3
	c4 = base.I32_wrap_i64(hA)<<(uint(c1)%32) | c3
	c5 = 146097
	c6 = base.I32_div_u_s(c4, c5)
	eR = base.I64_extend_i32_u(c4-c6*c5|c3) * 2939745
	aA = base.I32_wrap_i64(eR)
	gl = base.I32_div_u_s(aA, int32(11758980))
	c7 = gl*2141 + 132377
	c8 = int32(uint32(c7) >> 16)
	gm = base.B2i32(3598247879 < uint32(aA))
	if 3598247879 < uint32(aA) {
		goto aZ
	}
	c9 = c8
a0:
	da = c9 << 2
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(da)+uint32(_consts[12]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(gn)
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(gp)
	gq = base.I32_div_u_s(c7&65535, int32(2141))
	db = gq + 1
	dc = 10
	dd = base.I32_div_u_s(db, dc)
	de = 48
	gr = dd | de
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(gr)
	gs = db - dd*dc | de
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(gs)
	e = b + 72
	aB = base.I32_wrap_i64(int64(uint64(eR)>>32)) + c6*100 + gm - 1468000
	if aB < 0 {
		goto a1
	}
	n = aB
a2:
	if uint32(n) <= 9999 {
		goto a3
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aC + 1
	if uint32(n) <= 99999 {
		goto a4
	}
	do = 100000
	dp = base.I32_div_u_s(n, do)
	y = 48
	gx = dp + y
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(gx)
	dq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dq + D
	dr = n - dp*do
	ds = 10000
	dt = base.I32_div_u_s(dr, ds)
	gy = dt | y
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(gy)
	du = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = du + D
	dv = dr - dt*ds
	dw = 65535
	dx = 1000
	dy = base.I32_div_u_s(dv&dw, dx)
	gz = dy + y
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(gz)
	dz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dz + D
	dA = dv - dy*dx
	dB = 100
	dC = base.I32_div_u_s(dA&dw, dB)
	gA = dC | y
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(gA)
	dD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dD + D
	dE = dA - dC*dB
	dF = 10
	dG = base.I32_div_u_s(dE&255, dF)
	gB = dG | y
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(gB)
	dH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dH + D
	gC = dE - dG*dF | y
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(gC)
a5:
	goto m
ab:
	by = as + bx
	goto ac
ad:
	bH = bG - 12
	goto ae
af:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bN + 1
	fU = 45
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fU)
	k = 0 - au
	goto ag
r:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ci + aw
	cj = cg - ch*1000
	ck = 100
	cl = base.I32_div_u_s(cj&65535, ck)
	ax = 48
	f4 = cl | ax
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(f4)
	cm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cm + aw
	cn = cj - cl*ck
	co = 10
	cp = base.I32_div_u_s(cn&255, co)
	f5 = cp | ax
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(f5)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cq + aw
	f6 = cn - cp*co | ax
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(f6)
	goto aj
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bO + 1
	bP = base.I32_div_u_s(k&65535, int32(1000))
	fV = bP + 48
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fV)
	cg = k
	ch = bP
	goto r
ai:
	bQ = 10000
	bR = base.I32_div_u_s(k, bQ)
	bS = 48
	fW = bR | bS
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(fW)
	bT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bT + 1
	bU = k - bR*bQ
	bV = base.I32_div_u_s(bU&65535, int32(1000))
	fX = bV + bS
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(fX)
	cg = bU
	ch = bV
	goto r
ak:
	cJ = 45
	goto al
aX:
	c0 = az + cZ
	goto aY
aZ:
	c9 = c8 - 12
	goto a0
a1:
	df = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = df + 1
	gt = 45
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(gt)
	n = 0 - aB
	goto a2
s:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dK + aD
	dL = dI - dJ*1000
	dM = 100
	dN = base.I32_div_u_s(dL&65535, dM)
	aE = 48
	gD = dN | aE
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(gD)
	dO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dO + aD
	dP = dL - dN*dM
	dQ = 10
	dR = base.I32_div_u_s(dP&255, dQ)
	gE = dR | aE
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(gE)
	dS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dS + aD
	gF = dP - dR*dQ | aE
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(gF)
	goto a5
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dg + 1
	dh = base.I32_div_u_s(n&65535, int32(1000))
	gu = dh + 48
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(gu)
	dI = n
	dJ = dh
	goto s
a4:
	di = 10000
	dj = base.I32_div_u_s(n, di)
	dk = 48
	gv = dj | dk
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(gv)
	dl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dl + 1
	dm = n - dj*di
	dn = base.I32_div_u_s(dm&65535, int32(1000))
	gw = dn + dk
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(gw)
	dI = dm
	dJ = dn
	goto s
aV:
	dU = 45
	goto aW
i:
	F = aH
	goto an
b:
	m.StepsLeft = c - 1
	gT = Fn5977(m, l0, S, E, aF)
	a = m.M
	c = m.StepsLeft
	aH = gT
	goto i
a6:
	el = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[22])))
	if el != 0 {
		aH = el
		goto i
	}
	goto b
am:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if E == 0 {
		goto a6
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[20])))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if E == 1 {
		goto a7
	}
	if base.I32_extend8_s(aG) < 0 {
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[21]))))
	if ee == 255 {
		goto b
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(S)+1)))
	if ef < 0 {
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[21]))))
	if eg == 255 {
		goto b
	}
	eh = ed + ee<<8 + eg<<2
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei == 0 {
		goto b
	}
	aH = ei
	goto i
a7:
	eh = ed + aG<<2 + 16384
	goto a8
av:
	es = 0
	goto aw
ay:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto az
aq:
	ew = 0
	goto ar
at:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto au
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cK, c, n, cL, cM, cN, aA, cO, cP, cQ, v, cR, cS, cT, cU int32
	var cV, U, cW, g, cX, cY, cZ, c0, c1, c2, c3, c4, aB, c5, aC, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, k, u, di, aD, dj int32
	var V, W, aE, aF, aG, aH, w, aI, dk, E, aJ, dl, aK, x, aL, dm int32
	var dn, aM, aN, aO, aP, do, dp, aQ, aR, aS, dq, F, dr, aT, ds, dt int32
	var d, G, aU, du, X, h, r, aV, dv, dw, dx, aW, dy, aX, dz, dA int32
	var H, dB, aY, aZ, Y, a0, dC, a1, dD, dE, dF, dG, dH, dI, Z, a2 int32
	var dJ, aa, a3, a4, dK, a5, a6, a7, ab, a8, a9, dL, I, ba, dM, ac int32
	var bb, bc, bd, ad, be, bf, dN, J, bg, dO, ae, bh, bi, bj, bk, y int32
	var af, bl, bm, bn, z, dP, dQ, bo, K, bp, bq, dR, br, ag, bs, bt int32
	var bu, bv, dS, bw, dT, e, L, bx, dU, ah, i, s, by, dV, dW, dX int32
	var bz, dY, bA, dZ, d0, N, d1, bB, bC, ai, bD, d2, bE, d3, d4, d5 int32
	var d6, d7, d8, aj, bF, d9, ak, bG, bH, ea, bI, bJ, bK, al, bL, bM int32
	var eb, O, bN, ec, am, bO, bP, bQ, an, bR, bS, ed, P, bT, ee, ao int32
	var bU, bV, bW, bX, A, ap, bY, bZ, b0, B, ef, eg, b1, Q, b2, b3 int32
	var eh, b4, aq, b5, b6, b7, b8, ar, ei, f, b9, ej, C, ek, l, as int32
	var ca, cb, el, j, cc, o, p, cd, ce, cf, em, en, cg, at, eo, ep int32
	var eq, ch, ci, cj, ck, er, cl, es, et, eu, R, ev, ew, ex, cm, cn int32
	var au, co, cp, cq, ey, ez, eA, eB, cr, eC, eD, eE, cs, ct, cu, eF int32
	var eG, eH, eI, eJ, eK, cv, eL, eM, eN, eO, eP, eQ, av, cw, cx, cy int32
	var eR, aw, eS, ax, eT, eU, S, eV, eW, T, eX, cz, eY, eZ, e0, e1 int32
	var cA, cB, cC, cD, ay, e2, e3, e4 int32
	var cE, az, e5, q, t, cF, cG, e6, cH, cI, e7, e8, e9, cJ, fa int64
	_, _, _, _ = cP, cS, eJ, e2
	D = 0
	cK = m.G0
	c = cK - 144
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	if n != 0 {
		goto q
	}
r:
	if l1 != 0 {
		goto s
	}
	U = 8637704
t:
	cE = *(*int64)(unsafe.Add(a, uint32(U)))
	if cE&-4294967296 == -489626271744 {
		goto u
	}
	cW = m.G0
	g = cW - 16
	m.G0 = g
	az = *(*int64)(unsafe.Add(a, uint32(U)))
	if az&-4294967296 == -498216206336 {
		goto v
	}
	q = az
w:
	t = q & -4294967296
	if t != -541165879296 {
		goto x
	}
	m.StepsLeft = b - 1
	c1 = Fn1778(m, l0, base.I32_wrap_i64(q), 0)
	a = m.M
	b = m.StepsLeft
	k = c1
a:
	m.G0 = g + 16
	u = k
y:
	if u != 0 {
		goto z
	}
	cD = D
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ay != 0 {
		goto B
	}
C:
	m.G0 = c + 144
	m.StepsLeft = b
	return cD
q:
	cL = 8554443
	cM = 8554359
	cN = c + 140
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(cO) <= uint32(aA) {
		goto D
	}
E:
	cP = 4
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	v = cQ + aA*40
	cR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(cL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+4)), uint32(cM))
	cS = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+8)), uint32(cN))
	cT = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+32)), uint32(cT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+24)), uint32(cR))
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	cV = cU + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(cV))
	goto r
D:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto E
s:
	U = l2 + 16
	goto t
u:
	u = base.I32_wrap_i64(cE)
	goto y
F:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[9])))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+1300))
	k = dh
	goto a
G:
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	k = 0
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cX
	m.StepsLeft = b - 1
	cY = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto G
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	q = e5
	goto w
H:
	if uint64(q) <= 18446743528248705023 {
		goto I
	}
	if t <= -493921239041 {
		goto J
	}
	if t != -493921239040 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c6
	m.StepsLeft = b - 1
	c7 = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	k = c7
	goto a
x:
	if t != -489626271744 {
		goto H
	}
	k = base.I32_wrap_i64(q)
	goto a
I:
	m.StepsLeft = b - 1
	c2 = Fn1790(m, l0, base.F64_reinterpret_i64(q), 10)
	a = m.M
	b = m.StepsLeft
	k = c2
	goto a
h:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[9])))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+2112))
	k = dc
	goto a
J:
	if t == -532575944704 {
		goto F
	}
	if t != -515396075520 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[9])))
	if base.I32_wrap_i64(q) != 0 {
		goto L
	}
	aB = 544
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+aB)))
	k = c5
	goto a
L:
	aB = 1876
	goto M
K:
	if t != -485331304448 {
		goto h
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aC)
	a = m.M
	b = m.StepsLeft
	k = aC
	goto a
z:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if di&16 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	V = Fn5955(m, u, l0)
	a = m.M
	b = m.StepsLeft
	W = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aE
	if V == 0 {
		cA = W
		cB = D
		cC = aE
		goto O
	}
	aF = W
	aG = V
	aH = c + 136
P:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	aI = c + 60
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 128
	m.StepsLeft = b - 1
	dk = Fn5968(m, aI, l0, aG)
	a = m.M
	b = m.StepsLeft
	if dk == w {
		T = D
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aJ == 0 {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if aK&64 != 0 {
		goto R
	}
	x = dl
S:
	aL = aK & 1024
	if aL != 0 {
		goto T
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aM = dn
U:
	aN = aM&65535 - 9
	if int32(1)<<(uint(aN)%32)&8388627 != 0 {
		goto V
	}
	aO = 0
W:
	if aO == 0 {
		goto X
	}
Y:
	aS = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 91, aS, 1)
	a = m.M
	b = m.StepsLeft
	T = aS
c:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if eX == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cz == c+96 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
i:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cA = e0
	cB = T
	cC = e1
O:
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC
	cD = cB
	goto A
N:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	aD = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aD
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj
	aF = aD
	aG = u
	aH = c + 136
	goto P
Q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 89, 0, 1)
	a = m.M
	b = m.StepsLeft
	T = D
	goto c
R:
	x = E + 8
	goto S
Z:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 52
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dq
	F = c + 48
	dr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if dr == 1 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	dS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv + dS<<(uint(bw)%32)
	dT = m.G0
	e = dT - 272
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 25362048
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	bx = c + 24
	dU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bx)))
	i = e + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	if by == dV {
		goto ab
	}
	bz = by
ac:
	dY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	bA = dY + bz<<3
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = e + 44
	*(*int32)(unsafe.Add(a, uint32(bA))) = 669
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))) = dZ + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = d0
ad:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e | bB
	cH = 21474836480
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = cH
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = cH
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = dU
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ah
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bC
	ai = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = e + 72
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = e + 108
	bD = e + 164
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = bD
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = F
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	bE = e + 248
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = bE
	cI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(F))) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = N + 52
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = d2
	m.StepsLeft = b - 1
	d3 = Fn6826(m, i, bE, e+268)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+248))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	*(*int32)(unsafe.Add(a, uint32(e))) = 25362048
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if d8 != 0 {
		goto ae
	}
af:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if bD != bI {
		goto ag
	}
ah:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if bK != 0 {
		goto ai
	}
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if bP != 0 {
		goto ak
	}
al:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if bV != e+108 {
		goto am
	}
an:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if bW != e+72 {
		goto ao
	}
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bX == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if ap == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	bZ = ap << 3
	b0 = bZ
	B = bY
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if ef != 669 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eg != e+44 {
		goto j
	}
	b1 = B + 8
	if uint32(b1) < uint32(bY+bZ) {
		goto ar
	}
	aq = ap
as:
	if aq == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23]))) = aq - 1
au:
	m.G0 = e + 272
	if d3 != 0 {
		goto k
	}
	S = 0
e:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	T = S
	goto c
T:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aM = dm
	goto U
V:
	aO = base.B2i32(uint32(aN) <= 23)
	goto W
X:
	aP = aJ - 1
	if aL != 0 {
		goto av
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(x+aP<<1))))
	aQ = dp
aw:
	aR = aQ&65535 - 9
	if base.B2i32(23 < uint32(aR))|base.B2i32(int32(1)<<(uint(aR)%32)&8388627 == 0) != 0 {
		goto Z
	}
	goto Y
av:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(x+aP))))
	aQ = do
	goto aw
k:
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	if e8<<32 == -498216206336 {
		goto ax
	}
	ar = 0
	ei = m.G0
	f = ei - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ar
	b9 = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	ej = 25380776
	C = f + 56
	ek = m.G0
	l = ek - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ca == b9 {
		goto ay
	}
	j = ca
az:
	switch j {
	case 0, 9, 10, 11:
		goto aA
	case 1:
		goto aB
	case 2, 3, 4:
		o = 0
		p = j
		goto b
	case 5, 6, 7:
		goto aC
	default:
	case 13, 14, 15:
		goto aD
	case 17, 18, 19:
		goto aE
	case 21, 22, 23:
		goto aF
	case 25, 26, 27:
		cc = j
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	ds = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT + ds
	dt = m.G0
	d = dt - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 25361020
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aU = c + 32
	du = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	h = d + 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	if aV == dv {
		goto aG
	}
	aW = aV
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	aX = dy + aW<<3
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(aX))) = 669
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = dz + 1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = dA
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d | aY
	cF = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cF
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = cF
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = du
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = X
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aZ
	Y = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 108
	a0 = d + 164
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = F
	dC = *(*int32)(unsafe.Add(a, uint32(H)+52))
	a1 = d + 248
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = a1
	cG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(F))) = cG
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = H + 52
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = cG
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = dC
	m.StepsLeft = b - 1
	dD = Fn6820(m, h, a1, d+268)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(d)+248))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(d))) = 25361020
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if dI != 0 {
		goto aJ
	}
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if a0 != a5 {
		goto aL
	}
aM:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if a7 != 0 {
		goto aN
	}
aO:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if bc != 0 {
		goto aP
	}
aQ:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if bi != d+108 {
		goto aR
	}
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bj != d+72 {
		goto aT
	}
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bk == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	if af == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	bm = af << 3
	bn = bm
	z = bl
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if dP != 669 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dQ != d+44 {
		goto m
	}
	bo = z + 8
	if uint32(bo) < uint32(bl+bm) {
		goto aW
	}
	ag = af
aX:
	if ag == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = ag - 1
aZ:
	m.G0 = d + 272
	if dD != 0 {
		goto k
	}
	S = 0
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	H = l0
	goto aI
aG:
	m.StepsLeft = b - 1
	dw = Fn11146(m, r+5184, 8)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		goto a0
	}
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	aW = dx
	goto aH
aJ:
	Z = aY
	a2 = aZ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+152))
	aa = *(*int32)(unsafe.Add(a, uint32(dJ+Z)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a3 != aa+24 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	a4 = a2 + 1
	dK = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if uint32(a4) < uint32(dK) {
		Z = Z + 8
		a2 = a4
		goto a1
	}
	goto aK
a2:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a3
aL:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	ab = a6
	a8 = a7
	a9 = a6
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)+44))
	I = *(*int32)(unsafe.Add(a, uint32(dL+ab)))
	if I != 0 {
		goto a5
	}
	ac = a8
a6:
	bb = a9 + 1
	if uint32(bb) < uint32(ac) {
		ab = ab + 4
		a8 = ac
		a9 = bb
		goto a4
	}
	goto aO
a5:
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ba != I+24 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ac = dM
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto a8
aP:
	bd = 0
	ad = bd
	be = bc
	bf = bd
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+80))
	J = *(*int32)(unsafe.Add(a, uint32(dN+ad)))
	if J != 0 {
		goto ba
	}
	ae = be
bb:
	bh = bf + 1
	if uint32(bh) < uint32(ae) {
		ad = ad + 4
		be = ae
		bf = bh
		goto a9
	}
	goto aQ
ba:
	bg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bg != J+24 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(h)+84))
	ae = dO
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto bd
aR:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto aU
aY:
	bu = 0
	m.StepsLeft = b - 1
	Fn10874(m, bu, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto aZ
m:
	bs = 8
	bt = bn - bs
	if bt != 0 {
		bn = bt
		z = z + bs
		goto aV
	}
	goto f
aW:
	K = bo
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 8
	e6 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K-bp))) = e6
	bq = K + bp
	dR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	if uint32(bq) < uint32(dR+br<<3) {
		K = bq
		goto be
	}
	ag = br
	goto aX
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	N = l0
	goto ad
ab:
	m.StepsLeft = b - 1
	dW = Fn11146(m, s+5184, 8)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		goto bf
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	bz = dX
	goto ac
ae:
	aj = bB
	bF = bC
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	ak = *(*int32)(unsafe.Add(a, uint32(d9+aj)))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bG != ak+24 {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	bH = bF + 1
	ea = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if uint32(bH) < uint32(ea) {
		aj = aj + 8
		bF = bH
		goto bg
	}
	goto af
bh:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto bi
ag:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	al = bJ
	bL = bK
	bM = bJ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+44))
	O = *(*int32)(unsafe.Add(a, uint32(eb+al)))
	if O != 0 {
		goto bk
	}
	am = bL
bl:
	bO = bM + 1
	if uint32(bO) < uint32(am) {
		al = al + 4
		bL = am
		bM = bO
		goto bj
	}
	goto aj
bk:
	bN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bN != O+24 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(i)+48))
	am = ec
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto bn
ak:
	bQ = 0
	an = bQ
	bR = bP
	bS = bQ
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+80))
	P = *(*int32)(unsafe.Add(a, uint32(ed+an)))
	if P != 0 {
		goto bp
	}
	ao = bR
bq:
	bU = bS + 1
	if uint32(bU) < uint32(ao) {
		an = an + 4
		bR = ao
		bS = bU
		goto bo
	}
	goto al
bp:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bT != P+24 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(i)+84))
	ao = ee
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto bs
am:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto ap
at:
	b7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b7, b7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto au
j:
	b5 = 8
	b6 = b0 - b5
	if b6 != 0 {
		b0 = b6
		B = B + b5
		goto aq
	}
	goto d
ar:
	Q = b1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 8
	e7 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q-b2))) = e7
	b3 = Q + b2
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if uint32(b3) < uint32(eh+b4<<3) {
		Q = b3
		goto bt
	}
	aq = b4
	goto as
ax:
	b8 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 90, b8, 1)
	a = m.M
	b = m.StepsLeft
	S = b8
	goto e
bu:
	co = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = au
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cp
	if au != 0 {
		goto bv
	}
	av = ar
	cw = cp
	cx = co
bw:
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw
	m.G0 = f + 96
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + cy
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + cy
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eR
	aw = 0
	if av == aw {
		ax = aw
		goto n
	}
	m.StepsLeft = b - 1
	eS = Fn6844(m, l0, c+20, 1)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		ax = aw
		goto n
	}
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fa | -498216206336
	ax = 1
n:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	S = ax
	goto e
b:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[26]))
	if ce == cd {
		at = cd
		goto o
	}
	cf = 0
	em = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	if em == cf {
		at = cf
		goto o
	}
	en = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if en&128 != 0 {
		goto bx
	}
	cg = 1
by:
	at = cg
o:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ep = *(*int32)(unsafe.Add(a, _consts[28]))
	eq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	ch = Fn5881(m, l0, ej, eo, ep, o, eq)
	a = m.M
	b = m.StepsLeft
	ci = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ch
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cj
	if ch != 0 {
		goto bz
	}
	cm = cj
	cn = ci
	au = ar
bA:
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm
	m.G0 = l + 16
	goto bu
aC:
	o = 2
	p = j
	goto b
l:
	o = 16
	p = cc
	goto b
ay:
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if 16 < uint32(cb) {
		cc = 25
		goto l
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[30]))))
	j = el
	goto az
aF:
	o = 12
	p = j
	goto b
aE:
	o = 8
	p = j
	goto b
aB:
	o = 7
	p = j
	goto b
aD:
	o = 6
	p = j
	goto b
aA:
	o = 4
	p = j
	goto b
bx:
	cg = 2
	goto by
bz:
	ck = 1
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	if er != 0 {
		R = ck
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	if cl == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	if es == 0 {
		goto p
	}
	et = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if et&16 == 0 {
		R = ck
		goto g
	}
p:
	if as == 0 {
		goto bB
	}
	eu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	R = eu & 1
g:
	m.StepsLeft = b - 1
	ev = Fn1633(m, l0, (p+at)&255, R, l+12, as)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cm = ex
	cn = ew
	au = ev
	goto bA
bB:
	R = 0
	goto g
bv:
	cq = 48
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l0 + cq
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[9])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+1504))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = eB
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 28
	cr = 52
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + cr
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eC
	cJ = e9 | -489626271744
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = -1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C | 4
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = cJ
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = 0
	eE = 127
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = eD
	cs = f + cq
	ct = f + 36
	cu = f + cr
	m.StepsLeft = b - 1
	eF = Fn7000(m, l0, cs, ct, f+72, cu)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(f)+60))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	if eF != 0 {
		goto bC
	}
bD:
	cv = 0
bE:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	av = cv
	cw = eQ
	cx = eP
	goto bw
bF:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cv = eK
	goto bE
bC:
	eI = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if eI == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	eJ = Fn1070(m, cu, l0, cs, ct)
	a = m.M
	b = m.StepsLeft
	goto bD
B:
	e2 = 8
	e3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	e4 = e3 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+8)), uint32(e4))
	goto C
}
func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, em, c, b0, b1, en, b2, eo, ep, eq, b3, b4, er, es, et, eu int32
	var b5, ev, b6, aL, ew, aM, b7, aN, ex, aO, b8, ey, ez, eA, eB, eC int32
	var eD, Y, q, Z, b9, aa, at, eE, aP, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, d, ca, J, cb, eP, eQ, cc, aQ, aR, aS, cd, eR, eS int32
	var eT, eU, eV, s, ce, ab, au, eW, aT, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e, cf, K, cg, e7, e8, ch, aU, aV, aW, ci, e9, fa int32
	var fb, fc, fd, fe, t, ff, fg, fh, fi, aX, fj, fk, fl, cj, fm, L int32
	var ck, fn, fo, fp, fq, fr, fs, l, aY, ft, cl, fu, cm, aZ, fv, fw int32
	var cn, co, fx, fy, cp, fz, cq, cr, fA, fB, cs, fC, ac, fD, a0, a1 int32
	var fE, fF, ct, fG, A, av, ad, cu, cv, ae, aw, fH, a2, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, f, cw, N, cx, fS, fT, cy, a3, a4 int32
	var a5, cz, fU, fV, fW, fX, fY, ax, af, cA, ag, ay, fZ, a6, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, g, cB, O, cC, ga, gb, cD, a7 int32
	var a8, a9, cE, gc, gd, ge, gf, gg, gh, gi, gj, cF, cG, x, cH, gk int32
	var gl, gm, ba, gn, gp, ah, gq, gr, cI, gs, P, cJ, gt, gu, gv, gw int32
	var gx, gy, n, bb, gz, cK, gA, cL, bc, gB, gC, cM, cN, gD, gE, cO int32
	var gF, cP, cQ, gG, gH, cR, gI, B, gJ, gK, gL, cS, gM, cT, gN, cU int32
	var ai, gO, gP, cV, gQ, gR, gS, cW, cX, cY, r, cZ, c0, c1, bd, c2 int32
	var c3, aj, c4, ak, az, gT, be, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, h, c5, Q, c6, g4, g5, c7, bf, bg, bh, c8, g6, g7, g8, g9 int32
	var ha, u, c9, al, aA, hb, bi, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, i, da, R, db, hm, hn, dc, bj, bk, bl, dd, ho, hp, hq, hr int32
	var hs, bm, de, df, dg, S, bn, ht, bo, bp, dh, bq, hu, br, bs, di int32
	var dj, hv, dk, hw, hx, hy, dl, bt, bu, bv, hz, hA, hB, C, dm, D int32
	var E, F, G, dn, hC, hD, hE, hF, hG, hH, hI, hJ, do, hK, T, dp int32
	var hL, hM, hN, hO, hP, hQ, o, bw, hR, dq, hS, dr, bx, hT, hU, ds int32
	var dt, hV, hW, du, hX, dv, dw, hY, hZ, dx, h0, aB, h1, h2, h3, h4 int32
	var h5, h6, U, h7, h8, h9, ia, ib, ic, aC, id, ie, am, y, by, ig int32
	var ih, ii, dy, ij, V, dz, ik, il, im, in, io, ip, p, bz, iq, dA int32
	var ir, dB, bA, is, it, dC, dD, iu, iv, dE, iw, dF, dG, ix, iy, dH int32
	var iz, an, iA, bB, bC, iB, iC, dI, iD, ao, iE, iF, iG, aD, ap, dJ int32
	var dK, aq, aE, iH, bD, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, j int32
	var dL, W, dM, iS, iT, dN, bE, bF, bG, dO, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, aF, ar, dP, as, aG, i2, bH, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, k, dQ, X, dR, jd, je, dS, bI, bJ, bK, dT, jf, jg int32
	var jh, ji, jj, bL, jk, jl, jm, dU, jn, jo, bM, jp, bN, jq, jr, js int32
	var z, v, w, H, I, dV, bO, jt, dW, ju, bP, aH, aI, bQ, jv, dX int32
	var jw, aJ, dY, jx, jy int32
	var dZ, jz, jA, d0, d1, bR, d2, bS, d3, d4, d5, bT, d6, d7, d8, bU int64
	var d9, ea, jB, jC, eb, ec, bV, ed, bW, jD, ee, bX, ef, eg, eh, ei int64
	var bY, ej, ek, el, bZ int64
	_ = eu
	aK = 0
	em = m.G0
	c = em - 80
	m.G0 = c
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	if en&48 == aK {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	eo = *(*int32)(unsafe.Add(a, uint32(b2)))
	if eo == 25377664 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622339
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622219
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622339
	base.Wasm_trap_unreachable()
	for {
	}
N:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	m.G0 = c + 80
	m.StepsLeft = b
	return dY
n:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d9
	ea = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ea
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ea
	*(*int32)(unsafe.Add(a, uint32(c))) = 25378020
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jB
	cG = c + 24
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+4)))
	if gk&48 != 0 {
		goto Z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+4)))
	if gs&48 != 0 {
		B = x
		goto z
	}
	P = x
	cJ = cI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if gu != 25437567 {
		B = P
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P&-1048576)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+672))
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gw == gy {
		B = P
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if n == 0 {
		goto a
	}
	bb = n & -1048576
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gz != 0 {
		goto a
	}
	cK = bb - -64
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(n)>>6)&16380-256)))))
	cL = int32(uint32(n) >> 3)
	if int32(uint32(gA)>>(uint(cL)%32))&1 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	gB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if gB != 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if gF == 1 {
		goto a
	}
	cP = 1
	cQ = cL&131071 + cP
	gG = 0
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(cQ)>>3)&32764-256)))))
	if int32(uint32(gH)>>(uint(cQ)%32))&cP == gG {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, n)
	a = m.M
	b = m.StepsLeft
a:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+4)))
	if gI&48 == 0 {
		P = n
		cJ = cR
		goto aa
	}
	B = n
z:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+4)))
	if gK&48 != 0 {
		goto O
	}
	gL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gL != 25436536 {
		goto O
	}
	cS = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, cS, 1)
	a = m.M
	b = m.StepsLeft
	aJ = cS
A:
	dY = aJ
	goto N
W:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eq = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if ep != eq {
		goto n
	}
	b3 = b0 + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 != 0 {
		goto ac
	}
ad:
	eu = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto ae
	}
	b5 = 48
af:
	dZ = *(*int64)(unsafe.Add(a, uint32(b3+b5)))
	if dZ&-4294967296 == -498216206336 {
		goto ag
	}
ah:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25378000
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eD
	jz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jz
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	jA = *(*int64)(unsafe.Add(a, uint32(q+88)))
	if l3 == 1 {
		goto ai
	}
	d0 = -541165879295
aj:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jA&4294967294 | d0
	Z = 9
	b9 = q + 88
	d1 = *(*int64)(unsafe.Add(a, uint32(b9)))
	if uint64(d1) < 18446743571198377984 {
		goto o
	}
	aa = base.I32_wrap_i64(d1)
	at = aa & -1048576
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if eE != 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(at)+32))
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+8))))
	if eF == 0 {
		goto o
	}
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(aa)>>6)&16380-192)))))
	if int32(uint32(eG)>>(uint(int32(uint32(aa)>>3))%32))&1 != 0 {
		goto o
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	if eH == 1 {
		goto ak
	}
al:
	eM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aa&-4096)+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eM, aa, eO)
	a = m.M
	b = m.StepsLeft
o:
	bR = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = bR
	if uint64(bR) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bR)&-1048576)))
	if d == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ca != q {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(Z) < uint32(J) {
		goto am
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cc = eQ + J
	if uint32(cc) < uint32(Z) {
		goto B
	}
	aQ = 10
	aR = cc
an:
	if uint32(Z) < uint32(J) {
		goto ao
	}
	aS = J
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aS
	if uint32(aQ) < uint32(aR) {
		goto aq
	}
	cd = aQ
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cd - aS
as:
	if l3 == 1 {
		goto at
	}
	s = 5
au:
	ce = q + s<<3 + 16
	d2 = *(*int64)(unsafe.Add(a, uint32(ce)))
	if uint64(d2) < 18446743571198377984 {
		goto p
	}
	ab = base.I32_wrap_i64(d2)
	au = ab & -1048576
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if eW != 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(au)+32))
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	if eX == 0 {
		goto p
	}
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(ab)>>6)&16380-192)))))
	if int32(uint32(eY)>>(uint(int32(uint32(ab)>>3))%32))&1 != 0 {
		goto p
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if eZ == 1 {
		goto av
	}
aw:
	e4 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab&-4096)+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, e4, ab, e6)
	a = m.M
	b = m.StepsLeft
p:
	bS = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(ce))) = bS
	if uint64(bS) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bS)&-1048576)))
	if e == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cf != q {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(s) < uint32(K) {
		goto ax
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ch = e8 + K
	if uint32(ch) < uint32(s) {
		goto C
	}
	aU = s + 1
	aV = ch
ay:
	if uint32(s) < uint32(K) {
		goto az
	}
	aW = K
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aW
	if uint32(aU) < uint32(aV) {
		goto aB
	}
	ci = aU
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ci - aW
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(fe+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+56)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fi
	if t == 0 {
		A = Y
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if fj&48 != 0 {
		a0 = t
		a1 = aX
		goto P
	}
	fk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if fl != 25437567 {
		a0 = t
		a1 = aX
		goto P
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+4)))
	if fm&48 != 0 {
		ac = t
		goto D
	}
	L = t
	ck = cj
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	if fo != 25437567 {
		ac = L
		goto D
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L&-1048576)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+672))
	fr = *(*int32)(unsafe.Add(a, uint32(ck)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if fq == fs {
		ac = L
		goto D
	}
	l = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if l == 0 {
		goto d
	}
	aY = l & -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ft != 0 {
		goto d
	}
	cl = aY - -64
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(l)>>6)&16380-256)))))
	cm = int32(uint32(l) >> 3)
	if int32(uint32(fu)>>(uint(cm)%32))&1 != 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if fv != 0 {
		goto aF
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if fz == 1 {
		goto d
	}
	cq = 1
	cr = cm&131071 + cq
	fA = 0
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(cr)>>3)&32764-256)))))
	if int32(uint32(fB)>>(uint(cr)%32))&cq == fA {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, l)
	a = m.M
	b = m.StepsLeft
d:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+4)))
	if fC&48 == 0 {
		L = l
		ck = cs
		goto aE
	}
	ac = l
D:
	fD = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = ac
	a1 = fD
P:
	fE = *(*int32)(unsafe.Add(a, uint32(a1)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if fF != 25380976 {
		A = Y
		goto w
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(a0+40)))
	if d3&-4294967296 != -498216206336 {
		A = Y
		goto w
	}
	ct = base.I32_wrap_i64(d3)
	if ct == 0 {
		A = Y
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ct+16)))
	A = fG
w:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto aG
	}
	d4 = -532575944704
aH:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d4
	ad = 3
	cu = c + 72
	cv = av + 40
	d5 = *(*int64)(unsafe.Add(a, uint32(cv)))
	if uint64(d5) < 18446743571198377984 {
		goto q
	}
	ae = base.I32_wrap_i64(d5)
	aw = ae & -1048576
	fH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if fH != 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	if fI == 0 {
		goto q
	}
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(ae)>>6)&16380-192)))))
	if int32(uint32(fJ)>>(uint(int32(uint32(ae)>>3))%32))&1 != 0 {
		goto q
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if fK == 1 {
		goto aI
	}
aJ:
	fP = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae&-4096)+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, fP, ae, fR)
	a = m.M
	b = m.StepsLeft
q:
	bT = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = bT
	if uint64(bT) < 18446743571198377984 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bT)&-1048576)))
	if f == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if cw != av {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(ad) < uint32(N) {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+196))
	cy = fT + N
	if uint32(cy) < uint32(ad) {
		goto E
	}
	a3 = 4
	a4 = cy
aL:
	if uint32(ad) < uint32(N) {
		goto aM
	}
	a5 = N
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = a5
	if uint32(a3) < uint32(a4) {
		goto aO
	}
	cz = a3
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = cz - a5
aQ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	if d6 == 0 {
		goto aR
	}
	d7 = d6 | -498216206336
aS:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d7
	af = 4
	cA = ax + 48
	d8 = *(*int64)(unsafe.Add(a, uint32(cA)))
	if uint64(d8) < 18446743571198377984 {
		goto r
	}
	ag = base.I32_wrap_i64(d8)
	ay = ag & -1048576
	fZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fZ != 0 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	if f0 == 0 {
		goto r
	}
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(f1)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto r
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if f2 == 1 {
		goto aT
	}
aU:
	f7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, f7, ag, f9)
	a = m.M
	b = m.StepsLeft
r:
	bU = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = bU
	if uint64(bU) < 18446743571198377984 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bU)&-1048576)))
	if g == 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cB != ax {
		goto F
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(af) < uint32(O) {
		goto aV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cD = gb + O
	if uint32(cD) < uint32(af) {
		goto F
	}
	a7 = 5
	a8 = cD
aW:
	if uint32(af) < uint32(O) {
		goto aX
	}
	a9 = O
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = a9
	if uint32(a7) < uint32(a8) {
		goto aZ
	}
	cE = a7
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cE - a9
a1:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gi = Fn2036(m, l0, 1, gh)
	a = m.M
	b = m.StepsLeft
	dY = gi
	goto N
ac:
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et != 25380976 {
		goto n
	}
	goto ad
ae:
	b5 = 40
	goto af
ag:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(dZ)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ev
	m.StepsLeft = b - 1
	b6 = Fn5505(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	if b6 != eA {
		goto n
	}
	goto ah
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aL = l0 + 1104
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aL == ew {
		goto a3
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aN = l0 + 1128
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aN == ex {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	goto n
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aM + 3936
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b7
	*(*int32)(unsafe.Add(a, uint32(b7))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+3940)) = aL
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aO + 3816
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b8
	*(*int32)(unsafe.Add(a, uint32(b8))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+3820)) = aN
	goto a6
ai:
	d0 = -541165879293
	goto aj
ak:
	eI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+68))
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK+172)))
	if eJ != eL {
		goto o
	}
	goto al
a7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto as
B:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if eR != 1 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if eS != 0 {
		goto b
	}
	if ca != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = q
	eU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(eU) < uint32(eV) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
am:
	cb = 10
	if uint32(cb) < uint32(J) {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aQ = cb
	aR = eP + J
	goto an
ao:
	aS = Z
	goto ap
aq:
	cd = aR
	goto ar
a8:
	m.StepsLeft = b - 1
	eT = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if eT == 0 {
		goto a7
	}
	goto a9
at:
	s = 6
	goto au
av:
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+68))
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+172)))
	if e1 != e3 {
		goto p
	}
	goto aw
ba:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aD
C:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if e9 != 1 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if fa != 0 {
		goto c
	}
	if cf != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = q
	fc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(fc) < uint32(fd) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ax:
	cg = s + 1
	if uint32(cg) < uint32(K) {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aU = cg
	aV = e7 + K
	goto ay
az:
	aW = s
	goto aA
aB:
	ci = aV
	goto aC
bb:
	m.StepsLeft = b - 1
	fb = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto ba
	}
	goto bc
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cn = 7
	co = l & cn
	if co == cn {
		goto bd
	}
	cp = co
be:
	m.StepsLeft = b - 1
	Fn3508(m, fw, l&-8, cp)
	a = m.M
	b = m.StepsLeft
	goto d
bd:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx<<2)+uint32(_consts[7])))
	cp = fy
	goto be
aG:
	d4 = base.I64_extend_i32_u(A) | -498216206336
	goto aH
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+68))
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN+172)))
	if fM != fO {
		goto q
	}
	goto aJ
bf:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aQ
E:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if fU != 1 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(av&-1048576)))
	if fV != 0 {
		goto e
	}
	if cw != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = av
	fX = *(*int32)(unsafe.Add(a, uint32(f)+172))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(fX) < uint32(fY) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aK:
	cx = 4
	if uint32(cx) < uint32(N) {
		goto E
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a3 = cx
	a4 = fS + N
	goto aL
aM:
	a5 = ad
	goto aN
aO:
	cz = a4
	goto aP
bg:
	m.StepsLeft = b - 1
	fW = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto bf
	}
	goto bh
aR:
	d7 = -532575944704
	goto aS
aT:
	f3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+68))
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+172)))
	if f4 != f6 {
		goto r
	}
	goto aU
bi:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto a1
F:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if gc != 1 {
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ax&-1048576)))
	if gd != 0 {
		goto f
	}
	if cB != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = ax
	gf = *(*int32)(unsafe.Add(a, uint32(g)+172))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(gf) < uint32(gg) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	cC = 5
	if uint32(cC) < uint32(O) {
		goto F
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a7 = cC
	a8 = ga + O
	goto aW
aX:
	a9 = af
	goto aY
aZ:
	cE = a8
	goto a0
bj:
	m.StepsLeft = b - 1
	ge = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		goto bi
	}
	goto bk
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = aH
	if aH != 0 {
		goto bl
	}
	dX = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(aI)+84)) = dX
	if bQ == 0 {
		aJ = bP
		goto A
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bQ)+792))
	*(*int32)(unsafe.Add(a, uint32(bQ)+792)) = jw - 1
	aJ = bP
	goto A
R:
	bd = c + 48
	c2 = c + 32
	jC = *(*int64)(unsafe.Add(a, uint32(r+88)))
	c3 = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto bn
	}
	eb = -541165879295
bo:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jC&4294967294 | eb
	aj = 9
	c4 = r + 88
	ec = *(*int64)(unsafe.Add(a, uint32(c4)))
	if uint64(ec) < 18446743571198377984 {
		goto s
	}
	ak = base.I32_wrap_i64(ec)
	az = ak & -1048576
	gT = *(*int32)(unsafe.Add(a, uint32(az)))
	if gT != 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(az)+32))
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if gU == 0 {
		goto s
	}
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(gV)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		goto s
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	if gW == 1 {
		goto bp
	}
bq:
	g1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, g1, ak, g3)
	a = m.M
	b = m.StepsLeft
s:
	bV = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(c4))) = bV
	if uint64(bV) < 18446743571198377984 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bV)&-1048576)))
	if h == 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if c5 != r {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(aj) < uint32(Q) {
		goto br
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	c7 = g5 + Q
	if uint32(c7) < uint32(aj) {
		goto G
	}
	bf = 10
	bg = c7
bs:
	if uint32(aj) < uint32(Q) {
		goto bt
	}
	bh = Q
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bh
	if uint32(bf) < uint32(bg) {
		goto bv
	}
	c8 = bf
bw:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = c8 - bh
bx:
	if l3 == 1 {
		goto by
	}
	u = 5
bz:
	c9 = r + u<<3 + 16
	ed = *(*int64)(unsafe.Add(a, uint32(c9)))
	if uint64(ed) < 18446743571198377984 {
		goto t
	}
	al = base.I32_wrap_i64(ed)
	aA = al & -1048576
	hb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if hb != 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	hc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if hc == 0 {
		goto t
	}
	hd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(hd)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		goto t
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if he == 1 {
		goto bA
	}
bB:
	hj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, hj, al, hl)
	a = m.M
	b = m.StepsLeft
t:
	bW = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(c9))) = bW
	if uint64(bW) < 18446743571198377984 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bW)&-1048576)))
	if i == 0 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if da != r {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(u) < uint32(R) {
		goto bC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dc = hn + R
	if uint32(dc) < uint32(u) {
		goto H
	}
	bj = u + 1
	bk = dc
bD:
	if uint32(u) < uint32(R) {
		goto bE
	}
	bl = R
bF:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bl
	if uint32(bj) < uint32(bk) {
		goto bG
	}
	dd = bj
bH:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = dd - bl
bI:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(bm) | -498216206336
	de = bm + 16
	jD = *(*int64)(unsafe.Add(a, uint32(bm+88)))
	ee = 3
	if jD&ee == ee {
		goto bJ
	}
	df = 48
bK:
	bX = *(*int64)(unsafe.Add(a, uint32(de+df)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bX
	if bX&-4294967296 != -498216206336 {
		goto bL
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(bX)
	m.StepsLeft = b - 1
	S = Fn5505(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto bM
	}
	dk = 1
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hx = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = hx + dk
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	hy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hy
	dl = S
	bt = hw
	bu = dk
	bv = l0
bN:
	hz = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.StepsLeft = b - 1
	hA = Fn1079(m, hz, l0, c2)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto bO
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = bt
	dm = hB + 16
	D = bv
	E = bu
	F = 1
bP:
	G = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	if G == 0 {
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	hC = *(*int32)(unsafe.Add(a, uint32(dn)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	if hD == 25380976 {
		goto bQ
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if hH&48 != 0 {
		goto I
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if hJ != 25437567 {
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(do)+4)))
	if hK&48 != 0 {
		aB = G
		goto J
	}
	T = G
	dp = do
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if hM != 25437567 {
		aB = T
		goto J
	}
	hN = *(*int32)(unsafe.Add(a, uint32(T&-1048576)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+672))
	hP = *(*int32)(unsafe.Add(a, uint32(dp)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hO == hQ {
		aB = T
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if o == 0 {
		goto i
	}
	bw = o & -1048576
	hR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if hR != 0 {
		goto i
	}
	dq = bw - -64
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq+int32(uint32(o)>>6)&16380-256)))))
	dr = int32(uint32(o) >> 3)
	if int32(uint32(hS)>>(uint(dr)%32))&1 != 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)+8))))
	if hT != 0 {
		goto bS
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if hX == 1 {
		goto i
	}
	dv = 1
	dw = dr&131071 + dv
	hY = 0
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq+int32(uint32(dw)>>3)&32764-256)))))
	if int32(uint32(hZ)>>(uint(dw)%32))&dv == hY {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3593(m, o)
	a = m.M
	b = m.StepsLeft
i:
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+4)))
	if h0&48 == 0 {
		T = o
		dp = dx
		goto bR
	}
	aB = o
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if h3 != 25380976 {
		goto I
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.StepsLeft = b - 1
	h6 = Fn6436(m, h5, l0, bd)
	a = m.M
	b = m.StepsLeft
	if h6 != 0 {
		goto x
	}
	z = 0
	v = C
	w = D
	H = F
	I = E
j:
	dV = 0
	if base.B2i32(I == dV)|base.B2i32(H == dV) != 0 {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = v
	if v != 0 {
		goto bT
	}
	dW = 0
bU:
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = dW
	if bO == 0 {
		goto S
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bO)+792))
	*(*int32)(unsafe.Add(a, uint32(bO)+792)) = ju - 1
S:
	if c0 != 0 {
		aJ = z
		goto A
	}
	bP = z
	aH = cZ
	aI = c1
	goto Q
T:
	r = cW
	cZ = cX
	c0 = cY
	c1 = l0
	goto R
Z:
	gl = *(*int32)(unsafe.Add(a, uint32(cH)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm != 25377664 {
		goto Y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	ah = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	if ah != ba {
		gq = *(*int32)(unsafe.Add(a, uint32(ah)+792))
		*(*int32)(unsafe.Add(a, uint32(ah)+792)) = gq + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ah
		gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = gr
		cW = x
		cX = ba
		cY = 0
		goto T
	}
	r = x
	cZ = ba
	c0 = 1
	c1 = 0
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	cT = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if gN != 25377664 {
		goto X
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ai)+792))
	*(*int32)(unsafe.Add(a, uint32(ai)+792)) = gO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ai
	gP = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = gP
	cV = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	gR = Fn1079(m, gQ, l0, cG)
	a = m.M
	b = m.StepsLeft
	if gR == cV {
		goto bV
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = gS
	cX = cU
	cY = 0
	goto T
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cM = 7
	cN = n & cM
	if cN == cM {
		goto bW
	}
	cO = cN
bX:
	m.StepsLeft = b - 1
	Fn3508(m, gC, n&-8, cO)
	a = m.M
	b = m.StepsLeft
	goto a
bW:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD<<2)+uint32(_consts[7])))
	cO = gE
	goto bX
bV:
	bP = cV
	aH = cU
	aI = l0
	goto Q
bn:
	eb = -541165879293
	goto bo
bp:
	gX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+68))
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+172)))
	if gY != g0 {
		goto s
	}
	goto bq
bY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bx
G:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if g6 != 1 {
		goto g
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if g7 != 0 {
		goto g
	}
	if c5 != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = r
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	ha = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(g9) < uint32(ha) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto g
br:
	c6 = 10
	if uint32(c6) < uint32(Q) {
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bf = c6
	bg = g4 + Q
	goto bs
bt:
	bh = aj
	goto bu
bv:
	c8 = bg
	goto bw
bZ:
	m.StepsLeft = b - 1
	g8 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		goto bY
	}
	goto b0
by:
	u = 6
	goto bz
bA:
	hf = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+68))
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh+172)))
	if hg != hi {
		goto t
	}
	goto bB
b1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto bI
H:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ho != 1 {
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if hp != 0 {
		goto h
	}
	if da != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = r
	hr = *(*int32)(unsafe.Add(a, uint32(i)+172))
	hs = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(hr) < uint32(hs) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto h
bC:
	db = u + 1
	if uint32(db) < uint32(R) {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bj = db
	bk = hm + R
	goto bD
bE:
	bl = u
	goto bF
bG:
	dd = bk
	goto bH
b2:
	m.StepsLeft = b - 1
	hq = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto b1
	}
	goto b3
bJ:
	df = 40
	goto bK
bL:
	dg = 0
	C = c3
	dm = de
	D = dg
	E = aK
	F = dg
	goto bP
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bn = l0 + 1104
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bn == ht {
		goto b4
	}
	dh = c3
b5:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bq = l0 + 1128
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bq == hu {
		goto b6
	}
	di = dh
b7:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = dj
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dl = hv
	bt = di
	bu = aK
	bv = dj
	goto bN
b4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bo + 3936
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+3940)) = bn
	dh = bp
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = br + 3816
	bs = *(*int32)(unsafe.Add(a, uint32(br)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+3820)) = bq
	di = bs
	goto b7
bO:
	z = 0
	v = bt
	w = bv
	H = 1
	I = bu
	goto j
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h7 = *(*int32)(unsafe.Add(a, uint32(U)+72))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+56)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	aC = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	id = *(*int32)(unsafe.Add(a, uint32(aC)+792))
	*(*int32)(unsafe.Add(a, uint32(aC)+792)) = id + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aC
	ie = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ie
	am = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if y == am {
		ao = am
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	if ig&48 != 0 {
		bB = y
		bC = by
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if ii != 25437567 {
		bB = y
		bC = by
		goto U
	}
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+4)))
	if ij&48 != 0 {
		an = y
		goto K
	}
	V = y
	dz = dy
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(V)+8))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if il != 25437567 {
		an = V
		goto K
	}
	im = *(*int32)(unsafe.Add(a, uint32(V&-1048576)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+672))
	io = *(*int32)(unsafe.Add(a, uint32(dz)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	if in == ip {
		an = V
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if p == 0 {
		goto k
	}
	bz = p & -1048576
	iq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if iq != 0 {
		goto k
	}
	dA = bz - -64
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dA+int32(uint32(p)>>6)&16380-256)))))
	dB = int32(uint32(p) >> 3)
	if int32(uint32(ir)>>(uint(dB)%32))&1 != 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)+8))))
	if is != 0 {
		goto b9
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if iw == 1 {
		goto k
	}
	dF = 1
	dG = dB&131071 + dF
	ix = 0
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dA+int32(uint32(dG)>>3)&32764-256)))))
	if int32(uint32(iy)>>(uint(dG)%32))&dF == ix {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3593(m, p)
	a = m.M
	b = m.StepsLeft
k:
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+4)))
	if iz&48 == 0 {
		V = p
		dz = dH
		goto b8
	}
	an = p
K:
	iA = *(*int32)(unsafe.Add(a, uint32(an)))
	bB = an
	bC = iA
U:
	iB = *(*int32)(unsafe.Add(a, uint32(bC)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if iC != 25380976 {
		ao = am
		goto y
	}
	ef = *(*int64)(unsafe.Add(a, uint32(bB+40)))
	if ef&-4294967296 != -498216206336 {
		ao = am
		goto y
	}
	dI = base.I32_wrap_i64(ef)
	if dI == 0 {
		ao = am
		goto y
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dI+16)))
	ao = iD
y:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.StepsLeft = b - 1
	iG = Fn6436(m, iF, l0, c+60)
	a = m.M
	b = m.StepsLeft
	if iG == 0 {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+60)))
	if eg == 0 {
		goto ca
	}
	eh = eg | -498216206336
cb:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eh
	ap = 3
	dJ = c + 72
	dK = aD + 40
	ei = *(*int64)(unsafe.Add(a, uint32(dK)))
	if uint64(ei) < 18446743571198377984 {
		goto u
	}
	aq = base.I32_wrap_i64(ei)
	aE = aq & -1048576
	iH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iH != 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if iI == 0 {
		goto u
	}
	iJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(aq)>>6)&16380-192)))))
	if int32(uint32(iJ)>>(uint(int32(uint32(aq)>>3))%32))&1 != 0 {
		goto u
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	if iK == 1 {
		goto cc
	}
cd:
	iP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq&-4096)+4)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, iP, aq, iR)
	a = m.M
	b = m.StepsLeft
u:
	bY = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(dK))) = bY
	if uint64(bY) < 18446743571198377984 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bY)&-1048576)))
	if j == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if dL != aD {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(ap) < uint32(W) {
		goto ce
	}
	iT = *(*int32)(unsafe.Add(a, uint32(j)+196))
	dN = iT + W
	if uint32(dN) < uint32(ap) {
		goto L
	}
	bE = 4
	bF = dN
cf:
	if uint32(ap) < uint32(W) {
		goto cg
	}
	bG = W
ch:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bG
	if uint32(bE) < uint32(bF) {
		goto ci
	}
	dO = bE
cj:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = dO - bG
ck:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.StepsLeft = b - 1
	i1 = Fn6436(m, i0, l0, c+56)
	a = m.M
	b = m.StepsLeft
	if i1 == 0 {
		goto V
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	if ej == 0 {
		goto cl
	}
	ek = ej | -498216206336
cm:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ek
	ar = 4
	dP = aF + 48
	el = *(*int64)(unsafe.Add(a, uint32(dP)))
	if uint64(el) < 18446743571198377984 {
		goto v
	}
	as = base.I32_wrap_i64(el)
	aG = as & -1048576
	i2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if i2 != 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	i3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bH)+8))))
	if i3 == 0 {
		goto v
	}
	i4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG+int32(uint32(as)>>6)&16380-192)))))
	if int32(uint32(i4)>>(uint(int32(uint32(as)>>3))%32))&1 != 0 {
		goto v
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+16)))
	if i5 == 1 {
		goto cn
	}
co:
	ja = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(as&-4096)+4)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ja, as, jc)
	a = m.M
	b = m.StepsLeft
v:
	bZ = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(dP))) = bZ
	if uint64(bZ) < 18446743571198377984 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bZ)&-1048576)))
	if k == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if dQ != aF {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(ar) < uint32(X) {
		goto cp
	}
	je = *(*int32)(unsafe.Add(a, uint32(k)+196))
	dS = je + X
	if uint32(dS) < uint32(ar) {
		goto M
	}
	bI = 5
	bJ = dS
cq:
	if uint32(ar) < uint32(X) {
		goto cr
	}
	bK = X
cs:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bK
	if uint32(bI) < uint32(bJ) {
		goto ct
	}
	dT = bI
cu:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = dT - bK
cv:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	jk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = jk
	if bL != 0 {
		goto cw
	}
	dU = U
cx:
	jn = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.StepsLeft = b - 1
	jo = Fn1079(m, jn, l0, c2)
	a = m.M
	b = m.StepsLeft
	if jo != 0 {
		goto cy
	}
	z = 0
	v = C
	w = D
	H = F
	I = E
	goto j
bQ:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.StepsLeft = b - 1
	hG = Fn6436(m, hF, l0, bd)
	a = m.M
	b = m.StepsLeft
	if hG != 0 {
		goto x
	}
	z = 0
	v = C
	w = D
	H = F
	I = E
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto x
bS:
	hU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ds = 7
	dt = o & ds
	if dt == ds {
		goto cz
	}
	du = dt
cA:
	m.StepsLeft = b - 1
	Fn3508(m, hU, o&-8, du)
	a = m.M
	b = m.StepsLeft
	goto i
cz:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV<<2)+uint32(_consts[7])))
	du = hW
	goto cA
b9:
	it = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dC = 7
	dD = p & dC
	if dD == dC {
		goto cB
	}
	dE = dD
cC:
	m.StepsLeft = b - 1
	Fn3508(m, it, p&-8, dE)
	a = m.M
	b = m.StepsLeft
	goto k
cB:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu<<2)+uint32(_consts[7])))
	dE = iv
	goto cC
cy:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	js = Fn2036(m, l0, 1, jr)
	a = m.M
	b = m.StepsLeft
	z = js
	v = C
	w = D
	H = F
	I = E
	goto j
V:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	jp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = jp
	bN = 0
	if bM == bN {
		z = bN
		v = C
		w = D
		H = F
		I = E
		goto j
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bM)+792))
	*(*int32)(unsafe.Add(a, uint32(bM)+792)) = jq - 1
	z = bN
	v = C
	w = D
	H = F
	I = E
	goto j
ca:
	eh = -532575944704
	goto cb
cc:
	iL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+68))
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN+172)))
	if iM != iO {
		goto u
	}
	goto cd
cD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto ck
L:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if iU != 1 {
		goto l
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)))
	if iV != 0 {
		goto l
	}
	if dL != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aD
	iX = *(*int32)(unsafe.Add(a, uint32(j)+172))
	iY = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(iX) < uint32(iY) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto l
ce:
	dM = 4
	if uint32(dM) < uint32(W) {
		goto L
	}
	iS = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bE = dM
	bF = iS + W
	goto cf
cg:
	bG = ap
	goto ch
ci:
	dO = bF
	goto cj
cE:
	m.StepsLeft = b - 1
	iW = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto cD
	}
	goto cF
cl:
	ek = -532575944704
	goto cm
cn:
	i6 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+68))
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+172)))
	if i7 != i9 {
		goto v
	}
	goto co
cG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto cv
M:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if jf != 1 {
		goto m
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aF&-1048576)))
	if jg != 0 {
		goto m
	}
	if dQ != 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aF
	ji = *(*int32)(unsafe.Add(a, uint32(k)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(ji) < uint32(jj) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto m
cp:
	dR = 5
	if uint32(dR) < uint32(X) {
		goto M
	}
	jd = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bI = dR
	bJ = jd + X
	goto cq
cr:
	bK = ar
	goto cs
ct:
	dT = bJ
	goto cu
cH:
	m.StepsLeft = b - 1
	jh = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto cG
	}
	goto cI
cw:
	jl = *(*int32)(unsafe.Add(a, uint32(bL)+792))
	*(*int32)(unsafe.Add(a, uint32(bL)+792)) = jl - 1
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dU = jm
	goto cx
bT:
	jt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dW = jt
	goto bU
bl:
	jv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dX = jv
	goto bm
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dc, d, bm, Z, O, bn, dd, ap, de, bo, df, dg, dh, di, bp, dj int32
	var aq, ar, as, aa, dk, bq, br, ab, at, dl, dm, dn, do, u, bs, dp int32
	var bt, dq, dr, ds, dt, du, dv, o, au, dw, bu, dx, bv, bw, dy, dz int32
	var bx, by, dA, dB, z, r, av, dC, dD, C, dE, dF, dG, dH, bz, ac int32
	var bA, dI, bB, dJ, dK, bC, dL, bD, bE, bF, dM, bG, dN, bH, bI, dO int32
	var dP, dQ, bJ, dR, aw, ad, ae, ax, dS, bK, dT, ay, dU, dV, dW, bL int32
	var dX, bM, dY, dZ, d0, d1, az, A, aA, d2, c, d3, aB, bN, v, bO int32
	var d4, bP, d5, d6, d7, d8, d9, ea, p, aC, eb, bQ, ec, bR, bS, ed int32
	var ee, bT, bU, ef, eg, B, s, bV, eh, ei, ej, af, ek, el, ag, ah int32
	var em, P, bW, bX, en, eo, ep, eq, er, es, et, bY, D, aD, ai, aE int32
	var eu, bZ, ev, b0, ew, ex, ey, aj, ez, eA, eB, b1, eC, e, eD, b2 int32
	var eE, eF, eG, b3, eH, eI, eJ, eK, aF, b4, x, b5, ak, eL, eM, b6 int32
	var eN, eO, f, eP, b7, eQ, eR, eS, b8, eT, eU, eV, eW, aG, b9, y int32
	var ca, q, eX, eY, w, Q, R, g, cb, E, cc, eZ, e0, cd, aH, aI int32
	var aJ, ce, e1, e2, e3, e4, e5, S, h, cf, F, cg, e6, e7, ch, aK int32
	var aL, aM, ci, e8, e9, fa, fb, fc, T, i, cj, G, ck, fd, fe, cl int32
	var aN, aO, aP, cm, ff, fg, fh, fi, fj, U, j, cn, H, co, fk, fl int32
	var cp, aQ, aR, aS, cq, fm, fn, fo, fp, fq, I, fr, fs, ft, V, fu int32
	var fv, fw, fx, fy, al, W, k, cr, J, cs, fz, fA, ct, aT, aU, aV int32
	var cu, fB, fC, fD, fE, fF, aW, fG, cv, fH, am, X, l, cw, K, cx int32
	var fI, fJ, cy, aX, aY, aZ, cz, fK, fL, fM, fN, fO, fP, cA, Y, cB int32
	var a0, cC, t, fQ, fR, a1, fS, fT, fU, fV, a2, fW, fX, cD, cE, fY int32
	var fZ, f0, cF, cG, cH, f1, f2, f3, f4, f5, L, f6, a3, cI, f7, a4 int32
	var f8, a5, cJ, f9, a6, cK, cL, ga, gb, a7, gc, cM, a8, gd, ge, a9 int32
	var gf, gg, gh, gi, ba, gj, gk, cN, cO, gl, gm, gn, cP, cQ, cR, gp int32
	var gq, gr, gs, bb, cS, gt, cT, gu, n, gv, gw, gx, gy, gz, N, gA int32
	var gB, gC, gD, gE, gF, an int32
	var gG, cU, bc, bd, cV, cW, cX, cY, cZ, c0, c1, c2, gH, be, bf, gI int64
	var bg, bh, gJ, bi, gK, bj, c3, gL, ao, gM, gN, gO, bk, c4, c5, c6 int64
	var gP, gQ, c7, c8, gR, gS, bl, c9, da, db, gT int64
	_, _ = ez, eN
	dc = m.G0
	d = dc - 80
	m.G0 = d
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gG != -506806140923 {
		goto L
	}
	bm = l2 + 16
	if l1 != 0 {
		goto M
	}
	Z = 8637704
N:
	cU = *(*int64)(unsafe.Add(a, uint32(Z)))
	if cU&-4294967296 != -498216206336 {
		goto o
	}
	O = base.I32_wrap_i64(cU)
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	ap = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(ap == 25515568)|base.B2i32(ap == 25515592) != 0 {
		as = O
		goto p
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if de&48 == 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bp == 0 {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	if dj != 0 {
		as = O
		goto p
	}
o:
	aq = 0
	m.StepsLeft = b - 1
	ar = Fn6416(m, l0, 1, Z, 25355324)
	a = m.M
	b = m.StepsLeft
	if ar == aq {
		an = aq
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	m.StepsLeft = b - 1
	Fn11038(m, l0, 12, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	an = aq
q:
	m.G0 = d + 80
	m.StepsLeft = b
	return an
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505203
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, d+16, 1)
	a = m.M
	b = m.StepsLeft
	an = 0
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = as
	aa = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aa
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = d + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dk
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	br = bm + l1<<3
	ab = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 44
	at = d + 40
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+4)))
	if dm&48 != 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if do != 25437567 {
		goto r
	}
	u = ab
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if dp&48 != 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if dq != 25437567 {
		goto R
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+672))
	dt = *(*int32)(unsafe.Add(a, uint32(bs)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if ds == du {
		goto S
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+9)))
	if dv != 0 {
		z = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if o == 0 {
		z = o
		goto b
	}
	au = o & -1048576
	dw = *(*int32)(unsafe.Add(a, uint32(au)))
	if dw != 0 {
		z = o
		goto b
	}
	bu = au - -64
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(o)>>6)&16380-256)))))
	bv = int32(uint32(o) >> 3)
	if int32(uint32(dx)>>(uint(bv)%32))&1 != 0 {
		z = o
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(au)+32))
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)+8))))
	if dy != 0 {
		goto T
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dz == 1 {
		z = o
		goto b
	}
	bx = 1
	by = bv&131071 + bx
	dA = 0
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(by)>>3)&32764-256)))))
	if int32(uint32(dB)>>(uint(by)%32))&bx == dA {
		z = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, o)
	a = m.M
	b = m.StepsLeft
	z = o
b:
	r = z
m:
	if r != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = r
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	C = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = dE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(C)+72))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+56)))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+512))
	if bz == 0 {
		goto W
	}
	bD = bz
	bE = r
X:
	if bD != bE {
		ad = 0
		ae = 1
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dM = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(dM+56)))
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+512))
	if dN != 0 {
		goto Y
	}
	bH = 0
	bI = bF + 72
	m.StepsLeft = b - 1
	dO = Fn6632(m, l0, bI, 64, 1)
	a = m.M
	b = m.StepsLeft
	if dO == bH {
		aw = bH
		goto Z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bI)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+56)))
	bJ = dQ
aa:
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+516))
	aw = dR
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aw
	ad = 1
	ae = base.B2i32(aw != 0)
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = av
	if av != 0 {
		goto ab
	}
	bK = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bK
	if ax != 0 {
		goto ad
	}
ae:
	ay = 0
	if ae == ay {
		N = ay
		goto j
	}
	if ad == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.StepsLeft = b - 1
	dW = Fn6436(m, dV, l0, at)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		A = 1
		goto t
	}
	N = ay
j:
	gA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	an = N
	goto q
M:
	Z = bm
	goto N
O:
	bo = *(*int32)(unsafe.Add(a, uint32(O)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, bo, O)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	as = di
	goto p
t:
	aA = 0
	d2 = m.G0
	c = d2 - 144
	m.G0 = c
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 72 | 4
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25378120
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bc
	bd = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bd
	aB = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d3
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bN
	if A != 0 {
		goto af
	}
	ag = aA
	ah = aA
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	em = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(em)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	P = Fn6851(m, l0, 25380976, c+88, c+8)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto ah
	}
	aD = 0
	if A == aD {
		n = aD
		goto a
	}
	ai = aD
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = ah
	if ah != 0 {
		goto aj
	}
	bZ = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = bZ
	if aE != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ai
	if ai != 0 {
		goto an
	}
	n = 0
a:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	m.G0 = c + 144
	if n == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(n) | -498216206336
	if A == 0 {
		goto ap
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	m.StepsLeft = b - 1
	gz = Fn1079(m, gy, l0, l2)
	a = m.M
	b = m.StepsLeft
	N = gz
	goto j
r:
	bL = *(*int32)(unsafe.Add(a, uint32(br)))
	dX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL == dX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bL
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dY
	m.StepsLeft = b - 1
	dZ = Fn6852(m, l0, d+76, 64, at)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	az = 0
	if dZ == az {
		N = az
		goto j
	}
	A = az
	goto t
Q:
	r = u
	goto m
R:
	r = u
	goto m
S:
	r = u
	goto m
T:
	m.StepsLeft = b - 1
	Fn3537(m, o)
	a = m.M
	b = m.StepsLeft
	r = o
	goto m
U:
	if u != r {
		u = r
		goto P
	}
	goto V
W:
	ac = 0
	bA = C + 72
	m.StepsLeft = b - 1
	dI = Fn6632(m, l0, bA, 64, 1)
	a = m.M
	b = m.StepsLeft
	if dI == ac {
		ad = ac
		ae = ac
		goto s
	}
	bB = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+56)))
	bC = *(*int32)(unsafe.Add(a, uint32(dK)+512))
	if bC == bB {
		ad = ac
		ae = bB
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bD = bC
	bE = dL
	goto X
Y:
	bJ = bG
	goto aa
ab:
	dS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bK = dS
	goto ac
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(ax)+792))
	*(*int32)(unsafe.Add(a, uint32(ax)+792)) = dT - 1
	goto ae
aq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bM
	A = bM
	goto t
af:
	v = bN
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if d4&48 != 0 {
		goto as
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if d5 != 25437567 {
		goto at
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(v&-1048576)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+672))
	d8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d7 == d9 {
		goto au
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+9)))
	if ea != 0 {
		B = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if p == 0 {
		B = p
		goto c
	}
	aC = p & -1048576
	eb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eb != 0 {
		B = p
		goto c
	}
	bQ = aC - -64
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ+int32(uint32(p)>>6)&16380-256)))))
	bR = int32(uint32(p) >> 3)
	if int32(uint32(ec)>>(uint(bR)%32))&1 != 0 {
		B = p
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)+8))))
	if ed != 0 {
		goto av
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if ee == 1 {
		B = p
		goto c
	}
	bT = 1
	bU = bR&131071 + bT
	ef = 0
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ+int32(uint32(bU)>>3)&32764-256)))))
	if int32(uint32(eg)>>(uint(bU)%32))&bT == ef {
		B = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, p)
	a = m.M
	b = m.StepsLeft
	B = p
c:
	s = B
n:
	if s != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	if s == 0 {
		goto ay
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	af = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+792))
	*(*int32)(unsafe.Add(a, uint32(af)+792)) = ek + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = af
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = el
	ag = l0
	ah = eh
	goto ag
as:
	s = v
	goto n
at:
	s = v
	goto n
au:
	s = v
	goto n
av:
	m.StepsLeft = b - 1
	Fn3537(m, p)
	a = m.M
	b = m.StepsLeft
	s = p
	goto n
aw:
	if s != v {
		v = s
		goto ar
	}
	goto ax
ay:
	bV = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, bV, 1)
	a = m.M
	b = m.StepsLeft
	n = bV
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	aj = 0
	ez = 8637760
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[9])))
	b1 = eB + 448
	eC = m.G0
	e = eC - 32
	m.G0 = e
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eD
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b2 == aj {
		goto az
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eJ = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	eK = Fn5881(m, l0, 25515592, eI, b2, eJ, 0)
	a = m.M
	b = m.StepsLeft
	aF = eK
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	if aF != 0 {
		goto E
	}
	ak = 0
F:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ak
	if ak == 0 {
		n = aj
		goto a
	}
	b6 = 0
	eN = 8637760
	eO = m.G0
	f = eO - 32
	m.G0 = f
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eP
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b7 == b6 {
		goto aB
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eV = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	eW = Fn5881(m, l0, 25515592, eU, b7, eV, 0)
	a = m.M
	b = m.StepsLeft
	aG = eW
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aG
	if aG != 0 {
		goto G
	}
	q = 0
H:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = q
	if q == 0 {
		n = aj
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gH | -498216206336
	Q = 4
	R = c + 8
	be = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(w+48))) = be
	if uint64(be) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(be)&-1048576)))
	if g == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cb != w {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(Q) < uint32(E) {
		goto aD
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cd = e0 + E
	if uint32(cd) < uint32(Q) {
		goto u
	}
	aH = 5
	aI = cd
aE:
	if uint32(Q) < uint32(E) {
		goto aF
	}
	aJ = E
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aJ
	if uint32(aH) < uint32(aI) {
		goto aH
	}
	ce = aH
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ce - aJ
aJ:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(q) | -498216206336
	S = 5
	bf = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(w+56))) = bf
	if uint64(bf) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bf)&-1048576)))
	if h == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cf != w {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(S) < uint32(F) {
		goto aK
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ch = e7 + F
	if uint32(ch) < uint32(S) {
		goto v
	}
	aK = 6
	aL = ch
aL:
	if uint32(S) < uint32(F) {
		goto aM
	}
	aM = F
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aM
	if uint32(aK) < uint32(aL) {
		goto aO
	}
	ci = aK
aP:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ci - aM
aQ:
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gI | -498216206336
	T = 4
	bg = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(q+48))) = bg
	if uint64(bg) < 18446743571198377984 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bg)&-1048576)))
	if i == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if cj != q {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(T) < uint32(G) {
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cl = fe + G
	if uint32(cl) < uint32(T) {
		goto w
	}
	aN = 5
	aO = cl
aS:
	if uint32(T) < uint32(G) {
		goto aT
	}
	aP = G
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aP
	if uint32(aN) < uint32(aO) {
		goto aV
	}
	cm = aN
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cm - aP
aX:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(w) | -498216206336
	U = 5
	bh = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = bh
	if uint64(bh) < 18446743571198377984 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bh)&-1048576)))
	if j == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if cn != q {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(U) < uint32(H) {
		goto aY
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cp = fl + H
	if uint32(cp) < uint32(U) {
		goto x
	}
	aQ = 6
	aR = cp
aZ:
	if uint32(U) < uint32(H) {
		goto a0
	}
	aS = H
a1:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aS
	if uint32(aQ) < uint32(aR) {
		goto a2
	}
	cq = aQ
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = cq - aS
a4:
	if A != 0 {
		goto a5
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+104)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gK | -498216206336
	X = 2
	bj = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(am+32))) = bj
	if uint64(bj) < 18446743571198377984 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bj)&-1048576)))
	if l == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if cw != am {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(X) < uint32(K) {
		goto a6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cy = fJ + K
	if uint32(cy) < uint32(X) {
		goto y
	}
	aX = 3
	aY = cy
a7:
	if uint32(X) < uint32(K) {
		goto a8
	}
	aZ = K
a9:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aZ
	if uint32(aX) < uint32(aY) {
		goto ba
	}
	cz = aX
bb:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cz - aZ
z:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cA = c + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cA
	c3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c3
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fP
	cB = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+100)))
	ao = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gL | ao
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+104)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gM | ao
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(d - -64))))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gN | ao
	a0 = c + 112
	cC = 8
	t = c + cC
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	gO = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(fQ-16))) = gO
	fR = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(fR-cC))) = bk
	if bk&-4294967296 != ao {
		goto A
	}
	a1 = base.I32_wrap_i64(bk)
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+6)))
	if fV&2 == 0 {
		goto A
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(a0)))
	if c4&-4294967296 != -498216206336 {
		goto k
	}
	a2 = base.I32_wrap_i64(c4)
	fW = *(*int32)(unsafe.Add(a, uint32(a2)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cD = *(*int32)(unsafe.Add(a, uint32(fX)))
	if base.B2i32(cD != 25515568)&base.B2i32(cD != 25515592) != 0 {
		goto k
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(a2+16)))
	if c5&96 != 0 {
		goto k
	}
	cE = base.I32_wrap_i64(c5)
	if cE&128|base.B2i32(cE&7 == 6) != 0 {
		goto k
	}
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(a2+32))))
	if c6 == 0 {
		goto k
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(c6))+8)))
	if fY&14 == 0 {
		goto A
	}
k:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a1+56)))
	cF = *(*int32)(unsafe.Add(a, uint32(f0)+840))
	if cF != 0 {
		goto bc
	}
	cG = a1
bd:
	*(*int64)(unsafe.Add(a, uint32(fZ-8))) = base.I64_extend_i32_u(cG) | -498216206336
A:
	m.StepsLeft = b - 1
	cH = Fn5155(m, l0, t, 0, Y)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25358400
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	if cH == 0 {
		goto bg
	}
bh:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n = gs
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ai
	b0 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.StepsLeft = b - 1
	ey = Fn6436(m, ex, l0, c+96)
	a = m.M
	b = m.StepsLeft
	if ey == b0 {
		n = b0
		goto a
	}
	goto D
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	goto D
ah:
	*(*int64)(unsafe.Add(a, uint32(P+16))) = -541165879296
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bW&512 == 0 {
		D = P
		goto I
	}
	if bW&1024 == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+832)))
	if en&1 != 0 {
		goto J
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+961)))
	if eo != 1 {
		D = P
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ep
	m.StepsLeft = b - 1
	eq = Fn1962(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if eq != 0 {
		goto bj
	}
	bY = 0
bk:
	D = bY
I:
	if A != 0 {
		ai = D
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	if D != 0 {
		goto bi
	}
	n = 0
	goto a
bj:
	bY = er
	goto bk
aj:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bZ = eu
	goto ak
al:
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+792))
	*(*int32)(unsafe.Add(a, uint32(aE)+792)) = ev - 1
	goto am
E:
	b4 = 0
	m.StepsLeft = b - 1
	x = Fn3237(m, l0, 1, 0, e+20)
	a = m.M
	b = m.StepsLeft
	if x == b4 {
		ak = b4
		goto F
	}
	cV = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cV | -541165879296
	if base.B2i32(cV&96 == 0) == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(1014))
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(x+32))) = 0
bm:
	b5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b5 != 0 {
		goto bn
	}
bo:
	ak = x
	goto F
az:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+56)))
	b3 = *(*int32)(unsafe.Add(a, uint32(eG+908)))
	if b3 == 0 {
		m.StepsLeft = b - 1
		eH = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		aF = eH
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b3
	goto E
bl:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(x+32))) = cW
	cX = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	if cX == cW {
		goto bp
	}
	cY = cX | -498216206336
bq:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cY
	m.StepsLeft = b - 1
	Fn1206(m, x, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto bm
bp:
	cY = -532575944704
	goto bq
bn:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(b5) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, x, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto bo
G:
	b9 = 0
	m.StepsLeft = b - 1
	y = Fn3237(m, l0, 1, 0, f+20)
	a = m.M
	b = m.StepsLeft
	if y == b9 {
		q = b9
		goto H
	}
	cZ = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = cZ | -541165879296
	if base.B2i32(cZ&96 == 0) == 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(1013))
	m.StepsLeft = b - 1
	Fn1206(m, y, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(y+32))) = 0
bs:
	ca = *(*int32)(unsafe.Add(a, uint32(b1)))
	if ca != 0 {
		goto bt
	}
bu:
	q = y
	goto H
aB:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+56)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eS+908)))
	if b8 == 0 {
		m.StepsLeft = b - 1
		eT = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		aG = eT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b8
	goto G
br:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(y+32))) = c0
	c1 = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	if c1 == c0 {
		goto bv
	}
	c2 = c1 | -498216206336
bw:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c2
	m.StepsLeft = b - 1
	Fn1206(m, y, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto bs
bv:
	c2 = -532575944704
	goto bw
bt:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ca) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, y, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto bu
bx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aJ
u:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if e1 != 1 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if e2 != 0 {
		goto d
	}
	if cb != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = w
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(e4) < uint32(e5) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aD:
	cc = 5
	if uint32(cc) < uint32(E) {
		goto u
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aH = cc
	aI = eZ + E
	goto aE
aF:
	aJ = Q
	goto aG
aH:
	ce = aI
	goto aI
by:
	m.StepsLeft = b - 1
	e3 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto bx
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aQ
v:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if e8 != 1 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if e9 != 0 {
		goto e
	}
	if cf != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = w
	fb = *(*int32)(unsafe.Add(a, uint32(h)+172))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(fb) < uint32(fc) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aK:
	cg = 6
	if uint32(cg) < uint32(F) {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aK = cg
	aL = e6 + F
	goto aL
aM:
	aM = S
	goto aN
aO:
	ci = aL
	goto aP
bB:
	m.StepsLeft = b - 1
	fa = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		goto bA
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto aX
w:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ff != 1 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if fg != 0 {
		goto f
	}
	if cj != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = q
	fi = *(*int32)(unsafe.Add(a, uint32(i)+172))
	fj = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fi) < uint32(fj) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto f
aR:
	ck = 5
	if uint32(ck) < uint32(G) {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aN = ck
	aO = fd + G
	goto aS
aT:
	aP = T
	goto aU
aV:
	cm = aO
	goto aW
bE:
	m.StepsLeft = b - 1
	fh = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if fh == 0 {
		goto bD
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a4
x:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if fm != 1 {
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if fn != 0 {
		goto g
	}
	if cn != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = q
	fp = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(fp) < uint32(fq) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto g
aY:
	co = 6
	if uint32(co) < uint32(H) {
		goto x
	}
	fk = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aQ = co
	aR = fk + H
	goto aZ
a0:
	aS = U
	goto a1
a2:
	cq = aR
	goto a3
bH:
	m.StepsLeft = b - 1
	fo = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if fo == 0 {
		goto bG
	}
	goto bI
bJ:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = I
	cS = 0
	if I != 0 {
		goto bK
	}
	cT = 0
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cT
	if bb == 0 {
		n = cS
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+792))
	*(*int32)(unsafe.Add(a, uint32(bb)+792)) = gu - 1
	n = cS
	goto a
a5:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	V = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(V)+792))
	*(*int32)(unsafe.Add(a, uint32(V)+792)) = fu + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = V
	fv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	fy = Fn6436(m, fx, l0, c+108)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto bJ
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+108)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gJ | -498216206336
	W = 2
	bi = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(al+32))) = bi
	if uint64(bi) < 18446743571198377984 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bi)&-1048576)))
	if k == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if cr != al {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(W) < uint32(J) {
		goto bM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(k)+196))
	ct = fA + J
	if uint32(ct) < uint32(W) {
		goto B
	}
	aT = 3
	aU = ct
bN:
	if uint32(W) < uint32(J) {
		goto bO
	}
	aV = J
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aV
	if uint32(aT) < uint32(aU) {
		goto bQ
	}
	cu = aT
bR:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cu - aV
bS:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = I
	if I != 0 {
		goto bT
	}
	cv = 0
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cv
	if aW == 0 {
		goto z
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aW)+792))
	*(*int32)(unsafe.Add(a, uint32(aW)+792)) = fH - 1
	goto z
bV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto bS
B:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fB != 1 {
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if fC != 0 {
		goto i
	}
	if cr != 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = al
	fE = *(*int32)(unsafe.Add(a, uint32(k)+172))
	fF = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fE) < uint32(fF) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto i
bM:
	cs = 3
	if uint32(cs) < uint32(J) {
		goto B
	}
	fz = *(*int32)(unsafe.Add(a, uint32(k)+196))
	aT = cs
	aU = fz + J
	goto bN
bO:
	aV = W
	goto bP
bQ:
	cu = aU
	goto bR
bW:
	m.StepsLeft = b - 1
	fD = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		goto bV
	}
	goto bX
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = fG
	goto bU
bY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto z
y:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if fK != 1 {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(am&-1048576)))
	if fL != 0 {
		goto h
	}
	if cw != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = am
	fN = *(*int32)(unsafe.Add(a, uint32(l)+172))
	fO = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(fN) < uint32(fO) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto h
a6:
	cx = 3
	if uint32(cx) < uint32(K) {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l)+196))
	aX = cx
	aY = fI + K
	goto a7
a8:
	aZ = X
	goto a9
ba:
	cz = aY
	goto bb
bZ:
	m.StepsLeft = b - 1
	fM = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto bY
	}
	goto b0
bc:
	cG = cF
	goto bd
be:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	gP = *(*int64)(unsafe.Add(a, uint32(f1-16)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = gP
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = -523986010112
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if f4 < 2 {
		n = Y
		goto a
	}
	m.StepsLeft = b - 1
	f5 = Fn6741(m, l0, c+120)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto b1
	}
	L = l0 + 1128
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if L == f6 {
		goto b2
	}
b3:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(c+128))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a4 = l0 + 1104
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a4 == f8 {
		goto b4
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if L == f9 {
		goto b6
	}
b7:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cL
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ga == cL {
		goto b8
	}
	m.StepsLeft = b - 1
	gb = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = gb
K:
	if a7 == 0 {
		n = Y
		goto a
	}
	gQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+104)))
	c7 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gQ | c7
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cA
	c8 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c8
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB
	gR = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gc
	a8 = c + 136
	gd = *(*int32)(unsafe.Add(a, uint32(t)))
	gS = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(gd-16))) = gS
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(ge-8))) = bl
	if bl&-4294967296 != c7 {
		goto C
	}
	a9 = base.I32_wrap_i64(bl)
	gf = *(*int32)(unsafe.Add(a, uint32(a9)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+6)))
	if gi&2 == 0 {
		goto C
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(a8)))
	if c9&-4294967296 != -498216206336 {
		goto l
	}
	ba = base.I32_wrap_i64(c9)
	gj = *(*int32)(unsafe.Add(a, uint32(ba)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cN = *(*int32)(unsafe.Add(a, uint32(gk)))
	if base.B2i32(cN != 25515568)&base.B2i32(cN != 25515592) != 0 {
		goto l
	}
	da = *(*int64)(unsafe.Add(a, uint32(ba+16)))
	if da&96 != 0 {
		goto l
	}
	cO = base.I32_wrap_i64(da)
	if cO&128|base.B2i32(cO&7 == 6) != 0 {
		goto l
	}
	db = int64(*(*uint32)(unsafe.Add(a, uint32(ba+32))))
	if db == 0 {
		goto l
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(db))+8)))
	if gl&14 == 0 {
		goto C
	}
l:
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	gn = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	cP = *(*int32)(unsafe.Add(a, uint32(gn)+840))
	if cP != 0 {
		goto b9
	}
	cQ = a9
ca:
	*(*int64)(unsafe.Add(a, uint32(gm-8))) = base.I64_extend_i32_u(cQ) | -498216206336
C:
	m.StepsLeft = b - 1
	cR = Fn5155(m, l0, t, 0, cM)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		goto cb
	}
cc:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	if cR == 0 {
		n = Y
		goto a
	}
	goto bh
b1:
	a7 = 0
	goto K
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a3 + 3816
	cI = *(*int32)(unsafe.Add(a, uint32(a3)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = L
	*(*int32)(unsafe.Add(a, uint32(a3)+3820)) = L
	goto b3
b4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a5 + 3936
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+3940)) = a4
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a6 + 3816
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cK
	*(*int32)(unsafe.Add(a, uint32(cK))) = L
	*(*int32)(unsafe.Add(a, uint32(a6)+3820)) = L
	goto b7
b8:
	a7 = 1
	goto K
b9:
	cQ = cP
	goto ca
cb:
	gp = *(*int32)(unsafe.Add(a, uint32(t)))
	gT = *(*int64)(unsafe.Add(a, uint32(gp-16)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = gT
	goto cc
bK:
	gt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cT = gt
	goto bL
ao:
	N = 0
	goto j
ap:
	N = 1
	goto j
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, aU, b, O, aV, P, k, t, aW, Q, l, n, R, S, T, u int32
	var aX, aY, U, d, h, V, i, aZ, W, X, o, v, a0, a1, a2, Y int32
	var w, a3, a4, a5, Z, aa, ab, a6, ac, a7, a8, f, ad, x, ae, af int32
	var p, y, ag, ah, ai, aj, a9, ak, al, am, z, an, A, ao, ba, ap int32
	var aq, bb, ar, as, bc, at, au, bd, av, aw, ax, q, r, be, B, C int32
	var bf, bg, D, bh, E, ay, az, aA, bi, F, aB, bj, g, aC, aD, bk int32
	var aE, aF, aG, bl, bm, bn, bo, bp, bq, br, G, bs, aH, bt, aI, bu int32
	var aJ, bv, bw, s, bx, by, aK, H, aL, bz, I, bA, e, J, bB, aM int32
	var K, aN, bC, L, bD, bE, bF, bG int32
	var j, aO, aP, aQ, aR int64
	var aS, aT float64
	_, _, _, _, _, _ = aZ, bk, bB, bD, bF, bG
	N = 0
	j = 0
	aU = m.G0
	b = aU - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+173)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < 8 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aV & 536870911
	if P == 536870910 {
		goto d
	}
	k = O & -4
	t = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if t == 0 {
		B = k
		C = N
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Q = aW + 33
	if Q == 0 {
		B = k
		C = N
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	n = *(*int32)(unsafe.Add(a, uint32(t)+8))
	R = 33
	S = n + R
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = S + T
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	U = u + (aX - (T + int32(uint32(aY)>>2)&12)) - R
	if u == U {
		goto g
	}
	d = u
	h = l
	V = 0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if i == -128 {
		r = h
		goto b
	}
	aZ = base.B2i32(i < 0)
	if i < 0 {
		goto i
	}
	W = 15
j:
	X = V + W&i
	if P+Q-S < X {
		r = h
		goto b
	}
	if i < 0 {
		goto k
	}
	o = int32(uint32(i&240) >> 4)
l:
	switch o {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		f = h
	}
a:
	ad = 1
	x = d + ad
	if ad<<(uint(o)%32)&482 != 0 {
		q = x
		goto f
	}
	ae = 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(ae)%32))+uint32(_consts[33]))))
	p = base.I32_extend8_s(af)
	if af&ae != 0 {
		goto r
	}
	z = x
	an = p
s:
	if uint32(p-1) < 3 {
		q = z
		goto f
	}
	A = z
	ao = an
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if ba < 0 {
		goto u
	}
	ap = 1
v:
	aq = A + ap
	bb = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if bb < 0 {
		goto w
	}
	ar = 1
x:
	as = aq + ar
	bc = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if bc < 0 {
		goto y
	}
	at = 1
z:
	au = as + at
	bd = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if bd < 0 {
		goto A
	}
	av = 1
B:
	aw = au + av
	ax = ao - 4
	if ax != 0 {
		A = aw
		ao = ax
		goto t
	}
	q = aw
f:
	if q != U {
		d = q
		h = f
		V = X
		goto h
	}
	r = f
b:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = be & -4
	C = r
e:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aO = *(*int64)(unsafe.Add(a, uint32(bf+24)))
	if aO&-4294967296 == -523986010112 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO))+60))
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = c - 1
	bh = Fn1018(m, D)
	a = m.M
	c = m.StepsLeft
	E = bh + 1
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = 0
	if E == ay {
		F = ay
		goto E
	}
	az = E - 1
	aA = az + D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bi != 47 {
		E = az
		goto D
	}
	F = aA
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	if F != 0 {
		goto F
	}
	aB = D
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bj = m.G0
	g = bj - 32
	m.G0 = g
	aC = b + 96
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 21
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	aD = b + 160
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	m.StepsLeft = c - 1
	bk = Fn10906(m, g+16, 8406515, aC)
	a = m.M
	c = m.StepsLeft
	aE = 20
	aF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aE) <= uint32(aF) {
		goto H
	}
	aG = aF
I:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+aG))) = uint8(bl)
	m.G0 = g + 32
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm&-4)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo+bp&536870911+33))))
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	m.StepsLeft = c - 1
	Fn11121(m, b+144, 8452465, b+80, 12, 13)
	a = m.M
	c = m.StepsLeft
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 2684354560 <= uint32(G) {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>27)&28)+uint32(_consts[35])))
	if G&-536870912 == 1073741824 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) <= 3489660927 {
		goto L
	}
	aI = 8525138
M:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	m.StepsLeft = c - 1
	Fn11121(m, b+128, 8406290, b - -64, 15, 16)
	a = m.M
	c = m.StepsLeft
	aJ = aI
N:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	if l1 != 0 {
		goto O
	}
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bv&-536870912 == 1073741824 {
		s = 8637602
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch bw&3 - 1 {
	case 0:
		goto Q
	case 1:
		s = 8526200
		goto c
	case 2:
		goto R
	default:
	}
	s = 8469394
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l3 != 0 {
		goto S
	}
	aK = 8637602
T:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aK
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aJ
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b+H))) = bs
	*(*int32)(unsafe.Add(a, uint32(b+28))) = by & 16777215
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 160
	aL = 8630769
	bz = m.G0
	I = bz - H
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	bA = m.G0
	e = bA - 1072
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+1052)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(e)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(e)+1060)) = 0
	J = e + H
	*(*int32)(unsafe.Add(a, uint32(e)+1064)) = J
	m.StepsLeft = c - 1
	bB = Fn10906(m, e+1056, aL, b)
	a = m.M
	c = m.StepsLeft
	aM = 1023
	K = *(*int32)(unsafe.Add(a, uint32(e)+1060))
	if uint32(aM) <= uint32(K) {
		goto U
	}
	aN = K
V:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+J))) = uint8(bC)
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	if K <= 1023 {
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	bF = Fn1052(m, L, aL, bE)
	a = m.M
	c = m.StepsLeft
X:
	m.StepsLeft = c - 1
	bG = Fn965(m, L)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + 1072
	m.G0 = I + 16
	m.G0 = b + 192
	m.StepsLeft = c
	return
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604553
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = l
	goto b
i:
	W = 127
	goto j
m:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if !(a8 < 0) {
	}
	f = h
	goto a
o:
	ac = h + 1
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 0 <= a7 {
		f = ac
		goto a
	}
	f = ac
	goto a
n:
	f = h + 1
	goto a
q:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if w < 0 {
		goto Y
	}
	Z = w
	aa = 1
Z:
	ab = l + Z
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d+1+aa))))
	if 0 <= a6 {
		f = ab
		goto a
	}
	f = ab
	goto a
p:
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if v < 0 {
		goto aa
	}
	Y = v
ab:
	f = Y + l
	goto a
k:
	o = 8
	goto l
aa:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	Y = a0 | (a1<<16 | v&127<<24 | a2<<8)
	goto ab
Y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	Z = a3 | (a4<<16 | w&127<<24 | a5<<8)
	aa = 4
	goto Z
r:
	y = x
	ag = p
	ah = p & 3
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = 1
	aj = ag - ai
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if a9 < 0 {
		goto ad
	}
	ak = ai
ae:
	al = y + ak
	am = ah - 1
	if am != 0 {
		y = al
		ag = aj
		ah = am
		goto ac
	}
	z = al
	an = aj
	goto s
ad:
	ak = 4
	goto ae
u:
	ap = 4
	goto v
w:
	ar = 4
	goto x
y:
	at = 4
	goto z
A:
	av = 4
	goto B
F:
	aB = F + 1
	goto G
H:
	aG = aE
	goto I
K:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aJ = 8637602
	goto N
L:
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>26)&60)+uint32(_consts[37])))
	aI = bt
	goto M
O:
	aS = float64(1)
	if base.F64_lt(l2, aS) != 0 {
		goto af
	}
	aT = aS
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(aT, float64(100))
	m.StepsLeft = c - 1
	Fn11121(m, b+112, 8627200, b+48, 15, 16)
	a = m.M
	c = m.StepsLeft
	goto P
af:
	aT = l2
	goto ag
R:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8598340
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	s = 8526211
	goto c
S:
	aK = 8527508
	goto T
U:
	aN = aM
	goto V
W:
	m.StepsLeft = c - 1
	bD = Fn977(m, J, L)
	a = m.M
	c = m.StepsLeft
	goto X
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, w, d, cf, cg, ch, fs, ft, q, x, aG, fu, fv, ci, fw, fx int32
	var fy, cj, ck, fz, cl, fA, fB, fC, fD, fE, fF, cm, fG, fH, cn, fI int32
	var co, fJ, fK, fL, cp, l, aH, L, cq, fM, cr, cs, N, fN, ct, cu int32
	var cv, cw, aI, aJ, aK, aL, aM, fO, aN, O, fP, aO, aP, fQ, aQ, cx int32
	var fR, fS, fT, fU, cy, fV, cz, cA, cB, c, aR, fW, fX, cC, fY, fZ int32
	var f0, cD, r, f1, f2, y, f3, cE, f4, cF, cG, cH, f5, cI, cJ, cK int32
	var cL, cM, f6, f7, f8, f9, ga, z, cN, gb, gc, cO, gd, A, cP, ge int32
	var cQ, gf, cR, cS, gg, B, gh, aS, gi, gj, t, gk, p, cT, gl, gm int32
	var gn, gp, gq, cU, C, gr, aT, gs, P, gt, gu, cV, h, cW, cX, aU int32
	var cY, aV, cZ, c0, Q, c1, gv, gw, c2, c3, c4, k, R, gx, gy, gz int32
	var gA, gB, gC, gD, gE, c5, aW, S, c6, gF, c7, c8, T, gG, c9, da int32
	var db, dc, aX, aY, aZ, dd, a0, gH, a1, U, gI, a2, a3, de, gJ, gK int32
	var df, u, gL, D, gM, dg, gN, dh, di, dj, gO, dk, dl, dm, dn, gP int32
	var do, gQ, gR, gS, i, dp, a4, a5, gT, a6, gU, dq, gV, gW, gX, gY int32
	var gZ, E, g0, a7, g1, V, g2, g3, g4, dr, ds, dt, du, dv, dw, W int32
	var g5, g6, g7, g8, g9, ha, n, a8, X, dx, hb, dy, dz, Y, hc, dA int32
	var dB, dC, dD, a9, ba, bb, bc, bd, hd, be, Z, he, bf, bg, hf, dE int32
	var bh, dF, hg, hh, hi, hj, dG, hk, dH, dI, j, dJ, s, dK, hl, dL int32
	var v, bi, bj, aa, ab, dM, ac, dN, ad, dO, hm, dP, dQ, bk, dR, dS int32
	var dT, bl, bm, dU, dV, hn, dW, ho, ae, hp, dX, hq, af, hr, dY, dZ int32
	var bn, ag, hs, bo, ht, hu, bp, bq, d0, ah, d1, d2, d3, hv, hw, d4 int32
	var d5, d6, hx, d7, d8, hy, hz, d9, ea, br, eb, bs, ai, ec, hA, ed int32
	var ee, aj, hB, ef, eg, eh, ei, bt, bu, bv, ej, bw, hC, bx, ak, hD int32
	var by, bz, bA, hE, hF, hG, hH, ek, el, al, F, e, bB, bC, bD, em int32
	var hI, en, eo, G, H, hJ, hK, hL, ep, eq, bE, er, hM, hN, g, am int32
	var hO, hP, hQ, bF, hR, hS, bG, an, es, hT, et, eu, ao, hU, ev, ew int32
	var ex, ey, bH, bI, bJ, bK, bL, hV, bM, ap, hW, bN, bO, I, bP, ez int32
	var eA, eB, hX, hY, hZ, o, bQ, aq, eC, h0, eD, eE, ar, h1, eF, eG int32
	var eH, eI, bR, bS, bT, bU, bV, h2, bW, as, h3, bX, bY, h4, eJ, bZ int32
	var eK, h5, h6, h7, h8, eL, h9, eM, ia, eN, ib, eO, ic, eP, eQ, J int32
	var id, ie, eR, b0, eS, b1, ig, ih, K, eT, eU, ii, eV, eW, eX, ij int32
	var at, eY, eZ, e0, e1, ik, e2, au, il, b2, im, b3, in, e3, io, e4 int32
	var ip, iq, e5, ir, is, e6, it, iu, iv, iw, b4, ix, iy, e7, iz, e8 int32
	var iA, iB, e9, iC, iD, fa, iE, iF, iG, iH, b5, iI, iJ, fb, iK int32
	var av, iL, iM, fc, b6, aw, iN, b7, fd, ax, fe, ff, b8, iO, iP, iQ int64
	var iR, iS, iT, b9, fg, ay, iU, iV, fh, ca, az, iW, cb, fi, aA, fj int64
	var fk, cc, iX, iY, fl, iZ, fm, i0, i1, fn, aB, fo, fp, fq, i2, i3 int64
	var i4, i5, cd, fr, aC, aD, i6, i7, aE, aF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fF, fP, f3, gl, gq, gI, gM, gU, gV, gZ, he, hv, hD, hH, hQ, hW
	_, _, _, _, _, _, _, _ = h3, ib, ic, ik, ix, iz, iI, iK
	ce = 0
	w = m.G0
	d = w + -64
	m.G0 = d
	cf = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cf
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 4294967296
	cg = w + -12
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cg
	m.StepsLeft = b - 1
	ch = Fn1044(m, cf)
	a = m.M
	b = m.StepsLeft
	if ch == ce {
		goto T
	}
	au = ch
c:
	il = m.G1
	*(*int32)(unsafe.Add(a, uint32(il+40))) = au
U:
	e4 = 8530256
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip+40)))
	m.StepsLeft = b - 1
	e5 = Fn927(m, iq)
	a = m.M
	b = m.StepsLeft
	ir = *(*int32)(unsafe.Add(a, _consts[15]))
	if ir < 0 {
		goto V
	}
	m.StepsLeft = b - 1
	is = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	e6 = is
W:
	it = *(*int32)(unsafe.Add(a, _consts[16]))
	iu = *(*int32)(unsafe.Add(a, _consts[17]))
	iv = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if iv == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	iw = Fn1018(m, e4)
	a = m.M
	b = m.StepsLeft
	b4 = 25925896
	m.StepsLeft = b - 1
	ix = Fn985(m, e4, iw, 1, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, b4)
	a = m.M
	b = m.StepsLeft
X:
	m.StepsLeft = b - 1
	iy = Fn1018(m, e5)
	a = m.M
	b = m.StepsLeft
	e7 = 25925896
	m.StepsLeft = b - 1
	iz = Fn985(m, e5, iy, 1, e7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = iu
	*(*int32)(unsafe.Add(a, _consts[16])) = it
	if base.B2i32(e6 == 0) == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e8 = 8530192
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA+40)))
	m.StepsLeft = b - 1
	e9 = Fn927(m, iB)
	a = m.M
	b = m.StepsLeft
	iC = *(*int32)(unsafe.Add(a, _consts[15]))
	if iC < 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	iD = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fa = iD
ab:
	iE = *(*int32)(unsafe.Add(a, _consts[16]))
	iF = *(*int32)(unsafe.Add(a, _consts[17]))
	iG = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if iG == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	iH = Fn1018(m, e8)
	a = m.M
	b = m.StepsLeft
	b5 = 25925896
	m.StepsLeft = b - 1
	iI = Fn985(m, e8, iH, 1, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, b5)
	a = m.M
	b = m.StepsLeft
ac:
	m.StepsLeft = b - 1
	iJ = Fn1018(m, e9)
	a = m.M
	b = m.StepsLeft
	fb = 25925896
	m.StepsLeft = b - 1
	iK = Fn985(m, e9, iJ, 1, fb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = iF
	*(*int32)(unsafe.Add(a, _consts[16])) = iE
	if base.B2i32(fa == 0) == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
z:
	io = m.G1
	*(*int32)(unsafe.Add(a, uint32(io+40))) = e3
	goto U
d:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+40))) = b3
	goto y
e:
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(im+40))) = b2
	goto y
A:
	m.G0 = d - -64
	m.StepsLeft = b
	return e2
f:
	ez = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ez
	eA = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eA
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 4294967296
	m.StepsLeft = b - 1
	eB = Fn1044(m, ez)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		au = eB
		goto c
	}
	if I != 0 {
		goto af
	}
ag:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3272)))
	if hZ == 1 {
		goto ah
	}
ai:
	o = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bQ = 0
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	eC = aq & 128
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eD = aq & 15
	if eD == bQ {
		bS = bQ
		bT = bQ
		goto g
	}
	eE = m.G1
	ar = eE + 52
	h1 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h1 != eF&1073741823 {
		bX = 63
		goto h
	}
	if aq&3 != 1 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if eG == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eG - 1
	bY = 0
aj:
	if bY != 0 {
		b2 = bY
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h4 != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if eA != eM {
		goto am
	}
an:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3272)))
	if ia == 0 {
		goto ao
	}
ap:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3616)) = uint8(eO)
	ic = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eQ = eP << 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if eP == eO {
		K = J
		goto C
	}
	id = *(*int32)(unsafe.Add(a, uint32(J)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+12))
	if ie != 0 {
		K = J
		goto C
	}
	eR = J
	b0 = eQ - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 0 {
		goto i
	}
	eS = 4
	b1 = eR + eS
	ig = *(*int32)(unsafe.Add(a, uint32(b1)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if ih == 0 {
		eR = b1
		b0 = b0 - eS
		goto aq
	}
	K = b1
C:
	eT = eQ + J
	if K == eT {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	ii = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eV = ii
	eW = K
	eX = eU
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(1)<<(uint(eV)%32)&12 != 0 {
		goto as
	}
at:
	at = eW + 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == eT {
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	eZ = at + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	if e0 == 0 {
		at = eZ
		goto au
	}
	eV = e0
	eW = eZ - 4
	eX = eY
	goto ar
D:
	if am == 0 {
		I = G
		bP = H
		goto f
	}
	bG = 0
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	es = an & 128
	hT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	et = an & 15
	if et == bG {
		bI = bG
		bJ = bG
		goto j
	}
	eu = m.G1
	ao = eu + 52
	hU = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hU != ev&1073741823 {
		bN = 63
		goto k
	}
	if an&3 != 1 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ew == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ew - 1
	bO = 0
av:
	if bO != 0 {
		b3 = bO
		goto d
	}
	I = G
	bP = H
	goto f
aw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8615610
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8615610
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if fs != 0 {
		goto ay
	}
	cp = 0
az:
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aH = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = L & 128
	fM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cr = L & 15
	if cr == aH {
		aJ = aH
		aK = aH
		goto l
	}
	cs = m.G1
	N = cs + 52
	fN = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fN != ct&1073741823 {
		aO = 63
		goto m
	}
	if L&3 != 1 {
		goto F
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cu == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cu - 1
	aP = 0
aA:
	if aP != 0 {
		b2 = aP
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fQ != 0 {
		goto aB
	}
aC:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cg != cA {
		goto aD
	}
aE:
	if cp != 0 {
		e2 = cz
		goto A
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3271)) = uint8(cB)
	c = l0 + 144
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aR == cB {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+aR-1))))
	if fX != 0 {
		goto n
	}
	cC = aR
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cD = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f0+cC-cD))))
	*(*uint8)(unsafe.Add(a, uint32(fY+fZ))) = uint8(r)
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = f1 + cD
	f2 = m.G0
	y = f2 - 16
	m.G0 = y
	m.StepsLeft = b - 1
	f3 = Fn914(m, 25349928, y)
	a = m.M
	b = m.StepsLeft
	if uint32(r) < 127 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn10874(m, r, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ft = m.G0
	q = ft - 32
	m.G0 = q
	x = l0 + 144
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aG == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+aG-1))))
	if fv != 0 {
		goto G
	}
	ci = aG
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cj = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fy+ci-cj))))
	*(*uint8)(unsafe.Add(a, uint32(fw+fx))) = uint8(ck)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fz + cj
	m.StepsLeft = b - 1
	Fn3729(m, x, ck)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cl != 0 {
		ci = cl
		goto aH
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fC = 128
	*(*uint8)(unsafe.Add(a, uint32(fA+fB))) = uint8(fC)
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fD + 1
G:
	m.StepsLeft = b - 1
	fE = Fn3718(m, x, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, x, fE)
	a = m.M
	b = m.StepsLeft
	av = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(q))) = av
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = av
	m.StepsLeft = b - 1
	fF = Fn3478(m, l0+4680, w+-24, q)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cm != 0 {
		goto aI
	}
	cn = 127
aJ:
	m.StepsLeft = b - 1
	Fn3729(m, x, cn&255)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if fI != 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if co == 0 {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+co-1))))
	if fK != 128 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3731(m, x)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = q + 32
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+3612))
	*(*int32)(unsafe.Add(a, uint32(l0)+3612)) = 1
	cp = base.B2i32(fL == 0)
	goto az
aI:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+cm-1))))
	cn = fH
	goto aJ
m:
	aP = aO
	goto aA
l:
	aL = l + 4
aK:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	fO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aL))), base.Ui32(aM), base.Ui32(aJ)))
	if aM != fO {
		goto aK
	}
	aN = 0
	if base.B2i32(cr == aN)|base.B2i32(cq == aN) == aN {
		goto aL
	}
aM:
	O = 0
	if base.B2i32(fM == O)&base.B2i32(O <= aM) != 0 {
		aO = O
		goto m
	}
	fP = base.AtomicNotify(m, aL, int32(0), int32(1))
	aO = O
	goto m
F:
	if cq != 0 {
		goto aN
	}
aO:
	cv = ct << 1 & (L << 29) >> 31 & 2147483647
	cw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI
	if aI == cs+124 {
		aJ = cv
		aK = N
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aI-4))) = cw
	aJ = cv
	aK = N
	goto l
aN:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = l + 16
	goto aO
aL:
	*(*int32)(unsafe.Add(a, uint32(aK)+80)) = 0
	goto aM
aB:
	aQ = 0
	cx = ce
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+aQ)))
	fT = *(*int32)(unsafe.Add(a, _consts[39]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+324))
	m.StepsLeft = b - 1
	m.T0[fU].(func(*base.Module, int32))(m, fS)
	a = m.M
	b = m.StepsLeft
	cy = cx + 1
	fV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(cy) < uint32(fV) {
		aQ = aQ + 4
		cx = cy
		goto aP
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto aE
n:
	ga = m.G0
	z = ga - 16
	m.G0 = z
	switch int32(-13) {
	case 0:
		goto aQ
	case 1:
		t = 128
		goto p
	default:
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cN != 0 {
		goto aR
	}
	cO = 127
aS:
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	A = gd
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(A) {
		goto aU
	}
	cP = A << 4
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[41]))))
	if ge == cO {
		t = A
		goto p
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[42]))))
	if cQ != 127 {
		A = cQ
		goto aT
	}
	m.StepsLeft = b - 1
	gf = Fn3719(m, 53)
	a = m.M
	b = m.StepsLeft
	cR = 66
	cS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cS == 0 {
		aS = cR
		goto H
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(gg+cS-1))))
	if base.B2i32(B == 0)|base.B2i32(B == 127) != 0 {
		aS = cR
		goto H
	}
	if 127 <= uint32(B) {
		goto aV
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(B<<4)+uint32(_consts[43]))))
	aS = gh
H:
	m.StepsLeft = b - 1
	gi = Fn3719(m, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(z))) = gf
	m.StepsLeft = b - 1
	gj = Fn10873(m, 8451942, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = gj
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	f8 = 128
	*(*uint8)(unsafe.Add(a, uint32(f6+f7))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = f9 + 1
	goto n
aX:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cM != 0 {
		cC = cM
		goto aF
	}
	goto aW
aY:
	cL = 0
	m.StepsLeft = b - 1
	Fn10874(m, cL, cL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	cK = 0
	m.StepsLeft = b - 1
	Fn10874(m, cK, cK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	iL = int64(*(*int32)(unsafe.Add(a, uint32(y)+8)))
	iM = *(*int64)(unsafe.Add(a, uint32(y)))
	fc = iL + iM*1000000000
	cE = c - -64 + r<<3
	b6 = *(*int64)(unsafe.Add(a, uint32(cE)))
	if uint64(fc) < uint64(b6) {
		goto a0
	}
	aw = fc
a1:
	if r != 0 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = aw
	cG = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cG == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cG - 1
	iN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	b7 = iN
a3:
	fd = 9223372036854775807
	ax = aw - b7
	if uint64(fd) <= uint64(ax) {
		goto a4
	}
	fe = ax
a5:
	if 0 < ax {
		goto a6
	}
	ff = ax
a7:
	if uint64(b7) < uint64(aw) {
		goto a8
	}
	b8 = ff
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cH != 0 {
		goto ba
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(cE))) = 0
	cJ = c + r<<3
	iP = *(*int64)(unsafe.Add(a, uint32(cJ)+1104))
	*(*int64)(unsafe.Add(a, uint32(cJ)+1104)) = iP + b8
	m.G0 = y + 16
	goto aX
a0:
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(f4)
	aw = b6
	goto a1
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cF == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cF - 1
	b7 = b6
	goto a3
a4:
	fe = fd
	goto a5
a6:
	ff = int64(-9223372036854775807 - 1)
	goto a7
a8:
	b8 = fe
	goto a9
ba:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cI = f5 + cH*2176 + r<<3 - 2072
	iO = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = iO + b8
	goto bb
bc:
	gk = m.G0
	p = gk - 16
	m.G0 = p
	cT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cT == 0 {
		goto bd
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn+cT-1))))
	m.StepsLeft = b - 1
	gq = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	iS = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	iT = *(*int64)(unsafe.Add(a, uint32(p)))
	b9 = iS + iT*1000000000
	cU = 127
	C = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if gp == cU {
		goto be
	}
	if C == 0 {
		cV = cU
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(gr+C-1))))
	if 127 <= uint32(aT) {
		cV = aT
		goto I
	}
	fg = *(*int64)(unsafe.Add(a, uint32(c - -64 + aT<<3)))
	if uint64(fg) <= uint64(b9) {
		goto bf
	}
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gs)
	P = C
	ay = fg
q:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(gt+P))) = uint8(t)
	gu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = gu + 1
	if 127 <= uint32(t) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(c+t<<3)+64)) = ay
	m.G0 = p + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cW = Fn1044(m, h+5328)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		au = cW
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if cX == 0 {
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	cY = cX << 3
	aV = cY - 8
	cZ = 24
	if aV&cZ != cZ {
		goto bh
	}
	c4 = aU
bi:
	if uint32(aV) < 24 {
		goto J
	}
	k = c4
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 2
	gx = *(*int32)(unsafe.Add(a, uint32(k+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	m.T0[gy].(func(*base.Module, int32, int32, int32))(m, l1, R, gx)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gA = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	m.T0[gA].(func(*base.Module, int32, int32, int32))(m, l1, R, gz)
	a = m.M
	b = m.StepsLeft
	gB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	gC = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	m.T0[gC].(func(*base.Module, int32, int32, int32))(m, l1, R, gB)
	a = m.M
	b = m.StepsLeft
	gD = *(*int32)(unsafe.Add(a, uint32(k+28)))
	gE = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	m.T0[gE].(func(*base.Module, int32, int32, int32))(m, l1, R, gD)
	a = m.M
	b = m.StepsLeft
	c5 = k + 32
	if c5 != aU+cY {
		k = c5
		goto bj
	}
J:
	aW = 0
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	c6 = S & 128
	gF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	c7 = S & 15
	if c7 == aW {
		aY = aW
		aZ = aW
		goto r
	}
	c8 = m.G1
	T = c8 + 52
	gG = *(*int32)(unsafe.Add(a, uint32(T)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	if gG != c9&1073741823 {
		a2 = 63
		goto s
	}
	if S&3 != 1 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if da == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = da - 1
	a3 = 0
bk:
	if a3 != 0 {
		b3 = a3
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if de != 0 {
		goto bl
	}
	df = 127
bm:
	u = df & 255
	gL = m.G0
	D = gL - 16
	m.G0 = D
	m.StepsLeft = b - 1
	gM = Fn914(m, 25349928, D)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn10874(m, A, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = z + 16
	goto bc
aQ:
	t = 127
	goto p
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+cN-1))))
	cO = gc
	goto aS
aV:
	m.StepsLeft = b - 1
	Fn10874(m, B, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn10874(m, cV, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	gl = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	iQ = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	iR = *(*int64)(unsafe.Add(a, uint32(p)))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	P = gm
	ay = iQ + iR*1000000000
	goto q
be:
	P = C
	ay = b9
	goto q
bf:
	P = C
	ay = b9
	goto q
bh:
	c0 = 3
	Q = aU
	c1 = 0 - (int32(uint32(aV)>>(uint(c0)%32))+1)&c0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32, int32, int32))(m, l1, 2, gv)
	a = m.M
	b = m.StepsLeft
	c2 = Q + 8
	c3 = c1 + 1
	if c3 != 0 {
		Q = c2
		c1 = c3
		goto bo
	}
	c4 = c2
	goto bi
s:
	a3 = a2
	goto bk
r:
	dd = h + 5332
bp:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	gH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dd))), base.Ui32(a0), base.Ui32(aY)))
	if a0 != gH {
		goto bp
	}
	a1 = 0
	if base.B2i32(c7 == a1)|base.B2i32(c6 == a1) == a1 {
		goto bq
	}
br:
	U = 0
	if base.B2i32(gF == U)&base.B2i32(U <= a0) != 0 {
		a2 = U
		goto s
	}
	gI = base.AtomicNotify(m, dd, int32(0), int32(1))
	a2 = U
	goto s
K:
	if c6 != 0 {
		goto bs
	}
bt:
	db = c9 << 1 & (S << 29) >> 31 & 2147483647
	dc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aX
	if aX == c8+124 {
		aY = db
		aZ = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aX-4))) = dc
	aY = db
	aZ = T
	goto r
bs:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = h + 5344
	goto bt
bq:
	*(*int32)(unsafe.Add(a, uint32(aZ)+80)) = 0
	goto br
bl:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+de-1))))
	df = gK
	goto bm
bu:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if gP != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if do == 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+do-1))))
	if gR != 128 {
		goto a
	}
	gS = m.G0
	i = gS - 16
	m.G0 = i
	dp = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dp != 0 {
		goto bv
	}
	ds = 0
	m.StepsLeft = b - 1
	Fn10874(m, ds, ds)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	dn = 0
	m.StepsLeft = b - 1
	Fn10874(m, dn, dn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	dm = 0
	m.StepsLeft = b - 1
	Fn10874(m, dm, dm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	iU = int64(*(*int32)(unsafe.Add(a, uint32(D)+8)))
	iV = *(*int64)(unsafe.Add(a, uint32(D)))
	fh = iU + iV*1000000000
	dg = c - -64 + u<<3
	ca = *(*int64)(unsafe.Add(a, uint32(dg)))
	if uint64(fh) < uint64(ca) {
		goto by
	}
	az = fh
bz:
	if u != 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = az
	di = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if di == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = di - 1
	iW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	cb = iW
bB:
	fi = 9223372036854775807
	aA = az - cb
	if uint64(fi) <= uint64(aA) {
		goto bC
	}
	fj = aA
bD:
	if 0 < aA {
		goto bE
	}
	fk = aA
bF:
	if uint64(cb) < uint64(az) {
		goto bG
	}
	cc = fk
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dj != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(dg))) = 0
	dl = c + u<<3
	iY = *(*int64)(unsafe.Add(a, uint32(dl)+1104))
	*(*int64)(unsafe.Add(a, uint32(dl)+1104)) = iY + cc
	m.G0 = D + 16
	goto bu
by:
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gN)
	az = ca
	goto bz
bA:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dh == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dh - 1
	cb = ca
	goto bB
bC:
	fj = fi
	goto bD
bE:
	fk = int64(-9223372036854775807 - 1)
	goto bF
bG:
	cc = fj
	goto bH
bI:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dk = gO + dj*2176 + u<<3 - 2072
	iX = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = iX + cc
	goto bJ
a:
	du = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = du
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 4294967296
	dv = w + -12
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dv
	m.StepsLeft = b - 1
	dw = Fn1044(m, du)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		e3 = dw
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+3300))
	if W != 0 {
		goto bK
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+3308))
	if g8 != 0 {
		goto b
	}
bL:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+3468))
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+3484))
	if g9|ha == 0 {
		goto bM
	}
b:
	m.StepsLeft = b - 1
	Fn3513(m, l0+4864, w+-24)
	a = m.M
	b = m.StepsLeft
bM:
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a8 = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	dx = X & 128
	hb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dy = X & 15
	if dy == a8 {
		ba = a8
		bb = a8
		goto t
	}
	dz = m.G1
	Y = dz + 52
	hc = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if hc != dA&1073741823 {
		bf = 63
		goto u
	}
	if X&3 != 1 {
		goto L
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dB == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dB - 1
	bg = 0
bN:
	if bg != 0 {
		b3 = bg
		goto d
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hf != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dv != dH {
		goto bQ
	}
bR:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if dI == 0 {
		goto M
	}
	j = dI
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+2308))
	if dJ != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	dY = Fn1044(m, l0+4472)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		au = dY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	dZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(dZ))
	bn = dZ
bV:
	f++
	if f&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j+392+bn<<2)))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if hs == 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bo&65535 == 0 {
		goto N
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[52]))))
	bp = bo
	bq = bo
bW:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = bp & 65535
	ah = d0 + ag
	d1 = ah&-1048576 | 64
	d2 = 256
	d3 = d1 + int32(uint32(ah)>>6)&16380 - d2
	hv = 0
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)))))
	d4 = -2
	d5 = 3
	d6 = int32(uint32(ah) >> (uint(d5) % 32))
	hx = hw & base.I32_rotl(d4, d6)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d3))), uint32(hx))
	d7 = d6&131071 + 1
	d8 = d1 + int32(uint32(d7)>>(uint(d5)%32))&32764 - d2
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d8)))))
	hz = hy & base.I32_rotl(d4, d7)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d8))), uint32(hz))
	if int32(uint32(bq)>>16) == d0 {
		goto bX
	}
	ea = bq
	br = bp + hu
bY:
	if br&65535 != 0 {
		bp = br
		bq = ea
		goto bW
	}
N:
	eb = bn + 1
	if eb != 45 {
		bn = eb
		goto bV
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(j)+1664)) = aD
	*(*int64)(unsafe.Add(a, uint32(j)+1656)) = aD
	*(*int64)(unsafe.Add(a, uint32(j)+1648)) = aD
	*(*int64)(unsafe.Add(a, uint32(j)+1640)) = aD
	bs = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	ec = ai & 128
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	ed = ai & 15
	if ed == bs {
		bu = bs
		bv = bs
		goto v
	}
	ee = m.G1
	aj = ee + 52
	hB = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if hB != ef&1073741823 {
		by = 63
		goto w
	}
	if ai&3 != 1 {
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if eg == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = eg - 1
	bz = 0
bZ:
	if bz != 0 {
		b2 = bz
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if bA == 0 {
		goto M
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)+196))
	hF = *(*int32)(unsafe.Add(a, uint32(bA)+196))
	if hE == hF {
		j = bA
		goto bS
	}
M:
	i6 = *(*int64)(unsafe.Add(a, uint32(l0)+3200))
	i7 = *(*int64)(unsafe.Add(a, uint32(l0)+3528))
	if i6 == i7 {
		goto b0
	}
b1:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if ek == 0 {
		goto b2
	}
	al = 0
	F = al
	e = ek
	bB = al
	bC = al
	bD = al
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+2336))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hI == 1 {
		goto b4
	}
	if em != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2336)) = F
	if F != 0 {
		goto b5
	}
	eo = e
b6:
	G = e
	H = eo
P:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1288)))
	if hJ != 2 {
		goto b7
	}
b8:
	if bD == 0 {
		goto b9
	}
	bE = bC
ca:
	m.StepsLeft = b - 1
	Fn3413(m, e+996)
	a = m.M
	b = m.StepsLeft
	er = 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1288)))
	if hM != 2 {
		g = bE
		am = er
		goto Q
	}
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1293)) = uint8(hN)
	g = bE
	am = er
Q:
	hO = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+1289)) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, uint32(e)+1004))
	hQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hP)+uint32(_consts[57]))), base.Ui32(int32(1))))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if bF == 0 {
		goto D
	}
	hR = *(*int32)(unsafe.Add(a, uint32(e)+196))
	hS = *(*int32)(unsafe.Add(a, uint32(bF)+196))
	if hR == hS {
		F = G
		e = bF
		bB = H
		bC = g
		bD = am
		goto b3
	}
	goto D
R:
	m.StepsLeft = b - 1
	Fn10874(m, dt, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	a4 = dp - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a4
	if a4 == 0 {
		goto S
	}
	a5 = a4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(gT+a5-1))))
	if uint32((a6-127)&255) < 2 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = a5 - 1
	if a6 != 0 {
		goto cc
	}
	fl = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	gU = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	fm = 9223372036854775807
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	i1 = *(*int64)(unsafe.Add(a, uint32(i)))
	fn = i0 + i1*1000000000
	aB = fn - fl
	if uint64(fm) <= uint64(aB) {
		goto cd
	}
	fo = aB
ce:
	if 0 < aB {
		goto cf
	}
	fp = aB
cg:
	if uint64(fl) < uint64(fn) {
		goto ch
	}
	fq = fp
ci:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = iZ + fq
	dq = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dq == 0 {
		goto cj
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+dq-1))))
	m.StepsLeft = b - 1
	gZ = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	i4 = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	i5 = *(*int64)(unsafe.Add(a, uint32(i)))
	cd = i4 + i5*1000000000
	E = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if gY == 127 {
		goto ck
	}
	if E == 0 {
		goto cl
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+E-1))))
	if 127 <= uint32(a7) {
		dt = a7
		goto R
	}
	fr = *(*int64)(unsafe.Add(a, uint32(c - -64 + a7<<3)))
	if uint64(fr) <= uint64(cd) {
		goto cm
	}
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(g1)
	V = E
	aC = fr
x:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g2+V))) = uint8(g3)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aC
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = g4 + 1
cn:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dr != 0 {
		a5 = dr
		goto cb
	}
S:
	m.G0 = i + 16
	goto a
cc:
	m.StepsLeft = b - 1
	Fn3730(m, c, a6)
	a = m.M
	b = m.StepsLeft
	goto cn
cd:
	fo = fm
	goto ce
cf:
	fp = int64(-9223372036854775807 - 1)
	goto cg
ch:
	fq = fo
	goto ci
cj:
	m.StepsLeft = b - 1
	gV = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	i2 = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	i3 = *(*int64)(unsafe.Add(a, uint32(i)))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	V = gW
	aC = i2 + i3*1000000000
	goto x
ck:
	V = E
	aC = cd
	goto x
cl:
	dt = 127
	goto R
cm:
	V = E
	aC = cd
	goto x
bK:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+3296))
	if g5 != W {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if g6 != W+16 {
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+3308))
	if g7 == 0 {
		goto bL
	}
	goto b
u:
	bg = bf
	goto bN
t:
	bc = n + 4
co:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	hd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bc))), base.Ui32(bd), base.Ui32(ba)))
	if bd != hd {
		goto co
	}
	be = 0
	if base.B2i32(dy == be)|base.B2i32(dx == be) == be {
		goto cp
	}
cq:
	Z = 0
	if base.B2i32(hb == Z)&base.B2i32(Z <= bd) != 0 {
		bf = Z
		goto u
	}
	he = base.AtomicNotify(m, bc, int32(0), int32(1))
	bf = Z
	goto u
L:
	if dx != 0 {
		goto cr
	}
cs:
	dC = dA << 1 & (X << 29) >> 31 & 2147483647
	dD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a9
	if a9 == dz+124 {
		ba = dC
		bb = Y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(a9-4))) = dD
	ba = dC
	bb = Y
	goto t
cr:
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = n + 16
	goto cs
cp:
	*(*int32)(unsafe.Add(a, uint32(bb)+80)) = 0
	goto cq
bO:
	dE = 0
	bh = dE
	dF = dE
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+bh)))
	hi = *(*int32)(unsafe.Add(a, _consts[39]))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+324))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32))(m, hh)
	a = m.M
	b = m.StepsLeft
	dG = dF + 1
	hk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(dG) < uint32(hk) {
		bh = bh + 4
		dF = dG
		goto ct
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto bR
bT:
	s = dJ + 24
	dK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dK != 0 {
		goto cu
	}
cv:
	goto bU
cw:
	dX = 0
	hq = m.G0
	af = hq - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(af))) = dX
	m.StepsLeft = b - 1
	hr = Fn10873(m, 8584077, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = hr
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	ho = m.G0
	ae = ho - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	m.StepsLeft = b - 1
	hp = Fn10873(m, 8584077, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = hp
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	dV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dW = *(*int32)(unsafe.Add(a, _consts[58]))
	if base.B2i32(uint32(dW) <= uint32(dV))&base.B2i32(uint32(dV+hn) <= uint32(dW+146800640)) == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	dL = dK
	v = 0
	bi = hl
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = v << 2
	aa = *(*int32)(unsafe.Add(a, uint32(bi+bj)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab&2147483646 != 0 {
		goto cB
	}
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = (ab-dM)&2147483647 | ab&-2147483648
	if ab&dM != 0 {
		goto cy
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(ac) <= uint32(v) {
		goto cx
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bj+4) < uint32(ac<<2) {
		goto cC
	}
	dR = ac
	dS = dN
cD:
	dT = dR - 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dT
	bl = dT
	bm = v
	dU = dS
cE:
	if uint32(bm) < uint32(bl) {
		dL = bl
		v = bm
		bi = dU
		goto cA
	}
	goto cv
cB:
	bl = dL
	bm = v + 1
	dU = bi
	goto cE
cC:
	ad = dN + bj + 4
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 4
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad-dO))) = hm
	dP = ad + dO
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(dP) < uint32(dQ+bk<<2) {
		ad = dP
		goto cF
	}
	if bk == 0 {
		goto cw
	}
	dR = bk
	dS = dQ
	goto cD
cz:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = d9
	br = d9
	goto bY
w:
	bz = by
	goto bZ
v:
	ej = l0 + 4476
cG:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	hC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ej))), base.Ui32(bw), base.Ui32(bu)))
	if bw != hC {
		goto cG
	}
	bx = 0
	if base.B2i32(ed == bx)|base.B2i32(ec == bx) == bx {
		goto cH
	}
cI:
	ak = 0
	if base.B2i32(hA == ak)&base.B2i32(ak <= bw) != 0 {
		by = ak
		goto w
	}
	hD = base.AtomicNotify(m, ej, int32(0), int32(1))
	by = ak
	goto w
O:
	if ec != 0 {
		goto cJ
	}
cK:
	eh = ef << 1 & (ai << 29) >> 31 & 2147483647
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bt
	if bt == ee+124 {
		bu = eh
		bv = aj
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bt-4))) = ei
	bu = eh
	bv = aj
	goto v
cJ:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = l0 + 4488
	goto cK
cH:
	*(*int32)(unsafe.Add(a, uint32(bv)+80)) = 0
	goto cI
b0:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aE
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
	m.StepsLeft = b - 1
	hH = Fn3480(m, hG, d+24)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	el = 0
	I = el
	bP = el
	goto f
b4:
	if em != 1 {
		goto ax
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(e)+2336)) = en
	if F == en {
		G = e
		H = e
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+2336)) = e
	G = F
	H = e
	goto P
b5:
	eo = bB
	goto b6
b7:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1289)))
	if hK != 2 {
		g = bC
		am = bD
		goto Q
	}
	goto b8
b9:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+1004))
	ep = hL + 6328
	m.StepsLeft = b - 1
	eq = Fn1044(m, ep)
	a = m.M
	b = m.StepsLeft
	if eq != 0 {
		e3 = eq
		goto z
	}
	bE = ep
	goto ca
k:
	bO = bN
	goto av
j:
	bK = g + 4
cL:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	hV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bK))), base.Ui32(bL), base.Ui32(bI)))
	if bL != hV {
		goto cL
	}
	bM = 0
	if base.B2i32(et == bM)|base.B2i32(es == bM) == bM {
		goto cM
	}
cN:
	ap = 0
	if base.B2i32(hT == ap)&base.B2i32(ap <= bL) != 0 {
		bN = ap
		goto k
	}
	hW = base.AtomicNotify(m, bK, int32(0), int32(1))
	bN = ap
	goto k
E:
	if es != 0 {
		goto cO
	}
cP:
	ex = ev << 1 & (an << 29) >> 31 & 2147483647
	ey = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bH
	if bH == eu+124 {
		bI = ex
		bJ = ao
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bH-4))) = ey
	bI = ex
	bJ = ao
	goto j
cO:
	*(*int32)(unsafe.Add(a, uint32(ao)+80)) = g + 16
	goto cP
cM:
	*(*int32)(unsafe.Add(a, uint32(bJ)+80)) = 0
	goto cN
af:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+3284))
	if hX != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3284)) = I
cR:
	*(*int32)(unsafe.Add(a, uint32(l0)+3288)) = bP
	goto ag
cQ:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+3288))
	*(*int32)(unsafe.Add(a, uint32(hY)+2336)) = I
	goto cR
ah:
	m.StepsLeft = b - 1
	Fn3513(m, l0+4800, d+40)
	a = m.M
	b = m.StepsLeft
	goto ai
h:
	bY = bX
	goto aj
g:
	bU = o + 4
cS:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	h2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bU))), base.Ui32(bV), base.Ui32(bS)))
	if bV != h2 {
		goto cS
	}
	bW = 0
	if base.B2i32(eD == bW)|base.B2i32(eC == bW) == bW {
		goto cT
	}
cU:
	as = 0
	if base.B2i32(h0 == as)&base.B2i32(as <= bV) != 0 {
		bX = as
		goto h
	}
	h3 = base.AtomicNotify(m, bU, int32(0), int32(1))
	bX = as
	goto h
B:
	if eC != 0 {
		goto cV
	}
cW:
	eH = eF << 1 & (aq << 29) >> 31 & 2147483647
	eI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bR
	if bR == eE+124 {
		bS = eH
		bT = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bR-4))) = eI
	bS = eH
	bT = ar
	goto g
cV:
	*(*int32)(unsafe.Add(a, uint32(ar)+80)) = o + 16
	goto cW
cT:
	*(*int32)(unsafe.Add(a, uint32(bT)+80)) = 0
	goto cU
ak:
	eJ = 0
	bZ = eJ
	eK = eJ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+bZ)))
	h7 = *(*int32)(unsafe.Add(a, _consts[39]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+324))
	m.StepsLeft = b - 1
	m.T0[h8].(func(*base.Module, int32))(m, h6)
	a = m.M
	b = m.StepsLeft
	eL = eK + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(eL) < uint32(h9) {
		bZ = bZ + 4
		eK = eL
		goto cX
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	eN = l0 + 4800
	m.StepsLeft = b - 1
	ib = Fn3480(m, eN, d+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3489(m, eN)
	a = m.M
	b = m.StepsLeft
	goto ap
i:
	e1 = 1
	ik = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(e1)))
	e2 = e1
	goto A
as:
	ij = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eX)+8)), uint32(ij))
	goto at
V:
	e6 = 0
	goto W
Y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	fa = 0
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ae
}
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c8, c, c9, ac, da, q, d, db, a5, dc, a6, j, dd, de, a7 int32
	var a8, ad, df, L, a9, ba, bb, ae, bc, dg, dh, bd, be, di, af, bf int32
	var T, bg, bh, ag, ah, bi, bj, dj, bk, bl, bm, bn, bo, ai, bp, aj int32
	var ak, bq, br, bs, bt, dk, bu, bv, bw, al, bx, N, O, by, dl, dm int32
	var am, bz, dn, do, dp, an, ao, bA, dq, ap, dr, aq, bB, ar, ds, as int32
	var bC, dt, du, dv, dw, dx, dy, dz, dA, at, dB, h, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, bD, bE, bF, x, y, bG, z, C, dK, dL, dM, F int32
	var bH, bI, dN, bJ, dO, D, dP, bK, dQ, dR, dS, bL, dT, dU, bM, U int32
	var bN, au, dV, bO, dW, bP, dX, dY, bQ, dZ, G, bR, l, d0, bS, d1 int32
	var av, P, V, d2, aw, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, f int32
	var bT, H, bU, ed, ee, bV, ax, ay, az, bW, ef, eg, eh, ei, ej, ek int32
	var bX, el, em, r, bY, en, eo, ep, eq, er, aA, bZ, es, et, eu, aB int32
	var ev, ew, b0, ex, A, aC, ey, E, ez, b1, eA, eB, eC, eD, eE, b2 int32
	var aD, W, b3, eF, X, b4, eG, b5, eH, eI, s, e, eJ, b6, eK, b7 int32
	var k, eL, eM, b8, b9, aE, eN, Q, ca, cb, cc, aF, cd, eO, eP, ce int32
	var cf, eQ, aG, cg, Y, ch, ci, aH, aI, cj, ck, eR, cl, cm, cn, co int32
	var cp, aJ, cq, aK, aL, cr, cs, ct, cu, eS, cv, cw, cx, aM, cy, R int32
	var S, aN, cz, eT, eU, aO, cA, eV, eW, eX, aP, aQ, cB, eY, aR, eZ int32
	var aS, cC, aT, e0, aU, cD, cE, e1, e2, e3, e4, e5, e6, e7, e8, aV int32
	var e9, i, fa, fb, fc, fd, fe, ff, fg, fh, cF, cG, cH, cI, cJ, cK int32
	var cL, t, u, Z, aW, fi, fj, fk, cM, fl, fm, cN, fn, fo, fp, cO int32
	var fq, fr, fs, ft, cP, aa, cQ, cR, fu, fv, fw, fx, fy, ab, cS, fz int32
	var cT, fA, fB, fC, fD, fE, cU, v, n, I, fF, fG, cV, fH, cW, g int32
	var cX, J, cY, fI, fJ, cZ, aX, aY, aZ, c0, fK, fL, fM, fN, fO, fP int32
	var c1, fQ, fR, w, c2, fS, fT, fU, fV, fW, a0, c3, fX, fY, fZ, a1 int32
	var f0, f1, o, f2, f3, f4, f5, p, f6, B, a2, f7 int32
	var f8, c4, f9, ga, c5, a3, gb, c6, c7, a4 int64
	_, _, _, _ = em, ev, fR, f0
	K = 0
	c8 = m.G0
	c = c8 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = da & 15
	if q == K {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if db&64 != 0 {
		goto O
	}
P:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dt == l2 {
		x = d
		y = K
		goto c
	}
	if q == 1 {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if du == l2 {
		bG = d
		goto t
	}
	if uint32(q) < 3 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dv == l2 {
		bF = d
		goto u
	}
	if q == 3 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l2 == dw {
		goto Q
	}
	if uint32(q) < 5 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dx == l2 {
		bE = d
		goto v
	}
	if q == 5 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l2 == dy {
		goto R
	}
	if uint32(q) < 7 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dz == l2 {
		bD = d
		goto w
	}
	if q == 7 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dA != l2 {
		goto d
	}
	z = d
	C = 7
j:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dK&8 != 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z+C<<2)+44))
	F = dM
T:
	if F&28 != 4 {
		p = 1
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+9)))
	if dN&200 != 0 {
		goto U
	}
	G = bH
	bR = bI
V:
	l = int32(uint32(F) >> 8)
	d0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bS = int32(uint32(d0)>>6) & 31
	if uint32(l) < uint32(bS) {
		goto W
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	av = d1 + (l-bS)<<3
X:
	c5 = *(*int64)(unsafe.Add(a, uint32(av)))
	if uint64(c5) < 18446743571198377984 {
		goto k
	}
	P = base.I32_wrap_i64(c5)
	V = P & -1048576
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if d2 != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+32))
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if d3 == 0 {
		goto k
	}
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(P)>>6)&16380-192)))))
	if int32(uint32(d4)>>(uint(int32(uint32(P)>>3))%32))&1 != 0 {
		goto k
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if d5 == 1 {
		goto Y
	}
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(P&-4096)+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ea, P, ec)
	a = m.M
	b = m.StepsLeft
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(av))) = a3
	if uint64(a3) < 18446743571198377984 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if f == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bT != G {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(l) < uint32(H) {
		goto aa
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bV = ee + H
	if uint32(bV) < uint32(l) {
		goto o
	}
	ax = l + 1
	ay = bV
ab:
	if uint32(l) < uint32(H) {
		goto ac
	}
	az = H
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = az
	if uint32(ax) < uint32(ay) {
		goto ae
	}
	bW = ax
af:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bW - az
i:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(b0)
	p = b0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
ag:
	f6 = m.G0
	B = f6 - 1056
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 8579281
	a2 = B + 32
	m.StepsLeft = b - 1
	Fn3720(m, a2, 8452071, B+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	f7 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, f7, 8631474, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = a2
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = 1
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if eA&2 != 0 {
		p = E
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[9])))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+1476))
	if l2 == eD {
		p = E
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if b2 == 0 {
		goto x
	}
	aD = b2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if b3&16 == 0 {
		p = E
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(eF)))
	if base.B2i32(25493792 <= uint32(X))&base.B2i32(uint32(X) < 25494656) != 0 {
		p = E
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if b4 != 0 {
		goto ai
	}
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if b5 != 0 {
		goto ak
	}
al:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if eI&2 == 0 {
		goto e
	}
	s = b3 & 15
	if s == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eJ&64 != 0 {
		goto am
	}
an:
	cE = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e1 == l2 {
		t = e
		u = cE
		goto f
	}
	if s == 1 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e2 == l2 {
		cL = e
		goto y
	}
	if uint32(s) < 3 {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e3 == l2 {
		cK = e
		goto z
	}
	if s == 3 {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if e4 == l2 {
		cJ = e
		goto A
	}
	if uint32(s) < 5 {
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if e5 == l2 {
		cI = e
		goto B
	}
	if s == 5 {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e6 == l2 {
		cH = e
		goto C
	}
	if uint32(s) < 7 {
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if e7 == l2 {
		cG = e
		goto D
	}
	if s == 7 {
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if e8 == l2 {
		cF = e
		goto ao
	}
h:
	aV = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e9&16 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fa == l2 {
		t = i
		u = cE
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fb == l2 {
		cL = i
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fc == l2 {
		cK = i
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fd == l2 {
		cJ = i
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if fe == l2 {
		cI = i
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ff == l2 {
		cH = i
		goto C
	}
	fg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if fg == l2 {
		cG = i
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if fh != l2 {
		aV = i
		goto ap
	}
	cF = i
ao:
	t = cF
	u = 7
f:
	Z = t
	aW = u
aq:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if fi&8 != 0 {
		goto ar
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Z+aW<<2)+44))
	cM = fk
as:
	if cM&28 != 4 {
		p = E
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 48
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(cO)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	if fs&1 == 0 {
		goto p
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+10)))
	if ft&1 != 0 {
		goto p
	}
	cP = 0
	aa = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fu = *(*int32)(unsafe.Add(a, uint32(cR)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+4)))
	if fw&aa == cP {
		ab = aa
		goto q
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+10)))
	if fx&1 != 0 {
		ab = aa
		goto q
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(cQ+16)))
	if base.B2i32(c7&-4294967296 == -523986010112)|base.B2i32(c7&4294967295 == 0) != 0 {
		ab = aa
		goto q
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fy = Fn5902(m, l0, l1, 65536)
	a = m.M
	b = m.StepsLeft
	ab = fy
q:
	if ab == 0 {
		o = cP
		goto b
	}
	cS = 1
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cT)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+4)))
	if fC&cS == 0 {
		goto p
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+10)))
	if fD&1 == 0 {
		o = cS
		goto b
	}
p:
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(fE)
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	m.StepsLeft = b - 1
	v = Fn5893(m, l0, l1, c+24, 7, c)
	a = m.M
	b = m.StepsLeft
	if v == cU {
		o = v
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(I)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	cV = int32(uint32(fG)>>6) & 31
	if uint32(n) < uint32(cV) {
		goto at
	}
	fH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cW = fH + (n-cV)<<3
au:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = a4
	if uint64(a4) < 18446743571198377984 {
		o = v
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a4)&-1048576)))
	if g == 0 {
		o = v
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cX != I {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(n) < uint32(J) {
		goto av
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cZ = fJ + J
	if uint32(cZ) < uint32(n) {
		goto r
	}
	aX = n + 1
	aY = cZ
aw:
	if uint32(n) < uint32(J) {
		goto ax
	}
	aZ = J
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aZ
	if uint32(aX) < uint32(aY) {
		goto az
	}
	c0 = aX
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = c0 - aZ
	o = v
b:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	p = o
	goto a
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a5 == 0 {
		goto aB
	}
	j = a5
aC:
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if l2 != dd {
		goto aD
	}
	a7 = j
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 != 0 {
		an = a8
		goto E
	}
	goto g
F:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dq {
		goto aF
	}
aG:
	goto P
aB:
	m.StepsLeft = b - 1
	dc = Fn5470(m, d, l0)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a6 == 0 {
		goto F
	}
	j = a6
	goto aC
E:
	ao = an & -8
	if ao == 0 {
		goto g
	}
	bA = an & 7
	if base.B2i32(d == ao)&base.B2i32(uint32(q) <= uint32(bA)) != 0 {
		goto g
	}
	z = ao
	C = bA
	goto j
aH:
	ad = c + 16
	df = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if df == 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	ba = 32 - a9
	if L != 0 {
		goto aJ
	}
	bb = 0
aK:
	ae = L + bb<<2
	bc = l2 & 7
	if bc != 0 {
		goto aL
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = 192
	if dh&bd == bd {
		goto aM
	}
	be = 20
aN:
	di = *(*int32)(unsafe.Add(a, uint32(l2+be)))
	af = di
G:
	bf = af * -1640531527
	if uint32(bf) <= 1 {
		goto aO
	}
	T = bf & -2
aP:
	bg = int32(uint32(T) >> (uint(a9) % 32))
	bh = bg << 2
	ag = ae + bh
	ah = bh + L
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bi == 0 {
		N = ag
		O = ah
		goto l
	}
	if T == bi&-2 {
		goto aQ
	}
aR:
	bk = -1
	bl = int32(int64(bk<<(uint(ba)%32)) ^ int64(bk))
	bm = bl & (bg + 1)
	bn = bm << 2
	bo = ae + bn
	ai = bn + L
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bp == 0 {
		N = bo
		O = ai
		goto l
	}
	aj = 2
	ak = bo
	bq = bp
	br = ai
	bs = bm
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == bq&-2 {
		goto aT
	}
aU:
	bu = (aj + bs) & bl
	bv = bu << 2
	bw = ae + bv
	al = bv + L
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if bx != 0 {
		aj = aj + 1
		ak = bw
		bq = bx
		br = al
		bs = bu
		goto aS
	}
	N = bw
	O = al
l:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
aV:
	f8 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = f8
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	by = base.I32_wrap_i64(c4)
	if by == 0 {
		am = K
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(c4)>>32)))))
	if uint32(dl) < 2 {
		am = K
		goto H
	}
	dm = *(*int32)(unsafe.Add(a, uint32(by)))
	am = dm
H:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = am
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bz == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(do) < 2 {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	an = dp
	goto E
aD:
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if de != l2 {
		goto aH
	}
	a7 = j + 8
	goto aE
aI:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	goto aV
aJ:
	bb = int32(1) << (uint(ba) % 32)
	goto aK
aL:
	if bc != 4 {
		af = l2 * -1640531527
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	af = dg
	goto G
aM:
	be = 28
	goto aN
aO:
	T = -2
	goto aP
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	dj = *(*int32)(unsafe.Add(a, uint32(bj&-8+bj&7<<2)+4))
	if dj == l2 {
		N = ag
		O = ah
		goto l
	}
	goto aR
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	dk = *(*int32)(unsafe.Add(a, uint32(bt&-8+bt&7<<2)+4))
	if dk == l2 {
		N = ak
		O = br
		goto l
	}
	goto aU
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ap = l0 + 1104
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ap == dr {
		goto aW
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ar = l0 + 1128
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ar == ds {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aG
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aq + 3936
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3940)) = ap
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = as + 3816
	bC = *(*int32)(unsafe.Add(a, uint32(as)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+3820)) = ar
	goto aZ
t:
	z = bG
	C = 1
	goto j
c:
	z = x
	C = y
	goto j
u:
	x = bF
	y = 2
	goto c
v:
	x = bE
	y = 4
	goto c
w:
	x = bD
	y = 6
	goto c
d:
	at = d
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dB&16 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(at)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dC == l2 {
		x = h
		y = K
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dD == l2 {
		bG = h
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dE == l2 {
		bF = h
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l2 == dF {
		goto a1
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if dG == l2 {
		bE = h
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if l2 == dH {
		goto a2
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if dI == l2 {
		bD = h
		goto w
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if dJ != l2 {
		at = h
		goto a0
	}
	x = h
	y = 7
	goto c
Q:
	z = d
	C = 3
	goto j
R:
	z = d
	C = 5
	goto j
a1:
	x = h
	y = 3
	goto c
a2:
	x = h
	y = 5
	goto c
S:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(z+C<<1)+36)))
	F = dL
	goto T
U:
	bJ = c + 28
	dO = m.G0
	D = dO - 16
	m.G0 = D
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dP&1 != 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+9)))
	if dR&128 == 0 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bK
	m.StepsLeft = b - 1
	Fn7027(m, D+8, dS+2448, D+4)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bL == 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if uint32(dU) <= 1 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7023(m, bM, l0, F)
	a = m.M
	b = m.StepsLeft
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if F&16 == 0 {
		goto a3
	}
a4:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	if dX&64 == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, U, dY)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = D + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	G = bQ
	bR = dZ
	goto V
a3:
	au = int32(uint32(F) >> 8)
	dV = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = int32(uint32(dV)>>6) & 31
	if uint32(au) < uint32(bO) {
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bP = dW + (au-bO)<<3
a6:
	f9 = *(*int64)(unsafe.Add(a, uint32(bP)))
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	if f9 == ga {
		goto s
	}
	goto a4
a5:
	bP = U + au<<3 + 16
	goto a6
W:
	av = G + l<<3 + 16
	goto X
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+68))
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+172)))
	if d7 != d9 {
		goto k
	}
	goto Z
a7:
	ex = m.G0
	A = ex - 1056
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 8579281
	aC = A + 32
	m.StepsLeft = b - 1
	Fn3720(m, aC, 8452071, A+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	ey = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, ey, 8631474, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ef != 1 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if eg != 0 {
		goto i
	}
	if bT != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = G
	ei = *(*int32)(unsafe.Add(a, uint32(f)+172))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ei) < uint32(ej) {
		goto i
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if ek == 0 {
		goto ba
	}
bb:
	r = *(*int32)(unsafe.Add(a, uint32(f)+256))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+144))
	en = *(*int32)(unsafe.Add(a, uint32(bY)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+968))
	if eo == 3 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if ep != 99 {
		goto I
	}
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aA = er - 1
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(bZ) <= uint32(aA) {
		goto bc
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)+8))
	et = *(*int32)(unsafe.Add(a, uint32(es+aA<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(r))) = et - -1048576
	eu = *(*int32)(unsafe.Add(a, uint32(bY)))
	aB = *(*int32)(unsafe.Add(a, uint32(eu)+68))
	ev = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aB)+1260)), base.Ui32(int32(1))))
	ew = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aB)+1276)), uint32(ew))
	m.StepsLeft = b - 1
	Fn7353(m, aB)
	a = m.M
	b = m.StepsLeft
I:
	goto i
aa:
	bU = l + 1
	if uint32(bU) < uint32(H) {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ax = bU
	ay = ed + H
	goto ab
ac:
	az = l
	goto ad
ae:
	bW = ay
	goto af
a8:
	m.StepsLeft = b - 1
	eh = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto a7
	}
	goto a9
ba:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(bX)
	el = *(*int32)(unsafe.Add(a, uint32(f)+252))
	em = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(el)+2284)), base.Ui32(bX)))
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10874(m, aA, bZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	goto x
ai:
	eG = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if eG != 0 {
		p = E
		goto a
	}
	goto aj
ak:
	eH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eH != 0 {
		p = E
		goto a
	}
	goto al
e:
	fl = *(*int32)(unsafe.Add(a, uint32(aD)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cN = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if cN != 0 {
		aD = cN
		goto ah
	}
	goto bd
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if b6 == 0 {
		goto be
	}
	k = b6
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 != eL {
		goto bg
	}
	b8 = k
bh:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 != 0 {
		aP = b9
		goto J
	}
	goto e
K:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= eY {
		goto bi
	}
bj:
	goto an
be:
	m.StepsLeft = b - 1
	eK = Fn5470(m, e, l0)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if b7 == 0 {
		goto K
	}
	k = b7
	goto bf
J:
	aQ = aP & -8
	if aQ == 0 {
		goto e
	}
	cB = aP & 7
	if base.B2i32(e == aQ)&base.B2i32(uint32(s) <= uint32(cB)) != 0 {
		goto e
	}
	Z = aQ
	aW = cB
	goto aq
bk:
	aE = c + 16
	eN = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if eN == 0 {
		goto bl
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	cb = 32 - ca
	if Q != 0 {
		goto bm
	}
	cc = 0
bn:
	aF = Q + cc<<2
	cd = l2 & 7
	if cd != 0 {
		goto bo
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = 192
	if eP&ce == ce {
		goto bp
	}
	cf = 20
bq:
	eQ = *(*int32)(unsafe.Add(a, uint32(l2+cf)))
	aG = eQ
L:
	cg = aG * -1640531527
	if uint32(cg) <= 1 {
		goto br
	}
	Y = cg & -2
bs:
	ch = int32(uint32(Y) >> (uint(ca) % 32))
	ci = ch << 2
	aH = aF + ci
	aI = ci + Q
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cj == 0 {
		R = aH
		S = aI
		goto n
	}
	if Y == cj&-2 {
		goto bt
	}
bu:
	cl = -1
	cm = int32(int64(cl<<(uint(cb)%32)) ^ int64(cl))
	cn = cm & (ch + 1)
	co = cn << 2
	cp = aF + co
	aJ = co + Q
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cq == 0 {
		R = cp
		S = aJ
		goto n
	}
	aK = 2
	aL = cp
	cr = cq
	cs = aJ
	ct = cn
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == cr&-2 {
		goto bw
	}
bx:
	cv = (aK + ct) & cm
	cw = cv << 2
	cx = aF + cw
	aM = cw + Q
	cy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cy != 0 {
		aK = aK + 1
		aL = cx
		cr = cy
		cs = aM
		ct = cv
		goto bv
	}
	R = cx
	S = aM
n:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
by:
	gb = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gb
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	aN = 0
	cz = base.I32_wrap_i64(c6)
	if cz == aN {
		aO = aN
		goto M
	}
	eT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(c6)>>32)))))
	if uint32(eT) < 2 {
		aO = aN
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = eU
M:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aO
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cA == 0 {
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if uint32(eW) < 2 {
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cA)))
	aP = eX
	goto J
bg:
	eM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eM != l2 {
		goto bk
	}
	b8 = k + 8
	goto bh
bl:
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	goto by
bm:
	cc = int32(1) << (uint(cb) % 32)
	goto bn
bo:
	if cd != 4 {
		aG = l2 * -1640531527
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	aG = eO
	goto L
bp:
	cf = 28
	goto bq
br:
	Y = -2
	goto bs
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)))
	eR = *(*int32)(unsafe.Add(a, uint32(ck&-8+ck&7<<2)+4))
	if eR == l2 {
		R = aH
		S = aI
		goto n
	}
	goto bu
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	eS = *(*int32)(unsafe.Add(a, uint32(cu&-8+cu&7<<2)+4))
	if eS == l2 {
		R = aL
		S = cs
		goto n
	}
	goto bx
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aR = l0 + 1104
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aR == eZ {
		goto bz
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aT = l0 + 1128
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aT == e0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto bj
bz:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aS + 3936
	cC = *(*int32)(unsafe.Add(a, uint32(aS)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cC
	*(*int32)(unsafe.Add(a, uint32(cC))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+3940)) = aR
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aU + 3816
	cD = *(*int32)(unsafe.Add(a, uint32(aU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+3820)) = aT
	goto bC
y:
	t = cL
	u = 1
	goto f
z:
	t = cK
	u = 2
	goto f
A:
	t = cJ
	u = 3
	goto f
B:
	t = cI
	u = 4
	goto f
C:
	t = cH
	u = 5
	goto f
D:
	t = cG
	u = 6
	goto f
ar:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(Z+aW<<1)+36)))
	cM = fj
	goto as
at:
	cW = I + n<<3 + 16
	goto au
r:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if fK != 1 {
		o = v
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if fL != 0 {
		o = v
		goto b
	}
	if cX != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = I
	fN = *(*int32)(unsafe.Add(a, uint32(g)+172))
	fO = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(fN) < uint32(fO) {
		o = v
		goto b
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if fP == 0 {
		goto bF
	}
bG:
	w = *(*int32)(unsafe.Add(a, uint32(g)+256))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(c2)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+968))
	if fT == 3 {
		goto N
	}
	fU = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if fU != 99 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w)+208)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a0 = fW - 1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(c3) <= uint32(a0) {
		goto bH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+a0<<2)))
	*(*int32)(unsafe.Add(a, uint32(w)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(w))) = fY - -1048576
	fZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fZ)+68))
	f0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a1)+1260)), base.Ui32(int32(1))))
	f1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a1)+1276)), uint32(f1))
	m.StepsLeft = b - 1
	Fn7353(m, a1)
	a = m.M
	b = m.StepsLeft
N:
	o = v
	goto b
av:
	cY = n + 1
	if uint32(cY) < uint32(J) {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aX = cY
	aY = fI + J
	goto aw
ax:
	aZ = n
	goto ay
az:
	c0 = aY
	goto aA
bD:
	m.StepsLeft = b - 1
	fM = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto ag
	}
	goto bE
bF:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(c1)
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+252))
	fR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fQ)+2284)), base.Ui32(c1)))
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn10874(m, a0, c3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, ad, e, ae, br, y, af, l, ag, bs, ah, bt, g, bu, bv, b int32
	var bw, ai, bx, z, aj, A, by, bz, bA, B, bB, bC, n, bD, bE, ak int32
	var bF, bG, bH, o, bI, al, C, bJ, bK, p, D, E, bL, bM, bN, F int32
	var bO, bP, q, bQ, bR, am, bS, G, an, bT, ao, bU, k, bV, ap, bW int32
	var bX, r, bY, bZ, aq, b0, H, I, ar, b1, as, J, at, b2, au, b3 int32
	var b4, av, K, b5, aw, b6, h, b7, b8, L, ax, N, b9, ca, cb, O int32
	var cc, cd, s, ce, cf, ay, cg, t, ch, ci, az, cj, aA, ck, aB, aC int32
	var cl, cm, aD, d, cn, u, co, aE, aF, cp, aG, aH, cq, aI, cr, cs int32
	var ct, P, Q, aJ, R, aK, S, cu, cv, cw, T, cx, cy, v, cz, cA int32
	var aL, cB, cC, cD, i, aM, cE, aN, cF, U, aO, V, cG, cH, cI, W int32
	var cJ, cK, w, cL, cM, aP, cN, X, cO, aQ, cP, aR, aS, aT, Y, cQ int32
	var aU, cR, aV, cS, cT, cU, aW, cV, cW, cX, aX, cY, cZ, Z, c0, c1 int32
	var c2, aY, c3, aZ, c4, c5, c6, a0, c7, c8, c9, a1, da, a2, db, dc int32
	var dd, aa, de, df, dg, dh, di, dj, a3, a4, a5, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, a6, a7, dt, f, a8, du, dv, dw, dx, dy, a9, ba int32
	var dz, bb, dA, dB, dC, bc, bd, be, bf, j, bg, ab, dD, dE, dF, dG int32
	var dH, bh, dI, dJ, dK, x, dL, dM, dN, dO, dP, dQ, dR, dS, bi int32
	var bj, bk, dT, bl, dU, bm, dV, bn, bo, dW, bp, bq, dX int64
	ac = 0
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ad
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(y-8))) = 4294967296
	af = 12
	l = y - af
	*(*int32)(unsafe.Add(a, uint32(l))) = br + 48
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	ag = y - 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	bs = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(bs)+36)) = l
	ah = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	*(*int32)(unsafe.Add(a, uint32(ah)+60)) = ag
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bv = m.G0
	b = bv - 368
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bw + ad
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if bx == ac {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	o = bH
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bI&32 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if al&3 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(al)+28))
	if C == 0 {
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+68)))
	if bJ != 1 {
		goto b
	}
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(C)+68)) = uint8(bK)
b:
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8537469, 0)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(g)+60))
	D = p & 3
	if 2 <= uint32(D) {
		goto p
	}
	F = p & -4
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bO&1 != 0 {
		goto q
	}
	q = F
r:
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if bQ&1 != 0 {
		goto s
	}
	am = q
t:
	bS = *(*int32)(unsafe.Add(a, uint32(am+32)))
	G = bS
e:
	an = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if an != 0 {
		goto u
	}
	ao = 0
v:
	bU = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	k = p & -4
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	ap = bV & 1
	if D == 2 {
		goto w
	}
	if ap != 0 {
		goto x
	}
	r = k
y:
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if bY&1 != 0 {
		goto z
	}
	aq = r
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	H = b0
f:
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ao+bU)+1))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(b1) <= uint32(ar) {
		goto g
	}
	as = I + 8
	if as != 0 {
		goto B
	}
	J = 4
C:
	if J != 0 {
		goto D
	}
	at = 4
E:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar<<2+at)))
	au = b2 & -8
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	av = *(*int32)(unsafe.Add(a, uint32(b4)))
	if base.B2i32(av != 25515568)&base.B2i32(av != 25515592) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	K = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = b + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	m.StepsLeft = c - 1
	Fn4323(m, e, g, l2)
	a = m.M
	c = m.StepsLeft
	h = b + 28
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if b7&3 == 2 {
		goto h
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if b8&1 != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ax = L & 3
	if 2 <= uint32(ax) {
		goto G
	}
	O = L & -4
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if cc&1 != 0 {
		goto H
	}
	s = O
I:
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if ce&1 != 0 {
		goto J
	}
	ay = s
K:
	cg = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	t = cg
i:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e + 16
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = t
	ci = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	az = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if az != 0 {
		goto L
	}
	aA = 0
M:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	aC = 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aC))))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aD = 32
	d = b + aD
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d | 4
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	bj = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bj
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(aD)
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm
	aE = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = u
	cp = 28
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aA + ci
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -64512
	aG = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aG
	aH = cl & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+339)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(base.B2i32(aH|aB == u))
	cq = m.G0
	aI = cq - aC
	m.G0 = aI
	cr = *(*int32)(unsafe.Add(a, uint32(d)+288))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		aa = ac
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+300))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if aJ == 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	i = cD
d:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM&3 != 0 {
		goto O
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	aN = base.B2i32(cE != 0)
P:
	if aN|aJ == 0 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(P)+60))
	aO = U & 3
	if 2 <= uint32(aO) {
		goto R
	}
	W = U & -4
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if cJ&1 != 0 {
		goto S
	}
	w = W
T:
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if cL&1 != 0 {
		goto U
	}
	aP = w
V:
	cN = *(*int32)(unsafe.Add(a, uint32(aP+32)))
	X = cN
k:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+296))
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if aQ != 0 {
		goto W
	}
	aR = 0
X:
	m.StepsLeft = c - 1
	aS = Fn4983(m, Q, i, cO-aR)
	a = m.M
	c = m.StepsLeft
	if aS == 0 {
		aa = 0
		goto j
	}
	aT = aS
Y:
	Y = b + 48
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+312))
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aV == cS {
		goto Z
	}
	aW = aV
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cW = 143
	*(*uint8)(unsafe.Add(a, uint32(aW+cV))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = cX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	Z = aX
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c0 == Z {
		goto ac
	}
	aY = Z
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+c3))) = uint8(aZ)
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c4 + aZ
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c6 + 1
	m.StepsLeft = c - 1
	Fn4707(m, d, base.I64_extend_i32_u(aU), 5)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a0 == c7 {
		goto af
	}
	a1 = a0
ag:
	da = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = 1
	db = int32(uint32(cR)>>3) & a2
	*(*uint8)(unsafe.Add(a, uint32(a1+da))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dc + a2
ah:
	m.StepsLeft = c - 1
	Fn4707(m, d, base.I64_extend_i32_u(aT), 12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8509503
	aa = 1
j:
	m.G0 = aI + 16
	if aa == 0 {
		goto ai
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+360))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	dg = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(dg)
	m.StepsLeft = c - 1
	dh = Fn4344(m, e, b+32, df, de, ck, l2, 1, b+366)
	a = m.M
	c = m.StepsLeft
	if dh != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537469
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if aG != a3 {
		goto ak
	}
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != a4 {
		goto am
	}
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aE != a5 {
		goto ao
	}
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
h:
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	a6 = 32
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + a6
	a7 = 16
	dt = m.G0
	f = dt - a6
	m.G0 = f
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a8+a7))))
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dy
	a9 = int32(uint32(du)>>3) & 1
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if ba == dB {
		goto aq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if a9 != 0 {
		goto ar
	}
	bc = 4
as:
	bd = 0
	m.StepsLeft = c - 1
	be = Fn5881(m, e, dx, dC, ba, bc, bd)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = be
	if be == bd {
		goto m
	}
at:
	bf = 0
	m.StepsLeft = c - 1
	j = Fn3237(m, e, a9, bf, f+16)
	a = m.M
	c = m.StepsLeft
	if j == bf {
		goto m
	}
	bg = 16
	ab = j + bg
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	dT = int64(*(*uint16)(unsafe.Add(a, uint32(dD+18))))
	bl = dT << 16
	dU = int64(*(*uint16)(unsafe.Add(a, uint32(ab))))
	bm = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ab))) = bl | dU | bm
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	dV = int64(*(*uint16)(unsafe.Add(a, uint32(dE+bg))))
	*(*int64)(unsafe.Add(a, uint32(ab))) = bl | dV | bm
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int64)(unsafe.Add(a, uint32(dF+40)))
	if bn&-4294967296 == -523986010112 {
		goto n
	}
	bo = bn & 4294967295
	if bo == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bo | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, j, 3, f+24)
	a = m.M
	c = m.StepsLeft
n:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	bh = 32
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(dI+bh))))
	*(*int64)(unsafe.Add(a, uint32(j+bh))) = dW
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(b+a7))))
	if bp == 0 {
		goto au
	}
	bq = bp | -498216206336
av:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bq
	m.StepsLeft = c - 1
	Fn1206(m, j, 1, f+8)
	a = m.M
	c = m.StepsLeft
	x = j
aw:
	m.G0 = f + 32
	dL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	if x != 0 {
		goto ax
	}
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	m.G0 = b + 368
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(dS)+60)) = bt
	if x != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aj = z & 3
	if 2 <= uint32(aj) {
		goto aA
	}
	B = z & -4
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bB&1 != 0 {
		goto aB
	}
	n = B
aC:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bD&1 != 0 {
		goto aD
	}
	ak = n
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	o = bF
	goto c
aA:
	if aj == 3 {
		goto a
	}
	A = z & -4
	by = 0
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bz&1 == by {
		o = A
		goto c
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	o = bA & -8
	goto c
aB:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	n = bC & -8
	goto aC
aD:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ak = bE & -8
	goto aE
p:
	if D == 3 {
		goto a
	}
	E = p & -4
	bL = 0
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bM&1 == bL {
		G = E
		goto e
	}
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	G = bN & -8
	goto e
q:
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	q = bP & -8
	goto r
s:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	am = bR & -8
	goto t
u:
	bT = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = bT + 33
	goto v
w:
	if ap == 0 {
		H = k
		goto f
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	H = bW & -8
	goto f
x:
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	r = bX & -8
	goto y
z:
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	aq = bZ & -8
	goto A
l:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dj = di + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dj)
	goto aj
F:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8592872
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
B:
	J = as
	goto C
D:
	at = J
	goto E
G:
	if ax == 3 {
		goto a
	}
	N = L & -4
	b9 = 0
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if ca&1 == b9 {
		t = N
		goto i
	}
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	t = cb & -8
	goto i
H:
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	s = cd & -8
	goto I
J:
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	ay = cf & -8
	goto K
L:
	cj = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = cj + 33
	goto M
N:
	R = *(*int32)(unsafe.Add(a, uint32(P)+60))
	aK = R & 3
	if 2 <= uint32(aK) {
		goto aF
	}
	T = R & -4
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if cx&1 != 0 {
		goto aG
	}
	v = T
aH:
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if cz&1 != 0 {
		goto aI
	}
	aL = v
aJ:
	cB = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	i = cB
	goto d
aF:
	if aK == 3 {
		goto a
	}
	S = R & -4
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if cv&1 == cu {
		i = S
		goto d
	}
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	i = cw & -8
	goto d
aG:
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	v = cy & -8
	goto aH
aI:
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	aL = cA & -8
	goto aJ
O:
	aN = 0
	goto P
Q:
	cF = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	aT = cF + 1400
	goto Y
R:
	if aO == 3 {
		goto a
	}
	V = U & -4
	cG = 0
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cH&1 == cG {
		X = V
		goto k
	}
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	X = cI & -8
	goto k
S:
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	w = cK & -8
	goto T
U:
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	aP = cM & -8
	goto V
W:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = cP + 33
	goto X
aK:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = cZ
	goto ab
Z:
	m.StepsLeft = c - 1
	cT = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cT == 0 {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = cU
	goto aa
aL:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(c5)
	goto ae
ac:
	m.StepsLeft = c - 1
	c1 = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c1 == 0 {
		goto aL
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = c2
	goto ad
aM:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dd)
	goto ah
af:
	m.StepsLeft = c - 1
	c8 = Fn11088(m, Y, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c8 == 0 {
		goto aM
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = c9
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8531279
	goto l
ak:
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
	goto al
am:
	m.StepsLeft = c - 1
	Fn1062(m, a4)
	a = m.M
	c = m.StepsLeft
	goto an
ao:
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
	goto ap
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	x = 0
	goto aw
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bb
	goto at
ar:
	bc = 7
	goto as
au:
	bq = -532575944704
	goto av
ax:
	*(*int64)(unsafe.Add(a, uint32(bu+72))) = base.I64_extend_i32_u(x) | -498216206336
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dX = *(*int64)(unsafe.Add(a, uint32(bi)+72))
	*(*int64)(unsafe.Add(a, uint32(bi)+72)) = -523986010112
	m.StepsLeft = c
	return dX
}
func Fn5235(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, t, u, T, e, U, bb, V, W, l, X, bc, Y, bd, k, Z int32
	var aa, be, bf, d, bg, ab, bh, v, ac, w, bi, bj, bk, x, bl, bm int32
	var n, bn, bo, ad, bp, bq, br, o, bs, ae, y, bt, bu, z, A, bv int32
	var af, ag, ah, bw, bx, by, ai, aj, bz, bA, bB, bC, B, ak, C, bD int32
	var bE, bF, D, bG, bH, p, bI, bJ, al, bK, q, bL, bM, am, bN, an int32
	var bO, ao, ap, bP, bQ, b, bR, aq, g, bS, ar, as, at, au, bT, f int32
	var h, bU, bV, bW, av, E, F, bX, aw, ax, bY, bZ, b0, b1, b2, b3 int32
	var b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, cd, az, G, H, ce, cf int32
	var aA, cg, aB, aC, ch, aD, ci, r, aE, cj, ck, cl, aF, cm, cn, co int32
	var aG, cp, cq, I, cr, cs, ct, aH, cu, cv, cw, cx, cy, J, cz, cA int32
	var i, aI, cB, cC, aJ, cD, cE, cF, K, L, cG, cH, cI, aK, cJ, cK int32
	var N, aL, aM, cL, cM, cN, aN, cO, cP, cQ, aO, cR, cS, O, cT, cU int32
	var cV, aP, cW, cX, cY, cZ, c0, aQ, P, c1, c2, aR, c3, c4, c5, aS int32
	var c6, c7, aT, c8, c9, da, aU, db, dc, dd, aV, de, df, Q, dg, dh int32
	var di, aW, dj, dk, dl, dm, dn, aX, aY, aZ, j, do, dp, a0, dq, dr int32
	var ds, dt, du, dv, a1, a2, a3, dw, dx, dy, dz, dA, dB, R, dC, dD int32
	var a4 int32
	var a5, dE, a6, a7, dF, a8, S, a9, dG, ba, dH int64
	s = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = l1
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = T
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = 8
	*(*int64)(unsafe.Add(a, uint32(s-V))) = 4294967296
	W = 12
	l = s - W
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 48
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	X = s - 16
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	bc = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(bc)+36)) = l
	Y = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	*(*int32)(unsafe.Add(a, uint32(Y)+60)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = t + V
	aa = u + 24
	be = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bf = m.G0
	d = bf - 384
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bg + T
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	if bh == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	o = br
d:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bs&32 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ae&3 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if y == 0 {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y)+68)))
	if bt != 1 {
		goto c
	}
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+68)) = uint8(bu)
c:
	z = 0
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8498528, z)
	a = m.M
	c = m.StepsLeft
	a5 = *(*int64)(unsafe.Add(a, uint32(aa)))
	if a5&-4294967296 != -498216206336 {
		goto j
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+44)) = uint32(a5)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e + 12
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bv
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(af)
	ag = d + 44
	m.StepsLeft = c - 1
	ah = Fn5160(m, e, ag, Z, d+35)
	a = m.M
	c = m.StepsLeft
	if ah == af {
		goto a
	}
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	*(*int64)(unsafe.Add(a, uint32(be+72))) = dE | -515396075520
	bw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ai = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.B2i32(ai == 25515568)|base.B2i32(ai == 25515592) == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn4323(m, e, k, l2)
	a = m.M
	c = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bB&3 == 2 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bC&1 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+60))
	ak = B & 3
	if 2 <= uint32(ak) {
		goto l
	}
	D = B & -4
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bG&1 != 0 {
		goto m
	}
	p = D
n:
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bI&1 != 0 {
		goto o
	}
	al = p
p:
	bK = *(*int32)(unsafe.Add(a, uint32(al+32)))
	q = bK
e:
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = e + 16
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 368
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = q
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	am = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if am != 0 {
		goto q
	}
	an = 0
r:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	ap = 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ap))))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + 48
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25412100
	a6 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = a6
	aq = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(aq)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = g
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = a7
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bQ
	ar = d + 76
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ar
	as = d + 144
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = an + bM
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = d + 376
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+324)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = -64512
	at = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = at
	au = bP & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+353)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+355)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+354)) = uint8(base.B2i32(au|ao == g))
	bT = m.G0
	f = bT - aq
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if base.B2i32(av != 25515568)&base.B2i32(av != 25515592) == g {
		goto s
	}
	a0 = g
t:
	m.G0 = f + 32
	if a0 == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+376))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	ds = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+382)) = uint16(ds)
	m.StepsLeft = c - 1
	dt = Fn4344(m, e, d+48, dr, dq, bO, l2, 1, d+382)
	a = m.M
	c = m.StepsLeft
	if dt != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8498528
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25412100
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if at != a1 {
		goto w
	}
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if as != a2 {
		goto y
	}
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ar != a3 {
		goto A
	}
B:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+368))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+372))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
a:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	R = ah
g:
	m.G0 = d + 384
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(dD)+60)) = bd
	ba = -523986010112
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ba
	if R != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
i:
	v = *(*int32)(unsafe.Add(a, uint32(k)+60))
	ac = v & 3
	if 2 <= uint32(ac) {
		goto D
	}
	x = v & -4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if bl&1 != 0 {
		goto E
	}
	n = x
F:
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bn&1 != 0 {
		goto G
	}
	ad = n
H:
	bp = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	o = bp
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ac == 3 {
		goto I
	}
	w = v & -4
	bi = 0
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if bj&1 == bi {
		o = w
		goto d
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	o = bk & -8
	goto d
E:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	n = bm & -8
	goto F
G:
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ad = bo & -8
	goto H
j:
	m.StepsLeft = c - 1
	A = Fn6416(m, e, -1, aa, 25355324)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		R = z
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	m.StepsLeft = c - 1
	Fn11038(m, e, 94, d+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	R = z
	goto g
k:
	aj = l2 + 18
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bz != 0 {
		goto a
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bA)
	goto a
f:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dv = du + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dv)
	goto v
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ak == 3 {
		goto J
	}
	C = B & -4
	bD = 0
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if bE&1 == bD {
		q = C
		goto e
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	q = bF & -8
	goto e
m:
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	p = bH & -8
	goto n
o:
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	al = bJ & -8
	goto p
q:
	bN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = bN + 33
	goto r
K:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8585249
	base.Wasm_trap_unreachable()
	for {
	}
s:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aw = 12
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f + aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F + aw
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bX
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	m.StepsLeft = c - 1
	b2 = Fn6859(m, ax, bY, b1|4, f+20, f+24)
	a = m.M
	c = m.StepsLeft
	if b2 == E {
		j = g
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if b3 != 1 {
		j = g
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+288))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+56)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if b4 != b8 {
		j = g
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(b9)+4)))
	a8 = dF << 32
	if a8 == -498216206336 {
		goto L
	}
	aC = g
M:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch + aD
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci + aD
	r = d + 64
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == cj {
		goto N
	}
	aF = aE
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+cm))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = co + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	I = aG
P:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cr == I {
		goto Q
	}
	aH = I
R:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+cu))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + 1
S:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy + J
	m.StepsLeft = c - 1
	Fn4706(m, b, J)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.StepsLeft = c - 1
	Fn11169(m, b, J, cA, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != aI {
		goto T
	}
U:
	if a8 == -498216206336 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == c8 {
		goto W
	}
	aU = aT
X:
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = 4
	*(*uint8)(unsafe.Add(a, uint32(aU+db))) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = dd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	Q = aV
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dg == Q {
		goto Z
	}
	aW = Q
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+dj))) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl + 1
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + aX
	aY = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, aY)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11172(m, b, aY, aX, 63)
	a = m.M
	c = m.StepsLeft
	aZ = 8499562
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aZ
	j = 1
b:
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	a0 = j
	goto t
L:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[9])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+1480))
	m.StepsLeft = c - 1
	Fn6986(m, f, ca, cd)
	a = m.M
	c = m.StepsLeft
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	a9 = 0
	if base.B2i32(S&1095216660480 == a9)|base.B2i32(S&24 != a9) != 0 {
		j = g
		goto b
	}
	az = base.I32_wrap_i64(S)
	G = int32(uint32(az) >> 8)
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aA = int32(uint32(cf)>>6) & 31
	if uint32(G) < uint32(aA) {
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aB = cg + (G-aA)<<3
ae:
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(aB)+4)))
	if dG<<32 != -498216206336 {
		j = g
		goto b
	}
	aC = az & -256
	goto M
ad:
	aB = H + G<<3 + 16
	goto ae
af:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = cq
	goto P
N:
	m.StepsLeft = c - 1
	ck = Fn11088(m, r, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ck == 0 {
		goto af
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = cl
	goto O
ag:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cx)
	goto S
Q:
	m.StepsLeft = c - 1
	cs = Fn11088(m, r, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cs == 0 {
		goto ag
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = ct
	goto R
T:
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if aJ == i {
		N = i
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if cE&64 == 0 {
		N = i
		goto h
	}
	m.StepsLeft = c - 1
	cF = Fn11177(m, b, 1, 0, 103)
	a = m.M
	c = m.StepsLeft
	K = aJ
	L = cF
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = c - 1
	Fn11169(m, b, L, cG, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aK = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	m.StepsLeft = c - 1
	cJ = Fn11177(m, b, L, 0, 103)
	a = m.M
	c = m.StepsLeft
	if aK != i {
		K = aK
		L = cJ
		goto ah
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = cK
h:
	aL = d + 64
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aM == cL {
		goto ai
	}
	aN = aM
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cP = 101
	*(*uint8)(unsafe.Add(a, uint32(aN+cO))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	O = aO
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cT == O {
		goto al
	}
	aP = O
am:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+cW))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + 1
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0 + aQ
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + aQ
	m.StepsLeft = c - 1
	Fn4706(m, b, P)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(N), 5)
	a = m.M
	c = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.StepsLeft = c - 1
	Fn11169(m, b, P, c2, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	goto U
ao:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = cS
	goto ak
ai:
	m.StepsLeft = c - 1
	cM = Fn1773(m, aL, 1)
	a = m.M
	c = m.StepsLeft
	if cM == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = cN
	goto aj
ap:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cZ)
	goto an
al:
	m.StepsLeft = c - 1
	cU = Fn1773(m, aL, 1)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		goto ap
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = cV
	goto am
V:
	aR = int32(uint32(aC) >> 8)
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aS = int32(uint32(c5)>>6) & 31
	if uint32(aR) < uint32(aS) {
		goto K
	}
	m.StepsLeft = c - 1
	c6 = Fn11175(m, b, 1, aR-aS, 91)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	c7 = Fn11174(m, b, c6, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11180(m, b, 0, c7, 1, 71)
	a = m.M
	c = m.StepsLeft
	aZ = 8498528
	goto ac
aq:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = df
	goto Y
W:
	m.StepsLeft = c - 1
	c9 = Fn11088(m, r, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c9 == 0 {
		goto aq
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = da
	goto X
ar:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dm)
	goto ab
Z:
	m.StepsLeft = c - 1
	dh = Fn11088(m, r, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto ar
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = di
	goto aa
u:
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = 8531279
	goto f
w:
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	m.StepsLeft = c - 1
	Fn1062(m, a2)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
	goto B
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dH = *(*int64)(unsafe.Add(a, uint32(a4)+72))
	*(*int64)(unsafe.Add(a, uint32(a4)+72)) = -523986010112
	m.StepsLeft = c
	return dH
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cS, a8, a9, f, cT, ba, cU, R, bb, cV, bc, cW, cX, cY, cZ int32
	var c0, c1, c2, S, al, c3, bd, am, i, l, x, c4, L, t, N, be int32
	var bf, H, an, bg, bh, bi, bj, e, T, c, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, bk, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, j, k, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var bl, aF, dD, g, bm, bn, aG, aH, aI, bo, aJ, aK, bp, aL, bq, br int32
	var aM, o, p, B, aN, bs, y, C, aO, aP, dE, aQ, bt, dF, bu, bv int32
	var bw, dG, bx, by, bz, bA, U, bB, aR, bC, bD, dH, bE, dI, bF, bG int32
	var bH, bI, dJ, dK, V, W, aS, bJ, bK, dL, X, Y, aT, aU, z, aV int32
	var dM, h, D, I, v, u, Z, aa, E, bL, dN, bM, dO, bN, bO, bP int32
	var dP, bQ, bR, dQ, O, ab, dR, A, bS, dS, bT, ac, bU, dT, F, J int32
	var bV, bW, dU, dV, bX, dW, dX, dY, bY, dZ, d0, aW, q, r, P, bZ int32
	var d1, d, b0, ad, ae, n, af, ag, G, s, b1, b2, w, b3, b4, ah int32
	var b5, b6, b7, b8, b9, ca, ai, d2, d3, d4, cb, cc, cd, aX, ce, aY int32
	var cf, cg, ch, ci, aZ, a0, d5, cj, ck, cl, a1, cm, cn, co, cp, cq int32
	var d6, cr, K, cs, d7, aj, d8, d9, a2, ct, cu, ea, cv, cw, cx, a3 int32
	var a4, a5, cy, cz, cA, cB, cC, cD, cE, cF, cG, eb, cH, ec, cI, ak int32
	var cJ, cK, ed, a6, cL, a7, ee int32
	var cM, cN, cO, cP, cQ, cR, ef int64
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = Q
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = cS - a8
	f = a9 + 1
	if f == Q {
		goto s
	}
	if 0 <= f {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = eb + cH
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ec - cH
u:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
s:
	if l1 != 0 {
		goto v
	}
w:
	goto k
v:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cT + ba
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cU - ba
	goto w
x:
	cI = 1
	ak = P + cI
	cJ = f - ak
	if base.B2i32(uint32(cJ) < 512)|base.B2i32(uint32(cJ) <= uint32(int32(uint32(ak)>>(uint(cI)%32)))) == 0 {
		goto y
	}
	a7 = l
z:
	ee = 0
	*(*uint16)(unsafe.Add(a, uint32(a7+P<<1))) = uint16(ee)
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	m.StepsLeft = b
	return
t:
	R = f << 1
	m.StepsLeft = b - 1
	bb = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto A
	}
	am = a8
	i = a9
	l = bb
B:
	if am != 0 {
		goto C
	}
	x = 1
D:
	c4 = m.G0
	L = c4 - 16
	m.G0 = L
	if uint32(i) <= uint32(f) {
		goto E
	}
	dR = m.G0
	A = dR - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 97
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 21522060
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+28)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 21522460
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = A + 12
	dS = m.G0
	bT = 16
	ac = dS - bT
	m.G0 = ac
	bU = A + 20
	ef = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bU
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = ef
	dT = m.G0
	F = dT - bT
	m.G0 = F
	J = ac + 4
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW&bS != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = J
	dY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+8)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+9)))
	m.StepsLeft = b - 1
	Fn535(m, F, 25335264, dY, dZ, d0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bc = 0
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW+172)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+968))
	if cZ != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cV+832)
	a = m.M
	b = m.StepsLeft
	switch bc {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if al == 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = bd
	i = c3 - bd
	l = al
	goto B
l:
	goto J
f:
	al = 0
	goto l
g:
	if S != 0 {
		al = S
		goto l
	}
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	m.StepsLeft = b - 1
	c2 = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	S = c2
	goto g
I:
	m.StepsLeft = b - 1
	c1 = Fn1064(m, bc, R)
	a = m.M
	b = m.StepsLeft
	S = c1
	goto g
H:
	m.StepsLeft = b - 1
	c0 = Fn1063(m, R, 1)
	a = m.M
	b = m.StepsLeft
	S = c0
	goto g
C:
	x = am
	goto D
b:
	m.G0 = L + 16
	if r != i {
		goto K
	}
	P = q
L:
	if P != -1 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	d1 = m.G0
	d = d1 - 256
	m.G0 = d
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b0 == ad {
		goto c
	}
	ae = b0 - ad
	n = 0
	af = bZ
	ag = bZ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = n + ad
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if s < 0 {
		goto N
	}
	cC = af
	cD = ag
	cE = n
O:
	cF = cE + 1
	if uint32(cF) < uint32(ae) {
		n = cF
		af = cC
		ag = cD
		goto M
	}
c:
	m.G0 = d + 256
	goto k
h:
	q = f
	r = aW
	goto b
E:
	t = Q
	N = Q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(f) {
		goto Q
	}
	aF = 21522572
	dD = m.G0
	g = dD - 32
	m.G0 = g
	if uint32(t) <= uint32(f) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	cN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cN
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cN
	m.StepsLeft = b - 1
	Fn197(m, 8389200, g+16, aF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.B2i32(uint32(i) <= uint32(I))|base.B2i32(uint32(f) <= uint32(D)) != 0 {
		q = D
		r = I
		goto b
	}
	v = D
	u = I
	Z = l + D<<1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = u + x
	E = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if E < 0 {
		goto T
	}
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(E)
	O = u + 1
U:
	ab = v + 1
	if uint32(i) <= uint32(O) {
		q = ab
		r = O
		goto b
	}
	if uint32(ab) < uint32(f) {
		v = ab
		u = O
		Z = Z + 2
		goto S
	}
	q = ab
	r = O
	goto b
V:
	aV = 21522588
	dM = m.G0
	h = dM - 32
	m.G0 = h
	if uint32(z) <= uint32(i) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	cQ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cQ
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cQ
	m.StepsLeft = b - 1
	Fn197(m, 8389200, h+16, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	br = aL + t
	aM = aL + N
	if uint32(i) < uint32(aM+4) {
		D = br
		I = aM
		goto d
	}
	o = br
	p = aM
	B = bq
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 30 <= uint32((B+62)&255) {
		goto X
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(p+x+1))))
	if -64 <= bJ {
		goto j
	}
	bK = 1
	dL = bJ&63 | B&31<<6
	*(*uint16)(unsafe.Add(a, uint32(l+o<<(uint(bK)%32)))) = uint16(dL)
	X = p + 2
	Y = o + bK
	if Y == f {
		aW = X
		goto h
	}
	if uint32(i) < uint32(p+6) {
		D = Y
		I = X
		goto d
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(X+x))))
	if aT < 0 {
		o = Y
		p = X
		B = aT
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l+Y<<1))) = uint16(aT)
	aU = o + 2
	z = p + 3
n:
	if uint32(z) <= uint32(i) {
		t = aU
		N = z
		goto P
	}
	goto V
o:
	bn = H & 15
	if bn != 0 {
		goto Y
	}
Z:
	q = t + H
	r = N + H
	goto b
Q:
	be = f - t
	bf = i - N
	if uint32(be) < uint32(bf) {
		goto aa
	}
	H = bf
ab:
	an = H & 1073741808
	bg = N + x
	bh = l + t<<1
	bi = int32(uint32(H) >> 4)
	if bi == 0 {
		goto ac
	}
	bj = bi
	e = bh
	T = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = T + bg
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(c5|(c6|(c7|(c8|(c9|(da|(db|(dc|(dd|(de|(df|(dg|(dh|(di|(dj|dk)))))))))))))))) == 0 {
		goto ae
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(dt)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(dB)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(dC)
	bl = bj - 1
	if bl != 0 {
		bj = bl
		e = e + 32
		T = T + 16
		goto ad
	}
	bm = an
	goto o
aa:
	H = be
	goto ab
ac:
	bm = 0
	goto o
ae:
	bk = L + 8
	ao = 0
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if ap < ao {
		j = ap
		k = ao
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ap)
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if aq < 0 {
		goto af
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(aq)
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if ar < 0 {
		goto ag
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ar)
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if as < 0 {
		goto ah
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(as)
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if at < 0 {
		goto ai
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(at)
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if au < 0 {
		goto aj
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(au)
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	if av < 0 {
		goto ak
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(av)
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	if aw < 0 {
		goto al
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(aw)
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if ax < 0 {
		goto am
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ax)
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	if ay < 0 {
		goto an
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ay)
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if az < 0 {
		goto ao
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(az)
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if aA < 0 {
		goto ap
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(aA)
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+12)))
	if aB < 0 {
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(aB)
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+13)))
	if aC < 0 {
		goto ar
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(aC)
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+14)))
	if aD < 0 {
		goto as
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aD)
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if aE < 0 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(aE)
	j = 0
	k = ao
a:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = k
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(j)
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	aL = dl + T
	bq = dm
	goto m
af:
	j = aq
	k = 1
	goto a
ag:
	j = ar
	k = 2
	goto a
ah:
	j = as
	k = 3
	goto a
ai:
	j = at
	k = 4
	goto a
aj:
	j = au
	k = 5
	goto a
ak:
	j = av
	k = 6
	goto a
al:
	j = aw
	k = 7
	goto a
am:
	j = ax
	k = 8
	goto a
an:
	j = ay
	k = 9
	goto a
ao:
	j = az
	k = 10
	goto a
ap:
	j = aA
	k = 11
	goto a
aq:
	j = aB
	k = 12
	goto a
ar:
	j = aC
	k = 13
	goto a
as:
	j = aD
	k = 14
	goto a
at:
	j = aE
	k = 15
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	cO = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cO
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cO
	m.StepsLeft = b - 1
	Fn197(m, 8389257, g+16, aF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if base.B2i32(uint32(t) <= uint32(f))|base.B2i32(uint32(f) < uint32(f)) != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	cM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | cM
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | cM
	m.StepsLeft = b - 1
	Fn197(m, 8389105, g+16, aF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aG = bh + an<<1
	aH = an + bg
	aI = bm
	bo = bn
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if aJ < 0 {
		aL = aI
		bq = aJ
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aJ)
	aK = 1
	bp = bo - aK
	if bp != 0 {
		aG = aG + 2
		aH = aH + aK
		aI = aI + aK
		bo = bp
		goto av
	}
	goto Z
j:
	q = o
	r = p
	goto b
X:
	aN = B & 255
	if uint32(aN) <= 239 {
		goto aw
	}
	bB = o + 1
	if bB == f {
		goto j
	}
	aR = p + x
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aR+3))))
	bD = 2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[64]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[65]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aR+bD))))
	if bC&192<<(uint(bD)%32)|(dH&dI|int32(uint32(bF)>>6)) != 514 {
		goto j
	}
	bG = 1
	bH = 63
	bI = bF & bH << 6
	dJ = bI | bC&bH | 56320
	*(*uint16)(unsafe.Add(a, uint32(l+bB<<(uint(bG)%32)))) = uint16(dJ)
	dK = int32(uint32(bE<<12&258048|aN<<18&1835008|bI)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l+o<<(uint(bG)%32)))) = uint16(dK)
	V = p + 4
	W = o + 2
	if W == f {
		aW = V
		goto h
	}
	if uint32(i) < uint32(p+8) {
		D = W
		I = V
		goto d
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(V+x))))
	if aS < 0 {
		o = W
		p = V
		B = aS
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l+W<<1))) = uint16(aS)
	aU = o + 3
	z = p + 5
	goto n
aw:
	bs = 1
	y = p
	C = o + bs
	aO = B
	aP = l + o<<(uint(bs)%32)
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aO&255)+uint32(_consts[64]))))
	aQ = y + x
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[65]))))
	bu = 2
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+bu))))
	if dE&dF|int32(uint32(bv)>>6) != bu {
		goto ay
	}
	bw = 63
	dG = bv&bw | (bt&bw<<6 | aO<<12)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(dG)
	if C == f {
		goto az
	}
	if uint32(i) < uint32(y+7) {
		goto aA
	}
	bx = 3
	by = y + bx
	bz = C + 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+bx))))
	U = base.I32_extend8_s(bA)
	if bA&240 == 224 {
		y = by
		C = bz
		aO = U
		aP = aP + 2
		goto ax
	}
	if U < 0 {
		o = C
		p = by
		B = U
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l+C<<1))) = uint16(U)
	aU = bz
	z = y + 4
	goto n
az:
	aW = y + 3
	goto h
aA:
	D = C
	I = y + 3
	goto d
ay:
	q = C - 1
	r = y
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	cR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cR
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cR
	m.StepsLeft = b - 1
	Fn197(m, 8389257, h+16, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if base.B2i32(uint32(z) <= uint32(i))|base.B2i32(uint32(i) < uint32(i)) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	cP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(h+12) | cP
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(h+8) | cP
	m.StepsLeft = b - 1
	Fn197(m, 8389105, h+16, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 30 <= uint32((E+62)&255) {
		goto aC
	}
	bQ = u + 2
	if uint32(i) < uint32(bQ) {
		q = v
		r = u
		goto b
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aa)+1)))
	if -65 < bR {
		q = v
		r = u
		goto b
	}
	dQ = bR&63 | E&31<<6
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(dQ)
	O = bQ
	goto U
aC:
	if 4294967280 <= uint32(E) {
		q = v
		r = u
		goto b
	}
	bL = u + 3
	if uint32(i) < uint32(bL) {
		q = v
		r = u
		goto b
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(E&255)+uint32(_consts[64]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[65]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if dN&dO|int32(uint32(bN)>>6) != 2 {
		q = v
		r = u
		goto b
	}
	bO = 1
	bP = 63
	dP = bN&bP | (bM&bP<<6 | E<<12)
	*(*uint16)(unsafe.Add(a, uint32(l+v<<(uint(bO)%32)))) = uint16(dP)
	q = v + bO
	r = bL
	goto b
F:
	dU = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = int32(uint32(bW) >> 1)
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+8)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+9)))
	m.StepsLeft = b - 1
	Fn535(m, F, 25335236, dV, dW, dX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	P = -1
	goto L
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = n
	cG = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, cG, 8403555, d+176, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = cG
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d+160, 1)
	a = m.M
	b = m.StepsLeft
	goto c
N:
	b1 = 255
	if uint32((base.I32_clz((s^-1)&b1)-29)&b1) <= 252 {
		goto aE
	}
	w = base.I32_clz(s<<24 ^ -1)
	b3 = n + w
	if uint32(ae) < uint32(b3) {
		goto aF
	}
	ca = -32
	ai = int32(*(*int8)(unsafe.Add(a, uint32(n+(ad+1)))))
	if base.B2i32(s == ca)&base.B2i32(ai&ca != -96)|base.B2i32(s == -19)&base.B2i32(-97 < ai)|(base.B2i32(s == -16)&base.B2i32(ai < -112)|base.B2i32(s == -12)&base.B2i32(-113 < ai)) != 0 {
		goto aD
	}
	if uint32(s) <= 4294967231 {
		goto e
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(G+1))))
	if -64 <= d2 {
		goto p
	}
	if w == 2 {
		goto e
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(G+2))))
	if -65 < d3 {
		goto p
	}
	if w == 3 {
		goto e
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(G+3))))
	if d4 < -64 {
		goto aG
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = n
	cb = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, cb, 8403555, d+240, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = cb
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d+224, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	b2 = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, b2, 8403555, d+16, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aF:
	if uint32(ae) < uint32(n+2) {
		goto aH
	}
	b4 = -32
	ah = int32(*(*int8)(unsafe.Add(a, uint32(G+1))))
	if base.B2i32(s == b4)&base.B2i32(ah&b4 != -96)|base.B2i32(s == -19)&base.B2i32(-97 < ah) != 0 {
		goto q
	}
	b5 = base.B2i32(ah < -112)
	if b5&base.B2i32(s == -16) != 0 {
		goto q
	}
	if b5|base.B2i32(s != -12) != 0 {
		goto aI
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	b6 = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, b6, 8403555, d+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b6
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d+32, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aH:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 131, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aI:
	if -64 <= ah {
		goto aJ
	}
	if w == 3 {
		goto aK
	}
	if uint32(ae) < uint32(n+3) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	b9 = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, b9, 8403555, d+112, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = b9
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d+96, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = n
	b7 = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, b7, 8403555, d+144, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = b7
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d+128, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
	b8 = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, b8, 8403555, d+80, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b8
	m.StepsLeft = b - 1
	Fn11038(m, l1, 49, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aL:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 131, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	cC = cA
	cD = cB
	cE = b3 - 1
	goto O
e:
	cc = -1
	cd = s & 255 & int32(int64(cc<<(uint(7-w)%32))^int64(cc))
	aX = w - 1
	ce = aX & 3
	if ce != 0 {
		goto aM
	}
	a1 = cd
	cm = G
	cn = af
	co = aX
	cp = ag
aN:
	cq = 2
	d6 = *(*int32)(unsafe.Add(a, uint32(w<<(uint(cq)%32))+uint32(_consts[66])))
	if 3 <= uint32(w-cq) {
		goto aO
	}
	a3 = a1
	a4 = cn
	a5 = cp
aP:
	if base.B2i32(a4&67108832 == 864)|base.B2i32(uint32(a3) < uint32(d6)) == 0 {
		goto aQ
	}
	cy = -1
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = cy
	cz = d + 245
	m.StepsLeft = b - 1
	Fn11121(m, cz, 8401618, d+208, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = cz
	m.StepsLeft = b - 1
	Fn11038(m, l1, 48, d+192, 1)
	a = m.M
	b = m.StepsLeft
	goto c
aG:
	if w == 1 {
		cA = af
		cB = ag
		goto r
	}
	goto e
aM:
	aY = cd
	cf = G
	cg = aX
	ch = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = aY << 6
	aZ = 1
	a0 = cf + aZ
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cj = ci | d5&63
	ck = cg - aZ
	cl = ch - aZ
	if cl != 0 {
		aY = cj
		cf = a0
		cg = ck
		ch = cl
		goto aS
	}
	a1 = cj
	cm = a0
	cn = aY
	co = ck
	cp = ci
	goto aN
aO:
	cr = a1
	K = cm + 4
	cs = co
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	aj = 63
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(K-3))))
	a2 = 6
	ct = d7&aj | (d8&aj|(cr<<12|d9&aj<<(uint(a2)%32)))<<(uint(a2)%32)
	cu = ct << (uint(a2) % 32)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cv = cu | ea&aj
	cw = 4
	cx = cs - cw
	if cx != 0 {
		cr = cv
		K = K + cw
		cs = cx
		goto aT
	}
	a3 = cv
	a4 = ct
	a5 = cu
	goto aP
aQ:
	if uint32(a5) < 1114112 {
		cA = a4
		cB = a5
		goto r
	}
	cy = a3
	goto aR
y:
	cK = 0
	if cK <= ak {
		goto aU
	}
	a6 = cK
aV:
	if a6 != 0 {
		goto aW
	}
	cL = l
aX:
	a7 = cL
	goto z
aU:
	m.StepsLeft = b - 1
	ed = Fn1064(m, l, ak<<1)
	a = m.M
	b = m.StepsLeft
	a6 = ed
	goto aV
aW:
	cL = a6
	goto aX
}
func Fn6536(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cP, b, cQ, Z, cR, az, H, aA, aa, cS, aB, aC, cT, cU, i, A int32
	var I, ab, aD, aE, ac, cV, B, aF, aG, ad, cW, J, aH, cX, aI, cY int32
	var ae, aJ, cZ, aK, aL, aM, af, c0, aN, c1, aO, aP, aQ, aR, r, c2 int32
	var c3, c4, aS, aT, aU, c5, ag, h, c6, aV, c7, s, c8, c9, da, db int32
	var ah, aW, aX, ai, dc, dd, de, df, aY, aZ, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, d, dr, ds, dt, du, dv, dw, dx, dy, a0, dz int32
	var a1, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, j, aj, dM int32
	var a2, dN, a3, dO, dP, dQ, dR, a4, a5, ak, dS, dT, dU, dV, a6, a7 int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, a8, d6, a9, d7, ba, d8 int32
	var d9, ea, eb, bb, bc, al, ec, ed, ee, ef, bd, be, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bf, eq, bg, er, es, et, eu, am, bh, an int32
	var ev, ew, ex, bi, ey, bj, ez, bk, eA, eB, eC, K, eD, bl, eE, L int32
	var eF, C, ao, bm, bn, bo, bp, ap, bq, br, bs, eG, bt, g, eH, bu int32
	var t, eI, eJ, eK, eL, bv, eM, bw, eN, eO, eP, eQ, eR, eS, bx, by int32
	var bz, bA, D, eT, eU, eV, eW, eX, N, aq, eY, eZ, bB, bC, e0, bD int32
	var bE, u, e1, e2, bF, e3, e4, bG, e5, e6, e7, bH, e8, bI, e9, fa int32
	var bJ, bK, bL, bM, fb, O, ar, fc, fd, bN, bO, fe, bP, ff, bQ, v int32
	var fg, fh, fi, fj, bR, fk, fl, fm, fn, fo, fp, bS, bT, bU, bV, bW int32
	var fq, fr, P, as, fs, ft, bX, bY, fu, bZ, fv, fw, fx, b0, w, fy int32
	var fz, fA, fB, b1, fC, fD, fE, fF, fG, fH, b2, b3, b4, b5, b6, fI int32
	var fJ, Q, at, fK, fL, b7, b8, fM, b9, fN, fO, fP, fQ, ca, x, fR int32
	var fS, fT, fU, cb, fV, fW, fX, fY, fZ, f0, cc, cd, ce, cf, R, f1 int32
	var f2, f3, f4, S, f5, e, f6, f7, f8, f9, ga, gb, gc, gd, cg, ge int32
	var ch, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, k, E, gs int32
	var ci, y, gt, gu, gv, gw, cj, gx, gy, gz, gA, gB, gC, ck, cl, cm int32
	var cn, co, gD, gE, T, gF, gG, cp, cq, gH, cr, gI, cs, z, gJ, gK int32
	var gL, gM, ct, gN, gO, gP, gQ, gR, gS, cu, cv, cw, cx, cy, gT, gU int32
	var U, cz, cA, gV, gW, gX, gY, F, gZ, cB, cC, g0, cD, g1, g2, g3 int32
	var V, f, g4, cE, cF, cG, au, g5, g6, av, g7, g8, g9, ha, W, hb int32
	var hc, hd, he, X, hf, hg, hh, hi, Y, hj, hk, hl, hm, aw, hn, o int32
	var cH, cI, cJ, ho, hp int32
	var hq, cK, ax, hr, l, p, hs, ht, cL, cM, hu, G, cN, cO, ay, hv int64
	var n, q int64
	_, _, _, _, _, _ = eH, ff, fx, fQ, gs, gI
	cP = m.G0
	b = cP - 288
	m.G0 = b
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cQ
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	if H == 0 {
		goto t
	}
	aA = H << 2
	aa = az
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cS != Z {
		goto I
	}
	m.StepsLeft = c - 1
	cT = Fn5977(m, l0, 8389324, 2, 0)
	a = m.M
	c = m.StepsLeft
	aw = cT
u:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if hn != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+1168))
	if 2 <= uint32(cH) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o)+1168)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(o)+1164))
	cJ = o + 1176
	if cI == cJ {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, cI)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+1172)) = 8
	*(*int32)(unsafe.Add(a, uint32(o)+1164)) = cJ
o:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	m.G0 = b + 288
	m.StepsLeft = c
	return aw
t:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if cU == H {
		goto K
	}
	aS = Z
	aT = az
	aU = H
L:
	*(*int32)(unsafe.Add(a, uint32(aT+aU<<2))) = aS
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = c5 + 1
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(ag)
	h = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = -523986010112
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aV = b + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 236
	s = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[9])))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+1212))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	db = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 216
	ah = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = db
	aW = b + 224
	aX = b + 8
	ai = b + 256
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aY = *(*int32)(unsafe.Add(a, uint32(df)+20))
	if aY != 0 {
		goto M
	}
N:
	m.StepsLeft = c - 1
	dg = Fn6978(m, l0, l1, aX, aW, ai)
	a = m.M
	c = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	di = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	if dg == 0 {
		Y = ag
		goto e
	}
O:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if cK&-4294967296 == -489626271744 {
		goto P
	}
	dq = m.G0
	d = dq - 16
	m.G0 = d
	ax = *(*int64)(unsafe.Add(a, uint32(ai)))
	if ax&-4294967296 == -498216206336 {
		goto Q
	}
	l = ax
R:
	p = l & -4294967296
	if p != -541165879296 {
		goto S
	}
	m.StepsLeft = c - 1
	dv = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	c = m.StepsLeft
	j = dv
b:
	m.G0 = d + 16
	aj = j
T:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	if aj == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -523986010112
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a2 = b + 216
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[9])))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+1088))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hs | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dR
	a4 = b + 192
	a5 = b + 8
	ak = b + 224
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	if a6 != 0 {
		goto V
	}
W:
	m.StepsLeft = c - 1
	dW = Fn6978(m, l0, l1, a5, a4, ak)
	a = m.M
	c = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	if dW == 0 {
		X = a3
		goto f
	}
X:
	m.StepsLeft = c - 1
	a8 = Fn6046(m, l0, ak)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a8
	if a8 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = -523986010112
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a9 = b + 184
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[9])))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+552))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ht | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eb
	bb = b + 160
	bc = b + 8
	al = b + 192
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bd = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	if bd != 0 {
		goto Z
	}
aa:
	m.StepsLeft = c - 1
	eg = Fn6978(m, l0, l1, bc, bb, al)
	a = m.M
	c = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	if eg == 0 {
		W = ba
		goto g
	}
ab:
	m.StepsLeft = c - 1
	bf = Fn6046(m, l0, al)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	if bf == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -523986010112
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = b + 152
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	am = *(*int32)(unsafe.Add(a, uint32(eu)))
	bh = base.B2i32(25511696 <= uint32(am)) & base.B2i32(uint32(am) < 25512032) & base.B2i32(am == 25511744)
	if bh != 0 {
		goto ad
	}
	bk = bg
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[9])))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+1016))
	K = b + 128
	m.StepsLeft = c - 1
	eD = Fn2284(m, l0, l1, l1, eC, K)
	a = m.M
	c = m.StepsLeft
	if eD == 0 {
		goto af
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if cL&-4294967296 == -541165879296 {
		goto ag
	}
	bl = 0
	eE = m.G0
	L = eE - 16
	m.G0 = L
	cM = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18446743528248705024 <= uint64(cM) {
		goto ah
	}
	G = cM
ai:
	C = base.I32_wrap_i64(int64(uint64(G)>>52)) & 2047
	if base.B2i32(uint32(C) < 1023)|base.B2i32(1106 < uint32(C)) != 0 {
		goto aj
	}
	ao = (C - 1023) & 65535
	bm = 52
	if 1076 <= uint32(C) {
		goto ak
	}
	cN = int64(uint64(G) >> (uint(base.I64_extend_i32_u(bm-ao)) % 64))
al:
	bn = base.I32_wrap_i64(cN)
	bo = 1
	bp = bo << (uint(ao) % 32)
	if uint32(C) < 1055 {
		goto am
	}
	ap = bn
an:
	if G < 0 {
		goto ao
	}
	bq = ap
ap:
	br = bq
aq:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = br
	bs = 1
ar:
	m.G0 = L + 16
	if bs == 0 {
		au = bl
		goto p
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25954168
	eG = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(eG)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 | bt
	g = 0
	eH = 8628209
	bu = b + 4
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eI == bt {
		goto at
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(eQ-t) <= 4 {
		goto au
	}
	bx = t
av:
	by = bx + 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	if uint32(t) <= uint32(by) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aB = 4
	aC = aA - aB
	if aC != 0 {
		aA = aC
		aa = aa + aB
		goto H
	}
	goto t
K:
	i = l0 + 1160
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A == l0+1176 {
		B = 16
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I == 0 {
		goto ax
	}
	if 268435455 < uint32(I) {
		goto ay
	}
	ab = 1
	aD = 3
	aE = I << (uint(aD) % 32)
	B = I<<(uint(ab)%32) | base.B2i32(uint32(aD) < uint32(ab<<(uint(0-base.I32_clz(aE-ab))%32)-aE))
v:
	if l0+1176 == A {
		goto az
	}
	aL = B << 2
	m.StepsLeft = c - 1
	aM = Fn1064(m, A, aL)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		aP = aM
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af&1 == 0 {
		goto aA
	}
	aN = af & -2
	c1 = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	m.StepsLeft = c - 1
	aO = Fn5610(m, c1, 2, aL, A, aN)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		aP = aO
		goto w
	}
	r = 0
d:
	if r == 0 {
		goto aB
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	aS = c3
	aT = c4
	aU = c2
	goto L
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac&1 != 0 {
		goto aC
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+74)) = uint8(cV)
	r = 0
	goto d
ax:
	B = 1
	goto v
aC:
	m.StepsLeft = c - 1
	Fn6732(m, ac&-2)
	a = m.M
	c = m.StepsLeft
	r = 0
	goto d
x:
	r = aR
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aQ
	aR = 1
	goto x
az:
	aF = B << 2
	m.StepsLeft = c - 1
	aG = Fn1061(m, aF)
	a = m.M
	c = m.StepsLeft
	if aG == 0 {
		goto aD
	}
	ae = aG
	aJ = A
aE:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = cZ << 2
	if aK != 0 {
		goto aF
	}
aG:
	aQ = ae
	goto y
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad&1 == 0 {
		goto aH
	}
	J = 0
	aH = ad & -2
	cX = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	m.StepsLeft = c - 1
	aI = Fn5610(m, cX, J, aF, J, aH)
	a = m.M
	c = m.StepsLeft
	if aI == J {
		aR = J
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = aI
	aJ = cY
	goto aE
aH:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+73)) = uint8(cW)
	r = 0
	goto d
aF:
	base.MemoryCopy(m, ae, aJ, aK)
	goto aG
w:
	aQ = aP
	goto y
aA:
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+73)) = uint8(c0)
	r = 0
	goto d
aB:
	aw = 0
	goto u
e:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	aw = Y
	goto u
aI:
	m.StepsLeft = c - 1
	dl = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aX, aW, ai)
	a = m.M
	c = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if dl != 0 {
		goto O
	}
	Y = 0
	goto e
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if aZ != 0 {
		goto aI
	}
	goto N
P:
	aj = base.I32_wrap_i64(cK)
	goto T
aJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9])))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+1300))
	j = dL
	goto b
aK:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	j = 0
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dr
	m.StepsLeft = c - 1
	ds = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		goto aK
	}
	hr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	l = hr
	goto R
aL:
	if uint64(l) <= 18446743528248705023 {
		goto aM
	}
	if p <= -493921239041 {
		goto aN
	}
	if p != -493921239040 {
		goto aO
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dA
	m.StepsLeft = c - 1
	dB = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	j = dB
	goto b
S:
	if p != -489626271744 {
		goto aL
	}
	j = base.I32_wrap_i64(l)
	goto b
aM:
	m.StepsLeft = c - 1
	dw = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	c = m.StepsLeft
	j = dw
	goto b
z:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[9])))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+2112))
	j = dG
	goto b
aN:
	if p == -532575944704 {
		goto aJ
	}
	if p != -515396075520 {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[9])))
	if base.I32_wrap_i64(l) != 0 {
		goto aP
	}
	a0 = 544
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(dy+a0)))
	j = dz
	goto b
aP:
	a0 = 1876
	goto aQ
aO:
	if p != -485331304448 {
		goto z
	}
	a1 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, a1)
	a = m.M
	c = m.StepsLeft
	j = a1
	goto b
U:
	Y = 0
	goto e
f:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	Y = X
	goto e
aR:
	m.StepsLeft = c - 1
	d1 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a5, a4, ak)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d1 != 0 {
		goto X
	}
	X = 0
	goto f
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 0 {
		goto aR
	}
	goto W
Y:
	X = 0
	goto f
g:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	he = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	X = W
	goto f
aS:
	m.StepsLeft = c - 1
	el = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, bc, bb, al)
	a = m.M
	c = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(b)+152))
	en = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	if el != 0 {
		goto ab
	}
	W = 0
	goto g
Z:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if be != 0 {
		goto aS
	}
	goto aa
ac:
	W = 0
	goto g
q:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	W = av
	goto g
ad:
	an = 0
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[9])))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+500))
	bi = b + 160
	m.StepsLeft = c - 1
	ey = Fn2284(m, l0, l1, l1, ex, bi)
	a = m.M
	c = m.StepsLeft
	if ey == an {
		av = an
		goto q
	}
	m.StepsLeft = c - 1
	bj = Fn6046(m, l0, bi)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	if bj == 0 {
		av = an
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = ez
	goto ae
p:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	av = au
	goto q
af:
	au = 0
	goto p
ag:
	*(*uint32)(unsafe.Add(a, uint32(b)+116)) = uint32(cL)
	goto as
ah:
	m.StepsLeft = c - 1
	eF = Fn1672(m, l0, K, L+8)
	a = m.M
	c = m.StepsLeft
	if eF == 0 {
		bs = bl
		goto ar
	}
	hu = *(*int64)(unsafe.Add(a, uint32(L)+8))
	G = hu
	goto ai
aj:
	br = 0
	goto aq
ak:
	cN = G << (uint(base.I64_extend_i32_u(ao-bm)) % 64)
	goto al
am:
	ap = int32(int64(bn&(bp-bo)) + int64(bp))
	goto an
ao:
	bq = 0 - ap
	goto ap
a:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch g4 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aT:
	au = f
	goto p
h:
	if N == 0 {
		f = g
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if eY&16 != 0 {
		bC = aq
		goto A
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	bB = Fn5955(m, aq, eZ)
	a = m.M
	c = m.StepsLeft
	if bB != 0 {
		bC = bB
		goto A
	}
	bD = 0
aW:
	if bD == 0 {
		f = g
		goto a
	}
	bE = b + 4
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e1 == 1 {
		goto aX
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == e8 {
		goto aY
	}
	bJ = u
aZ:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	if uint32(u) <= uint32(bK) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(eJ) < uint32(t+5) {
		goto a1
	}
	bv = t
a2:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = bv + eM
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(bw)+4)) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(bw))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eP + 5
	N = 1
	goto h
a1:
	m.StepsLeft = c - 1
	eK = Fn1105(m, bu, 5)
	a = m.M
	c = m.StepsLeft
	if eK != 0 {
		eL = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bv = eL
		goto a2
	}
	N = 0
	goto h
au:
	m.StepsLeft = c - 1
	eR = Fn1106(m, bu, 5)
	a = m.M
	c = m.StepsLeft
	if eR != 0 {
		eS = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bx = eS
		goto av
	}
	N = 0
	goto h
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bz != 0 {
		goto a3
	}
	bA = 2
a4:
	D = t<<1 + bA
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(eW)
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(eX)
	N = 1
	goto h
a3:
	bA = bz
	goto a4
A:
	m.StepsLeft = c - 1
	e0 = Fn1104(m, b, bC)
	a = m.M
	c = m.StepsLeft
	bD = e0
	goto aW
i:
	if O == 0 {
		f = g
		goto a
	}
	if bh != 0 {
		goto a5
	}
a6:
	as = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fs&16 != 0 {
		bY = as
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	bX = Fn5955(m, as, ft)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		bY = bX
		goto B
	}
	bZ = 0
a7:
	if bZ == 0 {
		f = g
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw != 0 {
		goto a8
	}
a9:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fN != 0 {
		goto ba
	}
bb:
	gI = 8622713
	cs = b + 4
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gJ == 1 {
		goto bc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(gQ-z) <= 1 {
		goto bd
	}
	cu = z
be:
	cv = cu + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	if uint32(z) <= uint32(cv) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e2) < uint32(u+1) {
		goto bg
	}
	bG = u
bh:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = 40
	*(*uint8)(unsafe.Add(a, uint32(bG+e5))) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e7 + bH
	O = bH
	goto i
bg:
	bF = 0
	m.StepsLeft = c - 1
	e3 = Fn1105(m, bE, 1)
	a = m.M
	c = m.StepsLeft
	if e3 == bF {
		O = bF
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = e4
	goto bh
aY:
	bI = 0
	m.StepsLeft = c - 1
	e9 = Fn1106(m, bE, 1)
	a = m.M
	c = m.StepsLeft
	if e9 == bI {
		O = bI
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bJ = fa
	goto aZ
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bL != 0 {
		goto bi
	}
	bM = 2
bj:
	fb = 40
	*(*uint16)(unsafe.Add(a, uint32(u<<1+bM))) = uint16(fb)
	O = 1
	goto i
bi:
	bM = bL
	goto bj
a5:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fc&16 != 0 {
		bO = ar
		goto C
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	bN = Fn5955(m, ar, fd)
	a = m.M
	c = m.StepsLeft
	if bN != 0 {
		bO = bN
		goto C
	}
	bP = 0
bk:
	if bP == 0 {
		f = g
		goto a
	}
	ff = 8629139
	bQ = b + 4
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fg == 1 {
		goto bl
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fn-v) <= 1 {
		goto bm
	}
	bS = v
bn:
	bT = bS + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	if uint32(v) <= uint32(bT) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = c - 1
	fe = Fn1104(m, b, bO)
	a = m.M
	c = m.StepsLeft
	bP = fe
	goto bk
j:
	if P == 0 {
		f = g
		goto a
	}
	goto a6
bl:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fh) < uint32(v+2) {
		goto bp
	}
	bR = v
bq:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(bR+fk))) = uint16(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fm + 2
	P = 1
	goto j
bp:
	m.StepsLeft = c - 1
	fi = Fn1105(m, bQ, 2)
	a = m.M
	c = m.StepsLeft
	if fi != 0 {
		fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bR = fj
		goto bq
	}
	P = 0
	goto j
bm:
	m.StepsLeft = c - 1
	fo = Fn1106(m, bQ, 2)
	a = m.M
	c = m.StepsLeft
	if fo != 0 {
		fp = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bS = fp
		goto bn
	}
	P = 0
	goto j
bo:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bU != 0 {
		goto br
	}
	bV = 2
bs:
	bW = v<<1 + bV
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(fq)
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(bW)+2)) = uint16(fr)
	P = 1
	goto j
br:
	bV = bU
	goto bs
B:
	m.StepsLeft = c - 1
	fu = Fn1104(m, b, bY)
	a = m.M
	c = m.StepsLeft
	bZ = fu
	goto a7
a8:
	fx = 8629139
	b0 = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fy == 1 {
		goto bt
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fF-w) <= 1 {
		goto bu
	}
	b2 = w
bv:
	b3 = b2 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if uint32(w) <= uint32(b3) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if Q == 0 {
		f = g
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fK&16 != 0 {
		b8 = at
		goto D
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	b7 = Fn5955(m, at, fL)
	a = m.M
	c = m.StepsLeft
	if b7 != 0 {
		b8 = b7
		goto D
	}
	b9 = 0
bx:
	if b9 == 0 {
		f = g
		goto a
	}
	goto a9
bt:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fz) < uint32(w+2) {
		goto by
	}
	b1 = w
bz:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fD = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(b1+fC))) = uint16(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE + 2
	Q = 1
	goto k
by:
	m.StepsLeft = c - 1
	fA = Fn1105(m, b0, 2)
	a = m.M
	c = m.StepsLeft
	if fA != 0 {
		fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b1 = fB
		goto bz
	}
	Q = 0
	goto k
bu:
	m.StepsLeft = c - 1
	fG = Fn1106(m, b0, 2)
	a = m.M
	c = m.StepsLeft
	if fG != 0 {
		fH = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b2 = fH
		goto bv
	}
	Q = 0
	goto k
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b4 != 0 {
		goto bA
	}
	b5 = 2
bB:
	b6 = w<<1 + b5
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(b6)+2)) = uint16(fJ)
	Q = 1
	goto k
bA:
	b5 = b4
	goto bB
D:
	m.StepsLeft = c - 1
	fM = Fn1104(m, b, b8)
	a = m.M
	c = m.StepsLeft
	b9 = fM
	goto bx
ba:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if fP == 0 {
		goto bC
	}
bD:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if cO&-4294967296 == -489626271744 {
		goto bE
	}
	f5 = m.G0
	e = f5 - 16
	m.G0 = e
	ay = *(*int64)(unsafe.Add(a, uint32(K)))
	if ay&-4294967296 == -498216206336 {
		goto bF
	}
	n = ay
bG:
	q = n & -4294967296
	if q != -541165879296 {
		goto bH
	}
	m.StepsLeft = c - 1
	ga = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	c = m.StepsLeft
	k = ga
c:
	m.G0 = e + 16
	E = k
bI:
	if E == 0 {
		f = g
		goto a
	}
	gs = 8629139
	ci = b + 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gt == 1 {
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(gA-y) <= 1 {
		goto bK
	}
	ck = y
bL:
	cl = ck + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cl
	if uint32(y) <= uint32(cl) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	fQ = 8628026
	ca = b + 4
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fR == 1 {
		goto bN
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fY-x) <= 3 {
		goto bO
	}
	cc = x
bP:
	cd = cc + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	if uint32(x) <= uint32(cd) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if S == 0 {
		f = g
		goto a
	}
	goto bD
bN:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fS) < uint32(x+4) {
		goto bR
	}
	cb = x
bS:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fW = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(cb+fV))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fX + 4
	S = 1
	goto l
bR:
	m.StepsLeft = c - 1
	fT = Fn1105(m, ca, 4)
	a = m.M
	c = m.StepsLeft
	if fT != 0 {
		fU = *(*int32)(unsafe.Add(a, uint32(b)+16))
		cb = fU
		goto bS
	}
	S = 0
	goto l
bO:
	m.StepsLeft = c - 1
	fZ = Fn1106(m, ca, 4)
	a = m.M
	c = m.StepsLeft
	if fZ != 0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		cc = f0
		goto bP
	}
	S = 0
	goto l
bQ:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ce != 0 {
		goto bT
	}
	cf = 2
bU:
	R = x<<1 + cf
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(f1)
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(f3)
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(f4)
	S = 1
	goto l
bT:
	cf = ce
	goto bU
bE:
	E = base.I32_wrap_i64(cO)
	goto bI
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[9])))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+1300))
	k = gr
	goto c
bW:
	gm = *(*int32)(unsafe.Add(a, uint32(e)))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	k = 0
	goto c
bF:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f6
	m.StepsLeft = c - 1
	f7 = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if f7 == 0 {
		goto bW
	}
	hv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	n = hv
	goto bG
bX:
	if uint64(n) <= 18446743528248705023 {
		goto bY
	}
	if q <= -493921239041 {
		goto bZ
	}
	if q != -493921239040 {
		goto b0
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = gf
	m.StepsLeft = c - 1
	gg = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	gh = *(*int32)(unsafe.Add(a, uint32(e)))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	k = gg
	goto c
bH:
	if q != -489626271744 {
		goto bX
	}
	k = base.I32_wrap_i64(n)
	goto c
bY:
	m.StepsLeft = c - 1
	gb = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	c = m.StepsLeft
	k = gb
	goto c
E:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[9])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+2112))
	k = gl
	goto c
bZ:
	if q == -532575944704 {
		goto bV
	}
	if q != -515396075520 {
		goto E
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[9])))
	if base.I32_wrap_i64(n) != 0 {
		goto b1
	}
	cg = 544
b2:
	ge = *(*int32)(unsafe.Add(a, uint32(gd+cg)))
	k = ge
	goto c
b1:
	cg = 1876
	goto b2
b0:
	if q != -485331304448 {
		goto E
	}
	ch = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, ch)
	a = m.M
	c = m.StepsLeft
	k = ch
	goto c
m:
	if T == 0 {
		f = g
		goto a
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if gF&16 != 0 {
		cq = E
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	cp = Fn5955(m, E, gG)
	a = m.M
	c = m.StepsLeft
	if cp != 0 {
		cq = cp
		goto F
	}
	cr = 0
b3:
	if cr == 0 {
		f = g
		goto a
	}
	goto bb
bJ:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(gu) < uint32(y+2) {
		goto b4
	}
	cj = y
b5:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gy = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(cj+gx))) = uint16(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gz + 2
	T = 1
	goto m
b4:
	m.StepsLeft = c - 1
	gv = Fn1105(m, ci, 2)
	a = m.M
	c = m.StepsLeft
	if gv != 0 {
		gw = *(*int32)(unsafe.Add(a, uint32(b)+16))
		cj = gw
		goto b5
	}
	T = 0
	goto m
bK:
	m.StepsLeft = c - 1
	gB = Fn1106(m, ci, 2)
	a = m.M
	c = m.StepsLeft
	if gB != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(b)+16))
		ck = gC
		goto bL
	}
	T = 0
	goto m
bM:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cm != 0 {
		goto b6
	}
	cn = 2
b7:
	co = y<<1 + cn
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(co)+2)) = uint16(gE)
	T = 1
	goto m
b6:
	cn = cm
	goto b7
F:
	m.StepsLeft = c - 1
	gH = Fn1104(m, b, cq)
	a = m.M
	c = m.StepsLeft
	cr = gH
	goto b3
n:
	if U == 0 {
		f = g
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if cz == cA {
		goto b8
	}
	if 1073741823 <= uint32(cz-cA) {
		goto b9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g1 == 1 {
		goto ca
	}
	m.StepsLeft = c - 1
	g3 = Fn5138(m, b, cD, 0)
	a = m.M
	c = m.StepsLeft
	V = g3
s:
	f = V
	goto a
bc:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(gK) < uint32(z+2) {
		goto cb
	}
	ct = z
cc:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gO = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(ct+gN))) = uint16(gO)
	gP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gP + 2
	U = 1
	goto n
cb:
	m.StepsLeft = c - 1
	gL = Fn1105(m, cs, 2)
	a = m.M
	c = m.StepsLeft
	if gL != 0 {
		gM = *(*int32)(unsafe.Add(a, uint32(b)+16))
		ct = gM
		goto cc
	}
	U = 0
	goto n
bd:
	m.StepsLeft = c - 1
	gR = Fn1106(m, cs, 2)
	a = m.M
	c = m.StepsLeft
	if gR != 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(b)+16))
		cu = gS
		goto be
	}
	U = 0
	goto n
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cw != 0 {
		goto cd
	}
	cx = 2
ce:
	cy = z<<1 + cx
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(gT)
	gU = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(cy)+2)) = uint16(gU)
	U = 1
	goto n
cd:
	cx = cw
	goto ce
b8:
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[9])))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+448))
	V = gY
	goto s
b9:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+160))
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = gZ + cB
	cC = 0
	m.StepsLeft = c - 1
	Fn1069(m, F, 129, cC)
	a = m.M
	c = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(F)+160))
	*(*int32)(unsafe.Add(a, uint32(F)+160)) = g0 - cB
	V = cC
	goto s
ca:
	m.StepsLeft = c - 1
	g2 = Fn5137(m, b, cD, 0)
	a = m.M
	c = m.StepsLeft
	V = g2
	goto s
G:
	m.StepsLeft = c - 1
	Fn1062(m, cG)
	a = m.M
	c = m.StepsLeft
	goto r
aV:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cF == b+24 {
		goto r
	}
	cG = cF
	goto G
aU:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cE != b+24 {
		cG = cE
		goto G
	}
	goto r
J:
	*(*int32)(unsafe.Add(a, uint32(o)+1168)) = cH - 1
	goto o
}
func Fn7730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, hP, c, hQ, hR, hS, Y, A, hT, f, B, Z, dj, n, hU, dk int32
	var bl, hV, C, hW, dl, hX, hY, hZ, h0, bm, dm, dn, do, bn, bo, h1 int32
	var h2, h3, dp, h4, h5, h6, dq, bp, dr, h7, bq, h8, d, aa, h9, D int32
	var ia, g, ib, ds, E, dt, du, dv, ic, dw, dx, ab, F, dy, G, ac int32
	var id, br, ie, ig, ih, ii, ij, ik, il, im, in, io, h, dz, o, dA int32
	var ip, iq, dB, bs, bt, bu, dC, ir, is, it, iu, iv, iw, ix, iy, dD int32
	var iz, ad, ae, bv, dE, bw, iA, af, bx, ag, by, iB, ah, dF, iC, dG int32
	var iD, bz, ai, dH, aj, ak, dI, dJ, bA, iE, al, dK, iF, dL, iG, bB int32
	var bC, iH, am, an, dM, dN, dO, iI, dP, bD, bE, H, iJ, dQ, bF, iK int32
	var dR, iL, dS, dT, dU, dV, dW, dX, dY, dZ, bG, I, d0, d1, bH, d2 int32
	var d3, d4, d5, d6, iM, d7, d8, iN, d9, iO, bI, bJ, iP, iQ, iR, ea int32
	var iS, ao, ap, bK, eb, bL, iT, aq, bM, ar, bN, iU, as, ec, iV, ed int32
	var iW, bO, at, ee, au, av, ef, eg, bP, iX, aw, eh, iY, ei, iZ, bQ int32
	var bR, i0, ax, ay, ej, ek, el, i1, em, bS, bT, J, i2, en, bU, i3 int32
	var eo, i4, j, ep, i5, i6, i7, eq, i8, az, aA, bV, er, bW, i9, aB int32
	var bX, aC, bY, ja, aD, es, jb, et, jc, bZ, aE, eu, aF, aG, ev, ew int32
	var b0, jd, aH, ex, je, ey, jf, b1, b2, jg, aI, aJ, ez, eA, eB, jh int32
	var eC, b3, b4, K, ji, eD, b5, jj, eE, eF, eG, eH, eI, b6, L, eJ int32
	var eK, b7, eL, eM, eN, eO, eP, jk, eQ, eR, jl, eS, jm, b8, b9, jn int32
	var jo, jp, p, eT, jq, jr, js, eU, ca, jt, eV, ju, eW, eX, jv, q int32
	var aK, eY, eZ, cb, e0, e1, e2, e3, e4, jw, e5, e6, jx, e7, jy, cc int32
	var cd, jz, jA, jB, r, e8, jC, jD, jE, e9, ce, jF, fa, jG, fb, fc int32
	var fd, cf, fe, N, ff, fg, fh, fi, jH, jI, fj, fk, cg, fl, fm, s int32
	var O, ch, fn, fo, ci, fp, fq, fr, fs, ft, jJ, fu, fv, jK, fw, jL int32
	var cj, ck, jM, jN, jO, fx, jP, aL, aM, cl, fy, cm, jQ, aN, cn, aO int32
	var co, jR, aP, fz, jS, fA, jT, cp, aQ, fB, aR, aS, fC, fD, cq, jU int32
	var aT, fE, jV, fF, jW, cr, cs, jX, aU, aV, fG, fH, fI, jY, fJ, ct int32
	var cu, P, jZ, fK, cv, j0, fL, fM, fN, fO, cw, Q, fP, fQ, cx, fR int32
	var fS, fT, fU, fV, j1, fW, fX, j2, fY, j3, cy, cz, j4, j5, j6, t int32
	var fZ, j7, j8, j9, f0, cA, ka, f1, kb, f2, f3, kc, f4, kd, R, k int32
	var cB, f5, f6, cC, f7, f8, f9, ga, gb, ke, gc, gd, kf, ge, kg, cD int32
	var cE, kh, ki, kj, u, gf, kk, kl, km, gg, cF, kn, gh, ko, gi, gj int32
	var kp, kq, kr, v, gk, ks, kt, ku, gl, cG, kv, gm, kw, gn, gp, S int32
	var aW, gq, gr, gs, cH, T, gt, gu, cI, gv, gw, gx, gy, gz, kx, gA int32
	var gB, ky, gC, kz, cJ, cK, kA, kB, kC, gD, kD, aX, aY, cL, gE, cM int32
	var kE, aZ, cN, a0, cO, kF, a1, gF, kG, gG, kH, cP, a2, gH, a3, a4 int32
	var gI, gJ, cQ, kI, a5, gK, kJ, gL, kK, cR, cS, kL, a6, a7, gM, gN int32
	var gO, kM, gP, cT, cU, U, kN, gQ, gR, cV, kO, gS, kP, kQ, w, a8 int32
	var cW, gT, gU, cX, gV, gW, gX, gY, gZ, kR, g0, g1, kS, g2, kT, cY int32
	var cZ, kU, kV, kW, g3, kX, a9, ba, c0, g4, c1, kY, bb, c2, bc, c3 int32
	var kZ, bd, g5, k0, g6, k1, c4, be, g7, bf, bg, g8, g9, c5, k2, bh int32
	var ha, k3, hb, k4, c6, c7, k5, bi, bj, hc, hd, he, k6, hf, c8, c9 int32
	var V, k7, hg, hh, da, k8, hi, x, hj, hk, hl, db, W, hm, hn, dc int32
	var ho, hp, hq, hr, hs, k9, ht, hu, la, hv, lb, dd, de, lc, ld, le int32
	var y, hw, hx, lf, lg, lh, hy, df, li, hz, lj, hA, hB, lk, hC, ll int32
	var hD, lm, e, ln, lo, hE, dg, lp, lq, hF, lr, bk, ls int32
	var lt, i, z, dh, lu, lv, hG, hH, hI, hJ, hK, lw, lx, hL, hM, hN int64
	var di, ly, lz, lA, lB, hO, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var X, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2 int64
	var l3 int64
	l = 0
	hP = m.G0
	c = hP - 304
	m.G0 = c
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	lt = *(*int64)(unsafe.Add(a, uint32(hQ-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+300)) = uint32(lt)
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = l0 + 12
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 292
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = hR
	m.StepsLeft = b - 1
	hS = Fn10925(m, l0, c+300, 5, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if hS == 0 {
		dg = l
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+300))
	i = *(*int64)(unsafe.Add(a, uint32(Y+32)))
	if i&-4294967296 != -523986010112 {
		goto aj
	}
ak:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+239)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = A
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = dh
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = 6
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+271)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = dh
	*(*uint16)(unsafe.Add(a, uint32(c)+280)) = uint16(A)
	hT = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+275)) = uint16(hT)
al:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25362088
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 | dq
	bp = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h6
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	dr = Y + 16
	hG = *(*int64)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dq
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[9])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h8
	hH = -489626271744
	if hG&-4294967296 == -523986010112 {
		goto am
	}
	hI = hG&4294967295 | hH
an:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = hI
	d = c + 80
	hJ = *(*int64)(unsafe.Add(a, uint32(Y+24)))
	if hJ&-4294967296 != -523986010112 {
		goto ao
	}
	aa = 0
ap:
	h9 = *(*int32)(unsafe.Add(a, uint32(bq)+316))
	if aa == h9 {
		goto aq
	}
	if aa == 0 {
		e = l
		goto a
	}
	dR = 2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dR
	iL = *(*int32)(unsafe.Add(a, uint32(bq)+1304))
	dS = iL
	dT = dR
	hO = base.I64_extend_i32_u(aa) | -489626271744
	dU = bp
ar:
	dV = 4
	dW = dU + dT<<(uint(dV)%32)
	*(*int32)(unsafe.Add(a, uint32(dW-8))) = dS
	*(*int64)(unsafe.Add(a, uint32(dW-16))) = hO
	dX = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if uint32(dX) < uint32(dV) {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8601105
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hF = 0
	lr = m.G0
	bk = lr - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(bk))) = hF
	m.StepsLeft = b - 1
	ls = Fn10873(m, 8584077, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ls
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583775
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+292))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lq
	m.G0 = c + 304
	m.StepsLeft = b
	return dg
au:
	f = c + 236
	B = base.I32_wrap_i64(i)
	Z = 3
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B & Z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = int32(uint32(B)>>5) & Z
	dj = 4
	n = 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32(B)>>(uint(dj)%32)) & n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32(B)>>2) & Z
	hU = base.I32_wrap_i64(int64(uint64(z)>>39)) & n
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(int64(uint64(z)>>37)) & Z
	dk = 15
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_wrap_i64(int64(uint64(z)>>33)) & dk
	bl = 31
	hV = base.I32_wrap_i64(int64(uint64(z)>>28)) & bl
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(hV)
	C = base.I32_wrap_i64(z)
	hW = int32(uint32(C)>>23) & bl
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(hW)
	dl = 127
	hX = int32(uint32(C)>>16)&dl - n
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(hX)
	hY = int32(uint32(C)>>9)&dl - n
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(hY)
	hZ = int32(uint32(C)>>(uint(dj)%32))&bl + n
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(hZ)
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(C&dk<<(uint(n)%32))+uint32(_consts[80]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h0)
	bm = base.I32_wrap_i64(int64(uint64(i) >> 7))
	dm = 65535
	if bm&dm == dm {
		goto av
	}
	bn = 31
	bo = 65
	h1 = bm&bn + bo
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(h1)
	h2 = int32(uint32(bm)>>10)&bn + bo
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(h2)
	h3 = int32(uint32(B)>>12)&bn + bo
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(h3)
aw:
	lu = int64(uint64(i) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(lu)
	lv = int64(uint64(i) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(f)+39)) = uint8(lv)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = base.I32_wrap_i64(int64(uint64(i)>>44)) & 7
	dp = 3
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = base.I32_wrap_i64(int64(uint64(i)>>42)) & dp
	h4 = base.I32_wrap_i64(int64(uint64(i)>>41)) & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(h4)
	h5 = base.I32_wrap_i64(int64(uint64(i)>>39)) & dp
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(h5)
	goto al
aj:
	z = *(*int64)(unsafe.Add(a, uint32(Y+40)))
	if z&-4294967296 != -523986010112 {
		goto au
	}
	goto ak
av:
	dn = c + 272
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(dn)+2)) = uint8(do)
	*(*uint16)(unsafe.Add(a, uint32(dn))) = uint16(do)
	goto aw
am:
	hI = hH
	goto an
a:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25362088
	ln = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	hE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if hE == bp {
		dg = e
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
	dg = e
	goto v
ao:
	aa = base.I32_wrap_i64(hJ)
	goto ap
aq:
	hK = *(*int64)(unsafe.Add(a, uint32(dr)))
	if hK&-4294967296 != -523986010112 {
		goto ax
	}
	D = 0
ay:
	ia = m.G0
	g = ia - 80
	m.G0 = g
	ib = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if ds&64 != 0 {
		goto az
	}
	E = ib
aA:
	dt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ds&1024 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dt
	if E != 0 {
		goto aC
	}
	dv = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = dv
	lx = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = lx
	m.StepsLeft = b - 1
	Fn7590(m, g+52, g+24)
	a = m.M
	b = m.StepsLeft
aE:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	if ic == 0 {
		goto aF
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+60)))
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(dw)
	hL = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = hL
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hL
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dw)
	m.StepsLeft = b - 1
	dx = Fn7591(m, l0, g+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 80
	if dx == 0 {
		e = l
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+300))
	hM = base.I64_extend_i32_u(dx) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hM
	F = 1
	dy = ab + 24
	hN = *(*int64)(unsafe.Add(a, uint32(dy)))
	if uint64(hN) < 18446743571198377984 {
		goto n
	}
	G = base.I32_wrap_i64(hN)
	ac = G & -1048576
	id = *(*int32)(unsafe.Add(a, uint32(ac)))
	if id != 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)+8))))
	if ie == 0 {
		goto n
	}
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(ig)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		goto n
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(br)+16)))
	if ih == 1 {
		goto aG
	}
aH:
	im = *(*int32)(unsafe.Add(a, uint32(br)+4))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	io = *(*int32)(unsafe.Add(a, uint32(in<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, im, G, io)
	a = m.M
	b = m.StepsLeft
n:
	di = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = di
	if uint64(di) < 18446743571198377984 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(di)&-1048576)))
	if h == 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if dz != ab {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(F) < uint32(o) {
		goto aI
	}
	iq = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dB = iq + o
	if uint32(dB) < uint32(F) {
		goto w
	}
	bs = 2
	bt = dB
aJ:
	if uint32(F) < uint32(o) {
		goto aK
	}
	bu = o
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bu
	if uint32(bs) < uint32(bt) {
		goto aM
	}
	dC = bs
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = dC - bu
aO:
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[9])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+1304))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if dD == iz {
		goto aP
	}
	dQ = dD
aQ:
	bF = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bF
	if bF == 0 {
		goto k
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dS = iy
	dT = bF
	hO = hM
	dU = iK
	goto ar
ax:
	D = base.I32_wrap_i64(hK)
	goto ay
az:
	E = D + 8
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dt
	if E != 0 {
		goto aR
	}
	du = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = du
	lw = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = lw
	m.StepsLeft = b - 1
	Fn5128(m, g+52, g+32)
	a = m.M
	b = m.StepsLeft
	goto aE
aR:
	du = E
	goto aS
aC:
	dv = E
	goto aD
aF:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+68))
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik+172)))
	if ij != il {
		goto n
	}
	goto aH
aT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto aO
w:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ir != 1 {
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if is != 0 {
		goto l
	}
	if dz != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = ab
	iu = *(*int32)(unsafe.Add(a, uint32(h)+172))
	iv = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(iu) < uint32(iv) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto l
aI:
	dA = 2
	if uint32(dA) < uint32(o) {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bs = dA
	bt = ip + o
	goto aJ
aK:
	bu = F
	goto aL
aM:
	dC = bt
	goto aN
aU:
	m.StepsLeft = b - 1
	it = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto aT
	}
	goto aV
aP:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == c+104 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto aX
	}
	if uint32(ae) <= 67108863 {
		goto aY
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&1 != 0 {
		goto aZ
	}
	iA = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+74)) = uint8(iA)
	H = 0
o:
	if H == 0 {
		e = l
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dQ = iJ
	goto aQ
x:
	bx = af << 4
	m.StepsLeft = b - 1
	ag = Fn1061(m, bx)
	a = m.M
	b = m.StepsLeft
	if c+104 == ad {
		goto a0
	}
	if ag == 0 {
		goto a1
	}
	bB = ad
	bC = ag
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iH == 0 {
		goto a3
	}
	am = bC
	an = bB
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(am))) = lB
	dM = 16
	dN = an + dM
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dN) < uint32(dO+iI<<4) {
		am = am + dM
		an = dN
		goto a4
	}
	dP = dO
a5:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	bD = bC
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bD
	bE = 1
O:
	H = bE
	goto o
aW:
	af = 16
	goto x
aX:
	af = 1
	goto x
aY:
	bv = 1
	dE = ae << 5
	af = ae<<(uint(bv)%32) | base.B2i32(15 < uint32(bv<<(uint(0-base.I32_clz(dE-bv))%32)-dE))
	goto x
aZ:
	m.StepsLeft = b - 1
	Fn6732(m, bw&-2)
	a = m.M
	b = m.StepsLeft
	H = 0
	goto o
a0:
	if ag == 0 {
		goto a6
	}
	bz = ad
	ai = ag
a7:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH == 0 {
		bD = ai
		goto N
	}
	aj = ai
	ak = bz
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = lz
	dI = 16
	dJ = ak + dI
	if uint32(dJ) < uint32(bz+dH<<4) {
		aj = aj + dI
		ak = dJ
		goto a8
	}
	bD = ai
	goto N
a6:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&1 == 0 {
		goto a9
	}
	ah = 0
	dF = by & -2
	iC = *(*int32)(unsafe.Add(a, uint32(dF)+112))
	m.StepsLeft = b - 1
	dG = Fn5610(m, iC, ah, bx, ah, dF)
	a = m.M
	b = m.StepsLeft
	if dG == ah {
		bE = ah
		goto O
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = iD
	ai = dG
	goto a7
a9:
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+73)) = uint8(iB)
	H = 0
	goto o
a1:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA&1 == 0 {
		goto ba
	}
	al = 0
	dK = bA & -2
	iF = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	m.StepsLeft = b - 1
	dL = Fn5610(m, iF, al, bx, al, dK)
	a = m.M
	b = m.StepsLeft
	if dL == al {
		bE = al
		goto O
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = iG
	bC = dL
	goto a2
ba:
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+73)) = uint8(iE)
	H = 0
	goto o
a3:
	dP = bB
	goto a5
P:
	S = 0
	aW = c + 236
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+44)))
	if uint32(gq) < 4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593064
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583590
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8595523
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8595438
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583540
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dY = 2
	dZ = dX << (uint(dY) % 32)
	bG = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[81])))
	I = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[82])))
	if uint32(I) <= uint32(dY) {
		goto bg
	}
	if uint32(I) < 1073741823 {
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iM + d7
	d8 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, d8)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iN - d7
	bJ = d8
bh:
	if bJ == 0 {
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[9])))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+1740))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ea == iS {
		goto bi
	}
	en = ea
bj:
	bU = en + 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bU
	if bU == 0 {
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eo = i3 + bU<<4
	*(*int32)(unsafe.Add(a, uint32(eo-8))) = iR
	*(*int64)(unsafe.Add(a, uint32(eo-16))) = base.I64_extend_i32_u(bJ) | -489626271744
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	switch i4 - 2 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
Q:
	m.StepsLeft = b - 1
	kc = Fn7699(m, l0, c+236, d)
	a = m.M
	b = m.StepsLeft
	if kc == 0 {
		goto p
	}
	f4 = 4
	kd = *(*int32)(unsafe.Add(a, uint32(c)+284))
	switch kd {
	case 0:
		R = 8468080
		k = f4
		goto y
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596567
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = 0
	goto a
z:
	bJ = bI
	goto bh
b:
	m.StepsLeft = b - 1
	iO = Fn5977(m, l0, bG, I, 0)
	a = m.M
	b = m.StepsLeft
	bI = iO
	goto z
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[22])))
	if d9 != 0 {
		bI = d9
		goto z
	}
	goto b
bg:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if I == 0 {
		goto bp
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[20])))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if I == 1 {
		goto bq
	}
	if base.I32_extend8_s(bH) < 0 {
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[21]))))
	if d2 == 255 {
		goto b
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(bG)+1)))
	if d3 < 0 {
		goto b
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[21]))))
	if d4 == 255 {
		goto b
	}
	d5 = d1 + d2<<8 + d4<<2
br:
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 == 0 {
		goto b
	}
	bI = d6
	goto z
bq:
	d5 = d1 + bH<<2 + 16384
	goto br
bi:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == c+104 {
		goto bs
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap == 0 {
		goto bt
	}
	if uint32(ap) <= 67108863 {
		goto bu
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL&1 != 0 {
		goto bv
	}
	iT = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+74)) = uint8(iT)
	J = 0
q:
	if J == 0 {
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	en = i2
	goto bj
A:
	bM = aq << 4
	m.StepsLeft = b - 1
	ar = Fn1061(m, bM)
	a = m.M
	b = m.StepsLeft
	if c+104 == ao {
		goto bw
	}
	if ar == 0 {
		goto bx
	}
	bQ = ao
	bR = ar
by:
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i0 == 0 {
		goto bz
	}
	ax = bR
	ay = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = lF
	ej = 16
	ek = ay + ej
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ek) < uint32(el+i1<<4) {
		ax = ax + ej
		ay = ek
		goto bA
	}
	em = el
bB:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	bS = bR
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bS
	bT = 1
S:
	J = bT
	goto q
bs:
	aq = 16
	goto A
bt:
	aq = 1
	goto A
bu:
	bK = 1
	eb = ap << 5
	aq = ap<<(uint(bK)%32) | base.B2i32(15 < uint32(bK<<(uint(0-base.I32_clz(eb-bK))%32)-eb))
	goto A
bv:
	m.StepsLeft = b - 1
	Fn6732(m, bL&-2)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto q
bw:
	if ar == 0 {
		goto bC
	}
	bO = ao
	at = ar
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ee == 0 {
		bS = at
		goto R
	}
	au = at
	av = bO
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = lD
	ef = 16
	eg = av + ef
	if uint32(eg) < uint32(bO+ee<<4) {
		au = au + ef
		av = eg
		goto bE
	}
	bS = at
	goto R
bC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN&1 == 0 {
		goto bF
	}
	as = 0
	ec = bN & -2
	iV = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	m.StepsLeft = b - 1
	ed = Fn5610(m, iV, as, bM, as, ec)
	a = m.M
	b = m.StepsLeft
	if ed == as {
		bT = as
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = iW
	at = ed
	goto bD
bF:
	iU = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+73)) = uint8(iU)
	J = 0
	goto q
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&1 == 0 {
		goto bG
	}
	aw = 0
	eh = bP & -2
	iY = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	m.StepsLeft = b - 1
	ei = Fn5610(m, iY, aw, bM, aw, eh)
	a = m.M
	b = m.StepsLeft
	if ei == aw {
		bT = aw
		goto S
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = iZ
	bR = ei
	goto by
bG:
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+73)) = uint8(iX)
	J = 0
	goto q
bz:
	em = bQ
	goto bB
bl:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c)+47)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+275)))
	if 45 <= uint32(fd) {
		goto be
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	if uint32((cf-45)&255) <= 209 {
		goto bd
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd<<2)+uint32(_consts[83])))
	m.StepsLeft = b - 1
	N = Fn1018(m, fe)
	a = m.M
	b = m.StepsLeft
	ff = 0
	fg = base.B2i32(N == ff)
	if fg|fg == ff {
		goto bH
	}
bI:
	if cf != 255 {
		goto bJ
	}
	s = N
bK:
	O = 0
	ch = c + 16
	if uint32(s) <= 2 {
		goto bL
	}
	if uint32(s) < 1073741823 {
		goto c
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jJ + fu
	fv = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, fv)
	a = m.M
	b = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jK - fu
	ck = fv
bM:
	if ck == 0 {
		e = O
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[9])))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+1916))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fx == jP {
		goto bN
	}
	fK = fx
bO:
	cv = fK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cv
	if cv == 0 {
		goto k
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fL = j0 + cv<<4
	*(*int32)(unsafe.Add(a, uint32(fL-8))) = jO
	*(*int64)(unsafe.Add(a, uint32(fL-16))) = base.I64_extend_i32_u(ck) | -489626271744
	fM = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if 3 <= uint32(fM) {
		goto bc
	}
	fN = 2
	fO = fM << (uint(fN) % 32)
	cw = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[84])))
	Q = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[85])))
	if uint32(Q) <= uint32(fN) {
		goto bP
	}
	if uint32(Q) < 1073741823 {
		goto d
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = j1 + fW
	fX = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, fX)
	a = m.M
	b = m.StepsLeft
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = j2 - fW
	cz = fX
bQ:
	if cz == 0 {
		e = O
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[9])))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+1920))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j6
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(cz) | -489626271744
	t = c - -64
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	j7 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if fZ == j7 {
		goto bR
	}
	f0 = fZ
bS:
	cA = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cA
	if cA != 0 {
		goto bT
	}
	f2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, f2, f2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	j = 0
	m.StepsLeft = b - 1
	ep = Fn5977(m, l0, c+272, 3, j)
	a = m.M
	b = m.StepsLeft
	if ep == j {
		e = j
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[9])))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+260))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if eq == i8 {
		goto bU
	}
	eD = eq
bV:
	b5 = eD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b5
	if b5 == 0 {
		goto k
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eE = 4
	eF = jj + b5<<(uint(eE)%32)
	*(*int32)(unsafe.Add(a, uint32(eF-8))) = i7
	*(*int64)(unsafe.Add(a, uint32(eF-16))) = base.I64_extend_i32_u(ep) | -489626271744
	eG = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(eE) <= uint32(eG) {
		goto bf
	}
	eH = 2
	eI = eG << (uint(eH) % 32)
	b6 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[86])))
	L = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[87])))
	if uint32(L) <= uint32(eH) {
		goto bW
	}
	if uint32(L) < 1073741823 {
		goto e
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jk + eQ
	eR = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eR)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jl - eQ
	b9 = eR
bX:
	if b9 == 0 {
		e = j
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[9])))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+264))
	*(*int32)(unsafe.Add(a, uint32(c))) = jp
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(b9) | -489626271744
	p = c - -64
	eT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	jq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if eT == jq {
		goto bY
	}
	eU = eT
bZ:
	ca = eU + 1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ca
	if ca != 0 {
		goto b0
	}
	eW = 0
	m.StepsLeft = b - 1
	Fn10874(m, eW, eW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az == c+104 {
		goto b1
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aA == 0 {
		goto b2
	}
	if uint32(aA) <= 67108863 {
		goto b3
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW&1 != 0 {
		goto b4
	}
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bW)+74)) = uint8(i9)
	K = 0
r:
	if K == 0 {
		e = j
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eD = ji
	goto bV
B:
	bX = aB << 4
	m.StepsLeft = b - 1
	aC = Fn1061(m, bX)
	a = m.M
	b = m.StepsLeft
	if c+104 == az {
		goto b5
	}
	if aC == 0 {
		goto b6
	}
	b1 = az
	b2 = aC
b7:
	jg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jg == 0 {
		goto b8
	}
	aI = b2
	aJ = b1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = lJ
	ez = 16
	eA = aJ + ez
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eA) < uint32(eB+jh<<4) {
		aI = aI + ez
		aJ = eA
		goto b9
	}
	eC = eB
ca:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	b3 = b2
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b3
	b4 = 1
U:
	K = b4
	goto r
b1:
	aB = 16
	goto B
b2:
	aB = 1
	goto B
b3:
	bV = 1
	er = aA << 5
	aB = aA<<(uint(bV)%32) | base.B2i32(15 < uint32(bV<<(uint(0-base.I32_clz(er-bV))%32)-er))
	goto B
b4:
	m.StepsLeft = b - 1
	Fn6732(m, bW&-2)
	a = m.M
	b = m.StepsLeft
	K = 0
	goto r
b5:
	if aC == 0 {
		goto cb
	}
	bZ = az
	aE = aC
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eu == 0 {
		b3 = aE
		goto T
	}
	aF = aE
	aG = bZ
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = lH
	ev = 16
	ew = aG + ev
	if uint32(ew) < uint32(bZ+eu<<4) {
		aF = aF + ev
		aG = ew
		goto cd
	}
	b3 = aE
	goto T
cb:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY&1 == 0 {
		goto ce
	}
	aD = 0
	es = bY & -2
	jb = *(*int32)(unsafe.Add(a, uint32(es)+112))
	m.StepsLeft = b - 1
	et = Fn5610(m, jb, aD, bX, aD, es)
	a = m.M
	b = m.StepsLeft
	if et == aD {
		b4 = aD
		goto U
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = jc
	aE = et
	goto cc
ce:
	ja = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+73)) = uint8(ja)
	K = 0
	goto r
b6:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0&1 == 0 {
		goto cf
	}
	aH = 0
	ex = b0 & -2
	je = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	m.StepsLeft = b - 1
	ey = Fn5610(m, je, aH, bX, aH, ex)
	a = m.M
	b = m.StepsLeft
	if ey == aH {
		b4 = aH
		goto U
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = jf
	b2 = ey
	goto b7
cf:
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+73)) = uint8(jd)
	K = 0
	goto r
b8:
	eC = b1
	goto ca
C:
	b9 = b8
	goto bX
e:
	m.StepsLeft = b - 1
	jm = Fn5977(m, l0, b6, L, 0)
	a = m.M
	b = m.StepsLeft
	b8 = jm
	goto C
cg:
	eS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[22])))
	if eS != 0 {
		b8 = eS
		goto C
	}
	goto e
bW:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if L == 0 {
		goto cg
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[20])))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if L == 1 {
		goto ch
	}
	if base.I32_extend8_s(b7) < 0 {
		goto e
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[21]))))
	if eL == 255 {
		goto e
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(b6)+1)))
	if eM < 0 {
		goto e
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[21]))))
	if eN == 255 {
		goto e
	}
	eO = eK + eL<<8 + eN<<2
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP == 0 {
		goto e
	}
	b8 = eP
	goto C
ch:
	eO = eK + b7<<2 + 16384
	goto ci
V:
	if eX == 0 {
		e = j
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch jv {
	case 0:
		q = 8
		aK = 8521866
		goto W
	case 1:
		goto cj
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8593532
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	jr = Fn1550(m, p+16)
	a = m.M
	b = m.StepsLeft
	if jr != 0 {
		js = *(*int32)(unsafe.Add(a, uint32(p)+24))
		eU = js
		goto bZ
	}
	eX = 0
	goto V
b0:
	lK = *(*int64)(unsafe.Add(a, uint32(c+16)))
	jt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eV = jt + ca<<4
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eV-8))) = ju
	*(*int64)(unsafe.Add(a, uint32(eV-16))) = lK
	eX = 1
	goto V
W:
	if uint32(q) <= 2 {
		goto ck
	}
	if uint32(q) < 1073741823 {
		goto f
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jw + e5
	e6 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, e6)
	a = m.M
	b = m.StepsLeft
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jx - e5
	cd = e6
cl:
	if cd == 0 {
		e = j
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[9])))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+268))
	*(*int32)(unsafe.Add(a, uint32(c))) = jB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(cd) | -489626271744
	r = c - -64
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	jC = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if e8 == jC {
		goto cm
	}
	e9 = e8
cn:
	ce = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ce
	if ce != 0 {
		goto co
	}
	fb = 0
	m.StepsLeft = b - 1
	Fn10874(m, fb, fb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	q = 10
	aK = 8492733
	goto W
D:
	cd = cc
	goto cl
f:
	m.StepsLeft = b - 1
	jy = Fn5977(m, l0, aK, q, 0)
	a = m.M
	b = m.StepsLeft
	cc = jy
	goto D
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[22])))
	if e7 != 0 {
		cc = e7
		goto D
	}
	goto f
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto cp
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[20])))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if q == 1 {
		goto cq
	}
	if base.I32_extend8_s(cb) < 0 {
		goto f
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[21]))))
	if e0 == 255 {
		goto f
	}
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(aK)+1)))
	if e1 < 0 {
		goto f
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[21]))))
	if e2 == 255 {
		goto f
	}
	e3 = eZ + e0<<8 + e2<<2
cr:
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == 0 {
		goto f
	}
	cc = e4
	goto D
cq:
	e3 = eZ + cb<<2 + 16384
	goto cr
X:
	if fc != 0 {
		goto Q
	}
	e = j
	goto a
cm:
	m.StepsLeft = b - 1
	jD = Fn1550(m, r+16)
	a = m.M
	b = m.StepsLeft
	if jD != 0 {
		jE = *(*int32)(unsafe.Add(a, uint32(r)+24))
		e9 = jE
		goto cn
	}
	fc = 0
	goto X
co:
	lL = *(*int64)(unsafe.Add(a, uint32(c+16)))
	jF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fa = jF + ce<<4
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fa-8))) = jG
	*(*int64)(unsafe.Add(a, uint32(fa-16))) = lL
	fc = 1
	goto X
bH:
	base.MemoryCopy(m, c+16, fe, N)
	goto bI
bJ:
	fh = c + 16
	fi = fh + N
	jH = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	*(*uint8)(unsafe.Add(a, uint32(fi)+4)) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(fi))) = jI
	fj = N + 5
	fk = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[83])))
	m.StepsLeft = b - 1
	cg = Fn1018(m, fk)
	a = m.M
	b = m.StepsLeft
	fl = 0
	fm = base.B2i32(cg == fl)
	if fm|fm == fl {
		goto cs
	}
ct:
	s = cg + fj
	goto bK
cs:
	base.MemoryCopy(m, fj+fh, fk, cg)
	goto ct
E:
	ck = cj
	goto bM
c:
	m.StepsLeft = b - 1
	jL = Fn5977(m, l0, ch, s, O)
	a = m.M
	b = m.StepsLeft
	cj = jL
	goto E
cu:
	fw = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[22])))
	if fw != 0 {
		cj = fw
		goto E
	}
	goto c
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s == 0 {
		goto cu
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[20])))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if s == 1 {
		goto cv
	}
	if base.I32_extend8_s(ci) < 0 {
		goto c
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[21]))))
	if fp == 255 {
		goto c
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(ch)+1)))
	if fq < 0 {
		goto c
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[21]))))
	if fr == 255 {
		goto c
	}
	fs = fo + fp<<8 + fr<<2
cw:
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft == 0 {
		goto c
	}
	cj = ft
	goto E
cv:
	fs = fo + ci<<2 + 16384
	goto cw
bN:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL == c+104 {
		goto cx
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == 0 {
		goto cy
	}
	if uint32(aM) <= 67108863 {
		goto cz
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if cm&1 != 0 {
		goto cA
	}
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+74)) = uint8(jQ)
	P = 0
s:
	if P == 0 {
		e = O
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fK = jZ
	goto bO
F:
	cn = aN << 4
	m.StepsLeft = b - 1
	aO = Fn1061(m, cn)
	a = m.M
	b = m.StepsLeft
	if c+104 == aL {
		goto cB
	}
	if aO == 0 {
		goto cC
	}
	cr = aL
	cs = aO
cD:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jX == 0 {
		goto cE
	}
	aU = cs
	aV = cr
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = lP
	fG = 16
	fH = aV + fG
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(fH) < uint32(fI+jY<<4) {
		aU = aU + fG
		aV = fH
		goto cF
	}
	fJ = fI
cG:
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
	ct = cs
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ct
	cu = 1
Z:
	P = cu
	goto s
cx:
	aN = 16
	goto F
cy:
	aN = 1
	goto F
cz:
	cl = 1
	fy = aM << 5
	aN = aM<<(uint(cl)%32) | base.B2i32(15 < uint32(cl<<(uint(0-base.I32_clz(fy-cl))%32)-fy))
	goto F
cA:
	m.StepsLeft = b - 1
	Fn6732(m, cm&-2)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto s
cB:
	if aO == 0 {
		goto cH
	}
	cp = aL
	aQ = aO
cI:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fB == 0 {
		ct = aQ
		goto Y
	}
	aR = aQ
	aS = cp
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = lN
	fC = 16
	fD = aS + fC
	if uint32(fD) < uint32(cp+fB<<4) {
		aR = aR + fC
		aS = fD
		goto cJ
	}
	ct = aQ
	goto Y
cH:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co&1 == 0 {
		goto cK
	}
	aP = 0
	fz = co & -2
	jS = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	m.StepsLeft = b - 1
	fA = Fn5610(m, jS, aP, cn, aP, fz)
	a = m.M
	b = m.StepsLeft
	if fA == aP {
		cu = aP
		goto Z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = jT
	aQ = fA
	goto cI
cK:
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+73)) = uint8(jR)
	P = 0
	goto s
cC:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq&1 == 0 {
		goto cL
	}
	aT = 0
	fE = cq & -2
	jV = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	m.StepsLeft = b - 1
	fF = Fn5610(m, jV, aT, cn, aT, fE)
	a = m.M
	b = m.StepsLeft
	if fF == aT {
		cu = aT
		goto Z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = jW
	cs = fF
	goto cD
cL:
	jU = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+73)) = uint8(jU)
	P = 0
	goto s
cE:
	fJ = cr
	goto cG
G:
	cz = cy
	goto bQ
d:
	m.StepsLeft = b - 1
	j3 = Fn5977(m, l0, cw, Q, 0)
	a = m.M
	b = m.StepsLeft
	cy = j3
	goto G
cM:
	fY = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[22])))
	if fY != 0 {
		cy = fY
		goto G
	}
	goto d
bP:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Q == 0 {
		goto cM
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[20])))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if Q == 1 {
		goto cN
	}
	if base.I32_extend8_s(cx) < 0 {
		goto d
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[21]))))
	if fR == 255 {
		goto d
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(cw)+1)))
	if fS < 0 {
		goto d
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[21]))))
	if fT == 255 {
		goto d
	}
	fU = fQ + fR<<8 + fT<<2
cO:
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if fV == 0 {
		goto d
	}
	cy = fV
	goto G
cN:
	fU = fQ + cx<<2 + 16384
	goto cO
aa:
	if f3 == 0 {
		e = O
		goto a
	}
	goto Q
bR:
	m.StepsLeft = b - 1
	j8 = Fn1550(m, t+16)
	a = m.M
	b = m.StepsLeft
	if j8 != 0 {
		j9 = *(*int32)(unsafe.Add(a, uint32(t)+24))
		f0 = j9
		goto bS
	}
	f3 = 0
	goto aa
bT:
	lQ = *(*int64)(unsafe.Add(a, uint32(c)))
	ka = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f1 = ka + cA<<4
	kb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f1-8))) = kb
	*(*int64)(unsafe.Add(a, uint32(f1-16))) = lQ
	f3 = 1
	goto aa
bo:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[9])))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+1964))
	*(*int32)(unsafe.Add(a, uint32(c))) = kr
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -515396075520
	v = c - -64
	gk = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ks = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if gk == ks {
		goto cP
	}
	gl = gk
cQ:
	cG = gl + 1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cG
	if cG != 0 {
		goto cR
	}
	gn = 0
	m.StepsLeft = b - 1
	Fn10874(m, gn, gn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cB = 0
	if uint32(k) <= 2 {
		goto cS
	}
	if uint32(k) < 1073741823 {
		goto g
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ke + gc
	gd = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, gd)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = kf - gc
	cE = gd
cT:
	if cE == 0 {
		e = cB
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[9])))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+1964))
	*(*int32)(unsafe.Add(a, uint32(c))) = kj
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(cE) | -489626271744
	u = c - -64
	gf = *(*int32)(unsafe.Add(a, uint32(u)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if gf == kk {
		goto cU
	}
	gg = gf
cV:
	cF = gg + 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = cF
	if cF != 0 {
		goto cW
	}
	gi = 0
	m.StepsLeft = b - 1
	Fn10874(m, gi, gi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	R = 8576945
	k = f4
	goto y
bm:
	R = 8431056
	k = 6
	goto y
H:
	cE = cD
	goto cT
g:
	m.StepsLeft = b - 1
	kg = Fn5977(m, l0, R, k, cB)
	a = m.M
	b = m.StepsLeft
	cD = kg
	goto H
cX:
	ge = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[22])))
	if ge != 0 {
		cD = ge
		goto H
	}
	goto g
cS:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto cX
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[20])))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if k == 1 {
		goto cY
	}
	if base.I32_extend8_s(cC) < 0 {
		goto g
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[21]))))
	if f7 == 255 {
		goto g
	}
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if f8 < 0 {
		goto g
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[21]))))
	if f9 == 255 {
		goto g
	}
	ga = f6 + f7<<8 + f9<<2
cZ:
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb == 0 {
		goto g
	}
	cD = gb
	goto H
cY:
	ga = f6 + cC<<2 + 16384
	goto cZ
ab:
	if gj == 0 {
		e = cB
		goto a
	}
	goto P
cU:
	m.StepsLeft = b - 1
	kl = Fn1550(m, u+16)
	a = m.M
	b = m.StepsLeft
	if kl != 0 {
		km = *(*int32)(unsafe.Add(a, uint32(u)+24))
		gg = km
		goto cV
	}
	gj = 0
	goto ab
cW:
	lR = *(*int64)(unsafe.Add(a, uint32(c+16)))
	kn = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gh = kn + cF<<4
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gh-8))) = ko
	*(*int64)(unsafe.Add(a, uint32(gh-16))) = lR
	gj = 1
	goto ab
ac:
	if gp != 0 {
		goto P
	}
	goto p
cP:
	m.StepsLeft = b - 1
	kt = Fn1550(m, v+16)
	a = m.M
	b = m.StepsLeft
	if kt != 0 {
		ku = *(*int32)(unsafe.Add(a, uint32(v)+24))
		gl = ku
		goto cQ
	}
	gp = 0
	goto ac
cR:
	lS = *(*int64)(unsafe.Add(a, uint32(c+16)))
	kv = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gm = kv + cG<<4
	kw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gm-8))) = kw
	*(*int64)(unsafe.Add(a, uint32(gm-16))) = lS
	gp = 1
	goto ac
c0:
	if x == 0 {
		e = S
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if 5 <= uint32(hj) {
		goto at
	}
	hk = 2
	hl = hj << (uint(hk) % 32)
	db = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[90])))
	W = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[91])))
	if uint32(W) <= uint32(hk) {
		goto c1
	}
	if uint32(W) < 1073741823 {
		goto h
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ht = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = k9 + ht
	hu = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, hu)
	a = m.M
	b = m.StepsLeft
	la = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = la - ht
	de = hu
c2:
	if de == 0 {
		e = S
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[9])))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+1676))
	*(*int32)(unsafe.Add(a, uint32(c))) = le
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(de) | -489626271744
	y = c - -64
	hw = c + 16
	hx = *(*int32)(unsafe.Add(a, uint32(y)+24))
	lf = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if hx == lf {
		goto c3
	}
	hy = hx
c4:
	df = hy + 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = df
	if df != 0 {
		goto c5
	}
	hA = 0
	m.StepsLeft = b - 1
	Fn10874(m, hA, hA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gr = 2
	gs = gq << (uint(gr) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[92])))
	T = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[93])))
	if uint32(T) <= uint32(gr) {
		goto c6
	}
	if uint32(T) < 1073741823 {
		goto i
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = kx + gA
	gB = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, gB)
	a = m.M
	b = m.StepsLeft
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ky - gA
	cK = gB
c7:
	if cK == 0 {
		x = l
		goto m
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[9])))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+1288))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gD == kD {
		goto c8
	}
	gQ = gD
c9:
	gR = 1
	cV = gQ + gR
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cV
	if cV == 0 {
		goto k
	}
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gS = kO + cV<<4
	*(*int32)(unsafe.Add(a, uint32(gS-8))) = kC
	*(*int64)(unsafe.Add(a, uint32(gS-16))) = base.I64_extend_i32_u(cK) | -489626271744
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+44)))
	if kP != 3 {
		x = gR
		goto m
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+45)))
	switch kQ {
	case 0:
		w = 5
		a8 = 8408969
		goto ad
	case 1:
		goto da
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8583636
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c0
I:
	cK = cJ
	goto c7
i:
	m.StepsLeft = b - 1
	kz = Fn5977(m, l0, cH, T, 0)
	a = m.M
	b = m.StepsLeft
	cJ = kz
	goto I
db:
	gC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[22])))
	if gC != 0 {
		cJ = gC
		goto I
	}
	goto i
c6:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if T == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[20])))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if T == 1 {
		goto dc
	}
	if base.I32_extend8_s(cI) < 0 {
		goto i
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[21]))))
	if gv == 255 {
		goto i
	}
	gw = int32(*(*int8)(unsafe.Add(a, uint32(cH)+1)))
	if gw < 0 {
		goto i
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[21]))))
	if gx == 255 {
		goto i
	}
	gy = gu + gv<<8 + gx<<2
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz == 0 {
		goto i
	}
	cJ = gz
	goto I
dc:
	gy = gu + cI<<2 + 16384
	goto dd
c8:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX == c+104 {
		goto de
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 0 {
		goto df
	}
	if uint32(aY) <= 67108863 {
		goto dg
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if cM&1 != 0 {
		goto dh
	}
	kE = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+74)) = uint8(kE)
	U = 0
t:
	if U == 0 {
		x = l
		goto m
	}
	kN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gQ = kN
	goto c9
J:
	cN = aZ << 4
	m.StepsLeft = b - 1
	a0 = Fn1061(m, cN)
	a = m.M
	b = m.StepsLeft
	if c+104 == aX {
		goto di
	}
	if a0 == 0 {
		goto dj
	}
	cR = aX
	cS = a0
dk:
	kL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kL == 0 {
		goto dl
	}
	a6 = cS
	a7 = cR
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = lW
	gM = 16
	gN = a7 + gM
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(gN) < uint32(gO+kM<<4) {
		a6 = a6 + gM
		a7 = gN
		goto dm
	}
	gP = gO
dn:
	m.StepsLeft = b - 1
	Fn1062(m, gP)
	a = m.M
	b = m.StepsLeft
	cT = cS
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	cU = 1
af:
	U = cU
	goto t
de:
	aZ = 16
	goto J
df:
	aZ = 1
	goto J
dg:
	cL = 1
	gE = aY << 5
	aZ = aY<<(uint(cL)%32) | base.B2i32(15 < uint32(cL<<(uint(0-base.I32_clz(gE-cL))%32)-gE))
	goto J
dh:
	m.StepsLeft = b - 1
	Fn6732(m, cM&-2)
	a = m.M
	b = m.StepsLeft
	U = 0
	goto t
di:
	if a0 == 0 {
		goto do
	}
	cP = aX
	a2 = a0
dp:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gH == 0 {
		cT = a2
		goto ae
	}
	a3 = a2
	a4 = cP
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = lU
	gI = 16
	gJ = a4 + gI
	if uint32(gJ) < uint32(cP+gH<<4) {
		a3 = a3 + gI
		a4 = gJ
		goto dq
	}
	cT = a2
	goto ae
do:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO&1 == 0 {
		goto dr
	}
	a1 = 0
	gF = cO & -2
	kG = *(*int32)(unsafe.Add(a, uint32(gF)+112))
	m.StepsLeft = b - 1
	gG = Fn5610(m, kG, a1, cN, a1, gF)
	a = m.M
	b = m.StepsLeft
	if gG == a1 {
		cU = a1
		goto af
	}
	kH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = kH
	a2 = gG
	goto dp
dr:
	kF = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(kF)
	U = 0
	goto t
dj:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ&1 == 0 {
		goto ds
	}
	a5 = 0
	gK = cQ & -2
	kJ = *(*int32)(unsafe.Add(a, uint32(gK)+112))
	m.StepsLeft = b - 1
	gL = Fn5610(m, kJ, a5, cN, a5, gK)
	a = m.M
	b = m.StepsLeft
	if gL == a5 {
		cU = a5
		goto af
	}
	kK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = kK
	cS = gL
	goto dk
ds:
	kI = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ)+73)) = uint8(kI)
	U = 0
	goto t
dl:
	gP = cR
	goto dn
ad:
	cW = 0
	if uint32(w) <= 2 {
		goto dt
	}
	if uint32(w) < 1073741823 {
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = kR + g0
	g1 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, g1)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = kS - g0
	cZ = g1
du:
	if cZ == 0 {
		x = cW
		goto m
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[9])))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+212))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g3 == kX {
		goto dv
	}
	hg = g3
dw:
	hh = 1
	da = hg + hh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = da
	if da == 0 {
		goto k
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hi = k8 + da<<4
	*(*int32)(unsafe.Add(a, uint32(hi-8))) = kW
	*(*int64)(unsafe.Add(a, uint32(hi-16))) = base.I64_extend_i32_u(cZ) | -489626271744
	x = hh
	goto m
da:
	w = 4
	a8 = 8492390
	goto ad
K:
	cZ = cY
	goto du
j:
	m.StepsLeft = b - 1
	kT = Fn5977(m, l0, a8, w, cW)
	a = m.M
	b = m.StepsLeft
	cY = kT
	goto K
dx:
	g2 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[22])))
	if g2 != 0 {
		cY = g2
		goto K
	}
	goto j
dt:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w == 0 {
		goto dx
	}
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[20])))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if w == 1 {
		goto dy
	}
	if base.I32_extend8_s(cX) < 0 {
		goto j
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[21]))))
	if gV == 255 {
		goto j
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(a8)+1)))
	if gW < 0 {
		goto j
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[21]))))
	if gX == 255 {
		goto j
	}
	gY = gU + gV<<8 + gX<<2
dz:
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	if gZ == 0 {
		goto j
	}
	cY = gZ
	goto K
dy:
	gY = gU + cX<<2 + 16384
	goto dz
dv:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a9 == c+104 {
		goto dA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba == 0 {
		goto dB
	}
	if uint32(ba) <= 67108863 {
		goto dC
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&1 != 0 {
		goto dD
	}
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+74)) = uint8(kY)
	V = 0
u:
	if V == 0 {
		x = cW
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hg = k7
	goto dw
L:
	c2 = bb << 4
	m.StepsLeft = b - 1
	bc = Fn1061(m, c2)
	a = m.M
	b = m.StepsLeft
	if c+104 == a9 {
		goto dE
	}
	if bc == 0 {
		goto dF
	}
	c6 = a9
	c7 = bc
dG:
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k5 == 0 {
		goto dH
	}
	bi = c7
	bj = c6
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = lZ
	l2 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = l2
	hc = 16
	hd = bj + hc
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(hd) < uint32(he+k6<<4) {
		bi = bi + hc
		bj = hd
		goto dI
	}
	hf = he
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, hf)
	a = m.M
	b = m.StepsLeft
	c8 = c7
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c8
	c9 = 1
ah:
	V = c9
	goto u
dA:
	bb = 16
	goto L
dB:
	bb = 1
	goto L
dC:
	c0 = 1
	g4 = ba << 5
	bb = ba<<(uint(c0)%32) | base.B2i32(15 < uint32(c0<<(uint(0-base.I32_clz(g4-c0))%32)-g4))
	goto L
dD:
	m.StepsLeft = b - 1
	Fn6732(m, c1&-2)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto u
dE:
	if bc == 0 {
		goto dK
	}
	c4 = a9
	be = bc
dL:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g7 == 0 {
		c8 = be
		goto ag
	}
	bf = be
	bg = c4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = lY
	g8 = 16
	g9 = bg + g8
	if uint32(g9) < uint32(c4+g7<<4) {
		bf = bf + g8
		bg = g9
		goto dM
	}
	c8 = be
	goto ag
dK:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3&1 == 0 {
		goto dN
	}
	bd = 0
	g5 = c3 & -2
	k0 = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	m.StepsLeft = b - 1
	g6 = Fn5610(m, k0, bd, c2, bd, g5)
	a = m.M
	b = m.StepsLeft
	if g6 == bd {
		c9 = bd
		goto ah
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = k1
	be = g6
	goto dL
dN:
	kZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+73)) = uint8(kZ)
	V = 0
	goto u
dF:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5&1 == 0 {
		goto dO
	}
	bh = 0
	ha = c5 & -2
	k3 = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	m.StepsLeft = b - 1
	hb = Fn5610(m, k3, bh, c2, bh, ha)
	a = m.M
	b = m.StepsLeft
	if hb == bh {
		c9 = bh
		goto ah
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = k4
	c7 = hb
	goto dG
dO:
	k2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5)+73)) = uint8(k2)
	V = 0
	goto u
dH:
	hf = c6
	goto dJ
M:
	de = dd
	goto c2
h:
	m.StepsLeft = b - 1
	lb = Fn5977(m, l0, db, W, 0)
	a = m.M
	b = m.StepsLeft
	dd = lb
	goto M
dP:
	hv = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[22])))
	if hv != 0 {
		dd = hv
		goto M
	}
	goto h
c1:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if W == 0 {
		goto dP
	}
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if W == 1 {
		goto dQ
	}
	if base.I32_extend8_s(dc) < 0 {
		goto h
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[21]))))
	if ho == 255 {
		goto h
	}
	hp = int32(*(*int8)(unsafe.Add(a, uint32(db)+1)))
	if hp < 0 {
		goto h
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[21]))))
	if hq == 255 {
		goto h
	}
	hr = hn + ho<<8 + hq<<2
dR:
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	if hs == 0 {
		goto h
	}
	dd = hs
	goto M
dQ:
	hr = hn + dc<<2 + 16384
	goto dR
ai:
	if hB == 0 {
		e = S
		goto a
	}
	m.StepsLeft = b - 1
	lk = Fn7700(m, l0, aW, d)
	a = m.M
	b = m.StepsLeft
	if lk == 0 {
		e = S
		goto a
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hC
	ll = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ll)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	hD = Fn5438(m, l0, d, hw)
	a = m.M
	b = m.StepsLeft
	if hD == hC {
		e = S
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(lm-16))) = base.I64_extend_i32_u(hD) | -498216206336
	e = 1
	goto a
c3:
	m.StepsLeft = b - 1
	lg = Fn1550(m, y+16)
	a = m.M
	b = m.StepsLeft
	if lg != 0 {
		lh = *(*int32)(unsafe.Add(a, uint32(y)+24))
		hy = lh
		goto c4
	}
	hB = 0
	goto ai
c5:
	l3 = *(*int64)(unsafe.Add(a, uint32(hw)))
	li = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hz = li + df<<4
	lj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hz-8))) = lj
	*(*int64)(unsafe.Add(a, uint32(hz-16))) = l3
	hB = 1
	goto ai
}
func Fn9544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, aX, c, aY, d, aZ, e, a0, a1, f, a2, g, a3, h, a4, a5 int32
	var i, a6, j, a7, k, a8, a9, l, ba, n, bb, o, bc, bd, p, be int32
	var q, bf, r, bg, bh, s, bi, t, bj, u, bk, bl, v, bm, w, bn int32
	var x, bo, bp, y, bq, z, br, A, bs, bt, B, bu, C, bv, D, bw int32
	var bx, E, by, F, bz, G, bA, bB, H, bC, I, bD, J, bE, bF, K int32
	var bG, L, bH, N, bI, bJ, O, bK, P, bL, Q, bM, bN, R, bO, S int32
	var bP, T, bQ, bR, U, bS, V, bT, W, bU, bV, X, bW, Y, bX, Z int32
	var bY, bZ, aa, b0, ab, b1, ac, b2, b3, ad, b4, ae, b5, af, b6, b7 int32
	var ag, b8, ah, b9, ai, ca, cb, aj, cc, ak, cd, al, ce, cf, am, cg int32
	var an, ch, ao, ci, cj, ap, ck, aq, cl, ar, cm, cn, as, co, at, cp int32
	var au, cq, cr, av, cs, aw, ct, ax, cu, cv, ay, cw, az, cx, aA, cy int32
	var cz, aB, cA, aC, cB, aD, cC, cD, aE, cE, aF, cF, aG, cG, cH, aH int32
	var cI, aI, cJ, aJ, cK, cL, aK, cM, aL, cN, aM, cO, cP, aN, cQ, aO int32
	var cR, aP, cS, cT, aQ, cU, aR, cV, aS, cW, cX, aT, cY, aU, cZ, aV int32
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = 25886168
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886224
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2052)))
	if aW&4 == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(l0)+2064))
		c = aX - 4
		aY = *(*int32)(unsafe.Add(a, uint32(c)))
		d = aY - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+2064))
			e = aZ - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = 25837860
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1988)))
	if a0&4 == 0 {
	} else {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
		f = a1 - 4
		a2 = *(*int32)(unsafe.Add(a, uint32(f)))
		g = a2 - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
			h = a3 - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1920)) = 25837860
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1924)))
	if a4&4 == 0 {
	} else {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1936))
		i = a5 - 4
		a6 = *(*int32)(unsafe.Add(a, uint32(i)))
		j = a6 - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1936))
			k = a7 - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = 25837860
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1860)))
	if a8&4 == 0 {
	} else {
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
		l = a9 - 4
		ba = *(*int32)(unsafe.Add(a, uint32(l)))
		n = ba - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			bb = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
			o = bb - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = 25886168
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1788)))
	if bc&4 == 0 {
	} else {
		bd = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
		p = bd - 4
		be = *(*int32)(unsafe.Add(a, uint32(p)))
		q = be - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			bf = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
			r = bf - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = 25837860
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1724)))
	if bg&4 == 0 {
	} else {
		bh = *(*int32)(unsafe.Add(a, uint32(l0)+1736))
		s = bh - 4
		bi = *(*int32)(unsafe.Add(a, uint32(s)))
		t = bi - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			bj = *(*int32)(unsafe.Add(a, uint32(l0)+1736))
			u = bj - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = 25837860
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1660)))
	if bk&4 == 0 {
	} else {
		bl = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
		v = bl - 4
		bm = *(*int32)(unsafe.Add(a, uint32(v)))
		w = bm - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			bn = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
			x = bn - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = 25837860
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1596)))
	if bo&4 == 0 {
	} else {
		bp = *(*int32)(unsafe.Add(a, uint32(l0)+1608))
		y = bp - 4
		bq = *(*int32)(unsafe.Add(a, uint32(y)))
		z = bq - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			br = *(*int32)(unsafe.Add(a, uint32(l0)+1608))
			A = br - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = 25886168
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if bs&4 == 0 {
	} else {
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
		B = bt - 4
		bu = *(*int32)(unsafe.Add(a, uint32(B)))
		C = bu - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			bv = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
			D = bv - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1456)) = 25837860
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1460)))
	if bw&4 == 0 {
	} else {
		bx = *(*int32)(unsafe.Add(a, uint32(l0)+1472))
		E = bx - 4
		by = *(*int32)(unsafe.Add(a, uint32(E)))
		F = by - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			bz = *(*int32)(unsafe.Add(a, uint32(l0)+1472))
			G = bz - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1392)) = 25837860
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1396)))
	if bA&4 == 0 {
	} else {
		bB = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
		H = bB - 4
		bC = *(*int32)(unsafe.Add(a, uint32(H)))
		I = bC - 1
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		if I != 0 {
		} else {
			bD = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
			J = bD - 4
			if J == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, J)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = 25837860
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1332)))
	if bE&4 == 0 {
	} else {
		bF = *(*int32)(unsafe.Add(a, uint32(l0)+1344))
		K = bF - 4
		bG = *(*int32)(unsafe.Add(a, uint32(K)))
		L = bG - 1
		*(*int32)(unsafe.Add(a, uint32(K))) = L
		if L != 0 {
		} else {
			bH = *(*int32)(unsafe.Add(a, uint32(l0)+1344))
			N = bH - 4
			if N == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1256)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = 25886168
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1260)))
	if bI&4 == 0 {
	} else {
		bJ = *(*int32)(unsafe.Add(a, uint32(l0)+1272))
		O = bJ - 4
		bK = *(*int32)(unsafe.Add(a, uint32(O)))
		P = bK - 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		if P != 0 {
		} else {
			bL = *(*int32)(unsafe.Add(a, uint32(l0)+1272))
			Q = bL - 4
			if Q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1192)) = 25837860
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1196)))
	if bM&4 == 0 {
	} else {
		bN = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
		R = bN - 4
		bO = *(*int32)(unsafe.Add(a, uint32(R)))
		S = bO - 1
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		if S != 0 {
		} else {
			bP = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
			T = bP - 4
			if T == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, T)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = 25837860
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1132)))
	if bQ&4 == 0 {
	} else {
		bR = *(*int32)(unsafe.Add(a, uint32(l0)+1144))
		U = bR - 4
		bS = *(*int32)(unsafe.Add(a, uint32(U)))
		V = bS - 1
		*(*int32)(unsafe.Add(a, uint32(U))) = V
		if V != 0 {
		} else {
			bT = *(*int32)(unsafe.Add(a, uint32(l0)+1144))
			W = bT - 4
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1064)) = 25837860
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1068)))
	if bU&4 == 0 {
	} else {
		bV = *(*int32)(unsafe.Add(a, uint32(l0)+1080))
		X = bV - 4
		bW = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = bW - 1
		*(*int32)(unsafe.Add(a, uint32(X))) = Y
		if Y != 0 {
		} else {
			bX = *(*int32)(unsafe.Add(a, uint32(l0)+1080))
			Z = bX - 4
			if Z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = 25886168
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+996)))
	if bY&4 == 0 {
	} else {
		bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
		aa = bZ - 4
		b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
		ab = b0 - 1
		*(*int32)(unsafe.Add(a, uint32(aa))) = ab
		if ab != 0 {
		} else {
			b1 = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
			ac = b1 - 4
			if ac == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ac)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = 25837860
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+932)))
	if b2&4 == 0 {
	} else {
		b3 = *(*int32)(unsafe.Add(a, uint32(l0)+944))
		ad = b3 - 4
		b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
		ae = b4 - 1
		*(*int32)(unsafe.Add(a, uint32(ad))) = ae
		if ae != 0 {
		} else {
			b5 = *(*int32)(unsafe.Add(a, uint32(l0)+944))
			af = b5 - 4
			if af == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, af)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = 25837860
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+868)))
	if b6&4 == 0 {
	} else {
		b7 = *(*int32)(unsafe.Add(a, uint32(l0)+880))
		ag = b7 - 4
		b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
		ah = b8 - 1
		*(*int32)(unsafe.Add(a, uint32(ag))) = ah
		if ah != 0 {
		} else {
			b9 = *(*int32)(unsafe.Add(a, uint32(l0)+880))
			ai = b9 - 4
			if ai == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ai)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = 25837860
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+804)))
	if ca&4 == 0 {
	} else {
		cb = *(*int32)(unsafe.Add(a, uint32(l0)+816))
		aj = cb - 4
		cc = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = cc - 1
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		if ak != 0 {
		} else {
			cd = *(*int32)(unsafe.Add(a, uint32(l0)+816))
			al = cd - 4
			if al == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, al)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = 25886168
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	if ce&4 == 0 {
	} else {
		cf = *(*int32)(unsafe.Add(a, uint32(l0)+744))
		am = cf - 4
		cg = *(*int32)(unsafe.Add(a, uint32(am)))
		an = cg - 1
		*(*int32)(unsafe.Add(a, uint32(am))) = an
		if an != 0 {
		} else {
			ch = *(*int32)(unsafe.Add(a, uint32(l0)+744))
			ao = ch - 4
			if ao == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ao)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = 25837860
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+668)))
	if ci&4 == 0 {
	} else {
		cj = *(*int32)(unsafe.Add(a, uint32(l0)+680))
		ap = cj - 4
		ck = *(*int32)(unsafe.Add(a, uint32(ap)))
		aq = ck - 1
		*(*int32)(unsafe.Add(a, uint32(ap))) = aq
		if aq != 0 {
		} else {
			cl = *(*int32)(unsafe.Add(a, uint32(l0)+680))
			ar = cl - 4
			if ar == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ar)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = 25837860
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+604)))
	if cm&4 == 0 {
	} else {
		cn = *(*int32)(unsafe.Add(a, uint32(l0)+616))
		as = cn - 4
		co = *(*int32)(unsafe.Add(a, uint32(as)))
		at = co - 1
		*(*int32)(unsafe.Add(a, uint32(as))) = at
		if at != 0 {
		} else {
			cp = *(*int32)(unsafe.Add(a, uint32(l0)+616))
			au = cp - 4
			if au == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, au)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 25837860
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+540)))
	if cq&4 == 0 {
	} else {
		cr = *(*int32)(unsafe.Add(a, uint32(l0)+552))
		av = cr - 4
		cs = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = cs - 1
		*(*int32)(unsafe.Add(a, uint32(av))) = aw
		if aw != 0 {
		} else {
			ct = *(*int32)(unsafe.Add(a, uint32(l0)+552))
			ax = ct - 4
			if ax == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ax)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 25886168
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if cu&4 == 0 {
	} else {
		cv = *(*int32)(unsafe.Add(a, uint32(l0)+480))
		ay = cv - 4
		cw = *(*int32)(unsafe.Add(a, uint32(ay)))
		az = cw - 1
		*(*int32)(unsafe.Add(a, uint32(ay))) = az
		if az != 0 {
		} else {
			cx = *(*int32)(unsafe.Add(a, uint32(l0)+480))
			aA = cx - 4
			if aA == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aA)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 25837860
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if cy&4 == 0 {
	} else {
		cz = *(*int32)(unsafe.Add(a, uint32(l0)+416))
		aB = cz - 4
		cA = *(*int32)(unsafe.Add(a, uint32(aB)))
		aC = cA - 1
		*(*int32)(unsafe.Add(a, uint32(aB))) = aC
		if aC != 0 {
		} else {
			cB = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			aD = cB - 4
			if aD == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aD)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 25837860
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if cC&4 == 0 {
	} else {
		cD = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		aE = cD - 4
		cE = *(*int32)(unsafe.Add(a, uint32(aE)))
		aF = cE - 1
		*(*int32)(unsafe.Add(a, uint32(aE))) = aF
		if aF != 0 {
		} else {
			cF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			aG = cF - 4
			if aG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 25837860
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cG&4 == 0 {
	} else {
		cH = *(*int32)(unsafe.Add(a, uint32(l0)+288))
		aH = cH - 4
		cI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aI = cI - 1
		*(*int32)(unsafe.Add(a, uint32(aH))) = aI
		if aI != 0 {
		} else {
			cJ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
			aJ = cJ - 4
			if aJ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aJ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25886168
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if cK&4 == 0 {
	} else {
		cL = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		aK = cL - 4
		cM = *(*int32)(unsafe.Add(a, uint32(aK)))
		aL = cM - 1
		*(*int32)(unsafe.Add(a, uint32(aK))) = aL
		if aL != 0 {
		} else {
			cN = *(*int32)(unsafe.Add(a, uint32(l0)+216))
			aM = cN - 4
			if aM == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aM)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 25837860
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cO&4 == 0 {
	} else {
		cP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		aN = cP - 4
		cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
		aO = cQ - 1
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		if aO != 0 {
		} else {
			cR = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			aP = cR - 4
			if aP == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aP)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25837860
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if cS&4 == 0 {
	} else {
		cT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		aQ = cT - 4
		cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aR = cU - 1
		*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
		if aR != 0 {
		} else {
			cV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			aS = cV - 4
			if aS == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aS)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cW&4 == 0 {
	} else {
		cX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		aT = cX - 4
		cY = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = cY - 1
		*(*int32)(unsafe.Add(a, uint32(aT))) = aU
		if aU != 0 {
		} else {
			cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			aV = cZ - 4
			if aV == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aV)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, c1, c, Y, c2, bf, u, v, c3, Z, w, c4, bg, c5, aa, x int32
	var bh, bi, bj, c6, F, c7, bk, bl, y, c8, bm, G, ab, H, c9, bn int32
	var I, J, z, da, db, h, d, bo, ac, K, L, bp, bq, N, O, e int32
	var br, bs, dc, ad, bt, ae, af, ag, bu, ah, ai, dd, de, aj, df, dg int32
	var dh, di, dj, ak, dk, bv, A, bw, P, bx, Q, al, g, by, bz, dl int32
	var q, R, am, bA, an, ao, ap, aq, ar, bB, as, at, au, av, aw, ax int32
	var bC, bD, ay, az, aA, aB, aC, aD, bE, aE, aF, dm, dn, aG, do, dp int32
	var dq, dr, bF, bG, ds, l, B, dt, C, S, aH, bH, aI, bI, du, aJ int32
	var aK, bJ, aL, dv, aM, bK, bL, i, j, bM, dw, bN, dx, bO, T, aN int32
	var dy, bP, aO, dz, dA, aP, bQ, bR, bS, dB, aQ, bT, dC, bU, bV, dD int32
	var bW, bX, dE, aR, bY, dF, bZ, b0, dG, b1, b2, b3, dH, aS, b4, dI int32
	var b5, b6, dJ, b7, aT, U, b8, dK, aU, n, b9, ca, cb, cc, r, aV int32
	var dL, aW, aX, dM, cd, ce, cf, aY, aZ, cg, ch, ci, cj, ck, D, cl int32
	var dN, dO, a0, V, cm, dP, a1, o, cn, co, cp, cq, s, a2, dQ, a3 int32
	var a4, dR, cr, cs, ct, a5, a6, cu, cv, cw, cx, cy, E, cz, dS, dT int32
	var dU, dV, cA, dW, cB, dX, cC, dY, t, dZ, cD, cE, d0, cF, d1, W int32
	var d2 int32
	var f, cG, d3, p, cH, a7, a8, cI, cJ, cK, cL, cM, k, cN, d4, X int64
	var cO, a9, cP, ba, bb, cQ, cR, cS, cT, cU, cV, bc, bd, cW, cX, cY int64
	var cZ, c0 int64
	var d5, d6, d7, d8 float64
	_, _, _ = c6, da, d2
	be = 0
	c1 = m.G0
	c = c1 - 96
	m.G0 = c
	Y = l1 + 6
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	u = base.I32_extend16_s(bf)
	if u < be {
		goto t
	}
	v = u >> 5
u:
	if v <= 0 {
		t = u
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bf&2 != 0 {
		goto v
	}
	Z = c3
w:
	w = be
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(Z+w))))
	if c4 != 58 {
		goto y
	}
	if w == -2 {
		t = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(c5)
	aa = 0
	x = w >> 1
	if x < v {
		goto z
	}
	bh = v
A:
	bi = 0
	if bi <= x {
		goto B
	}
	bj = bi
C:
	m.StepsLeft = b - 1
	c6 = Fn8759(m, c+32, aa, aa, Z, aa, bj)
	a = m.M
	b = m.StepsLeft
	F = x + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	bl = base.I32_extend16_s(bk)
	if bl < 0 {
		goto D
	}
	y = bl >> 5
E:
	if base.B2i32(y <= F)|base.B2i32(uint32(y) <= uint32(F)) != 0 {
		J = F
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bk&2 != 0 {
		goto F
	}
	bm = c8
G:
	G = F
	ab = x<<1 + bm + 2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(H) <= 255 {
		goto I
	}
	bn = 65535
	if base.B2i32(uint32((H-8234)&bn) < 65508)|base.B2i32(uint32((H-8208)&bn) < 24) != 0 {
		J = G
		goto i
	}
J:
	I = G + 1
	if base.B2i32(I < y)&base.B2i32(uint32(I) < uint32(y)) != 0 {
		G = I
		ab = ab + 2
		goto H
	}
	J = I
i:
	z = 0
	m.StepsLeft = b - 1
	da = Fn8759(m, l1, z, J, z, z, z)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if h < z {
		goto K
	}
	d = h >> 5
L:
	if d == 0 {
		goto M
	}
	ac = c + 38
	K = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h&2 != 0 {
		goto N
	}
	L = K
O:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(L+d<<1-2))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if base.B2i32(bp == 120)|base.B2i32(9 < uint32((bq-48)&65535)) != 0 {
		T = bq
		aN = bp
		goto l
	}
	if 0 < d {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bF = 0
	bG = 32
Q:
	ds = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(ds)
	l = bF
	B = bG
d:
	if B != 62 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	C = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if C < 0 {
		goto R
	}
	S = C >> 5
S:
	if S <= l {
		goto a
	}
	aH = S - l
	if uint32(aH) <= uint32(S) {
		goto T
	}
	bH = 0
U:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if C&2 != 0 {
		goto V
	}
	bI = aI
W:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	aJ = du
	aK = l<<1 + bI
	bJ = aH
	aL = bH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		i = C
		j = aI
		goto b
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(dv != 62)|base.B2i32(base.I32_extend16_s(aJ) <= 0) != 0 {
		i = C
		j = aI
		goto b
	}
	aM = 1
	bK = aJ - aM
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bK)
	bL = bJ - aM
	if bL != 0 {
		aJ = bK
		aK = aK + 2
		bJ = bL
		aL = aL - aM
		goto X
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dU&4 == 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cA = dV - 4
	dW = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = dW - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cC = dX - 4
	if cC == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
j:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = dY
h:
	if uint32(t&65535) < 32 {
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = base.I32_extend16_s(t)
	if cD < 0 {
		goto Y
	}
	cE = cD >> 5
Z:
	if cE == 0 {
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto aa
	}
	cF = d0
ab:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if d1 != 39 {
		goto c
	}
	W = 0
	m.StepsLeft = b - 1
	d2 = Fn8759(m, l1, W, 1, W, W, W)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
t:
	v = c2
	goto u
v:
	Z = Y
	goto w
y:
	bg = w + 2
	if v<<1 != bg {
		w = bg
		goto x
	}
	t = u
	goto h
z:
	bh = x
	goto A
B:
	bj = bh
	goto C
D:
	y = c7
	goto E
F:
	bm = Y
	goto G
I:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[94]))))
	if c9&4 != 0 {
		goto J
	}
	J = G
	goto i
l:
	if h&1 != 0 {
		goto m
	}
	if d <= 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h&2 != 0 {
		goto ac
	}
	bP = dy
ad:
	aO = d>>31&d<<1 + bP
	if aO == 25896676 {
		goto e
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if dz != 45 {
		goto m
	}
	if uint32(d) < 2 {
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+2)))
	if dA == 120 {
		goto e
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25896676
	if d != 3 {
		goto a
	}
ae:
	aP = c + 40
	bQ = 65535
	bR = base.B2i32(aN&bQ != 120)
	if bR|base.B2i32(T&bQ != 48) == 0 {
		goto af
	}
	if base.B2i32(T&65535 != 120)|bR == 0 {
		goto ag
	}
	b2 = 65535
	if base.B2i32(aN&b2 != 48)|base.B2i32(T&b2 != 120) == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25896682
	aT = c + 32
	U = 3
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+4)))
	if b8&1 != 0 {
		D = 255
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.I32_extend16_s(b8)
	if aU < 0 {
		goto ai
	}
	n = aU >> 5
aj:
	b9 = n & (n >> 31)
	ca = n - b9
	if n < ca {
		goto ak
	}
	cb = ca
al:
	cc = 0
	if cc <= n {
		goto am
	}
	r = cc
an:
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aV == 0 {
		goto ao
	}
	dL = base.B2i32(r < U)
	aW = base.B2i32(U < r) - dL
	if r < U {
		goto ap
	}
	aX = U
aq:
	if aX <= 0 {
		D = aW
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if aU&2 != 0 {
		goto ar
	}
	cd = dM
as:
	ce = b9<<1 + cd
	if ce == aV {
		D = aW
		goto f
	}
	cf = aX + 1
	aY = ce
	aZ = aV
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cg == ch {
		goto au
	}
	D = int32(uint32(cg-ch)>>15) | 1
f:
	cl = base.I32_extend8_s(D)
av:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dN
	if cl == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25896690
	a0 = c + 32
	V = 3
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+4)))
	if cm&1 != 0 {
		E = 255
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.I32_extend16_s(cm)
	if a1 < 0 {
		goto ax
	}
	o = a1 >> 5
ay:
	cn = o & (o >> 31)
	co = o - cn
	if o < co {
		goto az
	}
	cp = co
aA:
	cq = 0
	if cq <= o {
		goto aB
	}
	s = cq
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if a2 == 0 {
		goto aD
	}
	dQ = base.B2i32(s < V)
	a3 = base.B2i32(V < s) - dQ
	if s < V {
		goto aE
	}
	a4 = V
aF:
	if a4 <= 0 {
		E = a3
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a1&2 != 0 {
		goto aG
	}
	cr = dR
aH:
	cs = cn<<1 + cr
	if cs == a2 {
		E = a3
		goto g
	}
	ct = a4 + 1
	a5 = cs
	a6 = a2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cu == cv {
		goto aJ
	}
	E = int32(uint32(cu-cv)>>15) | 1
g:
	cz = base.I32_extend8_s(E)
aK:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dS
	if cz != 0 {
		goto a
	}
	dT = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -5
	goto a
K:
	d = db
	goto L
M:
	bo = 65535
	T = bo
	aN = bo
	goto l
N:
	L = ac
	goto O
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	if i&4 == 0 {
		goto c
	}
	bM = j - 4
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dw - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = dx - 4
	if bO == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	if p <= 0 {
		bF = d
		bG = e
		goto Q
	}
	cV = 10
	m.StepsLeft = b - 1
	d8 = Fn5608(m, base.F64_convert_i64_u(p))
	a = m.M
	b = m.StepsLeft
	aB = base.I32_trunc_sat_f64_s(base.F64_div(d8, float64(2.302585092994046)))
	if aB&1 != 0 {
		goto aM
	}
	bc = cV
aN:
	aC = aB + 1
	if 2 <= uint32(aC&65535) {
		goto aO
	}
	c0 = bc
aP:
	if p < c0 {
		goto aQ
	}
	aE = aC
aR:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aF != 0 {
		goto aS
	}
aT:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aG == 0 {
		l = d
		B = e
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	m.StepsLeft = b - 1
	m.T0[dr].(func(*base.Module, int32, int32, int32, int32))(m, aG, do, dp, l2)
	a = m.M
	b = m.StepsLeft
	l = d
	B = e
	goto d
P:
	N = 2
	O = 0
	f = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(N+L-2))))
	br = e - 48
	if uint32(br&65535) <= 9 {
		goto aV
	}
	bs = e - 47
	if base.B2i32(bs == 0)|base.B2i32(bs == 15) != 0 {
		goto aW
	}
	if uint32(e) <= 255 {
		goto aX
	}
	if 27 < uint32((e-8206)&65535) {
		ad = 0
		goto n
	}
	ad = base.B2i32(uint32((e-8232)&65535) < 65512)
n:
	if ad != 0 {
		p = f
		goto o
	}
	if e&65533 != 44 {
		i = h
		j = K
		goto b
	}
	p = f
o:
	bt = O + 1
	if bt != d {
		N = N + 2
		O = bt
		f = p
		goto aU
	}
	goto aL
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	if 0 < f {
		goto aY
	}
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(dj)
p:
	if e != 47 {
		goto aZ
	}
	ak = O + 1
	if ak < d {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	aq = ak
	ar = 47
a1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bB != 0 {
		as = bB
		at = aq
		au = ar
		goto q
	}
	ay = aq
	az = ar
	aA = 0
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(aA)
	l = ay
	B = az
	goto d
aV:
	cG = base.I64_extend_i32_u(br)
	if 0 < f {
		goto a2
	}
	if f < -922337203685477580 {
		i = h
		j = K
		goto b
	}
a3:
	p = f*10 + cG
	goto o
a2:
	d3 = base.I64_div_u_s(cG^9223372036854775806, int64(10))
	if uint64(f) <= uint64(d3) {
		goto a3
	}
	i = h
	j = K
	goto b
aX:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
	ad = int32(uint32(dc&4) >> 2)
	goto n
aY:
	cH = 10
	m.StepsLeft = b - 1
	d5 = Fn5608(m, base.F64_convert_i64_u(f))
	a = m.M
	b = m.StepsLeft
	ae = base.I32_trunc_sat_f64_s(base.F64_div(d5, float64(2.302585092994046)))
	if ae&1 != 0 {
		goto a4
	}
	a7 = cH
a5:
	af = ae + 1
	if 2 <= uint32(af&65535) {
		goto a6
	}
	cM = a7
a7:
	if f < cM {
		goto a8
	}
	ah = af
a9:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ai != 0 {
		goto ba
	}
bb:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aj == 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, int32, int32, int32))(m, aj, df, dg, l2)
	a = m.M
	b = m.StepsLeft
	goto p
a4:
	a7 = 1
	goto a5
a6:
	ag = af
	a8 = cH
	cI = a7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = a8 * a8
	if ag&2 != 0 {
		goto bd
	}
	cK = 1
be:
	cL = cK * cI
	bu = ag & 65535
	if 3 < uint32(bu) {
		ag = int32(uint32(bu) >> 1)
		a8 = cJ
		cI = cL
		goto bc
	}
	cM = cL
	goto a7
bd:
	cK = cJ
	goto be
a8:
	ah = ae
	goto a9
ba:
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	m.StepsLeft = b - 1
	m.T0[de].(func(*base.Module, int32, int32, int32, int32))(m, ai, 10, base.I32_extend16_s(ah), l2)
	a = m.M
	b = m.StepsLeft
	goto bb
aZ:
	l = O
	B = e
	goto d
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if a9 <= 0 {
		ay = at
		az = au
		aA = 0
		goto r
	}
	cP = base.I64_extend_i32_u(as)
	m.StepsLeft = b - 1
	d6 = Fn5608(m, base.F64_convert_i64_u(a9))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d7 = Fn5608(m, base.F64_convert_i32_s(as))
	a = m.M
	b = m.StepsLeft
	av = base.I32_trunc_sat_f64_s(base.F64_div(d6, d7))
	if av&1 != 0 {
		goto bf
	}
	ba = cP
bg:
	aw = av + 1
	if 2 <= uint32(aw&65535) {
		goto bh
	}
	cU = ba
bi:
	if a9 < cU {
		goto bj
	}
	bD = aw
bk:
	ay = at
	az = au
	aA = bD
	goto r
a0:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	A = base.I32_extend16_s(bv)
	if A < 0 {
		goto bl
	}
	bw = A >> 5
bm:
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bv&2 != 0 {
		goto bn
	}
	bx = P
bo:
	Q = ak
	al = bx + N
	k = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw) <= uint32(Q) {
		q = 65535
		R = 0
		goto k
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	by = g - 48
	if uint32(by&65535) <= 9 {
		goto bq
	}
	bz = 62
	if g == bz {
		goto br
	}
	if uint32(g) <= 255 {
		goto bs
	}
	if 27 < uint32((g-8206)&65535) {
		q = g
		R = 0
		goto k
	}
	q = g
	R = base.B2i32(uint32((g-8232)&65535) < 65512)
k:
	if R != 0 {
		am = q
		X = k
		goto s
	}
	if q&65533 != 44 {
		i = A
		j = P
		goto b
	}
	am = q
	X = k
s:
	bA = Q + 1
	if d != bA {
		Q = bA
		al = al + 2
		k = X
		goto bp
	}
	an = d
	ao = am
	cO = X
bt:
	ap = base.I32_wrap_i64(cO)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	if ap != 0 {
		as = ap
		at = an
		au = ao
		goto q
	}
	aq = an
	ar = ao
	goto a1
bl:
	bw = dk
	goto bm
bn:
	bx = ac
	goto bo
bq:
	cN = base.I64_extend_i32_u(by)
	if 0 < k {
		goto bu
	}
	if k < -922337203685477580 {
		i = A
		j = P
		goto b
	}
bv:
	am = g
	X = k*10 + cN
	goto s
bu:
	d4 = base.I64_div_u_s(cN^9223372036854775806, int64(10))
	if uint64(d4) < uint64(k) {
		i = A
		j = P
		goto b
	}
	goto bv
br:
	an = Q
	ao = bz
	cO = k
	goto bt
bs:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	q = g
	R = int32(uint32(dl&4) >> 2)
	goto k
bf:
	ba = 1
	goto bg
bh:
	ax = aw
	bb = cP
	cQ = ba
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = bb * bb
	if ax&2 != 0 {
		goto bx
	}
	cS = 1
by:
	cT = cS * cQ
	bC = ax & 65535
	if 3 < uint32(bC) {
		ax = int32(uint32(bC) >> 1)
		bb = cR
		cQ = cT
		goto bw
	}
	cU = cT
	goto bi
bx:
	cS = cR
	goto by
bj:
	bD = av
	goto bk
aM:
	bc = 1
	goto aN
aO:
	aD = aC
	bd = cV
	cW = bc
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = bd * bd
	if aD&2 != 0 {
		goto bA
	}
	cY = 1
bB:
	cZ = cY * cW
	bE = aD & 65535
	if 3 < uint32(bE) {
		aD = int32(uint32(bE) >> 1)
		bd = cX
		cW = cZ
		goto bz
	}
	c0 = cZ
	goto aP
bA:
	cY = cX
	goto bB
aQ:
	aE = aB
	goto aR
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(aF)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+16))
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int32, int32, int32, int32))(m, aF, 10, base.I32_extend16_s(aE), l2)
	a = m.M
	b = m.StepsLeft
	goto aT
R:
	S = dt
	goto S
T:
	bH = aH
	goto U
V:
	bI = ac
	goto W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25896676
	switch d - 2 {
	case 0:
		goto bC
	case 1:
		goto ae
	default:
		goto a
	}
ac:
	bP = c + 38
	goto ad
bC:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto a
af:
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3
	dB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if aQ < bS {
		goto bD
	}
	bT = aQ >> 5
bE:
	if 2 <= uint32(bT) {
		goto bF
	}
	bW = 65535
bG:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bW)
	goto a
bD:
	bT = dB
	goto bE
bF:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = 2
	if aQ&bU != 0 {
		goto bH
	}
	bV = dC + bU
bI:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bW = dD
	goto bG
bH:
	bV = aP
	goto bI
ag:
	bX = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	dE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if aR < bX {
		goto bJ
	}
	bY = aR >> 5
bK:
	if 2 <= uint32(bY) {
		goto bL
	}
	b1 = 65535
bM:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(b1)
	goto a
bJ:
	bY = dE
	goto bK
bL:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = 2
	if aR&bZ != 0 {
		goto bN
	}
	b0 = dF + bZ
bO:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	b1 = dG
	goto bM
bN:
	b0 = aP
	goto bO
ah:
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if aS < b3 {
		goto bP
	}
	b4 = aS >> 5
bQ:
	if 2 <= uint32(b4) {
		goto bR
	}
	b7 = 65535
bS:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(b7)
	goto a
bP:
	b4 = dH
	goto bQ
bR:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b5 = 2
	if aS&b5 != 0 {
		goto bT
	}
	b6 = dI + b5
bU:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	b7 = dJ
	goto bS
bT:
	b6 = aP
	goto bU
ai:
	n = dK
	goto aj
ak:
	cb = n
	goto al
am:
	r = cb
	goto an
ao:
	cl = base.I32_extend8_s(base.B2i32(r != 0))
	goto av
ap:
	aX = r
	goto aq
ar:
	cd = c + 38
	goto as
au:
	ci = 2
	cj = 1
	ck = cf - cj
	if cj < ck {
		cf = ck
		aY = aY + ci
		aZ = aZ + ci
		goto at
	}
	D = aW
	goto f
aw:
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(dO)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -6
	goto a
ax:
	o = dP
	goto ay
az:
	cp = o
	goto aA
aB:
	s = cp
	goto aC
aD:
	cz = base.I32_extend8_s(base.B2i32(s != 0))
	goto aK
aE:
	a4 = s
	goto aF
aG:
	cr = c + 38
	goto aH
aJ:
	cw = 2
	cx = 1
	cy = ct - cx
	if cx < cy {
		ct = cy
		a5 = a5 + cw
		a6 = a6 + cw
		goto aI
	}
	E = a3
	goto g
Y:
	cE = dZ
	goto Z
aa:
	cF = Y
	goto ab
}
func Fn10314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP int64
	var aQ, aR, q, aS, r, aT, s, c, t, u, v, aU, aV, aW, aX, aY int32
	var aZ, w, a0, x, a1, y, d, z, A, B, a2, a3, a4, a5, a6, a7 int32
	var a8, C, a9, D, ba, E, e, F, G, H, bb, bc, bd, be, bf, bg int32
	var I, bh, J, bi, K, f, L, N, O, bj, bk, bl, bm, bn, bo, P int32
	var bp, Q, bq, R, g, S, T, U, br, bs, bt, bu, bv, bw, V, bx int32
	var W, by, X, h, Y, Z, aa, bz, bA, bB, bC, bD, bE, ab, bF, ac int32
	var bG, ad, i, ae, af, ag, bH, bI, bJ, bK, bL, bM, ah, bN, ai, bO int32
	var aj, j, ak, al, am, bP, bQ, bR, bS, bT, bU, an, bV, ao, bW, ap int32
	var k, aq, ar, as, bX, bY, bZ, b0, b1, b2, at, b3, au, b4, av, l int32
	var aw, ax, ay, b5, b6, b7, b8, b9, ca, az, cb, aA, cc, aB, n, aC int32
	var aD, aE, cd, ce, cf, cg, ch, ci, aF, cj, aG, ck, aH, o, aI, aJ int32
	var aK, cl, cm, cn, co, cp, aL, cq, cr, aM, p, aN, aO, cs, ct int32
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aQ&4 == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		q = aR - 4
		aS = *(*int32)(unsafe.Add(a, uint32(q)))
		r = aS - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			s = aT - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	t = base.I32_extend16_s(c)
	if c&2 != 0 {
		if l0 == l1 {
		} else {
			u = t >> 5 << 1
			if u == 0 {
			} else {
				v = 18
				base.MemoryCopy(m, l0+v, l1+v, u)
			}
		}
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aU
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aV
		if t < 0 {
			aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW
		} else {
		}
		aX = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(aX)
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aY&4 == 0 {
	} else {
		aZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		w = aZ - 4
		a0 = *(*int32)(unsafe.Add(a, uint32(w)))
		x = a0 - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			a1 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			y = a1 - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+80)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(d)
	z = base.I32_extend16_s(d)
	if d&2 != 0 {
		if l0 == l1 {
		} else {
			A = z >> 5 << 1
			if A == 0 {
			} else {
				B = 82
				base.MemoryCopy(m, l0+B, l1+B, A)
			}
		}
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a2
		a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a3
		if z < 0 {
			a4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
		} else {
		}
		a5 = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+80)) = uint16(a5)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if a7&4 == 0 {
	} else {
		a8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		C = a8 - 4
		a9 = *(*int32)(unsafe.Add(a, uint32(C)))
		D = a9 - 1
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		if D != 0 {
		} else {
			ba = *(*int32)(unsafe.Add(a, uint32(l0)+160))
			E = ba - 4
			if E == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(e)
	F = base.I32_extend16_s(e)
	if e&2 != 0 {
		if l0 == l1 {
		} else {
			G = F >> 5 << 1
			if G == 0 {
			} else {
				H = 150
				base.MemoryCopy(m, l0+H, l1+H, G)
			}
		}
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(l1)+160))
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bb
		bc = *(*int32)(unsafe.Add(a, uint32(l1)+156))
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bc
		if F < 0 {
			bd = *(*int32)(unsafe.Add(a, uint32(l1)+152))
			*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bd
		} else {
		}
		be = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(be)
		*(*int64)(unsafe.Add(a, uint32(l1)+156)) = 0
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if bf&4 == 0 {
	} else {
		bg = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		I = bg - 4
		bh = *(*int32)(unsafe.Add(a, uint32(I)))
		J = bh - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			bi = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			K = bi - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+212)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+212)) = uint16(f)
	L = base.I32_extend16_s(f)
	if f&2 != 0 {
		if l0 == l1 {
		} else {
			N = L >> 5 << 1
			if N == 0 {
			} else {
				O = 214
				base.MemoryCopy(m, l0+O, l1+O, N)
			}
		}
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+224))
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bj
		bk = *(*int32)(unsafe.Add(a, uint32(l1)+220))
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bk
		if L < 0 {
			bl = *(*int32)(unsafe.Add(a, uint32(l1)+216))
			*(*int32)(unsafe.Add(a, uint32(l0)+216)) = bl
		} else {
		}
		bm = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+212)) = uint16(bm)
		*(*int64)(unsafe.Add(a, uint32(l1)+220)) = 0
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bn&4 == 0 {
	} else {
		bo = *(*int32)(unsafe.Add(a, uint32(l0)+288))
		P = bo - 4
		bp = *(*int32)(unsafe.Add(a, uint32(P)))
		Q = bp - 1
		*(*int32)(unsafe.Add(a, uint32(P))) = Q
		if Q != 0 {
		} else {
			bq = *(*int32)(unsafe.Add(a, uint32(l0)+288))
			R = bq - 4
			if R == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+276)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(g)
	S = base.I32_extend16_s(g)
	if g&2 != 0 {
		if l0 == l1 {
		} else {
			T = S >> 5 << 1
			if T == 0 {
			} else {
				U = 278
				base.MemoryCopy(m, l0+U, l1+U, T)
			}
		}
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(l1)+288))
		*(*int32)(unsafe.Add(a, uint32(l0)+288)) = br
		bs = *(*int32)(unsafe.Add(a, uint32(l1)+284))
		*(*int32)(unsafe.Add(a, uint32(l0)+284)) = bs
		if S < 0 {
			bt = *(*int32)(unsafe.Add(a, uint32(l1)+280))
			*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bt
		} else {
		}
		bu = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+276)) = uint16(bu)
		*(*int64)(unsafe.Add(a, uint32(l1)+284)) = 0
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if bv&4 == 0 {
	} else {
		bw = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		V = bw - 4
		bx = *(*int32)(unsafe.Add(a, uint32(V)))
		W = bx - 1
		*(*int32)(unsafe.Add(a, uint32(V))) = W
		if W != 0 {
		} else {
			by = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			X = by - 4
			if X == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, X)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+340)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(h)
	Y = base.I32_extend16_s(h)
	if h&2 != 0 {
		if l0 == l1 {
		} else {
			Z = Y >> 5 << 1
			if Z == 0 {
			} else {
				aa = 342
				base.MemoryCopy(m, l0+aa, l1+aa, Z)
			}
		}
	} else {
		bz = *(*int32)(unsafe.Add(a, uint32(l1)+352))
		*(*int32)(unsafe.Add(a, uint32(l0)+352)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(l1)+348))
		*(*int32)(unsafe.Add(a, uint32(l0)+348)) = bA
		if Y < 0 {
			bB = *(*int32)(unsafe.Add(a, uint32(l1)+344))
			*(*int32)(unsafe.Add(a, uint32(l0)+344)) = bB
		} else {
		}
		bC = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+340)) = uint16(bC)
		*(*int64)(unsafe.Add(a, uint32(l1)+348)) = 0
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if bD&4 == 0 {
	} else {
		bE = *(*int32)(unsafe.Add(a, uint32(l0)+416))
		ab = bE - 4
		bF = *(*int32)(unsafe.Add(a, uint32(ab)))
		ac = bF - 1
		*(*int32)(unsafe.Add(a, uint32(ab))) = ac
		if ac != 0 {
		} else {
			bG = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			ad = bG - 4
			if ad == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ad)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+404)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(i)
	ae = base.I32_extend16_s(i)
	if i&2 != 0 {
		if l0 == l1 {
		} else {
			af = ae >> 5 << 1
			if af == 0 {
			} else {
				ag = 406
				base.MemoryCopy(m, l0+ag, l1+ag, af)
			}
		}
	} else {
		bH = *(*int32)(unsafe.Add(a, uint32(l1)+416))
		*(*int32)(unsafe.Add(a, uint32(l0)+416)) = bH
		bI = *(*int32)(unsafe.Add(a, uint32(l1)+412))
		*(*int32)(unsafe.Add(a, uint32(l0)+412)) = bI
		if ae < 0 {
			bJ = *(*int32)(unsafe.Add(a, uint32(l1)+408))
			*(*int32)(unsafe.Add(a, uint32(l0)+408)) = bJ
		} else {
		}
		bK = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+404)) = uint16(bK)
		*(*int64)(unsafe.Add(a, uint32(l1)+412)) = 0
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if bL&4 == 0 {
	} else {
		bM = *(*int32)(unsafe.Add(a, uint32(l0)+480))
		ah = bM - 4
		bN = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = bN - 1
		*(*int32)(unsafe.Add(a, uint32(ah))) = ai
		if ai != 0 {
		} else {
			bO = *(*int32)(unsafe.Add(a, uint32(l0)+480))
			aj = bO - 4
			if aj == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aj)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+468)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(j)
	ak = base.I32_extend16_s(j)
	if j&2 != 0 {
		if l0 == l1 {
		} else {
			al = ak >> 5 << 1
			if al == 0 {
			} else {
				am = 470
				base.MemoryCopy(m, l0+am, l1+am, al)
			}
		}
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(l1)+480))
		*(*int32)(unsafe.Add(a, uint32(l0)+480)) = bP
		bQ = *(*int32)(unsafe.Add(a, uint32(l1)+476))
		*(*int32)(unsafe.Add(a, uint32(l0)+476)) = bQ
		if ak < 0 {
			bR = *(*int32)(unsafe.Add(a, uint32(l1)+472))
			*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bR
		} else {
		}
		bS = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+468)) = uint16(bS)
		*(*int64)(unsafe.Add(a, uint32(l1)+476)) = 0
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if bT&4 == 0 {
	} else {
		bU = *(*int32)(unsafe.Add(a, uint32(l0)+544))
		an = bU - 4
		bV = *(*int32)(unsafe.Add(a, uint32(an)))
		ao = bV - 1
		*(*int32)(unsafe.Add(a, uint32(an))) = ao
		if ao != 0 {
		} else {
			bW = *(*int32)(unsafe.Add(a, uint32(l0)+544))
			ap = bW - 4
			if ap == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ap)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+532)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+532)) = uint16(k)
	aq = base.I32_extend16_s(k)
	if k&2 != 0 {
		if l0 == l1 {
		} else {
			ar = aq >> 5 << 1
			if ar == 0 {
			} else {
				as = 534
				base.MemoryCopy(m, l0+as, l1+as, ar)
			}
		}
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(l1)+544))
		*(*int32)(unsafe.Add(a, uint32(l0)+544)) = bX
		bY = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = bY
		if aq < 0 {
			bZ = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			*(*int32)(unsafe.Add(a, uint32(l0)+536)) = bZ
		} else {
		}
		b0 = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+532)) = uint16(b0)
		*(*int64)(unsafe.Add(a, uint32(l1)+540)) = 0
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+596)))
	if b1&4 == 0 {
	} else {
		b2 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
		at = b2 - 4
		b3 = *(*int32)(unsafe.Add(a, uint32(at)))
		au = b3 - 1
		*(*int32)(unsafe.Add(a, uint32(at))) = au
		if au != 0 {
		} else {
			b4 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
			av = b4 - 4
			if av == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, av)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+596)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+596)) = uint16(l)
	aw = base.I32_extend16_s(l)
	if l&2 != 0 {
		if l0 == l1 {
		} else {
			ax = aw >> 5 << 1
			if ax == 0 {
			} else {
				ay = 598
				base.MemoryCopy(m, l0+ay, l1+ay, ax)
			}
		}
	} else {
		b5 = *(*int32)(unsafe.Add(a, uint32(l1)+608))
		*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b5
		b6 = *(*int32)(unsafe.Add(a, uint32(l1)+604))
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = b6
		if aw < 0 {
			b7 = *(*int32)(unsafe.Add(a, uint32(l1)+600))
			*(*int32)(unsafe.Add(a, uint32(l0)+600)) = b7
		} else {
		}
		b8 = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+596)) = uint16(b8)
		*(*int64)(unsafe.Add(a, uint32(l1)+604)) = 0
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+660)))
	if b9&4 == 0 {
	} else {
		ca = *(*int32)(unsafe.Add(a, uint32(l0)+672))
		az = ca - 4
		cb = *(*int32)(unsafe.Add(a, uint32(az)))
		aA = cb - 1
		*(*int32)(unsafe.Add(a, uint32(az))) = aA
		if aA != 0 {
		} else {
			cc = *(*int32)(unsafe.Add(a, uint32(l0)+672))
			aB = cc - 4
			if aB == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aB)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+660)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+660)) = uint16(n)
	aC = base.I32_extend16_s(n)
	if n&2 != 0 {
		if l0 == l1 {
		} else {
			aD = aC >> 5 << 1
			if aD == 0 {
			} else {
				aE = 662
				base.MemoryCopy(m, l0+aE, l1+aE, aD)
			}
		}
	} else {
		cd = *(*int32)(unsafe.Add(a, uint32(l1)+672))
		*(*int32)(unsafe.Add(a, uint32(l0)+672)) = cd
		ce = *(*int32)(unsafe.Add(a, uint32(l1)+668))
		*(*int32)(unsafe.Add(a, uint32(l0)+668)) = ce
		if aC < 0 {
			cf = *(*int32)(unsafe.Add(a, uint32(l1)+664))
			*(*int32)(unsafe.Add(a, uint32(l0)+664)) = cf
		} else {
		}
		cg = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+660)) = uint16(cg)
		*(*int64)(unsafe.Add(a, uint32(l1)+668)) = 0
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+724)))
	if ch&4 == 0 {
	} else {
		ci = *(*int32)(unsafe.Add(a, uint32(l0)+736))
		aF = ci - 4
		cj = *(*int32)(unsafe.Add(a, uint32(aF)))
		aG = cj - 1
		*(*int32)(unsafe.Add(a, uint32(aF))) = aG
		if aG != 0 {
		} else {
			ck = *(*int32)(unsafe.Add(a, uint32(l0)+736))
			aH = ck - 4
			if aH == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aH)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+724)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+724)) = uint16(o)
	aI = base.I32_extend16_s(o)
	if o&2 != 0 {
		if l0 == l1 {
		} else {
			aJ = aI >> 5 << 1
			if aJ == 0 {
			} else {
				aK = 726
				base.MemoryCopy(m, l0+aK, l1+aK, aJ)
			}
		}
	} else {
		cl = *(*int32)(unsafe.Add(a, uint32(l1)+736))
		*(*int32)(unsafe.Add(a, uint32(l0)+736)) = cl
		cm = *(*int32)(unsafe.Add(a, uint32(l1)+732))
		*(*int32)(unsafe.Add(a, uint32(l0)+732)) = cm
		if aI < 0 {
			cn = *(*int32)(unsafe.Add(a, uint32(l1)+728))
			*(*int32)(unsafe.Add(a, uint32(l0)+728)) = cn
		} else {
		}
		co = 1
		*(*uint16)(unsafe.Add(a, uint32(l1)+724)) = uint16(co)
		*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+792)))
	if cp == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		if aL == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aL)
			a = m.M
			b = m.StepsLeft
		}
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+788))
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+792)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+792)) = uint8(cr)
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+784))
	p = l1 + 793
	if aM == p {
		aN = l0 + 793
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = aN
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+788))
		if aO == 0 {
		} else {
			base.MemoryCopy(m, aN, p, aO)
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = aM
		cs = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+792)) = uint8(cs)
		*(*int32)(unsafe.Add(a, uint32(l1)+788)) = 40
		*(*int32)(unsafe.Add(a, uint32(l1)+784)) = p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+836))
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = ct
	*(*int32)(unsafe.Add(a, uint32(l1)+836)) = 0
	m.StepsLeft = b
	return l0
}
func Fn10346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, o, y, bo, p, ak, al, z, S, am, T, bp, bq, br, U, bs int32
	var A, B, an, bt, C, ao, ap, V, bu, D, E, aq, F, ar, bv, W int32
	var bw, bx, h, by, bz, c, bA, bB, as, bC, at, bD, au, X, u, av int32
	var bE, aw, G, bF, bG, bH, ax, bI, ay, bJ, az, i, bK, bL, d, bM int32
	var bN, aA, bO, aB, bP, aC, Y, v, aD, bQ, aE, H, bR, bS, bT, aF int32
	var bU, aG, bV, aH, j, bW, bX, e, bY, bZ, aI, b0, aJ, b1, aK, Z int32
	var w, aL, b2, aM, I, b3, b4, b5, aN, b6, aO, b7, aP, k, b8, b9 int32
	var f, ca, cb, aQ, cc, aR, cd, aS, aa, ab, aT, ce, cf, aU, cg, aV int32
	var ch, aW, ci, cj, ck, l, cl, cm, g, cn, co, aX, cp, aY, cq, aZ int32
	var ac, ad, a0, cr, cs, a1, ct, a2, cu, a3, cv, cw, cx, a4, a5, a6 int32
	var J, ae, a7, af, cy, cz, cA, ag, cB, K, L, a8, cC, a9, N, ba int32
	var ah, cD, O, P, bb, Q, bc, cE, cF, bd, n, s, cG, t, be, bf int32
	var ai, bg, bh, cH, cI, bi, cJ, x, cK, bj, cL, R, bk, aj, cM, cN int32
	var cO, bl, cP, cQ, q, r, cR, cS, bm int32
	var cT, cU, cV, cW, cX int64
	_, _, _ = bu, cD, cQ
	bn = m.G0
	o = bn - 848
	m.G0 = o
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bo <= 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p < 0 {
		W = y
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)+68))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if al == 0 {
		goto A
	}
	T = al
B:
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, T, p)
	a = m.M
	b = m.StepsLeft
	ar = br
C:
	if ar != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = bv
t:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32, int32))(m, l0, W)
	a = m.M
	b = m.StepsLeft
d:
	switch l1 + 15 {
	case 0, 5, 6, 7, 8, 9:
		goto D
	default:
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if 1114111 < p {
		W = y
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if p < bs {
		F = 0
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = A - 1
	an = 2
	if base.B2i32(A == an)|base.B2i32(A < an) != 0 {
		F = B
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U+A<<2-8)))
	if bt <= p {
		F = B
		goto e
	}
	C = int32(uint32(B) >> 1)
	ao = 0
	ap = B
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+C<<2)))
	bu = base.B2i32(p < V)
	if p < V {
		goto M
	}
	D = C
N:
	if p < V {
		goto O
	}
	E = ap
P:
	aq = int32(uint32(D+E) >> 1)
	if D != aq {
		C = aq
		ao = D
		ap = E
		goto L
	}
	F = E
e:
	ar = F & 1
	goto C
A:
	z = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if S == 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if am == 0 {
		z = S + 4
		goto Q
	}
	T = am
	goto B
M:
	D = ao
	goto N
O:
	E = C
	goto P
f:
	m.G0 = o + 848
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bm
	goto f
a:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32, int32))(m, l0, r)
	a = m.M
	b = m.StepsLeft
	bm = q
	goto u
R:
	q = l2
	r = R
	goto a
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	m.StepsLeft = b - 1
	bl = Fn10363(m, o+8, cM, cN, cO, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn10314(m, bk+376, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cQ = Fn10310(m, bl)
	a = m.M
	b = m.StepsLeft
	q = l1
	r = cP
	goto a
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a4 == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a6 == 0 {
		goto S
	}
	af = a6
T:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, af, l2)
	a = m.M
	b = m.StepsLeft
	bc = cA
U:
	if bc == 0 {
		goto g
	}
	bm = l2
	goto u
E:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = b - 1
	g = Fn11031(m, o+8, cm, 25899256, 772, 14)
	a = m.M
	b = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+312)))
	if cn&4 == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+324))
	aX = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+324))
	aZ = cq - 4
	if aZ == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
h:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l)+312)) = uint16(ac)
	ad = base.I32_extend16_s(ac)
	if ac&2 != 0 {
		goto V
	}
	cX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+320)) = cX
	if ad < 0 {
		goto W
	}
X:
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+372)) = cx
b:
	q = -5
	r = l + 304
	goto a
F:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	m.StepsLeft = b - 1
	f = Fn11031(m, o+8, b9, 25899212, 196, 13)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+240)))
	if ca&4 == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+252))
	aQ = cb - 4
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cc - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)+252))
	aS = cd - 4
	if aS == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
i:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	*(*uint16)(unsafe.Add(a, uint32(k)+240)) = uint16(aa)
	ab = base.I32_extend16_s(aa)
	if aa&2 != 0 {
		goto Y
	}
	cW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+248)) = cW
	if ab < 0 {
		goto Z
	}
aa:
	cj = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = ck
c:
	q = -4
	r = k + 232
	goto a
G:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	m.StepsLeft = b - 1
	e = Fn11030(m, o+8, bX, 1, 25899344, 1796, 16)
	a = m.M
	b = m.StepsLeft
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+164)))
	if bY&4 == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+176))
	aI = bZ - 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+176))
	aK = b1 - 4
	if aK == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
j:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	*(*uint16)(unsafe.Add(a, uint32(j)+164)) = uint16(Z)
	w = base.I32_extend16_s(Z)
	if Z&2 != 0 {
		goto ab
	}
	cV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+172)) = cV
	if w < 0 {
		goto ac
	}
ad:
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	I = aM
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25898948
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+224)) = b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	*(*uint8)(unsafe.Add(a, uint32(j)+228)) = uint8(b4)
	if I&4 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = b7 - 4
	if aP == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
l:
	q = -3
	r = j + 156
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = b - 1
	d = Fn11030(m, o+8, bL, 1, 25899300, 452, 12)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+88)))
	if bM&4 == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+100))
	aA = bN - 4
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bO - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+100))
	aC = bP - 4
	if aC == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
m:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(Y)
	v = base.I32_extend16_s(Y)
	if Y&2 != 0 {
		goto ae
	}
	cU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = cU
	if v < 0 {
		goto af
	}
ag:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	H = aE
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25898948
	bR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(bS)
	if H&4 == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = bT - 4
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bU - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = bV - 4
	if aH == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
o:
	q = -2
	r = i + 80
	goto a
I:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	c = Fn11030(m, o+8, bz, 1, 25899080, 388, 11)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bA&4 == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	as = bB - 4
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bC - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	au = bD - 4
	if au == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
p:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(X)
	u = base.I32_extend16_s(X)
	if X&2 != 0 {
		goto ah
	}
	cT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = cT
	if u < 0 {
		goto ai
	}
aj:
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	G = aw
q:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = 25898948
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	*(*uint8)(unsafe.Add(a, uint32(h)+76)) = uint8(bG)
	if G&4 == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bI - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = bJ - 4
	if az == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
r:
	q = -1
	r = h + 4
	goto a
ah:
	if h == c-4 {
		G = u
		goto q
	}
	av = u >> 5 << 1
	if av == 0 {
		G = u
		goto q
	}
	base.MemoryCopy(m, h+14, c+10, av)
	G = u
	goto q
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bE
	goto aj
ae:
	if i == d-80 {
		H = v
		goto n
	}
	aD = v >> 5 << 1
	if aD == 0 {
		H = v
		goto n
	}
	base.MemoryCopy(m, i+90, d+10, aD)
	H = v
	goto n
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = bQ
	goto ag
ab:
	if j == e-156 {
		I = w
		goto k
	}
	aL = w >> 5 << 1
	if aL == 0 {
		I = w
		goto k
	}
	base.MemoryCopy(m, j+166, e+10, aL)
	I = w
	goto k
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = b2
	goto ad
Y:
	if k == f-232 {
		goto v
	}
	aT = ab >> 5 << 1
	if aT == 0 {
		goto v
	}
	base.MemoryCopy(m, k+242, f+10, aT)
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = 25898948
	ce = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = ce
	if ab&4 == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = ch - 4
	if aW == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto c
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+244)) = ci
	goto aa
V:
	if l == g-304 {
		goto w
	}
	a0 = ad >> 5 << 1
	if a0 == 0 {
		goto w
	}
	base.MemoryCopy(m, l+314, g+10, a0)
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(g))) = 25898948
	cr = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+372)) = cr
	if ad&4 == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = ct - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a2 != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = cu - 4
	if a3 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+316)) = cv
	goto X
g:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l2
	cF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cF {
		goto f
	}
	bd = 0
	n = cE + 1216
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == cG {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	x = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bj + 1
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(cL+bj<<2))) = x
	R = x
x:
	if R != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto f
ao:
	if 1114111 < l2 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l2 < cB {
		Q = 0
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = K - 1
	a8 = 2
	if base.B2i32(K == a8)|base.B2i32(K < a8) != 0 {
		Q = L
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag+K<<2-8)))
	if cC <= l2 {
		Q = L
		goto s
	}
	a9 = L
	N = int32(uint32(L) >> 1)
	ba = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+N<<2)))
	cD = base.B2i32(l2 < ah)
	if l2 < ah {
		goto aq
	}
	O = N
ar:
	if l2 < ah {
		goto as
	}
	P = a9
at:
	bb = int32(uint32(O+P) >> 1)
	if O != bb {
		a9 = P
		N = bb
		ba = O
		goto ap
	}
	Q = P
s:
	bc = Q & 1
	goto U
S:
	J = a5
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if ae == 0 {
		goto ao
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if a7 == 0 {
		J = ae + 4
		goto au
	}
	af = a7
	goto T
aq:
	O = ba
	goto ar
as:
	P = N
	goto at
ak:
	if s == 8 {
		goto av
	}
	t = s << 1
aw:
	if t <= 0 {
		R = bd
		goto x
	}
	be = t << 2
	if be == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	bf = Fn1061(m, be)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		R = bd
		goto x
	}
	ai = bf
ay:
	if s <= 0 {
		goto y
	}
	if uint32(s) < uint32(t) {
		goto az
	}
	bg = t
aA:
	bh = bg << 2
	if bh == 0 {
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	base.MemoryCopy(m, ai, cH, bh)
y:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if cI == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bi == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
z:
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	goto al
av:
	t = 32
	goto aw
ax:
	ai = 25542640
	goto ay
az:
	bg = s
	goto aA
am:
	*(*int32)(unsafe.Add(a, uint32(x))) = 25899432
	cK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cK
	goto an
}
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, j, cM, k, aI, aJ, Q, aK, aL, cN, cO, aM, cP, d, cQ, b int32
	var e, z, cR, A, R, v, aN, aO, S, T, aP, cS, U, aQ, cT, aR int32
	var l, cU, n, aS, aT, V, aU, aV, cV, cW, aW, cX, B, cY, aX, aY int32
	var cZ, aZ, c0, a0, c1, f, C, c2, D, W, w, a1, a2, X, Y, a3 int32
	var c3, Z, a4, c4, a5, o, c5, p, a6, a7, aa, a8, a9, c6, c7, ba int32
	var c8, E, c9, bb, bc, da, bd, db, be, dc, bf, bg, dd, ab, bh, bi int32
	var de, df, ac, bj, bk, bl, F, bm, bn, dg, ad, bo, dh, ae, af, bp int32
	var bq, ag, br, bs, di, ah, bt, dj, ai, bu, dk, bv, dl, h, dm, g int32
	var dn, x, do, q, bw, dp, dq, dr, aj, ds, dt, du, bx, dv, dw, ak int32
	var dx, by, bz, dy, al, bA, bB, bC, bD, dz, bE, bF, am, dA, bG, r int32
	var bH, dB, dC, dD, an, dE, dF, dG, bI, dH, dI, ao, dJ, bJ, bK, dK int32
	var ap, bL, bM, bN, bO, dL, bP, bQ, aq, dM, bR, s, ar, bS, dN, as int32
	var bT, bU, bV, at, au, dO, t, av, bW, dP, aw, bX, bY, bZ, ax, ay int32
	var b0, G, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var cj, ck, cl, cm, H, az, u, I, cn, ei, co, ej, ek, el, em, cp int32
	var en, eo, ep, eq, er, es, cq, et, eu, cr, J, aA, K, cs, ct, cu int32
	var ev, aB int32
	var ew, ex, ey, ez, eA, eB, eC, aC, cv, eD, y, i int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, eE, eF, L, N, eG, cG float64
	var cH, cI, aD, aE, eH, eI, O, P, eJ, cJ, cK, cL, aF, aG float64
	_ = ei
	aH = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == cM {
		goto D
	}
E:
	m.StepsLeft = c - 1
	d = Fn1061(m, 192)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto F
	}
G:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu + 1
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ev+cu<<2))) = d
	aB = d
g:
	m.StepsLeft = c
	return aB
D:
	if j == 8 {
		goto H
	}
	k = j << 1
I:
	if k <= 0 {
		aB = aH
		goto g
	}
	aI = k << 2
	if aI == 0 {
		goto J
	}
	m.StepsLeft = c - 1
	aJ = Fn1061(m, aI)
	a = m.M
	c = m.StepsLeft
	if aJ == 0 {
		aB = aH
		goto g
	}
	Q = aJ
K:
	if j <= 0 {
		goto h
	}
	if uint32(j) < uint32(k) {
		goto L
	}
	aK = k
M:
	aL = aK << 2
	if aL == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, Q, cN, aL)
h:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cO == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aM)
	a = m.M
	c = m.StepsLeft
i:
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	goto E
H:
	k = 32
	goto I
J:
	Q = 25542640
	goto K
L:
	aK = j
	goto M
F:
	cQ = m.G0
	b = cQ - 288
	m.G0 = b
	e = b + 184
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = z
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 204
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if A != 0 {
		goto N
	}
	R = 8637602
O:
	m.StepsLeft = c - 1
	v = Fn1018(m, R)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto P
	}
Q:
	if A != 0 {
		goto c
	}
R:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ew
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cS <= 0 {
		goto j
	}
	U = 0
	aQ = z
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(cT+U)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == cU {
		goto T
	}
U:
	m.StepsLeft = c - 1
	B = Fn1061(m, 12)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto V
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0 + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c1+a0<<2))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
j:
	f = b + 96
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 116
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	D = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if D != 0 {
		goto W
	}
	W = 8637602
X:
	m.StepsLeft = c - 1
	w = Fn1018(m, W)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto Y
	}
Z:
	if D != 0 {
		goto d
	}
aa:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ey
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c3 <= 0 {
		goto k
	}
	Z = 0
	a4 = C
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c4+Z)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == c5 {
		goto ac
	}
ad:
	m.StepsLeft = c - 1
	E = Fn1061(m, 12)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be + 1
	dc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dc+be<<2))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
k:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eA
	bf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(dd)
	ab = b + 204
	if bf == ab {
		goto af
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ab
l:
	df = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = df
	eB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = eC
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ac
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(bk)
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl
	F = b + 116
	if F == ac {
		goto ag
	}
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ad = F
	bo = 1
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = dh
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = aC
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = aC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = eD
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = aC
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	if bo|base.B2i32(ad == 25542640) != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, ad)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if base.B2i32(af == 0)|base.B2i32(af == 25542640) != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < bp {
		goto ai
	}
aj:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if dk == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bv == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, bv)
	a = m.M
	c = m.StepsLeft
n:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dl {
		goto a
	}
	h = d + 16
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if dm != 2 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
a:
	m.G0 = b + 288
	goto G
o:
	if v != 0 {
		goto am
	}
an:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(v+T))) = uint8(aP)
	if A == aP {
		goto c
	}
	goto R
N:
	R = A
	goto O
P:
	aN = v + 1
	if aN == 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	S = Fn1061(m, aN)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = S
	if S != 0 {
		T = S
		goto o
	}
	goto Q
ao:
	aO = 25542640
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aO
	T = aO
	goto o
am:
	base.MemoryCopy(m, T, R, v)
	goto an
T:
	if l == 8 {
		goto ap
	}
	n = l << 1
aq:
	if n <= 0 {
		goto c
	}
	aS = n << 2
	if aS == 0 {
		goto ar
	}
	m.StepsLeft = c - 1
	aT = Fn1061(m, aS)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		goto c
	}
	V = aT
as:
	if l <= 0 {
		goto p
	}
	if uint32(l) < uint32(n) {
		goto at
	}
	aU = n
au:
	aV = aU << 2
	if aV == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, V, cV, aV)
p:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cW == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
q:
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	goto U
ap:
	n = 32
	goto aq
ar:
	V = 25542640
	goto as
at:
	aU = l
	goto au
V:
	cY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cY
	ex = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ex
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aX + aY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ+aX<<2))) = B
	aZ = aQ + aY
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c0 <= aZ {
		goto j
	}
	U = U + 4
	aQ = aZ
	goto S
r:
	if w != 0 {
		goto av
	}
aw:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(w+Y))) = uint8(a3)
	if D == a3 {
		goto d
	}
	goto aa
W:
	W = D
	goto X
Y:
	a1 = w + 1
	if a1 == 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	X = Fn1061(m, a1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = X
	if X != 0 {
		Y = X
		goto r
	}
	goto Z
ax:
	a2 = 25542640
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a2
	Y = a2
	goto r
av:
	base.MemoryCopy(m, Y, W, w)
	goto aw
ac:
	if o == 8 {
		goto ay
	}
	p = o << 1
az:
	if p <= 0 {
		goto d
	}
	a6 = p << 2
	if a6 == 0 {
		goto aA
	}
	m.StepsLeft = c - 1
	a7 = Fn1061(m, a6)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		goto d
	}
	aa = a7
aB:
	if o <= 0 {
		goto s
	}
	if uint32(o) < uint32(p) {
		goto aC
	}
	a8 = p
aD:
	a9 = a8 << 2
	if a9 == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, aa, c6, a9)
s:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if c7 == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ba == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, ba)
	a = m.M
	c = m.StepsLeft
t:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	goto ad
ay:
	p = 32
	goto az
aA:
	aa = 25542640
	goto aB
aC:
	a8 = o
	goto aD
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c9
	ez = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ez
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb + bc
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(da+bb<<2))) = E
	bd = a4 + bc
	db = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if db <= bd {
		goto k
	}
	Z = Z + 4
	a4 = bd
	goto ab
af:
	bh = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bh
	bi = bg << 2
	if bi == 0 {
		goto l
	}
	base.MemoryCopy(m, bh, ab, bi)
	goto l
ag:
	bm = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bm
	bn = bj << 2
	if bn != 0 {
		goto aE
	}
aF:
	ad = ac
	bo = base.B2i32(bk == 0)
	goto ah
aE:
	base.MemoryCopy(m, bm, F, bn)
	goto aF
ai:
	bq = 0
	ag = bq
	br = bq
	bs = bp
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ah = *(*int32)(unsafe.Add(a, uint32(di+ag)))
	bt = 0
	if base.B2i32(ah == bt)|base.B2i32(ah == 25542640) == bt {
		goto aH
	}
	ai = bs
aI:
	bu = br + 1
	if bu < ai {
		ag = ag + 4
		br = bu
		bs = ai
		goto aG
	}
	goto aj
aH:
	m.StepsLeft = c - 1
	Fn1062(m, ah)
	a = m.M
	c = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ai = dj
	goto aI
aJ:
	m.StepsLeft = c - 1
	x = Fn10799(m, h, g, l3, l4)
	a = m.M
	c = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < do {
		goto a
	}
	if x == 2 {
		goto aK
	}
	q = b + 280
	bw = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bw < dp {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if dq != 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ds == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dt != 1 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if du == 30 {
		goto u
	}
e:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bx
v:
	r = b + 272
	bH = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bH < dB {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if dC != 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dE == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if dF != 1 {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if dG == 30 {
		goto w
	}
f:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bI
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if s == 0 {
		goto aL
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+280))
	as = *(*int32)(unsafe.Add(a, uint32(d)+144))
	bT = 0
	if base.B2i32(as == bT)|base.B2i32(as == 25542640) == bT {
		goto aM
	}
aN:
	bU = s + 1
	if bU == 0 {
		goto aO
	}
	m.StepsLeft = c - 1
	at = Fn1061(m, bU)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = at
	if at == 0 {
		goto y
	}
	au = at
aP:
	if s != 0 {
		goto aQ
	}
aR:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(au+s))) = uint8(dO)
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if t == 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bX = 0
	if base.B2i32(aw == bX)|base.B2i32(aw == 25542640) == bX {
		goto aT
	}
aU:
	bY = t + 1
	if bY == 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	ax = Fn1061(m, bY)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ax
	if ax != 0 {
		ay = ax
		goto z
	}
aW:
	G = 1
aX:
	if G != base.B2i32(t != 0) {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
ak:
	g = d + 80
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if dn != 2 {
		goto aJ
	}
	goto al
aK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto a
u:
	dv = *(*int32)(unsafe.Add(a, _consts[95]))
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(dv+dw<<2)))
	if ak != 0 {
		goto a0
	}
	by = bw
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bz == 0 {
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	al = dy
	bA = bz
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto a3
	}
	bD = 8637602
a4:
	m.StepsLeft = c - 1
	dz = Fn1019(m, bD, ak, by)
	a = m.M
	c = m.StepsLeft
	if dz != 0 {
		goto a5
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if bF != 0 {
		goto a6
	}
	am = 8637602
a7:
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	m.StepsLeft = c - 1
	dA = Fn1018(m, am)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dA
	goto v
a0:
	m.StepsLeft = c - 1
	dx = Fn1018(m, ak)
	a = m.M
	c = m.StepsLeft
	by = dx
	goto a1
A:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bG
	goto v
a3:
	bD = bC
	goto a4
a5:
	bE = bA - 1
	if bE != 0 {
		al = al + 4
		bA = bE
		goto a2
	}
	goto A
a6:
	am = bF
	goto a7
w:
	dH = *(*int32)(unsafe.Add(a, _consts[95]))
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(dH+dI<<2)))
	if ao != 0 {
		goto a8
	}
	bJ = bH
a9:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bK == 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = dK
	bL = bK
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN != 0 {
		goto bb
	}
	bO = 8637602
bc:
	m.StepsLeft = c - 1
	dL = Fn1019(m, bO, ao, bJ)
	a = m.M
	c = m.StepsLeft
	if dL != 0 {
		goto bd
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if bQ != 0 {
		goto be
	}
	aq = 8637602
bf:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	m.StepsLeft = c - 1
	dM = Fn1018(m, aq)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dM
	goto x
a8:
	m.StepsLeft = c - 1
	dJ = Fn1018(m, ao)
	a = m.M
	c = m.StepsLeft
	bJ = dJ
	goto a9
B:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bR
	goto x
bb:
	bO = bN
	goto bc
bd:
	bP = bL - 1
	if bP != 0 {
		ap = ap + 4
		bL = bP
		goto ba
	}
	goto B
be:
	aq = bQ
	goto bf
aL:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+144))
	bS = 0
	if base.B2i32(ar == bS)|base.B2i32(ar == 25542640) == bS {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 0
	goto y
bg:
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto bh
aM:
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
	goto aN
aO:
	bV = 25542640
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bV
	au = bV
	goto aP
aQ:
	base.MemoryCopy(m, au, dN, s)
	goto aR
z:
	if t != 0 {
		goto bi
	}
bj:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+t))) = uint8(b0)
	G = b0
	goto aX
aS:
	av = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bW = 0
	if base.B2i32(av == bW)|base.B2i32(av == 25542640) == bW {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 0
	goto aW
bk:
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	goto bl
aT:
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
	goto aU
aV:
	bZ = 25542640
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bZ
	ay = bZ
	goto z
bi:
	base.MemoryCopy(m, ay, dP, t)
	goto bj
bm:
	if b1 == 0 {
		goto bn
	}
	if G == 0 {
		goto a
	}
	if x == 1 {
		cr = g
		goto C
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto a
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	b2 = 0
	if base.B2i32(b1 == b2)^base.B2i32(s != b2) != 0 {
		goto bm
	}
	goto aZ
C:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = i
	m.StepsLeft = c - 1
	Fn10802(m, b+184, cr, l3, l4)
	a = m.M
	c = m.StepsLeft
	eH = *(*float64)(unsafe.Add(a, uint32(b)+192))
	eI = *(*float64)(unsafe.Add(a, uint32(b)+184))
	J = b + 212
	aA = -120
	O = eH
	P = eI
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		goto bq
	}
	aF = O
	aG = P
br:
	ct = aA + 8
	if ct != 0 {
		J = J + 4
		aA = ct
		O = aF
		P = aG
		goto bp
	}
	*(*float64)(unsafe.Add(a, uint32(d)+160)) = aF
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = aG
	goto a
bs:
	if x != 1 {
		goto bo
	}
	cr = h
	goto C
bn:
	if G == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = y
	m.StepsLeft = c - 1
	Fn10802(m, b+96, h, l3, l4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn10802(m, b+8, g, l3, l4)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+104))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if x == 1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b3 + ci
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d4 + ch
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d5 + cg
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d6 + cf
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d7 + ce
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d8 + cd
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d9 + cc
	ea = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ea + cb
	cA = *(*float64)(unsafe.Add(a, uint32(b)+16))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eb + ca
	ec = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ec + b9
	ed = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ed + b8
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cj = eg + b6
	ck = eh + b7
	cl = ee + b4
	cm = ef + b5
	cC = cA
	cD = cB
	cE = cA
	cF = cB
bu:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	eF = *(*float64)(unsafe.Add(a, uint32(b)+24))
	H = b + 212
	az = -120
	L = base.F64_mul(cw, cC)
	N = base.F64_mul(cx, cF)
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	if u != 0 {
		goto bw
	}
	aD = L
	aE = N
bx:
	co = az + 8
	if co != 0 {
		H = H + 4
		az = co
		L = aD
		N = aE
		goto bv
	}
	*(*float64)(unsafe.Add(a, uint32(d)+160)) = aD
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = aE
	ej = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ej {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ek != 0 {
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if el != 0 {
		goto by
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq != 0 {
		goto b
	}
bz:
	er = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if er != 0 {
		goto bA
	}
bB:
	*(*float64)(unsafe.Add(a, uint32(d)+176)) = base.F64_div(base.F64_mul(cE, eF), cD)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_div(base.F64_mul(cw, eE), cx)
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(base.B2i32(x == 0))
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ci - b3
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ch - dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cg - dR
	dS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cf - dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce - dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cd - dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cc - dV
	dW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cb - dW
	cy = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ca - dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b9 - dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b8 - dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cj = b6 - d2
	ck = b7 - d3
	cl = b4 - d0
	cm = b5 - d1
	cC = cy
	cD = cy
	cE = cz
	cF = cz
	goto bu
bw:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	eG = *(*float64)(unsafe.Add(a, uint32(az)+uint32(_consts[96])))
	cn = u >> 31
	m.StepsLeft = c - 1
	cG = Fn1579(m, eG, base.F64_convert_i32_u(u^cn-cn))
	a = m.M
	c = m.StepsLeft
	ei = base.B2i32(u < I)
	if u < I {
		goto bC
	}
	cH = base.F64_mul(N, cG)
bD:
	if u < I {
		goto bE
	}
	cI = L
bF:
	aD = cI
	aE = cH
	goto bx
bC:
	cH = N
	goto bD
bE:
	cI = base.F64_mul(L, cG)
	goto bF
by:
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if en != 1 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if eo != 30 {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ep == 0 {
		goto bz
	}
	goto b
bA:
	es = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cq = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if et != 1 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eu != 30 {
		goto b
	}
	goto bB
bq:
	eJ = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	cs = K >> 31
	m.StepsLeft = c - 1
	cJ = Fn1579(m, eJ, base.F64_convert_i32_u(K^cs-cs))
	a = m.M
	c = m.StepsLeft
	if K < 0 {
		goto bG
	}
	cK = O
	cL = base.F64_mul(P, cJ)
bH:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	aF = cK
	aG = cL
	goto br
bG:
	cK = base.F64_mul(O, cJ)
	cL = P
	goto bH
}
func Fn11095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aQ, Z, f, aR, b, d, aa, aS, g, aT, aU, w, r, h, aV, aW int32
	var e, ab, aX, aY, ac, x, ad, aZ, a0, a1, ae, af, s, y, a2, a3 int32
	var a4, a5, a6, a7, ag, a8, ah, ai, a9, ba, bb, aj, ak, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, z, bn, bo, al, bp, i, bq, A int32
	var am, br, B, bs, C, an, bt, D, ao, E, bu, bv, bw, bx, o, by int32
	var bz, bA, bB, F, ap, bC, G, bD, aq, bE, bF, bG, ar, bH, as, H int32
	var bI, bJ, bK, at, bL, j, bM, I, au, bN, J, bO, K, av, bP, L int32
	var aw, N, bQ, bR, bS, bT, p, bU, bV, bW, bX, bY, ax, bZ, k, ay int32
	var b0, b1, b2, b3, b4, az, aA, b5, l, b6, O, aB, b7, P, b8, Q int32
	var aC, b9, R, aD, aE, ca, cb, S, cc, cd, t, ce, cf, cg, ch, aF int32
	var ci, cj, ck, u, cl, cm, aG, aH, cn, n, co, T, aI, cp, U, cq int32
	var V, aJ, cr, W, aK, aL, cs, ct, X, cu, cv, v, cw, cx, cy, cz int32
	var cA, Y, cB, cC, cD, cE, q, cF, cG, aM, cH, cI, cJ, cK, aN int32
	var cL, aO, cM, aP, cN, cO, cP, cQ int64
	aQ = m.G0
	Z = 16
	f = aQ - Z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + Z
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(cL == -506806140923))
	aR = m.G0
	b = aR - 160
	m.G0 = b
	d = f + 4
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int64)(unsafe.Add(a, uint32(aa-8)))
	if aO&-4294967296 != -498216206336 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(aO)
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25380696
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	r = b + 128
	h = b + 108
	m.StepsLeft = c - 1
	aV = Fn1967(m, l0, r, h, w)
	a = m.M
	c = m.StepsLeft
	if aV != 0 {
		goto m
	}
	aM = w
n:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	aN = aM
o:
	m.G0 = b + 160
	m.G0 = f + 16
	m.StepsLeft = c
	return aN
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+32, 1)
	a = m.M
	c = m.StepsLeft
	aN = 0
	goto o
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	e = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+56)))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+512))
	if ac == 0 {
		goto p
	}
	af = ac
q:
	s = b + 88
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af == y {
		goto r
	}
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+1568))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(y) | -498216206336
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	ag = 48
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	ah = b + 152
	ai = b + ag
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if aj != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	bc = Fn6978(m, l0, r, ai, ah, s)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bc == 0 {
		goto h
	}
v:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aP&-4294967296 != -498216206336 {
		goto e
	}
	F = base.I32_wrap_i64(aP)
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	if base.B2i32(G == 25515568)|base.B2i32(G == 25515592) != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if bD&48 == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ar == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if bH != 0 {
		goto a
	}
e:
	as = 0
	m.StepsLeft = c - 1
	H = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	c = m.StepsLeft
	if H != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bK < 2 {
		p = as
		goto b
	}
	at = b + 48
	m.StepsLeft = c - 1
	bL = Fn6741(m, l0, at)
	a = m.M
	c = m.StepsLeft
	if bL == 0 {
		p = as
		goto b
	}
	j = l0 + 1128
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == bM {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	J = l0 + 1104
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if J == bO {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == bP {
		goto D
	}
E:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = N
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bQ != 0 {
		goto F
	}
G:
	m.StepsLeft = c - 1
	bS = Fn1948(m, l0, b+116, at, h, b+152, 1)
	a = m.M
	c = m.StepsLeft
	if bS == 0 {
		p = N
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(bT-16))) = cN | -498216206336
	p = 1
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	q = p
c:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	aM = q
	goto n
p:
	x = 0
	ad = ab + 72
	m.StepsLeft = c - 1
	aZ = Fn6632(m, l0, ad, 64, 1)
	a = m.M
	c = m.StepsLeft
	if aZ == x {
		q = x
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+56)))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+512))
	if ae == 0 {
		q = x
		goto c
	}
	af = ae
	goto q
a:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax | 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 56
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	if aS != 0 {
		goto H
	}
	ay = 8637704
I:
	m.StepsLeft = c - 1
	b0 = Fn6585(m, ax, ay, 1)
	a = m.M
	c = m.StepsLeft
	if b0 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -523986010112
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if b4 < 2 {
		t = k
		goto f
	}
	az = b + 152
	aA = b + 140
	m.StepsLeft = c - 1
	b5 = Fn6741(m, l0, az)
	a = m.M
	c = m.StepsLeft
	if b5 == 0 {
		goto L
	}
	l = l0 + 1128
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == b6 {
		goto M
	}
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	P = l0 + 1104
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if P == b8 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == b9 {
		goto Q
	}
R:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aE
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ca == aE {
		goto S
	}
	m.StepsLeft = c - 1
	cb = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	S = cb
i:
	if S == 0 {
		t = k
		goto f
	}
	m.StepsLeft = c - 1
	cc = Fn1948(m, l0, b+116, az, h, aA, 1)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		t = k
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(cd-16))) = cO | -498216206336
	t = 1
f:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	Y = t
j:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	q = Y
	goto c
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+1080)))
	if a3 == 0 {
		goto a
	}
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bo < 2 {
		o = z
		goto d
	}
	al = b + 48
	m.StepsLeft = c - 1
	bp = Fn6741(m, l0, al)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		o = z
		goto d
	}
	i = l0 + 1128
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if i == bq {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	B = l0 + 1104
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if B == bs {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if i == bt {
		goto X
	}
Y:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = E
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bu != 0 {
		goto Z
	}
aa:
	m.StepsLeft = c - 1
	bw = Fn1948(m, l0, b+116, al, h, b+152, 1)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		o = E
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(bx-16))) = cM | -498216206336
	o = 1
d:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	q = o
	goto c
ab:
	m.StepsLeft = c - 1
	bh = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, ai, ah, s)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bh != 0 {
		goto v
	}
	goto h
t:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if ak != 0 {
		goto ab
	}
	goto u
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = A + 3816
	am = *(*int32)(unsafe.Add(a, uint32(A)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+3820)) = i
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = C + 3936
	an = *(*int32)(unsafe.Add(a, uint32(C)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+3940)) = B
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = D + 3816
	ao = *(*int32)(unsafe.Add(a, uint32(D)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+3820)) = i
	goto Y
Z:
	m.StepsLeft = c - 1
	bv = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bv == 0 {
		o = E
		goto d
	}
	goto aa
w:
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+132))
	m.StepsLeft = c - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aq, F)
	a = m.M
	c = m.StepsLeft
	if bG != 0 {
		goto a
	}
	goto e
x:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = I + 3816
	au = *(*int32)(unsafe.Add(a, uint32(I)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+3820)) = j
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = K + 3936
	av = *(*int32)(unsafe.Add(a, uint32(K)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+3940)) = J
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = L + 3816
	aw = *(*int32)(unsafe.Add(a, uint32(L)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+3820)) = j
	goto E
F:
	m.StepsLeft = c - 1
	bR = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		p = N
		goto b
	}
	goto G
ac:
	aF = b + 40
	m.StepsLeft = c - 1
	ci = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, aF, r, h, s, b+39)
	a = m.M
	c = m.StepsLeft
	if ci == 0 {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(cA-16))) = cQ | -498216206336
	Y = 1
	goto j
H:
	ay = aa
	goto I
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b1 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 1)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	S = 0
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = O + 3816
	aB = *(*int32)(unsafe.Add(a, uint32(O)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+3820)) = l
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = Q + 3936
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3940)) = P
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = R + 3816
	aD = *(*int32)(unsafe.Add(a, uint32(R)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+3820)) = l
	goto R
S:
	S = 1
	goto i
ad:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if cj == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -523986010112
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cm < 2 {
		v = u
		goto g
	}
	aG = b + 152
	aH = b + 140
	m.StepsLeft = c - 1
	cn = Fn6741(m, l0, aG)
	a = m.M
	c = m.StepsLeft
	if cn == 0 {
		goto ag
	}
	n = l0 + 1128
	co = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == co {
		goto ah
	}
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	U = l0 + 1104
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if U == cq {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == cr {
		goto al
	}
am:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aL
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cs == aL {
		goto an
	}
	m.StepsLeft = c - 1
	ct = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	X = ct
k:
	if X == 0 {
		v = u
		goto g
	}
	m.StepsLeft = c - 1
	cu = Fn1948(m, l0, b+116, aG, h, aH, 1)
	a = m.M
	c = m.StepsLeft
	if cu == 0 {
		v = u
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(cv-16))) = cP | -498216206336
	v = 1
g:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	Y = v
	goto j
ae:
	m.StepsLeft = c - 1
	Fn6587(m, aF)
	a = m.M
	c = m.StepsLeft
	goto af
ag:
	X = 0
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = T + 3816
	aI = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = n
	goto ai
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = V + 3936
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+3940)) = U
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = W + 3816
	aK = *(*int32)(unsafe.Add(a, uint32(W)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = n
	*(*int32)(unsafe.Add(a, uint32(W)+3820)) = n
	goto am
an:
	X = 1
	goto k
}
