//go:build !arm64 && !amd64

package p80

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p79"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn205(m *base.Module, l0 float64) float64 {
	var h, k, d, a, l, b, f, g, c float64
	var e, s, i, n, o, p int32
	var q, j, t, u, r int64
	h = base.F64_div(l0, float64(365.2425))
	if base.F64_gt(h, float64(0)) != 0 {
		k = base.F64_add(h, float64(1))
	} else {
		k = h
	}
	e = base.I32_trunc_sat_f64_s(k)
	s = base.I32_rem_s(e, int32(25))
	q = base.I64_extend_i32_s(e)
	j = q + 2147483999
	t = base.I64_div_u_s(j, int64(100))
	u = base.I64_div_u_s(j, int64(400))
	i = e - 1820
	if 100 <= uint32(e-2051) {
		d = base.F64_convert_i32_s(e - 2000)
		if uint32(e-2006) < 45 {
			return base.F64_div(base.F64_add(base.F64_add(base.F64_mul(d, float64(0.32217)), float64(62.92)), base.F64_mul(base.F64_mul(d, float64(0.005589)), d)), float64(86400))
		}
		if uint32(e-1987) < 19 {
			return base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(d, float64(0.3345)), float64(63.86)), base.F64_mul(base.F64_mul(d, float64(-0.060374)), d)), base.F64_mul(base.F64_mul(base.F64_mul(d, float64(0.0017275)), d), d)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(d, float64(0.000651814)), d), d), d)), base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(d, float64(2.373599e-05)), d), d), d), d)), float64(86400))
		}
		if s != 0 {
			n = 3
		} else {
			n = 15
		}
		if n&e != 0 {
			r = 181
		} else {
			r = 182
		}
		a = base.F64_div(base.F64_add(base.F64_convert_i64_s(q*365-t+int64(uint64(j)>>2)+u+r-520765234), float64(-693596)), float64(36525))
		if uint32(e-1900) < 87 {
			return base.F64_sub(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.000297)), float64(-2e-05)), base.F64_mul(a, base.F64_mul(a, float64(0.025184)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.181133))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.55304)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(-0.861938))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.677066)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.212591)))))))))
		}
		if uint32(e-1800) < 100 {
			return base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.003844)), float64(-9e-06)), base.F64_mul(a, base.F64_mul(a, float64(0.083563)))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(0.865736))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(4.867575)))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(15.845535))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(31.332267)))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(38.291999))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(28.316289)))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(11.636204))))))))))), base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, base.F64_mul(a, float64(2.043794))))))))))))
		}
		o = e - 1700
		if uint32(o) < 100 {
			f = base.F64_convert_i32_s(o)
			return base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(f, float64(-0.005092142)), float64(8.118780842)), base.F64_mul(base.F64_mul(f, float64(0.003336121)), f)), base.F64_mul(base.F64_mul(base.F64_mul(f, float64(-2.66484e-05)), f), f)), float64(86400))
		}
		p = e - 1600
		if uint32(p) < 100 {
			g = base.F64_convert_i32_s(p)
			return base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(g, float64(-0.9808)), float64(120)), base.F64_mul(base.F64_mul(g, float64(-0.01532)), g)), base.F64_mul(base.F64_mul(base.F64_mul(g, float64(0.000140272128)), g), g)), float64(86400))
		}
		if uint32(e-500) < 1100 {
			c = base.F64_div(base.F64_convert_i32_s(e-1000), float64(100))
			return base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-556.01)), float64(1574.2)), base.F64_mul(c, base.F64_mul(c, float64(71.23472)))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.319781))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-0.8503463)))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(-0.005050998))))))), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, float64(0.0083572073)))))))), float64(86400))
		}
		if 999 <= uint32(e+499) {
			l = base.F64_div(base.F64_convert_i32_s(i), float64(100))
			return base.F64_div(base.F64_add(base.F64_mul(l, base.F64_mul(l, float64(32))), float64(-20)), float64(86400))
		}
		b = base.F64_div(base.F64_convert_i32_s(e), float64(100))
		return base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-1014.41)), float64(10583.6)), base.F64_mul(b, base.F64_mul(b, float64(33.78311)))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(-5.952053))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(-0.1798452)))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.022174192))))))), base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, base.F64_mul(b, float64(0.0090316521)))))))), float64(86400))
	}
	return base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i32_u(2150-e), float64(0.5628)), base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_u(i*i), float64(10000)), float64(32)), float64(-20))), float64(86400))
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, bi, b, e, D, av, t, bj, E, bk, o, bl, aw, F, ax, ay int32
	var U, V, az, aA, G, W, bm, bn, bo, bp, bq, X, br, bs, l, r int32
	var Y, i, aB, bt, bu, bv, bw, aC, bx, aD, y, d, Z, by, bz, bA int32
	var bB, aE, bC, aa, s, bD, bE, ab, h, f, aF, u, bF, H, bG, p int32
	var bH, aG, I, aH, aI, ac, ad, aJ, aK, J, ae, bI, bJ, bK, af, bL int32
	var bM, aL, bN, bO, aM, z, bP, K, bQ, ag, g, v, aN, w, bR, L int32
	var bS, q, bT, aO, N, aP, aQ, ah, ai, aR, aS, O, aj, bU, bV, bW int32
	var bX, bY, aT, bZ, b0, b1, ak, j, aU, b2, b3, b4, b5, b6, aV, b7 int32
	var b8, b9, P, ca, aW, al, aX, aY, n, aZ, cb, cc, cd, ce, x, k int32
	var cf, a0, a1, cg, am, an, ch, ao, ci, cj, a2, ck, a3, cl, cm, cn int32
	var co, ap, cp, aq, a4, ar, A, Q, R, cq, cr, a5, a6, a7, cs, B int32
	var ct, cu, S, a8, cv, a9, T, as, ba, cw, bb, bc, bd, be, cx, cy int32
	var cz, cA, cB, bf, cC, bg, C, at, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM int32
	var bh, cN, cO int64
	_, _, _, _, _, _ = bj, bF, bP, bR, ce, cu
	au = 0
	bi = m.G0
	b = bi - 272
	m.G0 = b
	m.StepsLeft = c - 1
	Fn706(m, b+224, l3, b+240, b+239, b+238)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	e = b + 208
	D = 10
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bj = base.B2i32(t < 0)
	if t < 0 {
		goto l
	}
	E = 10
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t < 0 {
		goto n
	}
	o = t
o:
	if uint32(D) <= uint32(E-o) {
		goto p
	}
	F = D + o
	if 2147483639 <= uint32(F) {
		goto q
	}
	ax = E << 1
	if uint32(ax) < uint32(F) {
		goto r
	}
	ay = ax
s:
	if 1073741811 < uint32(E) {
		goto t
	}
	U = ay&2147483640 + 8
u:
	m.StepsLeft = c - 1
	V = Fn909(m, U)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto v
	}
w:
	if t < 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U | -2147483648
	G = F
	W = V
z:
	base.MemoryFill(m, o+W, int32(0), D)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bm < 0 {
		goto A
	}
	bn = G & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bn)
B:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(G+W))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if bq < 0 {
		goto C
	}
	X = e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(br)
	bs = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bs)
	l = l1
	r = X
	Y = au
	i = l2
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = 0
	if l == aB {
		y = 1
		d = aB
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bt != bu {
		y = 0
		d = l
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	m.StepsLeft = c - 1
	aC = m.T0[bw].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	bx = base.B2i32(aC == -1)
	if aC == -1 {
		goto E
	}
	aD = l
F:
	y = bx
	d = aD
f:
	if i == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if by != bz {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	m.StepsLeft = c - 1
	aE = m.T0[bB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	bC = base.B2i32(aE == -1)
	if aE == -1 {
		goto I
	}
	aa = i
J:
	if bC == y {
		x = r
		k = aa
		goto b
	}
	s = aa
g:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if ab < 0 {
		goto K
	}
	h = ab
L:
	if bD == r+h {
		goto M
	}
	j = r
N:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aU == b2 {
		goto O
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = b6
P:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+239)))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+238)))
	m.StepsLeft = c - 1
	b9 = Fn707(m, base.I32_extend8_s(aV), b+23, b+22, j, b+204, b7, b8, b+224, b+32, b+28, b+24, b+240)
	a = m.M
	c = m.StepsLeft
	if b9 != 0 {
		x = j
		k = s
		goto b
	}
	if Y != 0 {
		goto Q
	}
	P = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aW = ca - j
	if aW <= P {
		n = P
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aX = al - 43
	switch aX {
	case 0, 2:
		goto R
	default:
	}
	if al == 46 {
		goto S
	}
	if 10 <= uint32((al-48)&255) {
		x = j
		k = s
		goto b
	}
	n = 1
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aZ == cb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ + 1
	l = d
	r = j
	Y = n
	i = s
	goto e
q:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = av&2147483647 - 1
	goto m
n:
	o = bk
	goto o
p:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if av < 0 {
		goto U
	}
	aw = e
V:
	G = D + o
	W = aw
	goto z
U:
	aw = bl
	goto V
r:
	ay = F
	goto s
t:
	U = 2147483640
	goto u
v:
	if t < 0 {
		goto W
	}
	aA = e
X:
	base.MemoryCopy(m, V, aA, o)
	goto w
W:
	aA = az
	goto X
x:
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	goto B
C:
	X = bp
	goto D
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+228))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(b)+235)))
	if a0 < 0 {
		goto Z
	}
	a1 = a0
aa:
	if a1 != 0 {
		goto ab
	}
ac:
	ao = b + 32
h:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cj = m.G0
	a2 = cj - 32
	m.G0 = a2
	if x != ci {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	m.G0 = a2 + 32
	cN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cO
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap-ao < 5 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b)+235)))
	if aq < 0 {
		goto ae
	}
	a4 = aq
af:
	if a4 == 0 {
		goto c
	}
	ar = b + 32
	A = ap - 4
	if base.B2i32(ar == ap)|base.B2i32(uint32(A) <= uint32(ar)) == 0 {
		goto ag
	}
	B = aq
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cu = base.B2i32(base.I32_extend8_s(B) < 0)
	if base.I32_extend8_s(B) < 0 {
		goto ai
	}
	S = b + 224
aj:
	a8 = b + 32
	if uint32(a8) < uint32(A) {
		goto ak
	}
	bd = S
al:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if 125 < uint32((be-1)&255) {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(cx-1) < uint32(be) {
		goto c
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cy != cz {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	m.StepsLeft = c - 1
	bf = m.T0[cB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cC = base.B2i32(bf == -1)
	if bf == -1 {
		goto ap
	}
	bg = d
aq:
	C = cC
	at = bg
i:
	if k == 0 {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cD != cE {
		goto as
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	m.StepsLeft = c - 1
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	if C^base.B2i32(cH == -1) != 0 {
		goto d
	}
j:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cI | 2
d:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if cJ < 0 {
		goto at
	}
au:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(b)+235)))
	if cL < 0 {
		goto av
	}
aw:
	m.G0 = b + 272
	m.StepsLeft = c
	return at
E:
	aD = 0
	goto F
b:
	goto Y
G:
	Z = 0
	if y == Z {
		s = Z
		goto g
	}
	x = r
	k = Z
	goto b
H:
	if y == 0 {
		x = r
		k = i
		goto b
	}
	s = i
	goto g
I:
	aa = 0
	goto J
K:
	h = bE
	goto L
M:
	if 0 < h {
		goto ax
	}
	af = h << 1
	if ab < 0 {
		goto ay
	}
	bM = af & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(bM)
	aL = b + 208
az:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+af))) = uint8(bN)
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aM = bO&2147483647 - 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	bP = base.B2i32(z < 0)
	if z < 0 {
		goto aB
	}
	K = 10
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if z < 0 {
		goto aD
	}
	ag = z
aE:
	if uint32(ag) < uint32(K) {
		goto aF
	}
	if z < 0 {
		goto aG
	}
	bY = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(bY)
	aT = b + 208
aH:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+K))) = uint8(bZ)
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if b1 < 0 {
		goto aJ
	}
	ak = b + 208
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak + h
	j = ak
	goto N
ax:
	f = b + 208
	if h != 0 {
		goto aL
	}
aM:
	goto aA
aN:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bF = base.B2i32(u < 0)
	if u < 0 {
		goto aO
	}
	H = 10
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u < 0 {
		goto aQ
	}
	p = u
aR:
	if uint32(h) <= uint32(H-p) {
		goto aS
	}
	I = h + p
	if 2147483639 <= uint32(I) {
		goto aN
	}
	aH = H << 1
	if uint32(aH) < uint32(I) {
		goto aT
	}
	aI = aH
aU:
	if 1073741811 < uint32(H) {
		goto aV
	}
	ac = aI&2147483640 + 8
aW:
	m.StepsLeft = c - 1
	ad = Fn909(m, ac)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto aX
	}
aY:
	if u < 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac | -2147483648
	J = I
	ae = ad
a1:
	if h != 0 {
		goto a2
	}
a3:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bI < 0 {
		goto a4
	}
	bJ = J & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bJ)
a5:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(J+ae))) = uint8(bK)
	goto aM
aO:
	H = aF&2147483647 - 1
	goto aP
aQ:
	p = bG
	goto aR
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF < 0 {
		goto a6
	}
	aG = f
a7:
	J = h + p
	ae = aG
	goto a1
a6:
	aG = bH
	goto a7
aT:
	aI = I
	goto aU
aV:
	ac = 2147483640
	goto aW
aX:
	if u < 0 {
		goto a8
	}
	aK = f
a9:
	base.MemoryCopy(m, ad, aK, p)
	goto aY
a8:
	aK = aJ
	goto a9
aZ:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto a0
a2:
	base.MemoryFill(m, p+ae, int32(0), h)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	goto a5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = af
	bL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aL = bL
	goto az
aB:
	K = aM
	goto aC
aD:
	ag = bQ
	goto aE
aF:
	g = b + 208
	v = K - ag
	if v != 0 {
		goto ba
	}
bb:
	goto aI
bc:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bR = base.B2i32(w < 0)
	if w < 0 {
		goto bd
	}
	L = 10
be:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w < 0 {
		goto bf
	}
	q = w
bg:
	if uint32(v) <= uint32(L-q) {
		goto bh
	}
	N = v + q
	if 2147483639 <= uint32(N) {
		goto bc
	}
	aP = L << 1
	if uint32(aP) < uint32(N) {
		goto bi
	}
	aQ = aP
bj:
	if 1073741811 < uint32(L) {
		goto bk
	}
	ah = aQ&2147483640 + 8
bl:
	m.StepsLeft = c - 1
	ai = Fn909(m, ah)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto bm
	}
bn:
	if w < 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah | -2147483648
	O = N
	aj = ai
bq:
	if v != 0 {
		goto br
	}
bs:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bU < 0 {
		goto bt
	}
	bV = O & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(bV)
bu:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(O+aj))) = uint8(bW)
	goto bb
bd:
	L = aN&2147483647 - 1
	goto be
bf:
	q = bS
	goto bg
bh:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN < 0 {
		goto bv
	}
	aO = g
bw:
	O = v + q
	aj = aO
	goto bq
bv:
	aO = bT
	goto bw
bi:
	aQ = N
	goto bj
bk:
	ah = 2147483640
	goto bl
bm:
	if w < 0 {
		goto bx
	}
	aS = g
by:
	base.MemoryCopy(m, ai, aS, q)
	goto bn
bx:
	aS = aR
	goto by
bo:
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
	goto bp
br:
	base.MemoryFill(m, q+aj, int32(0), v)
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	goto bu
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	bX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aT = bX
	goto aH
aJ:
	ak = b0
	goto aK
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+36))
	m.StepsLeft = c - 1
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aV = b5
	goto P
Q:
	n = 1
	goto a
R:
	if aW == 1 {
		n = P
		goto a
	}
	switch aX {
	case 0, 2:
		goto bz
	default:
		n = P
		goto a
	}
S:
	n = 1
	goto a
bz:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aY == 46 {
		goto bA
	}
	if 9 < uint32((aY-48)&255) {
		x = j
		k = s
		goto b
	}
	n = 1
	goto a
bA:
	n = 1
	goto a
T:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	m.StepsLeft = c - 1
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	l = d
	r = j
	Y = n
	i = s
	goto e
bB:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = b + 32
	if 159 < am-an {
		ao = an
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 4
	ao = an
	goto h
Z:
	a1 = cf
	goto aa
ab:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if cg&1 != 0 {
		goto bB
	}
	goto ac
ad:
	ck = m.G1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(ck+40))) = a3
	cl = base.AtomicLoad32_8u(m, int32(25946740), a3)
	if cl&1 != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	cm = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if cm == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	cn = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cn
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
k:
	co = m.G0
	m.G0 = co - 16
	m.StepsLeft = c - 1
	Fn1056(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	a4 = cp
	goto af
ag:
	Q = ar
	R = A
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	a5 = 4
	a6 = Q + a5
	a7 = R - a5
	if uint32(a6) < uint32(a7) {
		Q = a6
		R = a7
		goto bC
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+235)))
	B = cs
	goto ah
ai:
	S = ct
	goto aj
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if base.I32_extend8_s(B) < 0 {
		goto bD
	}
	a9 = B & 255
bE:
	T = S
	as = a8
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((ba-1)&255) <= 125 {
		goto bG
	}
bH:
	bb = T + base.B2i32(1 < S+a9-T)
	bc = as + 4
	if uint32(bc) < uint32(A) {
		T = bb
		as = bc
		goto bF
	}
	bd = bb
	goto al
bD:
	a9 = cv
	goto bE
bG:
	cw = *(*int32)(unsafe.Add(a, uint32(as)))
	if cw != ba {
		goto am
	}
	goto bH
an:
	C = 1
	at = 0
	goto i
ao:
	C = 0
	at = d
	goto i
ap:
	bg = 0
	goto aq
ar:
	if C != 0 {
		goto j
	}
	goto d
as:
	if C == 0 {
		goto j
	}
	goto d
at:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	m.StepsLeft = c - 1
	Fn1062(m, cK)
	a = m.M
	c = m.StepsLeft
	goto au
av:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	m.StepsLeft = c - 1
	Fn1062(m, cM)
	a = m.M
	c = m.StepsLeft
	goto aw
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, bm, b, e, B, ax, r, bn, C, bo, l, bp, ay, D, az, aA int32
	var S, T, aB, aC, E, U, bq, br, bs, bt, bu, V, bv, bw, n, s int32
	var o, W, aD, bx, by, bz, bA, bB, X, bC, aE, d, Y, Z, aF, bD int32
	var bE, bF, bG, bH, aa, bI, ab, t, bJ, bK, ac, h, f, aG, u, bL int32
	var F, bM, p, bN, aH, G, aI, aJ, ad, ae, aK, aL, H, af, bO, bP int32
	var bQ, ag, bR, bS, aM, bT, bU, aN, x, bV, I, bW, ah, g, v, aO int32
	var w, bX, J, bY, q, bZ, aP, K, aQ, aR, ai, aj, aS, aT, L, ak int32
	var b0, b1, b2, b3, b4, aU, b5, b6, b7, al, i, aV, b8, b9, ca, cb int32
	var cc, aW, cd, ce, cf, N, cg, aX, am, aY, aZ, j, a0, ch, ci, cj int32
	var ck, y, k, cl, a1, a2, cm, an, ao, cn, ap, co, cp, a3, cq, a4 int32
	var cr, cs, ct, cu, aq, cv, ar, a5, as, z, O, P, cw, cx, a6, a7 int32
	var a8, cy, A, cz, cA, Q, a9, cB, ba, R, at, bb, cC, bc, bd, be int32
	var bf, cD, bg, cE, cF, cG, cH, cI, au, cJ, bh, av, bi, bj, cK, cL int32
	var cM, cN, cO, bk, cP, cQ, cR, cS, cT int32
	var bl, cU, cV int64
	_, _, _, _, _, _ = bn, bL, bV, bX, ck, cA
	aw = 0
	bm = m.G0
	b = bm - 352
	m.G0 = b
	m.StepsLeft = c - 1
	Fn725(m, b+220, l3, b+240, b+236, b+232)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	e = b + 208
	B = 10
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bn = base.B2i32(r < 0)
	if r < 0 {
		goto h
	}
	C = 10
i:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r < 0 {
		goto j
	}
	l = r
k:
	if uint32(B) <= uint32(C-l) {
		goto l
	}
	D = B + l
	if 2147483639 <= uint32(D) {
		goto m
	}
	az = C << 1
	if uint32(az) < uint32(D) {
		goto n
	}
	aA = az
o:
	if 1073741811 < uint32(C) {
		goto p
	}
	S = aA&2147483640 + 8
q:
	m.StepsLeft = c - 1
	T = Fn909(m, S)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto r
	}
s:
	if r < 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S | -2147483648
	E = D
	U = T
v:
	base.MemoryFill(m, l+U, int32(0), B)
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bq < 0 {
		goto w
	}
	br = E & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(br)
x:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(E+U))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if bu < 0 {
		goto y
	}
	V = e
z:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bv)
	bw = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bw)
	n = l1
	s = V
	o = l2
	W = aw
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto A
	}
	d = 0
	Y = 1
B:
	if o == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aF == bD {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	aa = bH
E:
	bI = base.B2i32(aa == -1)
	if aa == -1 {
		goto F
	}
	ab = o
G:
	if bI == Y {
		y = s
		k = ab
		goto b
	}
	t = ab
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if ac < 0 {
		goto I
	}
	h = ac
J:
	if bJ == s+h {
		goto K
	}
	i = s
L:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aV == b8 {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cc
N:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+232))
	m.StepsLeft = c - 1
	cf = Fn726(m, aW, b+23, b+22, i, b+204, cd, ce, b+220, b+32, b+28, b+24, b+240)
	a = m.M
	c = m.StepsLeft
	if cf != 0 {
		y = i
		k = t
		goto b
	}
	if W != 0 {
		goto O
	}
	N = 0
	cg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aX = cg - i
	if aX <= N {
		j = N
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aY = am - 43
	switch aY {
	case 0, 2:
		goto P
	default:
	}
	if am == 46 {
		goto Q
	}
	if 10 <= uint32((am-48)&255) {
		y = i
		k = t
		goto b
	}
	j = 1
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a0 == ch {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0 + 4
	n = d
	s = i
	o = t
	W = j
	goto d
m:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = ax&2147483647 - 1
	goto i
j:
	l = bo
	goto k
l:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax < 0 {
		goto S
	}
	ay = e
T:
	E = B + l
	U = ay
	goto v
S:
	ay = bp
	goto T
n:
	aA = D
	goto o
p:
	S = 2147483640
	goto q
r:
	if r < 0 {
		goto U
	}
	aC = e
V:
	base.MemoryCopy(m, T, aC, l)
	goto s
U:
	aC = aB
	goto V
t:
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	goto x
y:
	V = bt
	goto z
W:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b)+231)))
	if a1 < 0 {
		goto X
	}
	a2 = a1
Y:
	if a2 != 0 {
		goto Z
	}
aa:
	ap = b + 32
e:
	co = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cp = m.G0
	a3 = cp - 32
	m.G0 = a3
	if y != co {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	m.G0 = a3 + 32
	cU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cV
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq-ap < 5 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b)+231)))
	if ar < 0 {
		goto ac
	}
	a5 = ar
ad:
	if a5 == 0 {
		goto c
	}
	as = b + 32
	z = aq - 4
	if base.B2i32(as == aq)|base.B2i32(uint32(z) <= uint32(as)) == 0 {
		goto ae
	}
	A = ar
af:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cA = base.B2i32(base.I32_extend8_s(A) < 0)
	if base.I32_extend8_s(A) < 0 {
		goto ag
	}
	Q = b + 220
ah:
	a9 = b + 32
	if uint32(a9) < uint32(z) {
		goto ai
	}
	be = Q
aj:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if 125 < uint32((bf-1)&255) {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cD-1) < uint32(bf) {
		goto c
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bg == cE {
		goto am
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	au = cI
an:
	cJ = base.B2i32(au == -1)
	if au == -1 {
		goto ao
	}
	bh = d
ap:
	av = cJ
	bi = bh
aq:
	if k == 0 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bj == cK {
		goto as
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cO
at:
	if av^base.B2i32(bk == -1) != 0 {
		goto f
	}
au:
	cP = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cP | 2
f:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if cQ < 0 {
		goto av
	}
aw:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(b)+231)))
	if cS < 0 {
		goto ax
	}
ay:
	m.G0 = b + 352
	m.StepsLeft = c
	return bi
A:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD == bx {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	X = bB
aA:
	bC = base.B2i32(X == -1)
	if X == -1 {
		goto aB
	}
	aE = n
aC:
	d = aE
	Y = bC
	goto B
az:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+36))
	m.StepsLeft = c - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	X = bA
	goto aA
aB:
	aE = 0
	goto aC
b:
	goto W
C:
	Z = 0
	if Y == Z {
		t = Z
		goto H
	}
	y = s
	k = Z
	goto b
D:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	m.StepsLeft = c - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	aa = bG
	goto E
F:
	ab = 0
	goto G
I:
	h = bK
	goto J
K:
	if 0 < h {
		goto aD
	}
	ag = h << 1
	if ac < 0 {
		goto aE
	}
	bS = ag & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(bS)
	aM = b + 208
aF:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+ag))) = uint8(bT)
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = bU&2147483647 - 1
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	bV = base.B2i32(x < 0)
	if x < 0 {
		goto aH
	}
	I = 10
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if x < 0 {
		goto aJ
	}
	ah = x
aK:
	if uint32(ah) < uint32(I) {
		goto aL
	}
	if x < 0 {
		goto aM
	}
	b4 = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(b4)
	aU = b + 208
aN:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+I))) = uint8(b5)
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if b7 < 0 {
		goto aP
	}
	al = b + 208
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al + h
	i = al
	goto L
aD:
	f = b + 208
	if h != 0 {
		goto aR
	}
aS:
	goto aG
aT:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bL = base.B2i32(u < 0)
	if u < 0 {
		goto aU
	}
	F = 10
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u < 0 {
		goto aW
	}
	p = u
aX:
	if uint32(h) <= uint32(F-p) {
		goto aY
	}
	G = h + p
	if 2147483639 <= uint32(G) {
		goto aT
	}
	aI = F << 1
	if uint32(aI) < uint32(G) {
		goto aZ
	}
	aJ = aI
a0:
	if 1073741811 < uint32(F) {
		goto a1
	}
	ad = aJ&2147483640 + 8
a2:
	m.StepsLeft = c - 1
	ae = Fn909(m, ad)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto a3
	}
a4:
	if u < 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad | -2147483648
	H = G
	af = ae
a7:
	if h != 0 {
		goto a8
	}
a9:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bO < 0 {
		goto ba
	}
	bP = H & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bP)
bb:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(H+af))) = uint8(bQ)
	goto aS
aU:
	F = aG&2147483647 - 1
	goto aV
aW:
	p = bM
	goto aX
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG < 0 {
		goto bc
	}
	aH = f
bd:
	H = h + p
	af = aH
	goto a7
bc:
	aH = bN
	goto bd
aZ:
	aJ = G
	goto a0
a1:
	ad = 2147483640
	goto a2
a3:
	if u < 0 {
		goto be
	}
	aL = f
bf:
	base.MemoryCopy(m, ae, aL, p)
	goto a4
be:
	aL = aK
	goto bf
a5:
	m.StepsLeft = c - 1
	Fn1062(m, aK)
	a = m.M
	c = m.StepsLeft
	goto a6
a8:
	base.MemoryFill(m, p+af, int32(0), h)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	goto bb
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	bR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aM = bR
	goto aF
aH:
	I = aN
	goto aI
aJ:
	ah = bW
	goto aK
aL:
	g = b + 208
	v = I - ah
	if v != 0 {
		goto bg
	}
bh:
	goto aO
bi:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bX = base.B2i32(w < 0)
	if w < 0 {
		goto bj
	}
	J = 10
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w < 0 {
		goto bl
	}
	q = w
bm:
	if uint32(v) <= uint32(J-q) {
		goto bn
	}
	K = v + q
	if 2147483639 <= uint32(K) {
		goto bi
	}
	aQ = J << 1
	if uint32(aQ) < uint32(K) {
		goto bo
	}
	aR = aQ
bp:
	if 1073741811 < uint32(J) {
		goto bq
	}
	ai = aR&2147483640 + 8
br:
	m.StepsLeft = c - 1
	aj = Fn909(m, ai)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto bs
	}
bt:
	if w < 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai | -2147483648
	L = K
	ak = aj
bw:
	if v != 0 {
		goto bx
	}
by:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if b0 < 0 {
		goto bz
	}
	b1 = L & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(b1)
bA:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+ak))) = uint8(b2)
	goto bh
bj:
	J = aO&2147483647 - 1
	goto bk
bl:
	q = bY
	goto bm
bn:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO < 0 {
		goto bB
	}
	aP = g
bC:
	L = v + q
	ak = aP
	goto bw
bB:
	aP = bZ
	goto bC
bo:
	aR = K
	goto bp
bq:
	ai = 2147483640
	goto br
bs:
	if w < 0 {
		goto bD
	}
	aT = g
bE:
	base.MemoryCopy(m, aj, aT, q)
	goto bt
bD:
	aT = aS
	goto bE
bu:
	m.StepsLeft = c - 1
	Fn1062(m, aS)
	a = m.M
	c = m.StepsLeft
	goto bv
bx:
	base.MemoryFill(m, q+ak, int32(0), v)
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	goto bA
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aN
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aU = b3
	goto aN
aP:
	al = b6
	goto aQ
M:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+36))
	m.StepsLeft = c - 1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aW = cb
	goto N
O:
	j = 1
	goto a
P:
	if aX == 1 {
		j = N
		goto a
	}
	switch aY {
	case 0, 2:
		goto bF
	default:
		j = N
		goto a
	}
Q:
	j = 1
	goto a
bF:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aZ == 46 {
		goto bG
	}
	if 9 < uint32((aZ-48)&255) {
		y = i
		k = t
		goto b
	}
	j = 1
	goto a
bG:
	j = 1
	goto a
R:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+40))
	m.StepsLeft = c - 1
	ck = m.T0[cj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	n = d
	s = i
	o = t
	W = j
	goto d
bH:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = b + 32
	if 159 < an-ao {
		ap = ao
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(an))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 4
	ap = ao
	goto e
X:
	a2 = cl
	goto Y
Z:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if cm&1 != 0 {
		goto bH
	}
	goto aa
ab:
	cq = m.G1
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(cq+40))) = a4
	cr = base.AtomicLoad32_8u(m, int32(25946740), a4)
	if cr&1 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	cs = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if cs == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ct = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ct
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
g:
	cu = m.G0
	m.G0 = cu - 16
	m.StepsLeft = c - 1
	Fn1056(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a5 = cv
	goto ad
ae:
	O = as
	P = z
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	a6 = 4
	a7 = O + a6
	a8 = P - a6
	if uint32(a7) < uint32(a8) {
		O = a7
		P = a8
		goto bI
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+231)))
	A = cy
	goto af
ag:
	Q = cz
	goto ah
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if base.I32_extend8_s(A) < 0 {
		goto bJ
	}
	ba = A & 255
bK:
	R = Q
	at = a9
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if uint32((bb-1)&255) <= 125 {
		goto bM
	}
bN:
	bc = R + base.B2i32(1 < Q+ba-R)
	bd = at + 4
	if uint32(bd) < uint32(z) {
		R = bc
		at = bd
		goto bL
	}
	be = bc
	goto aj
bJ:
	ba = cB
	goto bK
bM:
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	if cC != bb {
		goto ak
	}
	goto bN
al:
	av = 1
	bi = 0
	goto aq
am:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	m.StepsLeft = c - 1
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	au = cH
	goto an
ao:
	bh = 0
	goto ap
ar:
	if av != 0 {
		goto au
	}
	goto f
as:
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	m.StepsLeft = c - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	bk = cN
	goto at
av:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	m.StepsLeft = c - 1
	Fn1062(m, cR)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.StepsLeft = c - 1
	Fn1062(m, cT)
	a = m.M
	c = m.StepsLeft
	goto ay
}
func Fn1065(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var d, O, z, i, c, ax, k, B, ay, az, r, P, Q, R, S, T int32
	var C, s, l, t, U, V, W, X, g, Y, Z, aA, aB, aC, aD, D int32
	var E, b, f, u, aE, aF, aG, aa, aH, ab, ac, aI, aJ, A, v, n int32
	var F, aK, aL, w, ad, ae, af, ag, ah, G, x, o, y, ai, aj, h int32
	var ak, al, aM, aN, aO, aP, H, I, j, J, am, an, ao, aQ, K, ap int32
	var aq, q, L, ar, as, at, aR, p, N, aS, au, av, aw int32
	_, _, _, _, _, _ = ay, aB, aF, aI, aK, aN
	d = l0 + l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&1 != 0 {
		b = l0
		f = l1
		goto a
	}
	if O&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + l1
	c = l0 - z
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != ax {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 3
	if W&X != X {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W & -2
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
c:
	m.StepsLeft = e
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = q << 2
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	p = aR
	N = j << (uint(at) % 32)
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&-8 == j {
		goto r
	}
	au = p + int32(uint32(N)>>29)&4
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		p = av
		N = N << 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(au+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	m.StepsLeft = e
	return
d:
	if r == 0 {
		b = c
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Y << 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if aA == c {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
u:
	if g == 0 {
		b = c
		f = i
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = g
	b = c
	f = i
	goto a
y:
	g = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	b = c
	f = i
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c != k {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto y
	}
	S = R
	T = c + 16
D:
	s = T
	t = S
	C = s
	l = t
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U != 0 {
		s = l + 20
		t = U
		C = s
		l = t
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V != 0 {
		s = l + 16
		t = V
		C = s
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = l
	goto d
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != B {
		goto z
	}
	ay = 25952400
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	b = c
	f = i
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	g = k
	goto d
C:
	S = Q
	T = c + 20
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = g
	if g != 0 {
		goto v
	}
	aB = 25952404
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aC & base.I32_rotl(int32(-2), Y)
	b = c
	f = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = g
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ac {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if aM == d {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
G:
	if h == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = h
	goto b
K:
	h = 0
	goto e
i:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == d {
		goto M
	}
	v = u&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= 255 {
		goto N
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ae != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af == 0 {
		goto K
	}
	ag = af
	ah = d + 16
Q:
	x = ah
	y = ag
	G = x
	o = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ai != 0 {
		x = o + 20
		y = ai
		G = x
		o = y
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aj != 0 {
		x = o + 16
		y = aj
		G = x
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h = o
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	aF = 25952412
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[7])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	aI = 25952408
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(b+A))) = A
	m.StepsLeft = e
	return
N:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
		goto b
	}
	aK = 25952400
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	h = n
	goto e
P:
	ag = ae
	ah = d + 20
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))) = h
	if h != 0 {
		goto H
	}
	aN = 25952404
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aO & base.I32_rotl(int32(-2), ak)
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = h
	goto J
k:
	J = j & 248
	am = J + 25952440
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))) = b
	*(*int32)(unsafe.Add(a, _consts[3])) = int32(int64(ar) | int64(as))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 25952704
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	m.StepsLeft = e
	return
o:
	at = 25 - int32(uint32(q)>>1)
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto c
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var co, b, t, cp, p, B, k, C, an, g, cq, cr, cs, ct, cu, cv int32
	var cw, cx, ao, d, cy, cz, ap, D, cA, cB, cC, aq, cD, cE, E, cF int32
	var ar, as, at, au, cG, cH, F, cI, av, aw, ax, ay, cJ, cK, G, cL int32
	var az, aA, aB, H, cM, aC, aD, aE, aF, cN, cO, u, cP, aG, aH, aI int32
	var cQ, aJ, aK, aL, aM, cR, cS, I, cT, aN, aO, aP, v, cU, aQ, aR int32
	var aS, cV, aT, aU, aV, aW, cW, cX, q, cY, aX, aY, aZ, cZ, a0, a1 int32
	var a2, c0, a3, a4, a5, a6, c1, c2, i, a7, c3, c4, c5, c6, a8, a9 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, h, e, ba, J, K, n int32
	var bb, dh, di, dj, L, N, dk, dl, bc, o, O, P, dm, Q, bd, R int32
	var be, bf, bg, dn, f, do, dp, bh, S, dq, dr, ds, bi, dt, du, T int32
	var dv, bj, bk, bl, bm, dw, dx, U, dy, bn, bo, bp, bq, dz, dA, V int32
	var dB, br, bs, bt, W, dC, bu, bv, bw, bx, dD, dE, w, dF, by, bz int32
	var bA, dG, bB, bC, bD, bE, dH, dI, X, dJ, bF, bG, bH, x, dK, bI int32
	var bJ, bK, dL, bL, bM, bN, bO, dM, dN, r, dO, bP, bQ, bR, dP, bS int32
	var bT, bU, dQ, bV, bW, bX, bY, dR, dS, j, bZ, y, dT, z, dU, dV int32
	var dW, dX, Y, dY, dZ, b0, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, b1, Z, aa, ec, ed, b2, ab, b3, ac, b4, b5, ee, ef, eg int32
	var eh, ad, ei, ej, b6, ek, el, em, b7, en, eo, ae, af, b8, ag, ep int32
	var b9, s, A, eq, ah, er, es, et, eu, ev, ew, ex, ey, ez, ca, cb int32
	var cc, cd, ce, eA, cf, ai, aj, ak, cg, eB, ch, ci, eC, al, cj, l int32
	var eD, eE int32
	var eF, ck, cl, eG, cm, am, cn int64
	co = m.G0
	b = co - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	t = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	if uint32(l4) <= uint32(l3) {
		goto t
	}
	p = b + 16
	B = l5 + 8
	k = l0 + 48
	C = b + 32
	an = b + 52
	g = l3
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if cq == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if 0 <= g {
		goto w
	}
	d = b - -64
	if uint32(g) <= 999999 {
		goto x
	}
	if uint32(g) <= 99999999 {
		goto y
	}
	I = base.I32_div_u_s(g, int32(100000000))
	if uint32(g) <= 999999999 {
		goto z
	}
	q = 1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(q)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cY)
	aX = g - I*100000000
	aY = 1000000
	aZ = base.I32_div_u_s(aX, aY)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<(uint(q)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cZ)
	a0 = aX - aZ*aY
	a1 = 10000
	a2 = base.I32_div_u_s(a0, a1)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<(uint(q)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(c0)
	a3 = a0 - a2*a1
	a4 = 65535
	a5 = 100
	a6 = base.I32_div_u_s(a3&a4, a5)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(q)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(c1)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32((a3-a6*a5)&a4<<(uint(q)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(c2)
	i = d + 10
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = c - 1
	a7 = Fn6707(m, l0, d, i-d, b+56)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if a8 != 0 {
		goto C
	}
D:
	m.StepsLeft = c - 1
	c7 = Fn6978(m, l0, l1, C, an, p)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	db = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c7 != 0 {
		goto i
	}
	l = 0
c:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	m.G0 = b + 80
	m.StepsLeft = c
	return l
t:
	l = 1
	goto c
E:
	l = al
	goto c
f:
	eC = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = eC + al
	cj = g + al
	if cj != l4 {
		g = cj
		goto u
	}
	goto E
j:
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if eg != 25358736 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = eh - 16
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if uint32(e+1) < uint32(ei) {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ej
l:
	b6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	el = *(*int32)(unsafe.Add(a, uint32(ek&-1048576)+32))
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(el)+8))))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if em != 0 {
		goto F
	}
	base.MemoryCopy(m, b7+e<<3, p, int32(8))
	eA = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if eA != 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = cf + e<<3
	aj = b6
	ak = 0 - e
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(cn) < 18446743571198377984 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cn)&-1048576)))
	if cg == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cf-16)))
	m.StepsLeft = c - 1
	Fn1174(m, cg, h, 1, int32(uint32(eB)>>21)-ak, aj)
	a = m.M
	c = m.StepsLeft
H:
	goto f
n:
	ac = b3
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(ac))) = -506806140927
	b4 = ac + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b4 != b5+ab<<3 {
		ac = b4
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b5-12))) = ab
	goto j
d:
	m.StepsLeft = c - 1
	eb = Fn6989(m, h, l0, o)
	a = m.M
	c = m.StepsLeft
	if eb == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = b1 - 16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(o) <= uint32(aa) {
		goto j
	}
	if uint32(aa) < uint32(e) {
		goto K
	}
	b2 = b1
L:
	ab = o
	b3 = b2 + aa<<3
	goto n
M:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	l = 0
	goto c
N:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	l = 0
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h != 0 {
		goto O
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d3+d4<<3))) = eG
	goto f
v:
	m.StepsLeft = c - 1
	cr = Fn1144(m, l0, l1, l2, g, b+24, p)
	a = m.M
	c = m.StepsLeft
	if cr == 0 {
		goto P
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cs == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if ct == 0 {
		goto Q
	}
R:
	goto f
P:
	l = 0
	goto c
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = -506806140927
	goto R
w:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g<<(uint(ao)%32) | ao
	goto B
x:
	if uint32(g) <= 9999 {
		goto S
	}
	E = base.I32_div_u_s(g, int32(10000))
	if uint32(g) <= 99999 {
		goto T
	}
	F = 1
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cI)
	av = g - E*10000
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(av&aw, ax)
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(F)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32((av-ay*ax)&aw<<(uint(F)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cK)
	i = d + 6
	goto a
S:
	if uint32(g) <= 99 {
		goto U
	}
	ap = g & 65535
	D = base.I32_div_u_s(ap, int32(100))
	if uint32(g) <= 999 {
		goto V
	}
	aq = 1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(aq)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cD)
	cE = int32(*(*uint16)(unsafe.Add(a, uint32((g-D*100)&65535<<(uint(aq)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cE)
	i = d + 4
	goto a
U:
	if !(uint32(g) <= 9) {
		cz = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cz)
		i = d + 2
		goto a
	}
	cy = g | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cy)
	i = d + 1
	goto a
V:
	cA = D | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cA)
	cB = base.I32_rem_u_s(ap, int32(100))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cC)
	i = d + 3
	goto a
T:
	cF = E | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cF)
	ar = base.I32_rem_u_s(g, int32(10000))
	as = 100
	at = base.I32_div_u_s(ar, as)
	au = 1
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(au)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32((ar-at*as)&65535<<(uint(au)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(cH)
	i = d + 5
	goto a
y:
	G = base.I32_div_u_s(g, int32(1000000))
	if !(uint32(g) <= 9999999) {
		u = 1
		cP = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(u)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cP)
		aG = g - G*1000000
		aH = 10000
		aI = base.I32_div_u_s(aG, aH)
		cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(u)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cQ)
		aJ = aG - aI*aH
		aK = 65535
		aL = 100
		aM = base.I32_div_u_s(aJ&aK, aL)
		cR = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(u)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cR)
		cS = int32(*(*uint16)(unsafe.Add(a, uint32((aJ-aM*aL)&aK<<(uint(u)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cS)
		i = d + 8
		goto a
	}
	cL = G + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cL)
	az = base.I32_rem_u_s(g, int32(1000000))
	aA = 10000
	aB = base.I32_div_u_s(az, aA)
	H = 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(H)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cM)
	aC = az - aB*aA
	aD = 65535
	aE = 100
	aF = base.I32_div_u_s(aC&aD, aE)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(H)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(cN)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32((aC-aF*aE)&aD<<(uint(H)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(cO)
	i = d + 7
	goto a
z:
	cT = I | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cT)
	aN = base.I32_rem_u_s(g, int32(100000000))
	aO = 1000000
	aP = base.I32_div_u_s(aN, aO)
	v = 1
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(v)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cU)
	aQ = aN - aP*aO
	aR = 10000
	aS = base.I32_div_u_s(aQ, aR)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<(uint(v)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(cV)
	aT = aQ - aS*aR
	aU = 65535
	aV = 100
	aW = base.I32_div_u_s(aT&aU, aV)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(v)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(cW)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32((aT-aW*aV)&aU<<(uint(v)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(cX)
	i = d + 9
	goto a
W:
	m.StepsLeft = c - 1
	dc = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, C, an, p)
	a = m.M
	c = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	de = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dc != 0 {
		goto i
	}
	l = 0
	goto c
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if a9 != 0 {
		goto W
	}
	goto D
O:
	e = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if J&2 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = K - 16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	dh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dh != 25358736 {
		goto o
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if di&2 == 0 {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(dj) <= uint32(e+1) {
		goto h
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(e) < uint32(L) {
		goto X
	}
	o = e + 1
	if base.B2i32(o == 0)|J&4 != 0 {
		goto h
	}
	if uint32(o) < 1001 {
		goto p
	}
	if 268435453 < uint32(o) {
		goto h
	}
	O = int32(uint32(o)>>3) - 1
	if uint32(L) < uint32(O) {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dm&128 == 0 {
		goto Y
	}
	if P == 0 {
		goto k
	}
	Q = K
	bd = P
	R = O
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ck = *(*int64)(unsafe.Add(a, uint32(Q)))
	cl = ck & -4294967296
	if base.B2i32(base.I32_wrap_i64(ck) != 1)&base.B2i32(cl == -506806140928) != 0 {
		goto N
	}
	if cl != -506806140928 {
		goto aa
	}
	bf = R
ab:
	bg = bd - 1
	if bg != 0 {
		Q = Q + 8
		bd = bg
		R = bf
		goto Z
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if 0 <= e {
		goto q
	}
	f = b + 44
	if uint32(e) <= 999999 {
		goto ac
	}
	if uint32(e) <= 99999999 {
		goto ad
	}
	X = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto ae
	}
	r = 1
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(r)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dO)
	bP = e - X*100000000
	bQ = 1000000
	bR = base.I32_div_u_s(bP, bQ)
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<(uint(r)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(dP)
	bS = bP - bR*bQ
	bT = 10000
	bU = base.I32_div_u_s(bS, bT)
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<(uint(r)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dQ)
	bV = bS - bU*bT
	bW = 65535
	bX = 100
	bY = base.I32_div_u_s(bV&bW, bX)
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<(uint(r)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(dR)
	dS = int32(*(*uint16)(unsafe.Add(a, uint32((bV-bY*bX)&bW<<(uint(r)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(dS)
	j = b + 54
b:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	m.StepsLeft = c - 1
	bZ = Fn6707(m, l0, f, j-f, b - -64)
	a = m.M
	c = m.StepsLeft
	if bZ == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
af:
	m.StepsLeft = c - 1
	d0 = Fn6838(m, l0, B, C, p, 1)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d0 != 0 {
		goto f
	}
	l = 0
	goto c
q:
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e<<(uint(b0)%32) | b0
	goto af
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	goto q
Y:
	if uint32(O) <= uint32(P) {
		goto d
	}
	goto k
p:
	if base.B2i32(J&16384 == 0)|L != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+72))
	z = *(*int32)(unsafe.Add(a, uint32(dT+56)))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dU != h {
		goto ag
	}
	Y = y + 1140
r:
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dY != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn6407(m, l0, h)
	a = m.M
	c = m.StepsLeft
	goto d
X:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(e) < uint32(N) {
		goto j
	}
	if uint32(N) < uint32(e) {
		goto ah
	}
	bc = K
ai:
	ab = e + 1
	b3 = bc + N<<3
	goto n
ah:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dk | 128
	dl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = dl
	goto ai
aa:
	be = R - 1
	if be == 0 {
		goto p
	}
	bf = be
	goto ab
ac:
	if uint32(e) <= 9999 {
		goto aj
	}
	T = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto ak
	}
	U = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dy)
	bn = e - T*10000
	bo = 65535
	bp = 100
	bq = base.I32_div_u_s(bn&bo, bp)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(U)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(dz)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32((bn-bq*bp)&bo<<(uint(U)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dA)
	j = b + 50
	goto b
aj:
	if uint32(e) <= 99 {
		goto al
	}
	bh = e & 65535
	S = base.I32_div_u_s(bh, int32(100))
	if uint32(e) <= 999 {
		goto am
	}
	bi = 1
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(bi)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32((e-S*100)&65535<<(uint(bi)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(du)
	j = b + 48
	goto b
al:
	if !(uint32(e) <= 9) {
		dp = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dp)
		j = b + 46
		goto b
	}
	do = e | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(do)
	j = b + 45
	goto b
am:
	dq = S | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dq)
	dr = base.I32_rem_u_s(bh, int32(100))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(ds)
	j = b + 47
	goto b
ak:
	dv = T | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dv)
	bj = base.I32_rem_u_s(e, int32(10000))
	bk = 100
	bl = base.I32_div_u_s(bj, bk)
	bm = 1
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<(uint(bm)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(dw)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32((bj-bl*bk)&65535<<(uint(bm)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(dx)
	j = b + 49
	goto b
ad:
	V = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		w = 1
		dF = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(w)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dF)
		by = e - V*1000000
		bz = 10000
		bA = base.I32_div_u_s(by, bz)
		dG = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<(uint(w)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(dG)
		bB = by - bA*bz
		bC = 65535
		bD = 100
		bE = base.I32_div_u_s(bB&bC, bD)
		dH = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(w)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dH)
		dI = int32(*(*uint16)(unsafe.Add(a, uint32((bB-bE*bD)&bC<<(uint(w)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(dI)
		j = b + 52
		goto b
	}
	dB = V + 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dB)
	br = base.I32_rem_u_s(e, int32(1000000))
	bs = 10000
	bt = base.I32_div_u_s(br, bs)
	W = 1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<(uint(W)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(dC)
	bu = br - bt*bs
	bv = 65535
	bw = 100
	bx = base.I32_div_u_s(bu&bv, bw)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(W)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(dD)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32((bu-bx*bw)&bv<<(uint(W)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(dE)
	j = b + 51
	goto b
ae:
	dJ = X | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dJ)
	bF = base.I32_rem_u_s(e, int32(100000000))
	bG = 1000000
	bH = base.I32_div_u_s(bF, bG)
	x = 1
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<(uint(x)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(dK)
	bI = bF - bH*bG
	bJ = 10000
	bK = base.I32_div_u_s(bI, bJ)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<(uint(x)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(dL)
	bL = bI - bK*bJ
	bM = 65535
	bN = 100
	bO = base.I32_div_u_s(bL&bM, bN)
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<(uint(x)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(dM)
	dN = int32(*(*uint16)(unsafe.Add(a, uint32((bL-bO*bN)&bM<<(uint(x)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+7)) = uint16(dN)
	j = b + 53
	goto b
an:
	Y = y + 1148
	goto r
ag:
	dV = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if dV != 0 {
		goto ao
	}
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if h != dX {
		goto d
	}
	Y = y + 1156
	goto r
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if h == dW {
		goto an
	}
	goto ap
J:
	l = 0
	goto c
K:
	ec = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ec | 128
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = ed
	goto L
g:
	goto H
F:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b7-16)))
	ae = e + int32(uint32(eo)>>21)
	af = p
	b8 = b6
	ag = e << 3
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = ep + ag
	cm = *(*int64)(unsafe.Add(a, uint32(b9)))
	if uint64(cm) < 18446743571198377984 {
		goto e
	}
	s = base.I32_wrap_i64(cm)
	A = s & -1048576
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	if eq != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)+32))
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	if er == 0 {
		goto e
	}
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(es)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if et == 1 {
		goto ar
	}
as:
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, ex, s, ez)
	a = m.M
	c = m.StepsLeft
e:
	am = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = am
	if uint64(am) < 18446743571198377984 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if ca == 0 {
		goto s
	}
	cb = 1
	m.StepsLeft = c - 1
	Fn1174(m, ca, h, cb, ae, cb)
	a = m.M
	c = m.StepsLeft
s:
	cc = 8
	cd = 1
	ce = b8 - cd
	if ce != 0 {
		ae = ae + cd
		af = af + cc
		b8 = ce
		ag = ag + cc
		goto aq
	}
	goto g
ar:
	eu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+68))
	ew = *(*int32)(unsafe.Add(a, uint32(en+172)))
	if ev != ew {
		goto e
	}
	goto as
m:
	ch = 1
	ci = aj - ch
	if ci != 0 {
		ai = ai + 8
		aj = ci
		ak = ak - ch
		goto G
	}
	goto g
	goto g
}
func Fn1216(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, h, v, i, F, d, j, w, x, k, e, y, l, c, G, z int32
	var H, I, n, J, A, o, K, L, N, O, P, Q, R, f, p, S int32
	var B, q, T, C, D, r, U, s, V, W, X, Y, Z, aa, ab, ac int32
	var g, t, E int32
	u = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == u {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto j
	}
	k = 1
k:
	e = k << 2
	m.StepsLeft = b - 1
	y = Fn1064(m, h, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto l
	}
	E = y
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 == 0 {
		goto n
	}
	s = r & -2
	V = *(*int32)(unsafe.Add(a, uint32(s)+112))
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+968))
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, V+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = T << 2
	if C != 0 {
		goto r
	}
s:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	m.StepsLeft = b
	return D
t:
	n = i & -2
	J = *(*int32)(unsafe.Add(a, uint32(n)+112))
	A = 0
	o = 4
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, J+832)
	a = m.M
	b = m.StepsLeft
	switch A {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	v = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		B = u
		q = v
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&1 != 0 {
		goto t
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+73)) = uint8(F)
	goto a
x:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto y
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(I)
	goto a
j:
	if 268435455 < uint32(d) {
		goto x
	}
	j = 1
	w = 3
	x = d << (uint(w) % 32)
	k = d<<(uint(j)%32) | base.B2i32(uint32(w) < uint32(j<<(uint(0-base.I32_clz(x-j))%32)-x))
	goto k
y:
	c = l & -2
	if c != 0 {
		goto z
	}
A:
	goto a
z:
	G = *(*int32)(unsafe.Add(a, uint32(c)+160))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = G + z
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H - z
	goto A
B:
	if p == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = S
	q = p
	goto f
g:
	goto B
c:
	p = 0
	goto g
d:
	if f != 0 {
		p = f
		goto g
	}
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
u:
	m.StepsLeft = b - 1
	R = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	f = R
	goto d
w:
	m.StepsLeft = b - 1
	Q = Fn1064(m, A, o)
	a = m.M
	b = m.StepsLeft
	f = Q
	goto d
v:
	m.StepsLeft = b - 1
	P = Fn1063(m, o, 1)
	a = m.M
	b = m.StepsLeft
	f = P
	goto d
r:
	base.MemoryCopy(m, q, B, C)
	goto s
n:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+73)) = uint8(U)
	goto a
C:
	if t != 0 {
		E = t
		goto m
	}
	goto a
h:
	goto C
b:
	t = 0
	goto h
e:
	if g != 0 {
		t = g
		goto h
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	ac = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	g = ac
	goto e
q:
	m.StepsLeft = b - 1
	ab = Fn1064(m, h, e)
	a = m.M
	b = m.StepsLeft
	g = ab
	goto e
p:
	m.StepsLeft = b - 1
	aa = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	g = aa
	goto e
}
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, z, aq, bO, bP, bQ, bR, bS, j, ar, bT, as, bU, bV, bW int32
	var bX, bY, bZ, e, L, b0, at, b1, au, av, b2, b3, aw, ax, b4, b5 int32
	var l, h, b6, b7, b8, ay, b9, ca, cb, cc, k, cd, N, ce, az, O int32
	var aA, cf, cg, ch, ci, n, d, A, o, i, aB, cj, ck, aC, aD, cl int32
	var cm, aE, aF, cn, co, cp, B, cq, aG, cr, cs, aH, aI, ct, cu, aJ int32
	var p, cv, q, cw, f, aK, aL, cx, cy, P, C, aM, cz, aN, aO, D int32
	var cA, aP, aQ, aR, aS, Q, R, S, T, U, cB, V, E, cC, W, X int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, cD, a1, a2, cE, r, cF, g, a3 int32
	var a4, cG, cH, Y, F, a5, cI, a6, a7, G, cJ, a8, a9, ba, bb, Z int32
	var aa, ab, ac, ad, cK, ae, H, cL, af, ag, bc, s, bd, cM, cN, be int32
	var bf, bg, cO, cP, bh, cQ, cR, bi, cS, cT, bj, cU, cV, cW, cX, ah int32
	var cY, cZ, bk, c0, bl, c1, bm, bn, c2, c3, bo, c4, c5, bp, c6, c7 int32
	var c8, c9, ai, da, db, bq, dc int32
	var w, dd, u, I, x, br, de, bs, bt, aj, bu, bv, df, dg, bw, bx int64
	var ak, by, bz, bA, dh, bB, bC, y, bD, bE, al, bF, bG, di, dj, bH int64
	var bI, am, bJ, bK, J, v, bL int64
	var an, bM, dk, bN, ao, ap float64
	_, _, _, _, _, _ = cC, cL, cY, c0, da, dc
	t = m.G0
	c = t + -64
	m.G0 = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&-4294967296 != -498216206336 {
		u = w
		goto d
	}
	z = base.I32_wrap_i64(w)
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == 25361976 {
		goto r
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if bQ&48 != 0 {
		u = w
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS != 25437567 {
		u = w
		goto d
	}
	j = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bT&48 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bU != 25437567 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+672))
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bW == bY {
		goto v
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if bZ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	L = e & -1048576
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b0 != 0 {
		l = e
		goto b
	}
	at = L - -64
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(e)>>6)&16380-256)))))
	au = int32(uint32(e) >> 3)
	if int32(uint32(b1)>>(uint(au)%32))&1 != 0 {
		l = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+32))
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	if b2 != 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if b3 == 1 {
		l = e
		goto b
	}
	aw = 1
	ax = au&131071 + aw
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(ax)>>3)&32764-256)))))
	if int32(uint32(b5)>>(uint(ax)%32))&aw == b4 {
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
		goto x
	}
y:
	if h == 0 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 == 25361976 {
		N = h
		goto j
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = dd
d:
	if 18446743528248705024 <= uint64(u) {
		goto A
	}
	ay = 0
B:
	switch ay {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto C
	case 6:
		goto D
	case 8:
		goto E
	case 10:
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
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = m.G1
	bm = 40
	*(*int32)(unsafe.Add(a, uint32(c1+bm))) = bl
	bn = 8530192
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+bm)))
	m.StepsLeft = b - 1
	bo = Fn927(m, c3)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c4 < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	c5 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bp = c5
L:
	c6 = *(*int32)(unsafe.Add(a, _consts[13]))
	c7 = *(*int32)(unsafe.Add(a, _consts[14]))
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if c8 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	c9 = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	da = Fn985(m, bn, c9, 1, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ai)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	db = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = 25925896
	m.StepsLeft = b - 1
	dc = Fn985(m, bo, db, 1, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = c7
	*(*int32)(unsafe.Add(a, _consts[13])) = c6
	if base.B2i32(bp == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bh = 8530256
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+40)))
	m.StepsLeft = b - 1
	bi = Fn927(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, _consts[12]))
	if cS < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	cT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bj = cT
Q:
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	cV = *(*int32)(unsafe.Add(a, _consts[14]))
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if cW == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	cX = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	ah = 25925896
	m.StepsLeft = b - 1
	cY = Fn985(m, bh, cX, 1, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ah)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	cZ = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = 25925896
	m.StepsLeft = b - 1
	c0 = Fn985(m, bi, cZ, 1, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cV
	*(*int32)(unsafe.Add(a, _consts[13])) = cU
	if base.B2i32(bj == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(cP+40))) = a3
	goto l
V:
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(cO+40))) = aK
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	m.G0 = c - -64
	m.StepsLeft = b
	return be
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 12
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + -20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	az = 16
	an = *(*float64)(unsafe.Add(a, uint32(N+az)))
	if l1 != 0 {
		goto W
	}
	O = 8637704
X:
	I = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(I) <= 18446743536838639615 {
		goto Y
	}
	aA = 0
	m.StepsLeft = b - 1
	cf = Fn1672(m, l0, O, t+-32)
	a = m.M
	b = m.StepsLeft
	if cf == aA {
		bd = aA
		goto Z
	}
aa:
	if base.F64_ne(an, an) != 0 {
		goto ab
	}
	x = base.I64_trunc_sat_f64_s(an)
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	n = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ac
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto ad
	}
	aE = A + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aF == 0 {
		goto ae
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cp = Fn1015(m, cn, co)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto af
	}
	aH = aE
ag:
	aI = aH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	ct = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = cu - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		goto ah
	}
ai:
	p = ct
aj:
	if p != 0 {
		goto ak
	}
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	aK = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto V
	}
	aL = f + 24
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cx != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 658
	dg = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dg
	bw = 1000
	bx = base.I64_div_s(x, bw)
	ak = (x-bx*bw)>>63 + bx
	if ak < -8640000000000 {
		goto an
	}
	by = ak
ao:
	if 8640000000000 < ak {
		goto ap
	}
	bz = by
aq:
	m.StepsLeft = b - 1
	cy = Fn6465(m, aL, f+112, bz, t+-56)
	a = m.M
	b = m.StepsLeft
	P = 0
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = C & 128
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = C & 15
	if aN == P {
		R = P
		S = P
		goto f
	}
	aO = m.G1
	D = aO + 52
	cA = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cA != aP&1073741823 {
		W = 63
		goto g
	}
	if C&3 != 1 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aQ - 1
	X = 0
ar:
	if X != 0 {
		bl = X
		goto k
	}
	aT = cy
as:
	bA = base.I64_extend_i32_s(aT) + x
	dh = base.I64_div_u_s(bA+46387767571200000, int64(86400000))
	aU = 3
	aV = base.I32_wrap_i64(dh)<<2 | aU
	aW = 146097
	aX = base.I32_div_u_s(aV, aW)
	aY = aV - aX*aW | aU
	bB = base.I64_extend_i32_u(aY) * 2939745
	aZ = -696719417
	a0 = aY * 2939745
	cD = base.I32_div_u_s(a0, int32(11758980))
	a1 = int32(uint32(cD*2141+132377) >> 16)
	if uint32(aZ) < uint32(a0) {
		goto at
	}
	a2 = a1
au:
	dk = *(*float64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	bN = Fn1377(m, base.F64_convert_i32_s(aX*100+base.I32_wrap_i64(int64(uint64(bB)>>32))+base.B2i32(uint32(aZ) < uint32(base.I32_wrap_i64(bB)))-1468000), base.F64_convert_i32_s(a2), dk)
	a = m.M
	b = m.StepsLeft
	bC = base.I64_rem_s(bA, int64(86400000))
	if uint64(base.I64_reinterpret_f64(bN)&9223372036854775807) < 9218868437227405312 {
		goto av
	}
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
aw:
	if base.F64_lt(base.F64_abs(ao), float64(8.6400000864e+15)) != 0 {
		goto ax
	}
	J = int64(-9223372036854775807 - 1)
ay:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = v
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = v
	*(*int64)(unsafe.Add(a, uint32(s+56))) = v
	*(*int64)(unsafe.Add(a, uint32(s+48))) = v
	*(*int64)(unsafe.Add(a, uint32(s+40))) = v
	*(*int64)(unsafe.Add(a, uint32(s+32))) = v
	bL = J >> 63
	if 8640000000000000 < uint64(J^bL-bL) {
		goto az
	}
	ap = base.F64_convert_i64_s(J)
aA:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = ap
	*(*float64)(unsafe.Add(a, uint32(l2))) = ap
aB:
	bd = 1
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	be = bd
	bf = cM
	bg = cN
	goto m
o:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + -20
	be = 0
	bf = cd
	bg = l0 + 12
	goto m
r:
	N = z
	goto j
t:
	h = j
	goto c
u:
	h = j
	goto c
v:
	h = j
	goto c
w:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
x:
	if j != h {
		j = h
		goto s
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8503546
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, t+-48, 2)
	a = m.M
	b = m.StepsLeft
	goto o
E:
	k = 8477382
	goto a
F:
	k = 8534366
	goto a
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	k = cc
	goto a
H:
	k = 8411591
	goto a
J:
	k = 8479425
	goto a
I:
	k = 8493787
	goto a
C:
	k = 8480040
	goto a
D:
	k = 8529440
	goto a
A:
	ay = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto B
W:
	O = l2 + az
	goto X
Y:
	if uint64(I) < 18446743528248705024 {
		goto aC
	}
	bM = base.F64_convert_i32_s(base.I32_wrap_i64(I))
aD:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bM
	goto aa
aC:
	bM = base.F64_reinterpret_i64(I)
	goto aD
ab:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aB
ac:
	p = 0
	goto aj
ae:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	br = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = br
	de = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = de
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = br
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = ck - aB
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC == 0 {
		goto aF
	}
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cl = Fn6462(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cm != 0 {
		goto e
	}
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aH
aF:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aG
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	B = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if B == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = cq - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
p:
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cr + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = cs
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ai
ak:
	cv = m.G0
	q = cv - 32
	m.G0 = q
	bs = 1000
	bt = base.I64_div_s(x, bs)
	aj = (x-bt*bs)>>63 + bt
	if aj < -8640000000000 {
		goto aI
	}
	bu = aj
aJ:
	if 8640000000000 < aj {
		goto aK
	}
	bv = bu
aL:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	df = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = df
	m.StepsLeft = b - 1
	cw = Fn6465(m, p, p+88, bv, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	aT = cw
	goto as
aI:
	bu = -8639999913600
	goto aJ
aK:
	bv = 8640000000000
	goto aL
al:
	m.StepsLeft = b - 1
	Fn6461(m, aL)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	by = -8639999913600
	goto ao
ap:
	bz = 8640000000000
	goto aq
g:
	X = W
	goto ar
f:
	T = f + 4
aM:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	cB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(U), base.Ui32(R)))
	if U != cB {
		goto aM
	}
	V = 0
	if base.B2i32(aN == V)|base.B2i32(aM == V) == V {
		goto aN
	}
aO:
	E = 0
	if base.B2i32(cz == E)&base.B2i32(E <= U) != 0 {
		W = E
		goto g
	}
	cC = base.AtomicNotify(m, T, int32(0), int32(1))
	W = E
	goto g
n:
	if aM != 0 {
		goto aP
	}
aQ:
	aR = aP << 1 & (C << 29) >> 31 & 2147483647
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	if Q == aO+124 {
		R = aR
		S = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q-4))) = aS
	R = aR
	S = D
	goto f
aP:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = f + 16
	goto aQ
aN:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 0
	goto aO
at:
	a2 = a1 - 12
	goto au
av:
	ao = base.F64_add(base.F64_mul(bN, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(bC>>63)&86400000+base.I32_wrap_i64(bC)))
	goto aw
ax:
	y = base.I64_trunc_sat_f64_s(ao)
	if p != 0 {
		goto aR
	}
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	a3 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto U
	}
	a4 = g + 24
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cG != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 657
	dj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = dj
	bH = 1000
	bI = base.I64_div_s(y, bH)
	am = (y-bI*bH)>>63 + bI
	if am < -8640000000000 {
		goto aU
	}
	bJ = am
aV:
	if 8640000000000 < am {
		goto aW
	}
	bK = bJ
aX:
	m.StepsLeft = b - 1
	cH = Fn6465(m, a4, g+72, bK, c)
	a = m.M
	b = m.StepsLeft
	Y = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = F & 128
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = F & 15
	if a6 == Y {
		aa = Y
		ab = Y
		goto h
	}
	a7 = m.G1
	G = a7 + 52
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cJ != a8&1073741823 {
		af = 63
		goto i
	}
	if F&3 != 1 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a9 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a9 - 1
	ag = 0
aY:
	if ag != 0 {
		bl = ag
		goto k
	}
	bc = cH
aZ:
	J = y - base.I64_extend_i32_s(bc)
	goto ay
aR:
	cE = m.G0
	r = cE - 32
	m.G0 = r
	bD = 1000
	bE = base.I64_div_s(y, bD)
	al = (y-bE*bD)>>63 + bE
	if al < -8640000000000 {
		goto a0
	}
	bF = al
a1:
	if 8640000000000 < al {
		goto a2
	}
	bG = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	di = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = di
	m.StepsLeft = b - 1
	cF = Fn6465(m, p, p+48, bG, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bc = cF
	goto aZ
a0:
	bF = -8639999913600
	goto a1
a2:
	bG = 8640000000000
	goto a3
aS:
	m.StepsLeft = b - 1
	Fn6461(m, a4)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	bJ = -8639999913600
	goto aV
aW:
	bK = 8640000000000
	goto aX
i:
	ag = af
	goto aY
h:
	ac = g + 4
a4:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ad), base.Ui32(aa)))
	if ad != cK {
		goto a4
	}
	ae = 0
	if base.B2i32(a6 == ae)|base.B2i32(a5 == ae) == ae {
		goto a5
	}
a6:
	H = 0
	if base.B2i32(cI == H)&base.B2i32(H <= ad) != 0 {
		af = H
		goto i
	}
	cL = base.AtomicNotify(m, ac, int32(0), int32(1))
	af = H
	goto i
q:
	if a5 != 0 {
		goto a7
	}
a8:
	ba = a8 << 1 & (F << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	if Z == a7+124 {
		aa = ba
		ab = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = bb
	aa = ba
	ab = G
	goto h
a7:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = g + 16
	goto a8
a5:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = 0
	goto a6
az:
	ap = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aA
P:
	bj = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
K:
	bp = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aC, b, i, aD, aE, w, j, f, x, aF, aG, y, n, K, L int32
	var k, z, o, N, O, P, Q, R, S, A, p, T, B, U, V, aH int32
	var aI, aJ, C, aK, W, X, Y, Z, aa, aL, aM, aN, aO, ab, aP, D int32
	var ac, E, aQ, aR, q int32
	var ad, v, ae, F, af, ag, ah, G, l, ai, aS, aj, ak, H, al, g int64
	var r, am, s, t, an, ao, ap, I, aq, J, ar, as, at, au int64
	var h, av, aw, ax, ay, d, az, aA, e, aB float64
	u = 0
	aC = m.G0
	b = aC - 32
	m.G0 = b
	i = l2 + 16
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l1 != 0 {
		goto h
	}
	if ad != -506806140923 {
		goto i
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	X = 12
	Y = l0 + X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	Z = b + X
	aa = *(*int32)(unsafe.Add(a, uint32(i+l1<<3)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa != aL {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
	e = float64(0)
n:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	aP = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	D = Fn6851(m, l0, 25377272, Z, b+16)
	a = m.M
	c = m.StepsLeft
	if D == ab {
		E = u
		goto e
	}
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	aB = e
p:
	ac = 0
	ar = base.I64_reinterpret_f64(e)
	as = ar & 9223372036854775807
	at = 9218868437227405312
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == ac)|(base.B2i32(ar == int64(-9223372036854775807-1))|base.B2i32(as == at)|base.B2i32(uint64(at) < uint64(as)))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == ac)|base.F64_ne(e, base.F64_trunc(e))) != 0 {
		goto q
	}
	au = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
r:
	*(*int64)(unsafe.Add(a, uint32(D+16))) = au
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(D) | -498216206336
	E = 1
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	q = E
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return q
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	q = 1
	goto b
h:
	v = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(v) < 18446743536838639616 {
		l = v
		goto c
	}
	ae = v & -4294967296
	if ae == -493921239040 {
		l = v
		goto c
	}
	if ae == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	aE = Fn1672(m, l0, i, b+16)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		q = u
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+16))
	af = base.I64_reinterpret_f64(h)
	ag = af & 9223372036854775807
	ah = 9218868437227405312
	w = 0
	if base.B2i32(af == int64(-9223372036854775807-1))|base.B2i32(ag == ah)|base.B2i32(uint64(ah) < uint64(ag))|base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == w)|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == w)|base.F64_ne(h, base.F64_trunc(h))) == w {
		goto u
	}
	if base.F64_ne(h, h) != 0 {
		goto v
	}
	av = h
w:
	G = base.I64_reinterpret_f64(av)
x:
	*(*int64)(unsafe.Add(a, uint32(i))) = G
	l = G
c:
	if l&-4294967296 == -493921239040 {
		goto y
	}
	aq = l
z:
	if ad == -506806140923 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
	q = 1
	goto b
s:
	m.StepsLeft = c - 1
	aD = Fn6869(m, l0, 4, i)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		q = u
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(uint64(F) < 18446743536838639616)|base.B2i32(F&-4294967296 == -493921239040) != 0 {
		l = F
		goto c
	}
	goto t
u:
	G = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto x
v:
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	goto w
y:
	j = base.I32_wrap_i64(l)
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		d = float64(0)
		goto d
	}
	x = j + 8
	if 3 <= uint32(f) {
		goto A
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	if f != 1 {
		goto B
	}
	ak = ai
C:
	aw = base.F64_convert_i64_u(ak)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aG&8 != 0 {
		goto D
	}
	ax = aw
E:
	d = ax
d:
	an = base.I64_reinterpret_f64(d)
	ao = an & 9223372036854775807
	ap = 9218868437227405312
	C = 0
	if base.B2i32(an == int64(-9223372036854775807-1))|base.B2i32(ao == ap)|base.B2i32(uint64(ap) < uint64(ao))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == C)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == C)|base.F64_ne(d, base.F64_trunc(d))) == C {
		goto F
	}
	if base.F64_ne(d, d) != 0 {
		goto G
	}
	az = d
H:
	I = base.I64_reinterpret_f64(az)
I:
	*(*int64)(unsafe.Add(a, uint32(i))) = I
	aq = I
	goto z
f:
	if y != 0 {
		goto J
	}
	n = 4
K:
	K = f - 1
	L = *(*int32)(unsafe.Add(a, uint32(n+K<<2)))
	k = base.I32_clz(L)
	z = k ^ -1 + f<<5
	if 1024 <= uint32(z) {
		goto L
	}
	o = (31 - k) & 255
	if o != 0 {
		goto M
	}
	H = 0
N:
	if 52 < uint32(o) {
		g = H
		A = k
		p = K
		goto g
	}
	N = 2
	O = f - N
	P = *(*int32)(unsafe.Add(a, uint32(n+O<<(uint(N)%32))))
	al = base.I64_extend_i32_u(P)<<(uint(base.I64_extend_i32_u(k+1))%64) | H
	if 21 <= uint32(o) {
		goto O
	}
	if uint32(f) <= 2 {
		goto P
	}
	R = f - 3
	S = *(*int32)(unsafe.Add(a, uint32(n+R<<2)))
	g = int64(uint64(base.I64_extend_i32_u(S))>>(uint(base.I64_extend_i32_u(o))%64)) | al
	A = S << (uint(k-10) % 32)
	p = R
g:
	r = base.I64_extend_i32_u(z)
	if g&2048 == 0 {
		goto Q
	}
	if g&4096 == 0 {
		goto R
	}
S:
	am = g + 2048
	if uint64(g) < 18446744073709549568 {
		s = am
		t = r
		goto a
	}
	if z != 1023 {
		goto T
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aJ&8 != 0 {
		goto U
	}
	ay = math.Float64frombits(uint64(0x7ff0000000000000))
V:
	d = ay
	goto d
A:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aF
	goto f
B:
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	aj = aS<<32 | ai
	if 9007199254740992 < uint64(aj) {
		y = x
		goto f
	}
	ak = aj
	goto C
D:
	ax = base.F64_neg(aw)
	goto E
J:
	n = y
	goto K
M:
	H = base.I64_extend_i32_u(L) << (uint(base.I64_extend_i32_u(64-o)) % 64)
	goto N
W:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Q = -1
	g = al
	A = P & int32(int64(Q<<(uint(10-k)%32))^int64(Q))
	p = O
	goto g
a:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	d = base.F64_reinterpret_i64(t<<52 | int64(uint64(s)>>12) + 4607182418800017408 | base.I64_extend_i32_u(aI&8)<<60)
	goto d
Q:
	s = g
	t = r
	goto a
X:
	s = g + 2048
	t = r
	goto a
R:
	if A != 0 {
		goto X
	}
	T = 1
	B = p<<2 + n - 4
	U = p + T
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = U - 1
	if V == 0 {
		goto Z
	}
	if base.B2i32(uint32(p-T) < uint32(f)) == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == 0 {
		B = B - 4
		U = V
		goto Y
	}
	goto S
Z:
	s = g
	t = r
	goto a
T:
	s = am
	t = r + 1
	goto a
U:
	ay = math.Float64frombits(uint64(0xfff0000000000000))
	goto V
F:
	I = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto I
G:
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	goto H
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	m.StepsLeft = c - 1
	aM = Fn6852(m, l0, b+24, 9, Z)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aM == 0 {
		E = u
		goto e
	}
	goto l
m:
	J = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(J) < 18446743528248705024 {
		goto aa
	}
	aA = base.F64_convert_i32_s(base.I32_wrap_i64(J))
ab:
	e = aA
	goto n
aa:
	aA = base.F64_reinterpret_i64(J)
	goto ab
o:
	aB = math.Float64frombits(uint64(0x7ff8000000000000))
	goto p
q:
	au = base.I64_reinterpret_f64(aB)
	goto r
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	var bx uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, by, c, bz, bA, ap, I, bB, bC, h, bD, u, p, J, bE, v int32
	var q, bF, w, bG, aq, x, ar, bH, r, d, K, bI, L, bJ, as, at int32
	var au, av, aw, ax, bK, bL, ay, az, bM, bN, i, y, f, aA, bO, bP int32
	var bQ, bR, bS, bT, bU, z, bV, bW, N, k, g, O, bX, P, bY, aB int32
	var aC, aD, aE, aF, aG, bZ, b0, aH, aI, b1, b2, l, aJ, Q, R, b3 int32
	var b4, S, aK, b5, b6, b7, b8, b9, T, aL, ca, A, e, aM, cb, cc int32
	var aN, aO, U, aP, cd, aQ, B, V, aR, W, X, aS, aT, aU, Y, aV int32
	var aW, Z, aX, aa, ab, ac, ce, aY, aZ, ad, cf, a0, a1, cg, a2, ae int32
	var C, D, a3, a4, j, a5, af, ag, ch, ah, ci, a6, cj, a7, a8, a9 int32
	var ba, bb, ck, cl, bc, bd, cm, cn, s, co, cp, cq, ai, aj, cr, be int32
	var ak, bf, E, cs, bg, bh, bi, bj, bk, ct, cu, cv, cw, cx, al, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, am, cH, cI, cJ, bl, bm, n, F int32
	var cK, bn, t, cL, bo, o, bp, cM, cN, bq, br, cO, an, bs, bt, cP int32
	var cQ, G, cR, bu, bv, cS, ao, cT, cU, cV int32
	var bw, cW int64
	_, _, _, _ = b7, cq, cG, cV
	H = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if bz == H {
		goto n
	}
	ap = 1
o:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bC
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto p
	}
	u = 0
q:
	p = h + u<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	J = p + u<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if h == 0 {
		w = p
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(bE) {
		w = p
		goto i
	}
	v = h + 4
	q = u<<2 + h + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(q) {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bF) < 2 {
		v = v + 4
		q = q + 8
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	w = q
i:
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if w != J {
		goto t
	}
	bn = H
u:
	t = c + 4
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if cL != 1 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = cW + 256
	o = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bq = 32 - cN
	br = int32(1) << (uint(bq) % 32)
	cO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cO != 0 {
		goto v
	}
	an = 0
w:
	if uint32(bp+cM) < uint32(int32(uint32(an*3)>>2)) {
		goto f
	}
	bs = 2
	if uint32(bp) < uint32(int32(uint32(an)>>(uint(bs)%32))) {
		goto x
	}
	bt = br
y:
	m.StepsLeft = b - 1
	cP = Fn2567(m, o, bt)
	a = m.M
	b = m.StepsLeft
	if cP != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2534(m, o)
	a = m.M
	b = m.StepsLeft
f:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if cQ != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bu = cR << 2
	if 12 <= uint32(bu) {
		goto z
	}
	ao = 4
A:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cT == 0 {
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if int32(uint32(ao)>>(uint(32-cU)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cV = Fn2567(m, G, ao)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bB
	m.G0 = c + 32
	m.StepsLeft = b
	return bn & 1
n:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	ap = base.B2i32(bA == 6)
	goto o
p:
	u = int32(1) << (uint(32-bD) % 32)
	goto q
B:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = l1 + 12
	x = w
	ar = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(bH) {
		goto C
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	K = d & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if bI != 0 {
		goto E
	}
	L = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if r == L {
		goto F
	}
	at = base.B2i32(as == 3)
G:
	if at != 1 {
		i = L
		goto b
	}
	au = int32(uint32(d) >> 3)
	av = int32(1) << (uint(au) % 32)
	aw = K - -64
	ax = aw + int32(uint32(d)>>6)&16380 - 256
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if av&bK != 0 {
		i = L
		goto b
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if bL&av != 0 {
		goto H
	}
	ay = 1
	az = au&131071 + ay
	bM = 0
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(az)>>3)&32764-256)))))
	i = base.B2i32(bN&(ay<<(uint(az)%32)) != bM)
b:
	y = 0
	if d == y {
		k = y
		goto c
	}
	f = d
I:
	bx++
	if bx&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if bO&48 != 0 {
		k = f
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		k = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+672))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bS == bU {
		k = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if z != 0 {
		goto J
	}
K:
	k = 0
c:
	if d != k {
		goto L
	}
	g = 0
M:
	if g == 0 {
		ae = i
		C = y
		goto j
	}
	O = g & -1048576
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if bX != 0 {
		goto N
	}
	P = 2
	bY = *(*int32)(unsafe.Add(a, uint32(O)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if r == P {
		goto O
	}
	aC = base.B2i32(aB == 3)
P:
	if aC != 1 {
		l = P
		goto d
	}
	aD = int32(uint32(g) >> 3)
	aE = int32(1) << (uint(aD) % 32)
	aF = O - -64
	aG = aF + int32(uint32(g)>>6)&16380 - 256
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if aE&bZ != 0 {
		l = P
		goto d
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if b0&aE != 0 {
		goto Q
	}
	aH = 1
	aI = aD&131071 + aH
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF+int32(uint32(aI)>>3)&32764-256)))))
	l = base.B2i32(b2&(aH<<(uint(aI)%32)) != b1)
d:
	aJ = I & 255
	if uint32(aJ) < uint32(l) {
		goto R
	}
	Q = l
S:
	if base.B2i32(uint32(Q) <= uint32(i))|base.B2i32(Q != r) != 0 {
		ae = i
		C = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	R = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if b3 == R {
		goto T
	}
	S = R
	aK = R
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto V
	}
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 != b9 {
		goto X
	}
Y:
	ae = r
	C = 1
j:
	D = ae & 255
	a3 = 0
	a4 = x + 4
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(D == a3)|base.B2i32(j == a3) != 0 {
		ai = C
		goto k
	}
	a5 = I & 255
	if uint32(D) < uint32(a5) {
		goto Z
	}
	af = a5
aa:
	ag = j & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ch != 0 {
		goto ab
	}
	ah = 2
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cj == ah {
		goto ac
	}
	a7 = base.B2i32(a6 == 3)
ad:
	if a7 != 1 {
		s = ah
		goto e
	}
	a8 = int32(uint32(j) >> 3)
	a9 = int32(1) << (uint(a8) % 32)
	ba = ag - -64
	bb = ba + int32(uint32(j)>>6)&16380 - 256
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if a9&ck != 0 {
		s = ah
		goto e
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if cl&a9 != 0 {
		goto ae
	}
	bc = 1
	bd = a8&131071 + bc
	cm = 0
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(bd)>>3)&32764-256)))))
	s = base.B2i32(cn&(bc<<(uint(bd)%32)) != cm)
e:
	if base.B2i32(r != af)|base.B2i32(uint32(af) <= uint32(s)) != 0 {
		ai = C
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, l1, a4, 8500832)
	a = m.M
	b = m.StepsLeft
	ai = 1
k:
	aj = I & 255
	if base.B2i32(ap == 0)|base.B2i32(uint32(aj) <= uint32(D)) != 0 {
		goto h
	}
	if j != 0 {
		goto af
	}
	ak = 0
ag:
	if g == 0 {
		goto a
	}
	bf = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	if E != 0 {
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if int32(1)<<(uint(cv)%32)&12 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cw = Fn3802(m, aj, g, d)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto a
	}
	al = 0
l:
	if al != 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cz = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20]))), uint32(cz))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if cA != 6 {
		goto h
	}
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(cC) {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cD
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+8)) = uint8(am)
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+25)) = uint16(cH)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25400680
h:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = ai | ar
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = cI + 8
	F = cJ + 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bm) <= uint32(n) {
		goto aj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cK) < 2 {
		n = n + 8
		F = F + 4
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if n != bm {
		x = n
		ar = bl
		goto D
	}
	bn = bl
	goto u
E:
	i = 2
	goto b
F:
	at = base.B2i32(int32(1)<<(uint(as)%32)&140 != 0)
	goto G
H:
	i = 0
	goto b
J:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if bV&1 != 0 {
		goto ak
	}
	N = z
al:
	if N != 0 {
		f = N
		goto I
	}
	goto K
ak:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	N = bW & -8
	goto al
L:
	g = k
	goto M
N:
	l = 2
	goto d
O:
	aC = base.B2i32(int32(1)<<(uint(aB)%32)&140 != 0)
	goto P
Q:
	l = 0
	goto d
R:
	Q = aJ
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	S = l1
	aK = b4
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S)+104)) = aK
	goto W
X:
	T = c + 4
	aL = c + 28
	ca = m.G0
	A = ca - 16
	m.G0 = A
	e = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(T)))
	aM = base.I32_wrap_i64(bw)
	cb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bw
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Fn2560(m, e, A+8)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aO = 32 - aN
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = -2
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	aQ = cd * -480352335
	if uint32(aQ) <= 1 {
		goto am
	}
	B = aQ & aP
an:
	V = int32(uint32(B) >> (uint(aN) % 32))
	aR = 2
	W = U + V<<(uint(aR)%32)
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(X) < uint32(aR) {
		goto ao
	}
	aT = -1
	aU = V
	Y = 1
	aV = W
	aW = X
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW | Z
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = (aU + Y) & int32(int64(aT<<(uint(aO)%32))^int64(aT))
	ab = aX + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(Z) < uint32(ac) {
		aU = aa
		Y = Y + Z
		aV = ab
		aW = ac
		goto ap
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aY = ab
	aZ = ac
	ad = aX + int32(1)<<(uint(32-ce)%32)<<2 + aa<<3
aq:
	if aZ == 1 {
		goto ar
	}
	a1 = B
as:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cg + a2
	*(*uint8)(unsafe.Add(a, uint32(T)+20)) = uint8(a2)
	m.G0 = A + 16
	goto Y
am:
	B = aP
	goto an
ao:
	if U != 0 {
		goto at
	}
	aS = 0
au:
	aY = W
	aZ = X
	ad = U + aS<<2 + V<<3
	goto aq
at:
	aS = int32(1) << (uint(aO) % 32)
	goto au
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cf - a0
	a1 = B | a0
	goto as
Z:
	af = D
	goto aa
ab:
	s = 2
	goto e
ac:
	a7 = base.B2i32(int32(1)<<(uint(a6)%32)&140 != 0)
	goto ad
ae:
	s = 0
	goto e
af:
	cr = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cr != 0 {
		goto av
	}
	be = j
aw:
	ak = be
	goto ag
av:
	be = 0
	goto aw
a:
	if ak == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cx = Fn3802(m, aj, d, ak)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto m
	}
	al = 0
	goto l
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+240))
	if d == cs {
		goto a
	}
	bg = d & -4096
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if bh == 25952916 {
		goto ax
	}
	bj = bh
ay:
	bk = bj + int32(uint32(d)>>6)&60
	ct = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = int32(int64(ct) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(E)+240)) = d
	goto a
ax:
	m.StepsLeft = b - 1
	bi = Fn3387(m, E+232, bg)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto a
	}
	bj = bi
	goto ay
m:
	al = 1
	goto l
v:
	an = br
	goto w
x:
	bt = bs << (uint(bq) % 32)
	goto y
z:
	bv = 1
	cS = base.I32_div_u_s(bu|2, int32(3))
	ao = bv << (uint(0-base.I32_clz(cS-bv)) % 32)
	goto A
}
func Fn2571(m *base.Module, l0 int32, l1 int32) int32 {
	var bx uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, by, c, bz, bA, ap, I, bB, bC, h, bD, u, p, J, bE, v int32
	var q, bF, w, bG, aq, x, ar, bH, r, d, K, bI, L, bJ, as, at int32
	var au, av, aw, ax, bK, bL, ay, az, bM, bN, i, y, f, aA, bO, bP int32
	var bQ, bR, bS, bT, bU, z, bV, bW, N, k, g, O, bX, P, bY, aB int32
	var aC, aD, aE, aF, aG, bZ, b0, aH, aI, b1, b2, l, aJ, Q, R, b3 int32
	var b4, S, aK, b5, b6, b7, b8, b9, T, aL, ca, A, e, aM, cb, cc int32
	var aN, aO, U, aP, cd, aQ, B, V, aR, W, X, aS, aT, aU, Y, aV int32
	var aW, Z, aX, aa, ab, ac, ce, aY, aZ, ad, cf, a0, a1, cg, a2, ae int32
	var C, D, a3, a4, j, a5, af, ag, ch, ah, ci, a6, cj, a7, a8, a9 int32
	var ba, bb, ck, cl, bc, bd, cm, cn, s, co, cp, cq, ai, aj, cr, be int32
	var ak, bf, E, cs, bg, bh, bi, bj, bk, ct, cu, cv, cw, cx, al, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, am, cH, cI, cJ, bl, bm, n, F int32
	var cK, bn, t, cL, bo, o, bp, cM, cN, bq, br, cO, an, bs, bt, cP int32
	var cQ, G, cR, bu, bv, cS, ao, cT, cU, cV int32
	var bw, cW int64
	_, _, _, _ = b7, cq, cG, cV
	H = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if bz == H {
		goto n
	}
	ap = 1
o:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bC
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto p
	}
	u = 0
q:
	p = h + u<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	J = p + u<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if h == 0 {
		w = p
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(bE) {
		w = p
		goto i
	}
	v = h + 4
	q = u<<2 + h + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(q) {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bF) < 2 {
		v = v + 4
		q = q + 8
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	w = q
i:
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if w != J {
		goto t
	}
	bn = H
u:
	t = c + 4
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if cL != 1 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = cW + 256
	o = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bq = 32 - cN
	br = int32(1) << (uint(bq) % 32)
	cO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cO != 0 {
		goto v
	}
	an = 0
w:
	if uint32(bp+cM) < uint32(int32(uint32(an*3)>>2)) {
		goto f
	}
	bs = 2
	if uint32(bp) < uint32(int32(uint32(an)>>(uint(bs)%32))) {
		goto x
	}
	bt = br
y:
	m.StepsLeft = b - 1
	cP = Fn2497(m, o, bt, 0)
	a = m.M
	b = m.StepsLeft
	if cP != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2534(m, o)
	a = m.M
	b = m.StepsLeft
f:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if cQ != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bu = cR << 2
	if 12 <= uint32(bu) {
		goto z
	}
	ao = 4
A:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cT == 0 {
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if int32(uint32(ao)>>(uint(32-cU)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cV = Fn2497(m, G, ao, 0)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bB
	m.G0 = c + 32
	m.StepsLeft = b
	return bn & 1
n:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	ap = base.B2i32(bA == 6)
	goto o
p:
	u = int32(1) << (uint(32-bD) % 32)
	goto q
B:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = l1 + 12
	x = w
	ar = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(bH) {
		goto C
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	K = d & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if bI != 0 {
		goto E
	}
	L = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if r == L {
		goto F
	}
	at = base.B2i32(as == 3)
G:
	if at != 1 {
		i = L
		goto b
	}
	au = int32(uint32(d) >> 3)
	av = int32(1) << (uint(au) % 32)
	aw = K - -64
	ax = aw + int32(uint32(d)>>6)&16380 - 256
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if av&bK != 0 {
		i = L
		goto b
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if bL&av != 0 {
		goto H
	}
	ay = 1
	az = au&131071 + ay
	bM = 0
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(az)>>3)&32764-256)))))
	i = base.B2i32(bN&(ay<<(uint(az)%32)) != bM)
b:
	y = 0
	if d == y {
		k = y
		goto c
	}
	f = d
I:
	bx++
	if bx&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if bO&48 != 0 {
		k = f
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		k = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+672))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bS == bU {
		k = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if z != 0 {
		goto J
	}
K:
	k = 0
c:
	if d != k {
		goto L
	}
	g = 0
M:
	if g == 0 {
		ae = i
		C = y
		goto j
	}
	O = g & -1048576
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if bX != 0 {
		goto N
	}
	P = 2
	bY = *(*int32)(unsafe.Add(a, uint32(O)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if r == P {
		goto O
	}
	aC = base.B2i32(aB == 3)
P:
	if aC != 1 {
		l = P
		goto d
	}
	aD = int32(uint32(g) >> 3)
	aE = int32(1) << (uint(aD) % 32)
	aF = O - -64
	aG = aF + int32(uint32(g)>>6)&16380 - 256
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if aE&bZ != 0 {
		l = P
		goto d
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if b0&aE != 0 {
		goto Q
	}
	aH = 1
	aI = aD&131071 + aH
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF+int32(uint32(aI)>>3)&32764-256)))))
	l = base.B2i32(b2&(aH<<(uint(aI)%32)) != b1)
d:
	aJ = I & 255
	if uint32(aJ) < uint32(l) {
		goto R
	}
	Q = l
S:
	if base.B2i32(uint32(Q) <= uint32(i))|base.B2i32(Q != r) != 0 {
		ae = i
		C = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	R = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if b3 == R {
		goto T
	}
	S = R
	aK = R
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto V
	}
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 != b9 {
		goto X
	}
Y:
	ae = r
	C = 1
j:
	D = ae & 255
	a3 = 0
	a4 = x + 4
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(D == a3)|base.B2i32(j == a3) != 0 {
		ai = C
		goto k
	}
	a5 = I & 255
	if uint32(D) < uint32(a5) {
		goto Z
	}
	af = a5
aa:
	ag = j & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ch != 0 {
		goto ab
	}
	ah = 2
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cj == ah {
		goto ac
	}
	a7 = base.B2i32(a6 == 3)
ad:
	if a7 != 1 {
		s = ah
		goto e
	}
	a8 = int32(uint32(j) >> 3)
	a9 = int32(1) << (uint(a8) % 32)
	ba = ag - -64
	bb = ba + int32(uint32(j)>>6)&16380 - 256
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if a9&ck != 0 {
		s = ah
		goto e
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if cl&a9 != 0 {
		goto ae
	}
	bc = 1
	bd = a8&131071 + bc
	cm = 0
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(bd)>>3)&32764-256)))))
	s = base.B2i32(cn&(bc<<(uint(bd)%32)) != cm)
e:
	if base.B2i32(r != af)|base.B2i32(uint32(af) <= uint32(s)) != 0 {
		ai = C
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, l1, a4, 8500832)
	a = m.M
	b = m.StepsLeft
	ai = 1
k:
	aj = I & 255
	if base.B2i32(ap == 0)|base.B2i32(uint32(aj) <= uint32(D)) != 0 {
		goto h
	}
	if j != 0 {
		goto af
	}
	ak = 0
ag:
	if g == 0 {
		goto a
	}
	bf = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	if E != 0 {
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if int32(1)<<(uint(cv)%32)&12 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cw = Fn3802(m, aj, g, d)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto a
	}
	al = 0
l:
	if al != 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cz = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20]))), uint32(cz))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if cA != 6 {
		goto h
	}
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(cC) {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cD
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+8)) = uint8(am)
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+25)) = uint16(cH)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25400680
h:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = ai | ar
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = cI + 8
	F = cJ + 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bm) <= uint32(n) {
		goto aj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cK) < 2 {
		n = n + 8
		F = F + 4
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if n != bm {
		x = n
		ar = bl
		goto D
	}
	bn = bl
	goto u
E:
	i = 2
	goto b
F:
	at = base.B2i32(int32(1)<<(uint(as)%32)&140 != 0)
	goto G
H:
	i = 0
	goto b
J:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if bV&1 != 0 {
		goto ak
	}
	N = z
al:
	if N != 0 {
		f = N
		goto I
	}
	goto K
ak:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	N = bW & -8
	goto al
L:
	g = k
	goto M
N:
	l = 2
	goto d
O:
	aC = base.B2i32(int32(1)<<(uint(aB)%32)&140 != 0)
	goto P
Q:
	l = 0
	goto d
R:
	Q = aJ
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	S = l1
	aK = b4
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S)+104)) = aK
	goto W
X:
	T = c + 4
	aL = c + 28
	ca = m.G0
	A = ca - 16
	m.G0 = A
	e = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(T)))
	aM = base.I32_wrap_i64(bw)
	cb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bw
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Fn2560(m, e, A+8)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aO = 32 - aN
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = -2
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	aQ = cd * -480352335
	if uint32(aQ) <= 1 {
		goto am
	}
	B = aQ & aP
an:
	V = int32(uint32(B) >> (uint(aN) % 32))
	aR = 2
	W = U + V<<(uint(aR)%32)
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(X) < uint32(aR) {
		goto ao
	}
	aT = -1
	aU = V
	Y = 1
	aV = W
	aW = X
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW | Z
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = (aU + Y) & int32(int64(aT<<(uint(aO)%32))^int64(aT))
	ab = aX + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(Z) < uint32(ac) {
		aU = aa
		Y = Y + Z
		aV = ab
		aW = ac
		goto ap
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aY = ab
	aZ = ac
	ad = aX + int32(1)<<(uint(32-ce)%32)<<2 + aa<<3
aq:
	if aZ == 1 {
		goto ar
	}
	a1 = B
as:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cg + a2
	*(*uint8)(unsafe.Add(a, uint32(T)+20)) = uint8(a2)
	m.G0 = A + 16
	goto Y
am:
	B = aP
	goto an
ao:
	if U != 0 {
		goto at
	}
	aS = 0
au:
	aY = W
	aZ = X
	ad = U + aS<<2 + V<<3
	goto aq
at:
	aS = int32(1) << (uint(aO) % 32)
	goto au
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cf - a0
	a1 = B | a0
	goto as
Z:
	af = D
	goto aa
ab:
	s = 2
	goto e
ac:
	a7 = base.B2i32(int32(1)<<(uint(a6)%32)&140 != 0)
	goto ad
ae:
	s = 0
	goto e
af:
	cr = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cr != 0 {
		goto av
	}
	be = j
aw:
	ak = be
	goto ag
av:
	be = 0
	goto aw
a:
	if ak == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cx = Fn3802(m, aj, d, ak)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto m
	}
	al = 0
	goto l
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+240))
	if d == cs {
		goto a
	}
	bg = d & -4096
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if bh == 25952916 {
		goto ax
	}
	bj = bh
ay:
	bk = bj + int32(uint32(d)>>6)&60
	ct = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = int32(int64(ct) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(E)+240)) = d
	goto a
ax:
	m.StepsLeft = b - 1
	bi = Fn3387(m, E+232, bg)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto a
	}
	bj = bi
	goto ay
m:
	al = 1
	goto l
v:
	an = br
	goto w
x:
	bt = bs << (uint(bq) % 32)
	goto y
z:
	bv = 1
	cS = base.I32_div_u_s(bu|2, int32(3))
	ao = bv << (uint(0-base.I32_clz(cS-bv)) % 32)
	goto A
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fN, b, ad, fO, fP, fQ, fR, fS, fT, d, fU, fV, aA, fW, i, s int32
	var fX, cD, cE, H, cF, ae, cG, aB, cH, aC, cI, cJ, aD, fY, fZ, cK int32
	var aE, cL, aF, aG, cM, cN, f0, x, aH, aI, aJ, aK, cO, cP, aL, f1 int32
	var cQ, cR, cS, cT, I, f2, f3, cU, cV, cW, f4, cX, cY, aM, aN, cZ int32
	var f5, c0, aO, aP, aQ, c1, f6, f7, f8, f9, ga, c2, gb, aR, gc, gd int32
	var c3, ge, e, aS, gf, j, t, gg, c4, c5, J, c6, af, c7, aT, c8 int32
	var aU, c9, da, aV, gh, gi, db, aW, dc, aX, aY, dd, de, gj, y, aZ int32
	var a0, a1, a2, df, dg, a3, gk, dh, di, dj, dk, K, gl, gm, dl, dm int32
	var dn, gn, do, dp, a4, a5, dq, gp, dr, a6, a7, a8, ds, gq, gr, gs int32
	var gt, gu, dt, f, gv, du, a9, gw, k, u, gx, dv, dw, L, dx, ag int32
	var dy, ba, dz, bb, dA, dB, bc, gy, gz, dC, bd, dD, be, bf, dE, dF int32
	var gA, z, bg, bh, bi, bj, dG, dH, bk, gB, dI, dJ, dK, dL, N, gC int32
	var gD, dM, dN, dO, gE, dP, dQ, bl, bm, dR, gF, dS, bn, bo, bp, dT int32
	var gG, gH, gI, gJ, gK, dU, gL, bq, gM, gN, g, gO, dV, br, gP, l int32
	var v, gQ, dW, dX, O, dY, ah, dZ, bs, d0, bt, d1, d2, bu, gR, gS int32
	var d3, bv, d4, bw, bx, d5, d6, gT, A, by, bz, bA, bB, d7, d8, bC int32
	var gU, d9, ea, eb, ec, P, gV, gW, ed, ee, ef, gX, eg, eh, bD, bE int32
	var ei, gY, ej, bF, bG, bH, ek, gZ, g0, g1, g2, g3, el, g4, bI, em int32
	var g5, g6, en, q, eo, g7, Q, ep, g8, g9, ha, hb, hc, n, B, C int32
	var hd, he, R, eq, er, es, bJ, et, eu, ai, bK, bL, bM, bN, hf, ev int32
	var ew, bO, ex, bP, ey, ez, bQ, bR, bS, eA, hg, bT, eB, bU, eC, bV int32
	var eD, eE, eF, S, T, U, eG, eH, V, eI, hh, hi, eJ, eK, hj, hk int32
	var hl, hm, hn, ho, eL, hp, bW, eM, hq, eN, hr, eO, r, h, hs, eP int32
	var bX, ht, o, w, hu, eQ, eR, W, eS, aj, eT, bY, eU, bZ, eV, eW int32
	var b0, hv, hw, eX, b1, eY, b2, b3, eZ, e0, hx, D, b4, b5, b6, b7 int32
	var e1, e2, b8, hy, e3, e4, e5, e6, X, hz, hA, e7, e8, e9, hB, fa int32
	var fb, b9, ca, fc, hC, fd, cb, cc, cd, fe, hD, hE, hF, hG, hH, ff int32
	var hI, ce, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, cf, hU, hV int32
	var hW, fg, hX, hY, hZ, p, h0, h1, E, F, h2, h3, Y, fh, fi, fj int32
	var cg, fk, fl, ak, ch, ci, cj, ck, h4, fm, fn, cl, fo, cm, fp, fq int32
	var cn, co, cp, fr, h5, cq, fs, cr, ft, cs, fu, fv, fw, Z, aa, ab int32
	var fx, fy, ac, fz, h6, h7, fA, fB, h8, fC, h9, fD, ia, G int32
	var ib, fE, ic, id, ie, ct, cu, ig, ih, al, am, ii, an, ij, fF, ik int64
	var il, im, cv, cw, in, io, ao, ap, ip, aq, fG, iq, ir, is, cx, cy int64
	var it, iu, ar, as, iv, at, iw, fH, ix, iy, iz, cz, cA, iA, iB, au int64
	var av, iC, aw, fI, fJ, fK, fL, iD, iE, iF, cB, cC, iG, iH, ax, ay int64
	var iI, az, iJ, fM int64
	fN = m.G0
	b = fN - 112
	m.G0 = b
	switch l2 - 1 {
	case 0:
		goto U
	default:
	case 2, 9:
		goto V
	case 3, 4, 5, 6, 7:
		goto W
	case 8, 14, 15:
		goto b
	case 10:
		goto X
	case 11, 16, 17:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	}
c:
	G = 1
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return G
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = 0
	goto d
h:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(fg)+96))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hZ = Fn2726(m, hX, fg, b - -64, l1, 11, hY, l4)
	a = m.M
	c = m.StepsLeft
	if hZ == 0 {
		goto a
	}
	p = b + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+96))
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+392)))
	if h2 != 0 {
		goto ab
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if fy != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fM
	*(*int64)(unsafe.Add(a, uint32(p))) = fM
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h8)
w:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fC != 0 {
		goto ae
	}
	fD = h9
af:
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(fD)+13)) = uint8(ia)
	goto c
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+92)))
	if hU != 0 {
		goto ag
	}
	goto g
j:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hT = Fn2726(m, du, hR, b - -64, l1, l2, hS, l4)
	a = m.M
	c = m.StepsLeft
	if hT != 0 {
		goto c
	}
	goto a
k:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hQ = Fn2726(m, dV, hO, b - -64, l1, 13, hP, l4)
	a = m.M
	c = m.StepsLeft
	if hQ != 0 {
		goto c
	}
	goto a
b:
	h = b - -64
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	bX = 0
	ht = m.G0
	o = ht - 16
	w = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+392)))
	if hu != 0 {
		goto ah
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	e5 = e4 << 4
	if e4 != 0 {
		goto ai
	}
aj:
	hB = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hB)
	fa = e5 + w + 8
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fa
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
x:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if hD == 1 {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hF == 0 {
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if uint32(hH) < 2 {
		goto l
	}
al:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ff != 0 {
		goto am
	}
	ce = hI
an:
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+12)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1040)
	a = m.M
	c = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8589647
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if l1 == 536871164 {
		goto ao
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	if g8&4 == 0 {
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+88)))
	if g9&8 == 0 {
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	if ha != hb {
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+92)))
	if hc == 0 {
		goto g
	}
	n = b - -64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(Q+60)+12))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if hd != 0 {
		goto ap
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if eH != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fJ
	*(*int64)(unsafe.Add(a, uint32(n))) = fJ
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hj)
y:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hk == 1 {
		goto as
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hm == 0 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if uint32(ho) < 2 {
		goto b
	}
at:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eL != 0 {
		goto au
	}
	bW = hp
av:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	if 2 <= uint32(eM) {
		goto b
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fK
	hq = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	eN = 16
	hr = m.G0
	eO = 32
	r = hr - eO
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hq
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 35
	m.StepsLeft = c - 1
	Fn2731(m, l0, r+28, r+27, b+eN, r+20, r+eN, r+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = r + eO
	goto a
Z:
	g = b - -64
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	br = 0
	gP = m.G0
	l = gP - 16
	v = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+392)))
	if gQ != 0 {
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	eb = ea << 4
	if ea != 0 {
		goto ax
	}
ay:
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gX)
	eg = eb + v + 8
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eg
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
z:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gZ == 1 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 == 0 {
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(g3) < 2 {
		goto k
	}
aA:
	el = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if el != 0 {
		goto aB
	}
	bI = g4
aC:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+12)))
	if em == 13 {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fI
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	g6 = m.G0
	en = 32
	q = g6 - en
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+27)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = g5
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 35
	m.StepsLeft = c - 1
	Fn2731(m, l0, q+28, q+27, b+8, q+20, q+16, q+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = q + en
	goto a
Y:
	f = b - -64
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	a9 = 0
	gw = m.G0
	k = gw - 16
	u = *(*int32)(unsafe.Add(a, uint32(du)+12))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+392)))
	if gx != 0 {
		goto aD
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	dK = dJ << 4
	if dJ != 0 {
		goto aE
	}
aF:
	gE = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gE)
	dP = dK + u + 8
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dP
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
A:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gG == 1 {
		goto aG
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gI == 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if uint32(gK) < 2 {
		goto j
	}
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dU != 0 {
		goto aI
	}
	bq = gL
aJ:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+12)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1040)
	a = m.M
	c = m.StepsLeft
	goto a
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+92)))
	if ge == 0 {
		goto g
	}
	e = b - -64
	aS = 0
	gf = m.G0
	j = gf - 16
	t = *(*int32)(unsafe.Add(a, uint32(c3+60)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+392)))
	if gg != 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = di << 4
	if di != 0 {
		goto aL
	}
aM:
	gn = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gn)
	do = dj + t + 8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = do
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
B:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gq == 1 {
		goto aN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gs == 0 {
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(gu) < 2 {
		goto i
	}
aO:
	dt = 0
	m.StepsLeft = c - 1
	Fn11114(m, l0, 161, dt, 1)
	a = m.M
	c = m.StepsLeft
	G = dt
	goto d
X:
	d = b - -64
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+96))
	aA = 0
	fW = m.G0
	i = fW - 16
	s = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+392)))
	if fX != 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = cR << 4
	if cR != 0 {
		goto aQ
	}
aR:
	f4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f4)
	cX = cS + s + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
C:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if f6 == 1 {
		goto aS
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f8 == 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if uint32(ga) < 2 {
		goto h
	}
aT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 != 0 {
		goto aU
	}
	aR = gb
aV:
	gc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1040)
	a = m.M
	c = m.StepsLeft
	goto a
V:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+93)) = uint16(ad)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	fQ = Fn3158(m, fO, l1, l0, l2, fP, b+93, b+96)
	a = m.M
	c = m.StepsLeft
	if fQ == ad {
		G = ad
		goto d
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if fR == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+40, b+95, b - -64, b+108, b+104, b+100, 1040)
	a = m.M
	c = m.StepsLeft
	G = ad
	goto d
m:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	goto C
n:
	aM = base.I32_wrap_i64(int64(uint64(an) >> 32))
	aN = base.I32_wrap_i64(an)
	if aN == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1 < uint32(f5) {
		goto aX
	}
	c0 = 0
aY:
	aO = aN
	aP = aM
	aQ = c0
	goto m
aP:
	cD = -2
	cE = l1 * -1640531527
	if uint32(cE) <= 1 {
		goto aZ
	}
	H = cE & cD
a0:
	cF = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ae == cF {
		aO = aA
		aP = aA
		aQ = cF
		goto m
	}
	fE = *(*int64)(unsafe.Add(a, uint32(s)))
	cG = base.I32_wrap_i64(fE) & 255
	aB = int32(uint32(H) >> (uint(cG) % 32))
	cH = 2
	aC = ae + aB<<(uint(cH)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	cI = 32 - cG
	cJ = ae + int32(1)<<(uint(cI)%32)<<(uint(cH)%32) + aB<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cJ
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a1
	}
	if aD&-2 != H {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if l1 != fY {
		goto D
	}
	id = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = id
	goto n
aZ:
	H = cD
	goto a0
a1:
	ic = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = ic
	goto n
D:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fZ)
	cK = -1
	ie = *(*int64)(unsafe.Add(a, uint32(i)))
	aE = ae
	cL = aB
	aF = 1
	aG = aD
	cM = aC
	cN = aA
	ct = fE
	cu = ie
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cN != 0 {
		x = aE
		aH = i
		al = ct
		am = cu
		aI = 1
		goto E
	}
	if aG == 1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = aG | 1
	ih = *(*int64)(unsafe.Add(a, uint32(s)))
	f0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	x = f0
	aH = i + 8
	al = ih
	am = cu
	aI = 0
E:
	aJ = (cL + aF) & int32(int64(cK<<(uint(cI)%32))^int64(cK))
	aK = x + aJ<<2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	if x != 0 {
		goto a4
	}
	cO = 0
a5:
	cP = x + cO<<2 + aJ<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cP
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto a6
	}
	cQ = aH
a7:
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	ii = *(*int64)(unsafe.Add(a, uint32(cQ)))
	an = ii
	goto n
a3:
	ig = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aE
	aH = i
	al = ct
	am = ig
	aI = 1
	goto E
a4:
	cO = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	goto a5
F:
	aE = x
	cL = aJ
	aF = aF + 1
	aG = aL
	cM = aK
	cN = aI
	ct = al
	cu = am
	goto a2
a6:
	if aL&-2 != H {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if l1 != f1 {
		goto F
	}
	cQ = i + 8
	goto a7
aQ:
	cT = cS
	I = s + 8
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f2 == l1 {
		goto a9
	}
	cV = 16
	cW = cT - cV
	if cW != 0 {
		cT = cW
		I = I + cV
		goto a8
	}
	goto aR
a9:
	f3 = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	goto C
aW:
	cZ = 0
	aO = cZ
	aP = aM
	aQ = cZ
	goto m
aX:
	c0 = aN
	goto aY
aS:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if f7 != 0 {
		goto aT
	}
	goto h
aU:
	aR = c2
	goto aV
o:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	goto B
p:
	a4 = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	a5 = base.I32_wrap_i64(aq)
	if a5 == 0 {
		goto ba
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1 < uint32(gp) {
		goto bb
	}
	dr = 0
bc:
	a6 = a5
	a7 = a4
	a8 = dr
	goto o
aK:
	c4 = -2
	c5 = l1 * -1640531527
	if uint32(c5) <= 1 {
		goto bd
	}
	J = c5 & c4
be:
	c6 = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if af == c6 {
		a6 = aS
		a7 = aS
		a8 = c6
		goto o
	}
	fF = *(*int64)(unsafe.Add(a, uint32(t)))
	c7 = base.I32_wrap_i64(fF) & 255
	aT = int32(uint32(J) >> (uint(c7) % 32))
	c8 = 2
	aU = af + aT<<(uint(c8)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aU
	c9 = 32 - c7
	da = af + int32(1)<<(uint(c9)%32)<<(uint(c8)%32) + aT<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = da
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto bf
	}
	if aV&-2 != J {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(da)))
	if l1 != gh {
		goto G
	}
	il = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = il
	goto p
bd:
	J = c4
	goto be
bf:
	ik = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = ik
	goto p
G:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gi)
	db = -1
	im = *(*int64)(unsafe.Add(a, uint32(j)))
	aW = af
	dc = aT
	aX = 1
	aY = aV
	dd = aU
	de = aS
	cv = fF
	cw = im
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if de != 0 {
		y = aW
		aZ = j
		ao = cv
		ap = cw
		a0 = 1
		goto H
	}
	if aY == 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = aY | 1
	io = *(*int64)(unsafe.Add(a, uint32(t)))
	gj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	y = gj
	aZ = j + 8
	ao = io
	ap = cw
	a0 = 0
H:
	a1 = (dc + aX) & int32(int64(db<<(uint(c9)%32))^int64(db))
	a2 = y + a1<<2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	if y != 0 {
		goto bi
	}
	df = 0
bj:
	dg = y + df<<2 + a1<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dg
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		goto bk
	}
	dh = aZ
bl:
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	ip = *(*int64)(unsafe.Add(a, uint32(dh)))
	aq = ip
	goto p
bh:
	in = *(*int64)(unsafe.Add(a, uint32(j)+8))
	y = aW
	aZ = j
	ao = cv
	ap = in
	a0 = 1
	goto H
bi:
	df = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	goto bj
I:
	aW = y
	dc = a1
	aX = aX + 1
	aY = a3
	dd = a2
	de = a0
	cv = ao
	cw = ap
	goto bg
bk:
	if a3&-2 != J {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dg)))
	if l1 != gk {
		goto I
	}
	dh = j + 8
	goto bl
aL:
	dk = dj
	K = t + 8
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl == l1 {
		goto bn
	}
	dm = 16
	dn = dk - dm
	if dn != 0 {
		dk = dn
		K = K + dm
		goto bm
	}
	goto aM
bn:
	gm = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	goto B
ba:
	dq = 0
	a6 = dq
	a7 = a4
	a8 = dq
	goto o
bb:
	dr = a5
	goto bc
aN:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gr != 0 {
		goto aO
	}
	goto i
q:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	goto A
r:
	bl = base.I32_wrap_i64(int64(uint64(at) >> 32))
	bm = base.I32_wrap_i64(at)
	if bm == 0 {
		goto bo
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1 < uint32(gF) {
		goto bp
	}
	dS = 0
bq:
	bn = bm
	bo = bl
	bp = dS
	goto q
aD:
	dv = -2
	dw = l1 * -1640531527
	if uint32(dw) <= 1 {
		goto br
	}
	L = dw & dv
bs:
	dx = 0
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ag == dx {
		bn = a9
		bo = a9
		bp = dx
		goto q
	}
	fG = *(*int64)(unsafe.Add(a, uint32(u)))
	dy = base.I32_wrap_i64(fG) & 255
	ba = int32(uint32(L) >> (uint(dy) % 32))
	dz = 2
	bb = ag + ba<<(uint(dz)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bb
	dA = 32 - dy
	dB = ag + int32(1)<<(uint(dA)%32)<<(uint(dz)%32) + ba<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dB
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		goto bt
	}
	if bc&-2 != L {
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if l1 != gy {
		goto J
	}
	ir = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = ir
	goto r
br:
	L = dv
	goto bs
bt:
	iq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = iq
	goto r
J:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gz)
	dC = -1
	is = *(*int64)(unsafe.Add(a, uint32(k)))
	bd = ag
	dD = ba
	be = 1
	bf = bc
	dE = bb
	dF = a9
	cx = fG
	cy = is
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dF != 0 {
		z = bd
		bg = k
		ar = cx
		as = cy
		bh = 1
		goto K
	}
	if bf == 1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf | 1
	iu = *(*int64)(unsafe.Add(a, uint32(u)))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = gA
	bg = k + 8
	ar = iu
	as = cy
	bh = 0
K:
	bi = (dD + be) & int32(int64(dC<<(uint(dA)%32))^int64(dC))
	bj = z + bi<<2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj
	if z != 0 {
		goto bw
	}
	dG = 0
bx:
	dH = z + dG<<2 + bi<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dH
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		goto by
	}
	dI = bg
bz:
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	iv = *(*int64)(unsafe.Add(a, uint32(dI)))
	at = iv
	goto r
bv:
	it = *(*int64)(unsafe.Add(a, uint32(k)+8))
	z = bd
	bg = k
	ar = cx
	as = it
	bh = 1
	goto K
bw:
	dG = int32(1) << (uint(32-base.I32_wrap_i64(ar)&255) % 32)
	goto bx
L:
	bd = z
	dD = bi
	be = be + 1
	bf = bk
	dE = bj
	dF = bh
	cx = ar
	cy = as
	goto bu
by:
	if bk&-2 != L {
		goto L
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if l1 != gB {
		goto L
	}
	dI = k + 8
	goto bz
aE:
	dL = dK
	N = u + 8
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if gC == l1 {
		goto bB
	}
	dN = 16
	dO = dL - dN
	if dO != 0 {
		dL = dO
		N = N + dN
		goto bA
	}
	goto aF
bB:
	gD = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gD)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	goto A
bo:
	dR = 0
	bn = dR
	bo = bl
	bp = dR
	goto q
bp:
	dS = bm
	goto bq
aG:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gH != 0 {
		goto aH
	}
	goto j
aI:
	bq = dU
	goto aJ
s:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	goto z
t:
	bD = base.I32_wrap_i64(int64(uint64(aw) >> 32))
	bE = base.I32_wrap_i64(aw)
	if bE == 0 {
		goto bC
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1 < uint32(gY) {
		goto bD
	}
	ej = 0
bE:
	bF = bE
	bG = bD
	bH = ej
	goto s
aw:
	dW = -2
	dX = l1 * -1640531527
	if uint32(dX) <= 1 {
		goto bF
	}
	O = dX & dW
bG:
	dY = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ah == dY {
		bF = br
		bG = br
		bH = dY
		goto s
	}
	fH = *(*int64)(unsafe.Add(a, uint32(v)))
	dZ = base.I32_wrap_i64(fH) & 255
	bs = int32(uint32(O) >> (uint(dZ) % 32))
	d0 = 2
	bt = ah + bs<<(uint(d0)%32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	d1 = 32 - dZ
	d2 = ah + int32(1)<<(uint(d1)%32)<<(uint(d0)%32) + bs<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		goto bH
	}
	if bu&-2 != O {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d2)))
	if l1 != gR {
		goto M
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = iy
	goto t
bF:
	O = dW
	goto bG
bH:
	ix = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = ix
	goto t
M:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gS)
	d3 = -1
	iz = *(*int64)(unsafe.Add(a, uint32(l)))
	bv = ah
	d4 = bs
	bw = 1
	bx = bu
	d5 = bt
	d6 = br
	cz = fH
	cA = iz
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d6 != 0 {
		A = bv
		by = l
		au = cz
		av = cA
		bz = 1
		goto N
	}
	if bx == 1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = bx | 1
	iB = *(*int64)(unsafe.Add(a, uint32(v)))
	gT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	A = gT
	by = l + 8
	au = iB
	av = cA
	bz = 0
N:
	bA = (d4 + bw) & int32(int64(d3<<(uint(d1)%32))^int64(d3))
	bB = A + bA<<2
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bB
	if A != 0 {
		goto bK
	}
	d7 = 0
bL:
	d8 = A + d7<<2 + bA<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC != 0 {
		goto bM
	}
	d9 = by
bN:
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	iC = *(*int64)(unsafe.Add(a, uint32(d9)))
	aw = iC
	goto t
bJ:
	iA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	A = bv
	by = l
	au = cz
	av = iA
	bz = 1
	goto N
bK:
	d7 = int32(1) << (uint(32-base.I32_wrap_i64(au)&255) % 32)
	goto bL
O:
	bv = A
	d4 = bA
	bw = bw + 1
	bx = bC
	d5 = bB
	d6 = bz
	cz = au
	cA = av
	goto bI
bM:
	if bC&-2 != O {
		goto O
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d8)))
	if l1 != gU {
		goto O
	}
	d9 = l + 8
	goto bN
ax:
	ec = eb
	P = v + 8
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(P)))
	if gV == l1 {
		goto bP
	}
	ee = 16
	ef = ec - ee
	if ef != 0 {
		ec = ef
		P = P + ee
		goto bO
	}
	goto ay
bP:
	gW = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ed
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g))) = ed
	goto z
bC:
	ei = 0
	bF = ei
	bG = bD
	bH = ei
	goto s
bD:
	ej = bE
	goto bE
az:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if g0 != 0 {
		goto aA
	}
	goto k
aB:
	bI = el
	goto aC
ao:
	eo = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	Fn2623(m, l0, g7, 163, eo)
	a = m.M
	c = m.StepsLeft
	G = eo
	goto d
ap:
	he = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if he == 0 {
		S = B
		T = B
		U = B
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	er = 32 - eq
	if R != 0 {
		goto bQ
	}
	es = 0
bR:
	bJ = R + es<<2
	et = -2
	eu = l1 * -1640531527
	if uint32(eu) <= 1 {
		goto bS
	}
	ai = eu & et
bT:
	bK = int32(uint32(ai) >> (uint(eq) % 32))
	bL = bJ + bK<<4
	bM = R + bK<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		S = bL
		T = bM
		U = B
		goto e
	}
	if ai == bN&-2 {
		goto bU
	}
bV:
	ev = -1
	ew = int32(int64(ev<<(uint(er)%32)) ^ int64(ev))
	bO = ew & (bK + 1)
	ex = bJ + bO<<4
	bP = R + bO<<2
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ey == 0 {
		S = ex
		T = bP
		U = B
		goto e
	}
	ez = bO
	bQ = ex
	bR = 2
	bS = ey
	eA = bP
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ai == bS&-2 {
		goto bX
	}
bY:
	bT = (ez + bR) & ew
	eB = bJ + bT<<4
	bU = R + bT<<2
	eC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eC != 0 {
		ez = bT
		bQ = eB
		bR = bR + 1
		bS = eC
		eA = bU
		goto bW
	}
	S = eB
	T = bU
	U = B
e:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	goto y
bQ:
	es = int32(1) << (uint(er) % 32)
	goto bR
bS:
	ai = et
	goto bT
P:
	if 1 < uint32(eD) {
		goto bZ
	}
	eF = 0
b0:
	S = bV
	T = eE
	U = eF
	goto e
bU:
	hf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if l1 == hf {
		bV = bL
		eD = bN
		eE = bM
		goto P
	}
	goto bV
bX:
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if l1 == hg {
		bV = bQ
		eD = bS
		eE = eA
		goto P
	}
	goto bY
bZ:
	eF = bV
	goto b0
aq:
	V = C + 8
	eI = eH << 4
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if hh == l1 {
		goto b2
	}
	eJ = 16
	eK = eI - eJ
	if eK != 0 {
		V = V + eJ
		eI = eK
		goto b1
	}
	goto ar
b2:
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto y
as:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if hl != 0 {
		goto at
	}
	goto b
au:
	bW = eL
	goto av
u:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	goto x
v:
	b9 = base.I32_wrap_i64(int64(uint64(az) >> 32))
	ca = base.I32_wrap_i64(az)
	if ca == 0 {
		goto b3
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1 < uint32(hC) {
		goto b4
	}
	fd = 0
b5:
	cb = ca
	cc = b9
	cd = fd
	goto u
ah:
	eQ = -2
	eR = l1 * -1640531527
	if uint32(eR) <= 1 {
		goto b6
	}
	W = eR & eQ
b7:
	eS = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aj == eS {
		cb = bX
		cc = bX
		cd = eS
		goto u
	}
	fL = *(*int64)(unsafe.Add(a, uint32(w)))
	eT = base.I32_wrap_i64(fL) & 255
	bY = int32(uint32(W) >> (uint(eT) % 32))
	eU = 2
	bZ = aj + bY<<(uint(eU)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bZ
	eV = 32 - eT
	eW = aj + int32(1)<<(uint(eV)%32)<<(uint(eU)%32) + bY<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eW
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		goto b8
	}
	if b0&-2 != W {
		goto Q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if l1 != hv {
		goto Q
	}
	iE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iE
	goto v
b6:
	W = eQ
	goto b7
b8:
	iD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iD
	goto v
Q:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(hw)
	eX = -1
	iF = *(*int64)(unsafe.Add(a, uint32(o)))
	b1 = aj
	eY = bY
	b2 = 1
	b3 = b0
	eZ = bZ
	e0 = bX
	cB = fL
	cC = iF
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e0 != 0 {
		D = b1
		b4 = o
		ax = cB
		ay = cC
		b5 = 1
		goto R
	}
	if b3 == 1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b3 | 1
	iH = *(*int64)(unsafe.Add(a, uint32(w)))
	hx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	D = hx
	b4 = o + 8
	ax = iH
	ay = cC
	b5 = 0
R:
	b6 = (eY + b2) & int32(int64(eX<<(uint(eV)%32))^int64(eX))
	b7 = D + b6<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b7
	if D != 0 {
		goto cb
	}
	e1 = 0
cc:
	e2 = D + e1<<2 + b6<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto cd
	}
	e3 = b4
ce:
	*(*int64)(unsafe.Add(a, uint32(o))) = ay
	iI = *(*int64)(unsafe.Add(a, uint32(e3)))
	az = iI
	goto v
ca:
	iG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	D = b1
	b4 = o
	ax = cB
	ay = iG
	b5 = 1
	goto R
cb:
	e1 = int32(1) << (uint(32-base.I32_wrap_i64(ax)&255) % 32)
	goto cc
S:
	b1 = D
	eY = b6
	b2 = b2 + 1
	b3 = b8
	eZ = b7
	e0 = b5
	cB = ax
	cC = ay
	goto b9
cd:
	if b8&-2 != W {
		goto S
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e2)))
	if l1 != hy {
		goto S
	}
	e3 = o + 8
	goto ce
ai:
	e6 = e5
	X = w + 8
cf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(X)))
	if hz == l1 {
		goto cg
	}
	e8 = 16
	e9 = e6 - e8
	if e9 != 0 {
		e6 = e9
		X = X + e8
		goto cf
	}
	goto aj
cg:
	hA = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e7
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h))) = e7
	goto x
b3:
	fc = 0
	cb = fc
	cc = b9
	cd = fc
	goto u
b4:
	fd = ca
	goto b5
l:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hN = Fn2726(m, eP, hL, b - -64, l1, l2, hM, l4)
	a = m.M
	c = m.StepsLeft
	if hN != 0 {
		goto c
	}
	goto a
ak:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if hE != 0 {
		goto al
	}
	goto l
am:
	ce = ff
	goto an
ag:
	hV = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hW = Fn2726(m, cf+60, cf, b - -64, l1, 1, hV, l4)
	a = m.M
	c = m.StepsLeft
	if hW != 0 {
		goto c
	}
	goto a
ab:
	h3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if h3 == 0 {
		Z = E
		aa = E
		ab = E
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	fi = 32 - fh
	if Y != 0 {
		goto ch
	}
	fj = 0
ci:
	cg = Y + fj<<2
	fk = -2
	fl = l1 * -1640531527
	if uint32(fl) <= 1 {
		goto cj
	}
	ak = fl & fk
ck:
	ch = int32(uint32(ak) >> (uint(fh) % 32))
	ci = cg + ch<<4
	cj = Y + ch<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		Z = ci
		aa = cj
		ab = E
		goto f
	}
	if ak == ck&-2 {
		goto cl
	}
cm:
	fm = -1
	fn = int32(int64(fm<<(uint(fi)%32)) ^ int64(fm))
	cl = fn & (ch + 1)
	fo = cg + cl<<4
	cm = Y + cl<<2
	fp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fp == 0 {
		Z = fo
		aa = cm
		ab = E
		goto f
	}
	fq = cl
	cn = fo
	co = 2
	cp = fp
	fr = cm
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak == cp&-2 {
		goto co
	}
cp:
	cq = (fq + co) & fn
	fs = cg + cq<<4
	cr = Y + cq<<2
	ft = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ft != 0 {
		fq = cq
		cn = fs
		co = co + 1
		cp = ft
		fr = cr
		goto cn
	}
	Z = fs
	aa = cr
	ab = E
f:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	goto w
ch:
	fj = int32(1) << (uint(fi) % 32)
	goto ci
cj:
	ak = fk
	goto ck
T:
	if 1 < uint32(fu) {
		goto cq
	}
	fw = 0
cr:
	Z = cs
	aa = fv
	ab = fw
	goto f
cl:
	h4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if l1 == h4 {
		cs = ci
		fu = ck
		fv = cj
		goto T
	}
	goto cm
co:
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if l1 == h5 {
		cs = cn
		fu = cp
		fv = fr
		goto T
	}
	goto cp
cq:
	fw = cs
	goto cr
ac:
	ac = F + 8
	fz = fy << 4
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h6 == l1 {
		goto ct
	}
	fA = 16
	fB = fz - fA
	if fB != 0 {
		ac = ac + fA
		fz = fB
		goto cs
	}
	goto ad
ct:
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto w
ae:
	fD = fC
	goto af
}
func Fn2762(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a3, f, o, g, a4, a5, h, a6, x, p, L, al, N, O, am int32
	var P, q, r, an, ao, ap, aq, ar, Q, as, at, s, t, au, av, aw int32
	var ax, ay, y, a7, az, R, aA, a8, z, a9, ba, bb, bc, aB, S, aC int32
	var bd, aD, aE, be, bf, A, aF, B, bg, d, T, aG, U, aH, c, bh int32
	var j, aI, V, i, bi, bj, C, D, bk, E, F, aJ, W, bl, aK, aL int32
	var bm, aM, bn, bo, bp, aN, k, bq, br, G, X, Y, Z, bs, bt, u int32
	var bu, bv, aa, bw, H, bx, by, I, ab, ac, ad, bz, bA, ae, bB, bC int32
	var e, bD, bE, bF, v, bG, J, bH int32
	var bI, bJ, bK, bL, bM, af, ag, ah, l, n, aO, aP, aQ, aR, w, aS int64
	var aT, aU, ai, aV, aW, aX, aj, aY, ak, aZ, a0, a1, a2, bN, bO int64
	K = 0
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(o)+216))
	if 268435456 <= uint32(g) {
		goto l
	}
	h = o + 212
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+220))
	if a6 == g {
		goto m
	}
	az = g
n:
	R = az + 1
	*(*int32)(unsafe.Add(a, uint32(o)+216)) = R
	if R != 0 {
		goto o
	}
	aA = 0
	a8 = m.G0
	z = a8 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G0
	J = bG - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	m.StepsLeft = b - 1
	bH = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return v
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+74)) = uint8(a5)
	v = K
	goto a
o:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = bc + R<<4
	*(*int64)(unsafe.Add(a, uint32(aB-16))) = 0
	*(*int64)(unsafe.Add(a, uint32(aB-8))) = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+216))
	if uint32(aC) <= uint32(g) {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bd
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	if aD != 0 {
		goto q
	}
	aE = 2
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+212))
	bM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bM
	A = bf + g<<4
	aF = 8
	B = S + aF
	bg = m.G0
	d = bg - 32
	m.G0 = d
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	T = base.I32_wrap_i64(int64(uint64(af) >> 32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	aG = 1
	U = base.I32_wrap_i64(af)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T + U<<(uint(aG)%32)
	aH = 16
	c = d + aH
	bh = m.G0
	j = bh - aH
	m.G0 = j
	ag = 10
	aI = d + aF
	V = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(V-i) < 6 {
		C = i
		l = ag
		goto b
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bi != 48 {
		C = i
		l = ag
		goto b
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	switch bj - 66 {
	case 0, 32:
		ah = 2
		goto c
	default:
		C = i
		l = ag
	case 13, 45:
		goto s
	case 22, 54:
		goto t
	}
b:
	D = C
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bk != 48 {
		goto v
	}
	aM = D + 2
	if aM != V {
		D = aM
		goto u
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(c))) = a2
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bn)
e:
	m.G0 = j + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bo != 0 {
		goto w
	}
	aN = 0
	if aN <= U {
		goto x
	}
y:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+73)) = uint8(bu)
	aa = aN
f:
	m.G0 = d + 32
	if aa == 0 {
		v = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bO = *(*int64)(unsafe.Add(a, uint32(l0+bw<<5+628)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(bx) <= 19 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ac = (0-ab)&7 + ab
	ad = ac + 20
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(bz) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ad
	if ac != 0 {
		e = ac
		goto h
	}
g:
	m.StepsLeft = b - 1
	bA = Fn2611(m, H, 20)
	a = m.M
	b = m.StepsLeft
	ae = bA
A:
	if ae != 0 {
		e = ae
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+73)) = uint8(bC)
	v = 0
	goto a
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(bb)
	v = K
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 16 {
		goto C
	}
	ar = 0
	m.StepsLeft = b - 1
	Q = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if Q == ar {
		y = ar
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	ay = Q
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	y = 1
d:
	if y == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+216))
	az = a7
	goto n
C:
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p == 0 {
		goto G
	}
	if 67108863 < uint32(p) {
		y = 0
		goto d
	}
	L = 1
	al = p << 5
	N = p
	O = p<<(uint(L)%32) | base.B2i32(15 < uint32(L<<(uint(0-base.I32_clz(al-L))%32)-al))
H:
	am = 0
	m.StepsLeft = b - 1
	P = Fn1061(m, O<<4)
	a = m.M
	b = m.StepsLeft
	if P == am {
		y = am
		goto d
	}
	if N != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	ay = P
	goto F
G:
	N = 0
	O = 1
	goto H
I:
	q = P
	r = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r+an))))
	*(*uint8)(unsafe.Add(a, uint32(q+an))) = uint8(ao)
	if ao == 0 {
		goto L
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bJ
M:
	ap = 16
	aq = r + ap
	if uint32(aq) < uint32(x+N<<4) {
		q = q + ap
		r = aq
		goto K
	}
	goto J
L:
	bI = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bI
	goto M
D:
	at = 16
	s = Q
	t = at
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t+au))))
	*(*uint8)(unsafe.Add(a, uint32(s+au))) = uint8(av)
	if av == 0 {
		goto O
	}
	bL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bL
P:
	aw = 16
	ax = t + aw
	if uint32(ax) < uint32(as<<4+at) {
		s = s + aw
		t = ax
		goto N
	}
	goto E
O:
	bK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bK
	goto P
q:
	aE = aD
	goto r
c:
	C = i + 4
	l = ah
	goto b
s:
	ah = 8
	goto c
t:
	ah = 16
	goto c
v:
	E = D
	n = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(E) {
		goto R
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aJ = F - 48
	if uint32(aJ&65535) <= 9 {
		W = aJ
		goto i
	}
	if uint32((F-65)&65535) <= 25 {
		goto S
	}
	W = F - 87
i:
	aO = 4294967295
	aP = l & aO
	aQ = n & aO
	aR = aP * aQ
	w = 32
	aS = int64(uint64(l) >> (uint(w) % 64))
	aT = aQ * aS
	aU = int64(uint64(n) >> (uint(w) % 64))
	ai = aT + aP*aU
	aV = aR + ai<<(uint(w)%64)
	*(*int64)(unsafe.Add(a, uint32(j))) = aV
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aR))) + (aS*aU + (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(aT)))<<(uint(w)%64) | int64(uint64(ai)>>(uint(w)%64)))) + (n*0 + n>>63*l)
	aW = base.I64_extend_i32_u(W) & 255
	aX = 0
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	aY = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bl = base.B2i32(aY != aj>>63)
	if aY != aj>>63 {
		goto T
	}
	ak = aj
U:
	aZ = aW + ak
	aK = base.B2i32(uint64(aW) < uint64(aX)) ^ base.B2i32(aZ < ak)
	if aK == 0 {
		goto V
	}
W:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c))) = a1
	goto e
R:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = aL
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	goto e
S:
	W = F - 55
	goto i
T:
	ak = aX
	goto U
V:
	if aK != 0 {
		goto X
	}
	a0 = aZ
Y:
	if bl == 0 {
		E = E + 2
		n = a0
		goto Q
	}
	goto W
X:
	a0 = 0
	goto Y
w:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(bp)
	bN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = bN
	aa = aG
	goto f
Z:
	if k != 0 {
		goto aa
	}
ab:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(A))) = af&2147483647 | base.I64_extend_i32_u(u)<<32
	aa = 1
	goto f
x:
	k = U << 1
	bq = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(bq) < uint32(k) {
		goto ac
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if G == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Y = (0-X)&7 + X
	Z = Y + k
	bs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(bs) < uint32(Z))|base.B2i32(uint32(Z) < uint32(X)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	if Y != 0 {
		u = Y
		goto k
	}
j:
	m.StepsLeft = b - 1
	bt = Fn2611(m, B, k)
	a = m.M
	b = m.StepsLeft
	u = bt
k:
	if u != 0 {
		goto Z
	}
	goto y
ac:
	m.StepsLeft = b - 1
	br = Fn2612(m, B, k)
	a = m.M
	b = m.StepsLeft
	u = br
	goto k
aa:
	base.MemoryCopy(m, u, T, k)
	goto ab
h:
	bD = 1035
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bO
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bF = bE & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bF)
	v = e
	goto a
z:
	m.StepsLeft = b - 1
	by = Fn2612(m, H, 20)
	a = m.M
	b = m.StepsLeft
	ae = by
	goto A
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fN, b, ad, fO, fP, fQ, fR, fS, fT, d, fU, fV, aA, fW, i, s int32
	var fX, cD, cE, H, cF, ae, cG, aB, cH, aC, cI, cJ, aD, fY, fZ, cK int32
	var aE, cL, aF, aG, cM, cN, f0, x, aH, aI, aJ, aK, cO, cP, aL, f1 int32
	var cQ, cR, cS, cT, I, f2, f3, cU, cV, cW, f4, cX, cY, aM, aN, cZ int32
	var f5, c0, aO, aP, aQ, c1, f6, f7, f8, f9, ga, c2, gb, aR, gc, gd int32
	var c3, ge, e, aS, gf, j, t, gg, c4, c5, J, c6, af, c7, aT, c8 int32
	var aU, c9, da, aV, gh, gi, db, aW, dc, aX, aY, dd, de, gj, y, aZ int32
	var a0, a1, a2, df, dg, a3, gk, dh, di, dj, dk, K, gl, gm, dl, dm int32
	var dn, gn, do, dp, a4, a5, dq, gp, dr, a6, a7, a8, ds, gq, gr, gs int32
	var gt, gu, dt, f, gv, du, a9, gw, k, u, gx, dv, dw, L, dx, ag int32
	var dy, ba, dz, bb, dA, dB, bc, gy, gz, dC, bd, dD, be, bf, dE, dF int32
	var gA, z, bg, bh, bi, bj, dG, dH, bk, gB, dI, dJ, dK, dL, N, gC int32
	var gD, dM, dN, dO, gE, dP, dQ, bl, bm, dR, gF, dS, bn, bo, bp, dT int32
	var gG, gH, gI, gJ, gK, dU, gL, bq, gM, gN, g, gO, dV, br, gP, l int32
	var v, gQ, dW, dX, O, dY, ah, dZ, bs, d0, bt, d1, d2, bu, gR, gS int32
	var d3, bv, d4, bw, bx, d5, d6, gT, A, by, bz, bA, bB, d7, d8, bC int32
	var gU, d9, ea, eb, ec, P, gV, gW, ed, ee, ef, gX, eg, eh, bD, bE int32
	var ei, gY, ej, bF, bG, bH, ek, gZ, g0, g1, g2, g3, el, g4, bI, em int32
	var g5, g6, en, q, eo, g7, Q, ep, g8, g9, ha, hb, hc, n, B, C int32
	var hd, he, R, eq, er, es, bJ, et, eu, ai, bK, bL, bM, bN, hf, ev int32
	var ew, bO, ex, bP, ey, ez, bQ, bR, bS, eA, hg, bT, eB, bU, eC, bV int32
	var eD, eE, eF, S, T, U, eG, eH, V, eI, hh, hi, eJ, eK, hj, hk int32
	var hl, hm, hn, ho, eL, hp, bW, eM, hq, eN, hr, eO, r, h, hs, eP int32
	var bX, ht, o, w, hu, eQ, eR, W, eS, aj, eT, bY, eU, bZ, eV, eW int32
	var b0, hv, hw, eX, b1, eY, b2, b3, eZ, e0, hx, D, b4, b5, b6, b7 int32
	var e1, e2, b8, hy, e3, e4, e5, e6, X, hz, hA, e7, e8, e9, hB, fa int32
	var fb, b9, ca, fc, hC, fd, cb, cc, cd, fe, hD, hE, hF, hG, hH, ff int32
	var hI, ce, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, cf, hU, hV int32
	var hW, fg, hX, hY, hZ, p, h0, h1, E, F, h2, h3, Y, fh, fi, fj int32
	var cg, fk, fl, ak, ch, ci, cj, ck, h4, fm, fn, cl, fo, cm, fp, fq int32
	var cn, co, cp, fr, h5, cq, fs, cr, ft, cs, fu, fv, fw, Z, aa, ab int32
	var fx, fy, ac, fz, h6, h7, fA, fB, h8, fC, h9, fD, ia, G int32
	var ib, fE, ic, id, ie, ct, cu, ig, ih, al, am, ii, an, ij, fF, ik int64
	var il, im, cv, cw, in, io, ao, ap, ip, aq, fG, iq, ir, is, cx, cy int64
	var it, iu, ar, as, iv, at, iw, fH, ix, iy, iz, cz, cA, iA, iB, au int64
	var av, iC, aw, fI, fJ, fK, fL, iD, iE, iF, cB, cC, iG, iH, ax, ay int64
	var iI, az, iJ, fM int64
	fN = m.G0
	b = fN - 112
	m.G0 = b
	switch l2 - 1 {
	case 0:
		goto U
	default:
	case 2, 9:
		goto V
	case 3, 4, 5, 6, 7:
		goto W
	case 8, 14, 15:
		goto b
	case 10:
		goto X
	case 11, 16, 17:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	}
c:
	G = 1
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return G
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = 0
	goto d
h:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(fg)+96))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hZ = Fn2726(m, hX, fg, b - -64, l1, 11, hY, l4)
	a = m.M
	c = m.StepsLeft
	if hZ == 0 {
		goto a
	}
	p = b + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+96))
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+392)))
	if h2 != 0 {
		goto ab
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if fy != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fM
	*(*int64)(unsafe.Add(a, uint32(p))) = fM
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h8)
w:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fC != 0 {
		goto ae
	}
	fD = h9
af:
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(fD)+13)) = uint8(ia)
	goto c
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+92)))
	if hU != 0 {
		goto ag
	}
	goto g
j:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hT = Fn2726(m, du, hR, b - -64, l1, l2, hS, l4)
	a = m.M
	c = m.StepsLeft
	if hT != 0 {
		goto c
	}
	goto a
k:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hQ = Fn2726(m, dV, hO, b - -64, l1, 13, hP, l4)
	a = m.M
	c = m.StepsLeft
	if hQ != 0 {
		goto c
	}
	goto a
b:
	h = b - -64
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	bX = 0
	ht = m.G0
	o = ht - 16
	w = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+392)))
	if hu != 0 {
		goto ah
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	e5 = e4 << 4
	if e4 != 0 {
		goto ai
	}
aj:
	hB = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hB)
	fa = e5 + w + 8
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fa
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
x:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if hD == 1 {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hF == 0 {
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if uint32(hH) < 2 {
		goto l
	}
al:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ff != 0 {
		goto am
	}
	ce = hI
an:
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+12)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1028)
	a = m.M
	c = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8589647
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if l1 == 536871164 {
		goto ao
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	if g8&4 == 0 {
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+88)))
	if g9&8 == 0 {
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	if ha != hb {
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+92)))
	if hc == 0 {
		goto g
	}
	n = b - -64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(Q+60)+12))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if hd != 0 {
		goto ap
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if eH != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fJ
	*(*int64)(unsafe.Add(a, uint32(n))) = fJ
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hj)
y:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hk == 1 {
		goto as
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hm == 0 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if uint32(ho) < 2 {
		goto b
	}
at:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eL != 0 {
		goto au
	}
	bW = hp
av:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	if 2 <= uint32(eM) {
		goto b
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fK
	hq = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	eN = 16
	hr = m.G0
	eO = 32
	r = hr - eO
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hq
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 35
	m.StepsLeft = c - 1
	Fn2818(m, l0, r+28, r+27, b+eN, r+20, r+eN, r+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = r + eO
	goto a
Z:
	g = b - -64
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	br = 0
	gP = m.G0
	l = gP - 16
	v = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+392)))
	if gQ != 0 {
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	eb = ea << 4
	if ea != 0 {
		goto ax
	}
ay:
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gX)
	eg = eb + v + 8
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eg
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
z:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gZ == 1 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 == 0 {
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(g3) < 2 {
		goto k
	}
aA:
	el = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if el != 0 {
		goto aB
	}
	bI = g4
aC:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+12)))
	if em == 13 {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fI
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	g6 = m.G0
	en = 32
	q = g6 - en
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+27)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = g5
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 35
	m.StepsLeft = c - 1
	Fn2818(m, l0, q+28, q+27, b+8, q+20, q+16, q+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = q + en
	goto a
Y:
	f = b - -64
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	a9 = 0
	gw = m.G0
	k = gw - 16
	u = *(*int32)(unsafe.Add(a, uint32(du)+12))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+392)))
	if gx != 0 {
		goto aD
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	dK = dJ << 4
	if dJ != 0 {
		goto aE
	}
aF:
	gE = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gE)
	dP = dK + u + 8
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dP
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
A:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gG == 1 {
		goto aG
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gI == 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if uint32(gK) < 2 {
		goto j
	}
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dU != 0 {
		goto aI
	}
	bq = gL
aJ:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+12)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1028)
	a = m.M
	c = m.StepsLeft
	goto a
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+92)))
	if ge == 0 {
		goto g
	}
	e = b - -64
	aS = 0
	gf = m.G0
	j = gf - 16
	t = *(*int32)(unsafe.Add(a, uint32(c3+60)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+392)))
	if gg != 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = di << 4
	if di != 0 {
		goto aL
	}
aM:
	gn = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gn)
	do = dj + t + 8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = do
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
B:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gq == 1 {
		goto aN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gs == 0 {
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(gu) < 2 {
		goto i
	}
aO:
	dt = 0
	m.StepsLeft = c - 1
	Fn11114(m, l0, 161, dt, 1)
	a = m.M
	c = m.StepsLeft
	G = dt
	goto d
X:
	d = b - -64
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+96))
	aA = 0
	fW = m.G0
	i = fW - 16
	s = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+392)))
	if fX != 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = cR << 4
	if cR != 0 {
		goto aQ
	}
aR:
	f4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f4)
	cX = cS + s + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
C:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if f6 == 1 {
		goto aS
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f8 == 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if uint32(ga) < 2 {
		goto h
	}
aT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 != 0 {
		goto aU
	}
	aR = gb
aV:
	gc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+108, b+93, b+40, b+104, b+100, b+96, 1028)
	a = m.M
	c = m.StepsLeft
	goto a
V:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+93)) = uint16(ad)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	fQ = Fn3158(m, fO, l1, l0, l2, fP, b+93, b+96)
	a = m.M
	c = m.StepsLeft
	if fQ == ad {
		G = ad
		goto d
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if fR == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+40, b+95, b - -64, b+108, b+104, b+100, 1028)
	a = m.M
	c = m.StepsLeft
	G = ad
	goto d
m:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	goto C
n:
	aM = base.I32_wrap_i64(int64(uint64(an) >> 32))
	aN = base.I32_wrap_i64(an)
	if aN == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1 < uint32(f5) {
		goto aX
	}
	c0 = 0
aY:
	aO = aN
	aP = aM
	aQ = c0
	goto m
aP:
	cD = -2
	cE = l1 * -1640531527
	if uint32(cE) <= 1 {
		goto aZ
	}
	H = cE & cD
a0:
	cF = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ae == cF {
		aO = aA
		aP = aA
		aQ = cF
		goto m
	}
	fE = *(*int64)(unsafe.Add(a, uint32(s)))
	cG = base.I32_wrap_i64(fE) & 255
	aB = int32(uint32(H) >> (uint(cG) % 32))
	cH = 2
	aC = ae + aB<<(uint(cH)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	cI = 32 - cG
	cJ = ae + int32(1)<<(uint(cI)%32)<<(uint(cH)%32) + aB<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cJ
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a1
	}
	if aD&-2 != H {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if l1 != fY {
		goto D
	}
	id = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = id
	goto n
aZ:
	H = cD
	goto a0
a1:
	ic = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = ic
	goto n
D:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fZ)
	cK = -1
	ie = *(*int64)(unsafe.Add(a, uint32(i)))
	aE = ae
	cL = aB
	aF = 1
	aG = aD
	cM = aC
	cN = aA
	ct = fE
	cu = ie
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cN != 0 {
		x = aE
		aH = i
		al = ct
		am = cu
		aI = 1
		goto E
	}
	if aG == 1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = aG | 1
	ih = *(*int64)(unsafe.Add(a, uint32(s)))
	f0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	x = f0
	aH = i + 8
	al = ih
	am = cu
	aI = 0
E:
	aJ = (cL + aF) & int32(int64(cK<<(uint(cI)%32))^int64(cK))
	aK = x + aJ<<2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	if x != 0 {
		goto a4
	}
	cO = 0
a5:
	cP = x + cO<<2 + aJ<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cP
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto a6
	}
	cQ = aH
a7:
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	ii = *(*int64)(unsafe.Add(a, uint32(cQ)))
	an = ii
	goto n
a3:
	ig = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aE
	aH = i
	al = ct
	am = ig
	aI = 1
	goto E
a4:
	cO = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	goto a5
F:
	aE = x
	cL = aJ
	aF = aF + 1
	aG = aL
	cM = aK
	cN = aI
	ct = al
	cu = am
	goto a2
a6:
	if aL&-2 != H {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if l1 != f1 {
		goto F
	}
	cQ = i + 8
	goto a7
aQ:
	cT = cS
	I = s + 8
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f2 == l1 {
		goto a9
	}
	cV = 16
	cW = cT - cV
	if cW != 0 {
		cT = cW
		I = I + cV
		goto a8
	}
	goto aR
a9:
	f3 = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	goto C
aW:
	cZ = 0
	aO = cZ
	aP = aM
	aQ = cZ
	goto m
aX:
	c0 = aN
	goto aY
aS:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if f7 != 0 {
		goto aT
	}
	goto h
aU:
	aR = c2
	goto aV
o:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	goto B
p:
	a4 = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	a5 = base.I32_wrap_i64(aq)
	if a5 == 0 {
		goto ba
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1 < uint32(gp) {
		goto bb
	}
	dr = 0
bc:
	a6 = a5
	a7 = a4
	a8 = dr
	goto o
aK:
	c4 = -2
	c5 = l1 * -1640531527
	if uint32(c5) <= 1 {
		goto bd
	}
	J = c5 & c4
be:
	c6 = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if af == c6 {
		a6 = aS
		a7 = aS
		a8 = c6
		goto o
	}
	fF = *(*int64)(unsafe.Add(a, uint32(t)))
	c7 = base.I32_wrap_i64(fF) & 255
	aT = int32(uint32(J) >> (uint(c7) % 32))
	c8 = 2
	aU = af + aT<<(uint(c8)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aU
	c9 = 32 - c7
	da = af + int32(1)<<(uint(c9)%32)<<(uint(c8)%32) + aT<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = da
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto bf
	}
	if aV&-2 != J {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(da)))
	if l1 != gh {
		goto G
	}
	il = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = il
	goto p
bd:
	J = c4
	goto be
bf:
	ik = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = ik
	goto p
G:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gi)
	db = -1
	im = *(*int64)(unsafe.Add(a, uint32(j)))
	aW = af
	dc = aT
	aX = 1
	aY = aV
	dd = aU
	de = aS
	cv = fF
	cw = im
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if de != 0 {
		y = aW
		aZ = j
		ao = cv
		ap = cw
		a0 = 1
		goto H
	}
	if aY == 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = aY | 1
	io = *(*int64)(unsafe.Add(a, uint32(t)))
	gj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	y = gj
	aZ = j + 8
	ao = io
	ap = cw
	a0 = 0
H:
	a1 = (dc + aX) & int32(int64(db<<(uint(c9)%32))^int64(db))
	a2 = y + a1<<2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	if y != 0 {
		goto bi
	}
	df = 0
bj:
	dg = y + df<<2 + a1<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dg
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		goto bk
	}
	dh = aZ
bl:
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	ip = *(*int64)(unsafe.Add(a, uint32(dh)))
	aq = ip
	goto p
bh:
	in = *(*int64)(unsafe.Add(a, uint32(j)+8))
	y = aW
	aZ = j
	ao = cv
	ap = in
	a0 = 1
	goto H
bi:
	df = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	goto bj
I:
	aW = y
	dc = a1
	aX = aX + 1
	aY = a3
	dd = a2
	de = a0
	cv = ao
	cw = ap
	goto bg
bk:
	if a3&-2 != J {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dg)))
	if l1 != gk {
		goto I
	}
	dh = j + 8
	goto bl
aL:
	dk = dj
	K = t + 8
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl == l1 {
		goto bn
	}
	dm = 16
	dn = dk - dm
	if dn != 0 {
		dk = dn
		K = K + dm
		goto bm
	}
	goto aM
bn:
	gm = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	goto B
ba:
	dq = 0
	a6 = dq
	a7 = a4
	a8 = dq
	goto o
bb:
	dr = a5
	goto bc
aN:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gr != 0 {
		goto aO
	}
	goto i
q:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	goto A
r:
	bl = base.I32_wrap_i64(int64(uint64(at) >> 32))
	bm = base.I32_wrap_i64(at)
	if bm == 0 {
		goto bo
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1 < uint32(gF) {
		goto bp
	}
	dS = 0
bq:
	bn = bm
	bo = bl
	bp = dS
	goto q
aD:
	dv = -2
	dw = l1 * -1640531527
	if uint32(dw) <= 1 {
		goto br
	}
	L = dw & dv
bs:
	dx = 0
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ag == dx {
		bn = a9
		bo = a9
		bp = dx
		goto q
	}
	fG = *(*int64)(unsafe.Add(a, uint32(u)))
	dy = base.I32_wrap_i64(fG) & 255
	ba = int32(uint32(L) >> (uint(dy) % 32))
	dz = 2
	bb = ag + ba<<(uint(dz)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bb
	dA = 32 - dy
	dB = ag + int32(1)<<(uint(dA)%32)<<(uint(dz)%32) + ba<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dB
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		goto bt
	}
	if bc&-2 != L {
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if l1 != gy {
		goto J
	}
	ir = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = ir
	goto r
br:
	L = dv
	goto bs
bt:
	iq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = iq
	goto r
J:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gz)
	dC = -1
	is = *(*int64)(unsafe.Add(a, uint32(k)))
	bd = ag
	dD = ba
	be = 1
	bf = bc
	dE = bb
	dF = a9
	cx = fG
	cy = is
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dF != 0 {
		z = bd
		bg = k
		ar = cx
		as = cy
		bh = 1
		goto K
	}
	if bf == 1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf | 1
	iu = *(*int64)(unsafe.Add(a, uint32(u)))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = gA
	bg = k + 8
	ar = iu
	as = cy
	bh = 0
K:
	bi = (dD + be) & int32(int64(dC<<(uint(dA)%32))^int64(dC))
	bj = z + bi<<2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj
	if z != 0 {
		goto bw
	}
	dG = 0
bx:
	dH = z + dG<<2 + bi<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dH
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		goto by
	}
	dI = bg
bz:
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	iv = *(*int64)(unsafe.Add(a, uint32(dI)))
	at = iv
	goto r
bv:
	it = *(*int64)(unsafe.Add(a, uint32(k)+8))
	z = bd
	bg = k
	ar = cx
	as = it
	bh = 1
	goto K
bw:
	dG = int32(1) << (uint(32-base.I32_wrap_i64(ar)&255) % 32)
	goto bx
L:
	bd = z
	dD = bi
	be = be + 1
	bf = bk
	dE = bj
	dF = bh
	cx = ar
	cy = as
	goto bu
by:
	if bk&-2 != L {
		goto L
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if l1 != gB {
		goto L
	}
	dI = k + 8
	goto bz
aE:
	dL = dK
	N = u + 8
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if gC == l1 {
		goto bB
	}
	dN = 16
	dO = dL - dN
	if dO != 0 {
		dL = dO
		N = N + dN
		goto bA
	}
	goto aF
bB:
	gD = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gD)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	goto A
bo:
	dR = 0
	bn = dR
	bo = bl
	bp = dR
	goto q
bp:
	dS = bm
	goto bq
aG:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gH != 0 {
		goto aH
	}
	goto j
aI:
	bq = dU
	goto aJ
s:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	goto z
t:
	bD = base.I32_wrap_i64(int64(uint64(aw) >> 32))
	bE = base.I32_wrap_i64(aw)
	if bE == 0 {
		goto bC
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1 < uint32(gY) {
		goto bD
	}
	ej = 0
bE:
	bF = bE
	bG = bD
	bH = ej
	goto s
aw:
	dW = -2
	dX = l1 * -1640531527
	if uint32(dX) <= 1 {
		goto bF
	}
	O = dX & dW
bG:
	dY = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ah == dY {
		bF = br
		bG = br
		bH = dY
		goto s
	}
	fH = *(*int64)(unsafe.Add(a, uint32(v)))
	dZ = base.I32_wrap_i64(fH) & 255
	bs = int32(uint32(O) >> (uint(dZ) % 32))
	d0 = 2
	bt = ah + bs<<(uint(d0)%32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	d1 = 32 - dZ
	d2 = ah + int32(1)<<(uint(d1)%32)<<(uint(d0)%32) + bs<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		goto bH
	}
	if bu&-2 != O {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d2)))
	if l1 != gR {
		goto M
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = iy
	goto t
bF:
	O = dW
	goto bG
bH:
	ix = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = ix
	goto t
M:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gS)
	d3 = -1
	iz = *(*int64)(unsafe.Add(a, uint32(l)))
	bv = ah
	d4 = bs
	bw = 1
	bx = bu
	d5 = bt
	d6 = br
	cz = fH
	cA = iz
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d6 != 0 {
		A = bv
		by = l
		au = cz
		av = cA
		bz = 1
		goto N
	}
	if bx == 1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = bx | 1
	iB = *(*int64)(unsafe.Add(a, uint32(v)))
	gT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	A = gT
	by = l + 8
	au = iB
	av = cA
	bz = 0
N:
	bA = (d4 + bw) & int32(int64(d3<<(uint(d1)%32))^int64(d3))
	bB = A + bA<<2
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bB
	if A != 0 {
		goto bK
	}
	d7 = 0
bL:
	d8 = A + d7<<2 + bA<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC != 0 {
		goto bM
	}
	d9 = by
bN:
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	iC = *(*int64)(unsafe.Add(a, uint32(d9)))
	aw = iC
	goto t
bJ:
	iA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	A = bv
	by = l
	au = cz
	av = iA
	bz = 1
	goto N
bK:
	d7 = int32(1) << (uint(32-base.I32_wrap_i64(au)&255) % 32)
	goto bL
O:
	bv = A
	d4 = bA
	bw = bw + 1
	bx = bC
	d5 = bB
	d6 = bz
	cz = au
	cA = av
	goto bI
bM:
	if bC&-2 != O {
		goto O
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d8)))
	if l1 != gU {
		goto O
	}
	d9 = l + 8
	goto bN
ax:
	ec = eb
	P = v + 8
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(P)))
	if gV == l1 {
		goto bP
	}
	ee = 16
	ef = ec - ee
	if ef != 0 {
		ec = ef
		P = P + ee
		goto bO
	}
	goto ay
bP:
	gW = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ed
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g))) = ed
	goto z
bC:
	ei = 0
	bF = ei
	bG = bD
	bH = ei
	goto s
bD:
	ej = bE
	goto bE
az:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if g0 != 0 {
		goto aA
	}
	goto k
aB:
	bI = el
	goto aC
ao:
	eo = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	Fn2623(m, l0, g7, 163, eo)
	a = m.M
	c = m.StepsLeft
	G = eo
	goto d
ap:
	he = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if he == 0 {
		S = B
		T = B
		U = B
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	er = 32 - eq
	if R != 0 {
		goto bQ
	}
	es = 0
bR:
	bJ = R + es<<2
	et = -2
	eu = l1 * -1640531527
	if uint32(eu) <= 1 {
		goto bS
	}
	ai = eu & et
bT:
	bK = int32(uint32(ai) >> (uint(eq) % 32))
	bL = bJ + bK<<4
	bM = R + bK<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		S = bL
		T = bM
		U = B
		goto e
	}
	if ai == bN&-2 {
		goto bU
	}
bV:
	ev = -1
	ew = int32(int64(ev<<(uint(er)%32)) ^ int64(ev))
	bO = ew & (bK + 1)
	ex = bJ + bO<<4
	bP = R + bO<<2
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ey == 0 {
		S = ex
		T = bP
		U = B
		goto e
	}
	ez = bO
	bQ = ex
	bR = 2
	bS = ey
	eA = bP
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ai == bS&-2 {
		goto bX
	}
bY:
	bT = (ez + bR) & ew
	eB = bJ + bT<<4
	bU = R + bT<<2
	eC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eC != 0 {
		ez = bT
		bQ = eB
		bR = bR + 1
		bS = eC
		eA = bU
		goto bW
	}
	S = eB
	T = bU
	U = B
e:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	goto y
bQ:
	es = int32(1) << (uint(er) % 32)
	goto bR
bS:
	ai = et
	goto bT
P:
	if 1 < uint32(eD) {
		goto bZ
	}
	eF = 0
b0:
	S = bV
	T = eE
	U = eF
	goto e
bU:
	hf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if l1 == hf {
		bV = bL
		eD = bN
		eE = bM
		goto P
	}
	goto bV
bX:
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if l1 == hg {
		bV = bQ
		eD = bS
		eE = eA
		goto P
	}
	goto bY
bZ:
	eF = bV
	goto b0
aq:
	V = C + 8
	eI = eH << 4
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if hh == l1 {
		goto b2
	}
	eJ = 16
	eK = eI - eJ
	if eK != 0 {
		V = V + eJ
		eI = eK
		goto b1
	}
	goto ar
b2:
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto y
as:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if hl != 0 {
		goto at
	}
	goto b
au:
	bW = eL
	goto av
u:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	goto x
v:
	b9 = base.I32_wrap_i64(int64(uint64(az) >> 32))
	ca = base.I32_wrap_i64(az)
	if ca == 0 {
		goto b3
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1 < uint32(hC) {
		goto b4
	}
	fd = 0
b5:
	cb = ca
	cc = b9
	cd = fd
	goto u
ah:
	eQ = -2
	eR = l1 * -1640531527
	if uint32(eR) <= 1 {
		goto b6
	}
	W = eR & eQ
b7:
	eS = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aj == eS {
		cb = bX
		cc = bX
		cd = eS
		goto u
	}
	fL = *(*int64)(unsafe.Add(a, uint32(w)))
	eT = base.I32_wrap_i64(fL) & 255
	bY = int32(uint32(W) >> (uint(eT) % 32))
	eU = 2
	bZ = aj + bY<<(uint(eU)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bZ
	eV = 32 - eT
	eW = aj + int32(1)<<(uint(eV)%32)<<(uint(eU)%32) + bY<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eW
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		goto b8
	}
	if b0&-2 != W {
		goto Q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if l1 != hv {
		goto Q
	}
	iE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iE
	goto v
b6:
	W = eQ
	goto b7
b8:
	iD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iD
	goto v
Q:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(hw)
	eX = -1
	iF = *(*int64)(unsafe.Add(a, uint32(o)))
	b1 = aj
	eY = bY
	b2 = 1
	b3 = b0
	eZ = bZ
	e0 = bX
	cB = fL
	cC = iF
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e0 != 0 {
		D = b1
		b4 = o
		ax = cB
		ay = cC
		b5 = 1
		goto R
	}
	if b3 == 1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b3 | 1
	iH = *(*int64)(unsafe.Add(a, uint32(w)))
	hx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	D = hx
	b4 = o + 8
	ax = iH
	ay = cC
	b5 = 0
R:
	b6 = (eY + b2) & int32(int64(eX<<(uint(eV)%32))^int64(eX))
	b7 = D + b6<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b7
	if D != 0 {
		goto cb
	}
	e1 = 0
cc:
	e2 = D + e1<<2 + b6<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto cd
	}
	e3 = b4
ce:
	*(*int64)(unsafe.Add(a, uint32(o))) = ay
	iI = *(*int64)(unsafe.Add(a, uint32(e3)))
	az = iI
	goto v
ca:
	iG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	D = b1
	b4 = o
	ax = cB
	ay = iG
	b5 = 1
	goto R
cb:
	e1 = int32(1) << (uint(32-base.I32_wrap_i64(ax)&255) % 32)
	goto cc
S:
	b1 = D
	eY = b6
	b2 = b2 + 1
	b3 = b8
	eZ = b7
	e0 = b5
	cB = ax
	cC = ay
	goto b9
cd:
	if b8&-2 != W {
		goto S
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e2)))
	if l1 != hy {
		goto S
	}
	e3 = o + 8
	goto ce
ai:
	e6 = e5
	X = w + 8
cf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(X)))
	if hz == l1 {
		goto cg
	}
	e8 = 16
	e9 = e6 - e8
	if e9 != 0 {
		e6 = e9
		X = X + e8
		goto cf
	}
	goto aj
cg:
	hA = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e7
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h))) = e7
	goto x
b3:
	fc = 0
	cb = fc
	cc = b9
	cd = fc
	goto u
b4:
	fd = ca
	goto b5
l:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hN = Fn2726(m, eP, hL, b - -64, l1, l2, hM, l4)
	a = m.M
	c = m.StepsLeft
	if hN != 0 {
		goto c
	}
	goto a
ak:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if hE != 0 {
		goto al
	}
	goto l
am:
	ce = ff
	goto an
ag:
	hV = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hW = Fn2726(m, cf+60, cf, b - -64, l1, 1, hV, l4)
	a = m.M
	c = m.StepsLeft
	if hW != 0 {
		goto c
	}
	goto a
ab:
	h3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if h3 == 0 {
		Z = E
		aa = E
		ab = E
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	fi = 32 - fh
	if Y != 0 {
		goto ch
	}
	fj = 0
ci:
	cg = Y + fj<<2
	fk = -2
	fl = l1 * -1640531527
	if uint32(fl) <= 1 {
		goto cj
	}
	ak = fl & fk
ck:
	ch = int32(uint32(ak) >> (uint(fh) % 32))
	ci = cg + ch<<4
	cj = Y + ch<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		Z = ci
		aa = cj
		ab = E
		goto f
	}
	if ak == ck&-2 {
		goto cl
	}
cm:
	fm = -1
	fn = int32(int64(fm<<(uint(fi)%32)) ^ int64(fm))
	cl = fn & (ch + 1)
	fo = cg + cl<<4
	cm = Y + cl<<2
	fp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fp == 0 {
		Z = fo
		aa = cm
		ab = E
		goto f
	}
	fq = cl
	cn = fo
	co = 2
	cp = fp
	fr = cm
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak == cp&-2 {
		goto co
	}
cp:
	cq = (fq + co) & fn
	fs = cg + cq<<4
	cr = Y + cq<<2
	ft = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ft != 0 {
		fq = cq
		cn = fs
		co = co + 1
		cp = ft
		fr = cr
		goto cn
	}
	Z = fs
	aa = cr
	ab = E
f:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	goto w
ch:
	fj = int32(1) << (uint(fi) % 32)
	goto ci
cj:
	ak = fk
	goto ck
T:
	if 1 < uint32(fu) {
		goto cq
	}
	fw = 0
cr:
	Z = cs
	aa = fv
	ab = fw
	goto f
cl:
	h4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if l1 == h4 {
		cs = ci
		fu = ck
		fv = cj
		goto T
	}
	goto cm
co:
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if l1 == h5 {
		cs = cn
		fu = cp
		fv = fr
		goto T
	}
	goto cp
cq:
	fw = cs
	goto cr
ac:
	ac = F + 8
	fz = fy << 4
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h6 == l1 {
		goto ct
	}
	fA = 16
	fB = fz - fA
	if fB != 0 {
		ac = ac + fA
		fz = fB
		goto cs
	}
	goto ad
ct:
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto w
ae:
	fD = fC
	goto af
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fN, b, ad, fO, fP, fQ, fR, fS, fT, d, fU, fV, aA, fW, i, s int32
	var fX, cD, cE, H, cF, ae, cG, aB, cH, aC, cI, cJ, aD, fY, fZ, cK int32
	var aE, cL, aF, aG, cM, cN, f0, x, aH, aI, aJ, aK, cO, cP, aL, f1 int32
	var cQ, cR, cS, cT, I, f2, f3, cU, cV, cW, f4, cX, cY, aM, aN, cZ int32
	var f5, c0, aO, aP, aQ, c1, f6, f7, f8, f9, ga, c2, gb, aR, gc, gd int32
	var c3, ge, e, aS, gf, j, t, gg, c4, c5, J, c6, af, c7, aT, c8 int32
	var aU, c9, da, aV, gh, gi, db, aW, dc, aX, aY, dd, de, gj, y, aZ int32
	var a0, a1, a2, df, dg, a3, gk, dh, di, dj, dk, K, gl, gm, dl, dm int32
	var dn, gn, do, dp, a4, a5, dq, gp, dr, a6, a7, a8, ds, gq, gr, gs int32
	var gt, gu, dt, f, gv, du, a9, gw, k, u, gx, dv, dw, L, dx, ag int32
	var dy, ba, dz, bb, dA, dB, bc, gy, gz, dC, bd, dD, be, bf, dE, dF int32
	var gA, z, bg, bh, bi, bj, dG, dH, bk, gB, dI, dJ, dK, dL, N, gC int32
	var gD, dM, dN, dO, gE, dP, dQ, bl, bm, dR, gF, dS, bn, bo, bp, dT int32
	var gG, gH, gI, gJ, gK, dU, gL, bq, gM, gN, g, gO, dV, br, gP, l int32
	var v, gQ, dW, dX, O, dY, ah, dZ, bs, d0, bt, d1, d2, bu, gR, gS int32
	var d3, bv, d4, bw, bx, d5, d6, gT, A, by, bz, bA, bB, d7, d8, bC int32
	var gU, d9, ea, eb, ec, P, gV, gW, ed, ee, ef, gX, eg, eh, bD, bE int32
	var ei, gY, ej, bF, bG, bH, ek, gZ, g0, g1, g2, g3, el, g4, bI, em int32
	var g5, g6, en, q, eo, g7, Q, ep, g8, g9, ha, hb, hc, n, B, C int32
	var hd, he, R, eq, er, es, bJ, et, eu, ai, bK, bL, bM, bN, hf, ev int32
	var ew, bO, ex, bP, ey, ez, bQ, bR, bS, eA, hg, bT, eB, bU, eC, bV int32
	var eD, eE, eF, S, T, U, eG, eH, V, eI, hh, hi, eJ, eK, hj, hk int32
	var hl, hm, hn, ho, eL, hp, bW, eM, hq, eN, hr, eO, r, h, hs, eP int32
	var bX, ht, o, w, hu, eQ, eR, W, eS, aj, eT, bY, eU, bZ, eV, eW int32
	var b0, hv, hw, eX, b1, eY, b2, b3, eZ, e0, hx, D, b4, b5, b6, b7 int32
	var e1, e2, b8, hy, e3, e4, e5, e6, X, hz, hA, e7, e8, e9, hB, fa int32
	var fb, b9, ca, fc, hC, fd, cb, cc, cd, fe, hD, hE, hF, hG, hH, ff int32
	var hI, ce, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, cf, hU, hV int32
	var hW, fg, hX, hY, hZ, p, h0, h1, E, F, h2, h3, Y, fh, fi, fj int32
	var cg, fk, fl, ak, ch, ci, cj, ck, h4, fm, fn, cl, fo, cm, fp, fq int32
	var cn, co, cp, fr, h5, cq, fs, cr, ft, cs, fu, fv, fw, Z, aa, ab int32
	var fx, fy, ac, fz, h6, h7, fA, fB, h8, fC, h9, fD, ia, G int32
	var ib, fE, ic, id, ie, ct, cu, ig, ih, al, am, ii, an, ij, fF, ik int64
	var il, im, cv, cw, in, io, ao, ap, ip, aq, fG, iq, ir, is, cx, cy int64
	var it, iu, ar, as, iv, at, iw, fH, ix, iy, iz, cz, cA, iA, iB, au int64
	var av, iC, aw, fI, fJ, fK, fL, iD, iE, iF, cB, cC, iG, iH, ax, ay int64
	var iI, az, iJ, fM int64
	fN = m.G0
	b = fN - 112
	m.G0 = b
	switch l2 - 1 {
	case 0:
		goto U
	default:
	case 2, 9:
		goto V
	case 3, 4, 5, 6, 7:
		goto W
	case 8, 14, 15:
		goto b
	case 10:
		goto X
	case 11, 16, 17:
		goto Y
	case 12:
		goto Z
	case 13:
		goto aa
	}
c:
	G = 1
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return G
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = 0
	goto d
h:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(fg)+96))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hZ = Fn2726(m, hX, fg, b - -64, l1, 11, hY, l4)
	a = m.M
	c = m.StepsLeft
	if hZ == 0 {
		goto a
	}
	p = b + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+96))
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+392)))
	if h2 != 0 {
		goto ab
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if fy != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fM
	*(*int64)(unsafe.Add(a, uint32(p))) = fM
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h8)
w:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fC != 0 {
		goto ae
	}
	fD = h9
af:
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(fD)+13)) = uint8(ia)
	goto c
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+92)))
	if hU != 0 {
		goto ag
	}
	goto g
j:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hT = Fn2726(m, du, hR, b - -64, l1, l2, hS, l4)
	a = m.M
	c = m.StepsLeft
	if hT != 0 {
		goto c
	}
	goto a
k:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hQ = Fn2726(m, dV, hO, b - -64, l1, 13, hP, l4)
	a = m.M
	c = m.StepsLeft
	if hQ != 0 {
		goto c
	}
	goto a
b:
	h = b - -64
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	bX = 0
	ht = m.G0
	o = ht - 16
	w = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+392)))
	if hu != 0 {
		goto ah
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	e5 = e4 << 4
	if e4 != 0 {
		goto ai
	}
aj:
	hB = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hB)
	fa = e5 + w + 8
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fa
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
x:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if hD == 1 {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hF == 0 {
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if uint32(hH) < 2 {
		goto l
	}
al:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ff != 0 {
		goto am
	}
	ce = hI
an:
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+12)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+108, b+93, b+40, b+104, b+100, b+96)
	a = m.M
	c = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8589647
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if l1 == 536871164 {
		goto ao
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+4)))
	if g8&4 == 0 {
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+88)))
	if g9&8 == 0 {
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	if ha != hb {
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+92)))
	if hc == 0 {
		goto g
	}
	n = b - -64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(Q+60)+12))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if hd != 0 {
		goto ap
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if eH != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fJ
	*(*int64)(unsafe.Add(a, uint32(n))) = fJ
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hj)
y:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hk == 1 {
		goto as
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hm == 0 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if uint32(ho) < 2 {
		goto b
	}
at:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eL != 0 {
		goto au
	}
	bW = hp
av:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+12)))
	if 2 <= uint32(eM) {
		goto b
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fK
	hq = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	eN = 16
	hr = m.G0
	eO = 32
	r = hr - eO
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hq
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, r+28, r+27, b+eN, r+20, r+eN, r+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = r + eO
	goto a
Z:
	g = b - -64
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	br = 0
	gP = m.G0
	l = gP - 16
	v = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+392)))
	if gQ != 0 {
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	eb = ea << 4
	if ea != 0 {
		goto ax
	}
ay:
	gX = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gX)
	eg = eb + v + 8
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eg
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
z:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gZ == 1 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 == 0 {
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if uint32(g3) < 2 {
		goto k
	}
aA:
	el = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if el != 0 {
		goto aB
	}
	bI = g4
aC:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+12)))
	if em == 13 {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fI
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	g6 = m.G0
	en = 32
	q = g6 - en
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+27)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = g5
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 36
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, q+28, q+27, b+8, q+20, q+16, q+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = q + en
	goto a
Y:
	f = b - -64
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	a9 = 0
	gw = m.G0
	k = gw - 16
	u = *(*int32)(unsafe.Add(a, uint32(du)+12))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+392)))
	if gx != 0 {
		goto aD
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	dK = dJ << 4
	if dJ != 0 {
		goto aE
	}
aF:
	gE = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gE)
	dP = dK + u + 8
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dP
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
A:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gG == 1 {
		goto aG
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gI == 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if uint32(gK) < 2 {
		goto j
	}
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dU != 0 {
		goto aI
	}
	bq = gL
aJ:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+12)))
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+108, b+93, b+40, b+104, b+100, b+96)
	a = m.M
	c = m.StepsLeft
	goto a
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+92)))
	if ge == 0 {
		goto g
	}
	e = b - -64
	aS = 0
	gf = m.G0
	j = gf - 16
	t = *(*int32)(unsafe.Add(a, uint32(c3+60)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+392)))
	if gg != 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = di << 4
	if di != 0 {
		goto aL
	}
aM:
	gn = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gn)
	do = dj + t + 8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = do
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
B:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if gq == 1 {
		goto aN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gs == 0 {
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(gu) < 2 {
		goto i
	}
aO:
	dt = 0
	m.StepsLeft = c - 1
	Fn11114(m, l0, 161, dt, 1)
	a = m.M
	c = m.StepsLeft
	G = dt
	goto d
X:
	d = b - -64
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+96))
	aA = 0
	fW = m.G0
	i = fW - 16
	s = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+392)))
	if fX != 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = cR << 4
	if cR != 0 {
		goto aQ
	}
aR:
	f4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f4)
	cX = cS + s + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
C:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if f6 == 1 {
		goto aS
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f8 == 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if uint32(ga) < 2 {
		goto h
	}
aT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 != 0 {
		goto aU
	}
	aR = gb
aV:
	gc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+108, b+93, b+40, b+104, b+100, b+96)
	a = m.M
	c = m.StepsLeft
	goto a
V:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+93)) = uint16(ad)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	fQ = Fn3158(m, fO, l1, l0, l2, fP, b+93, b+96)
	a = m.M
	c = m.StepsLeft
	if fQ == ad {
		G = ad
		goto d
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if fR == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 36
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+40, b+95, b - -64, b+108, b+104, b+100)
	a = m.M
	c = m.StepsLeft
	G = ad
	goto d
m:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	goto C
n:
	aM = base.I32_wrap_i64(int64(uint64(an) >> 32))
	aN = base.I32_wrap_i64(an)
	if aN == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1 < uint32(f5) {
		goto aX
	}
	c0 = 0
aY:
	aO = aN
	aP = aM
	aQ = c0
	goto m
aP:
	cD = -2
	cE = l1 * -1640531527
	if uint32(cE) <= 1 {
		goto aZ
	}
	H = cE & cD
a0:
	cF = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ae == cF {
		aO = aA
		aP = aA
		aQ = cF
		goto m
	}
	fE = *(*int64)(unsafe.Add(a, uint32(s)))
	cG = base.I32_wrap_i64(fE) & 255
	aB = int32(uint32(H) >> (uint(cG) % 32))
	cH = 2
	aC = ae + aB<<(uint(cH)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	cI = 32 - cG
	cJ = ae + int32(1)<<(uint(cI)%32)<<(uint(cH)%32) + aB<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cJ
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a1
	}
	if aD&-2 != H {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if l1 != fY {
		goto D
	}
	id = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = id
	goto n
aZ:
	H = cD
	goto a0
a1:
	ic = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = ic
	goto n
D:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fZ)
	cK = -1
	ie = *(*int64)(unsafe.Add(a, uint32(i)))
	aE = ae
	cL = aB
	aF = 1
	aG = aD
	cM = aC
	cN = aA
	ct = fE
	cu = ie
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cN != 0 {
		x = aE
		aH = i
		al = ct
		am = cu
		aI = 1
		goto E
	}
	if aG == 1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = aG | 1
	ih = *(*int64)(unsafe.Add(a, uint32(s)))
	f0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	x = f0
	aH = i + 8
	al = ih
	am = cu
	aI = 0
E:
	aJ = (cL + aF) & int32(int64(cK<<(uint(cI)%32))^int64(cK))
	aK = x + aJ<<2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	if x != 0 {
		goto a4
	}
	cO = 0
a5:
	cP = x + cO<<2 + aJ<<4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cP
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto a6
	}
	cQ = aH
a7:
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	ii = *(*int64)(unsafe.Add(a, uint32(cQ)))
	an = ii
	goto n
a3:
	ig = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aE
	aH = i
	al = ct
	am = ig
	aI = 1
	goto E
a4:
	cO = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	goto a5
F:
	aE = x
	cL = aJ
	aF = aF + 1
	aG = aL
	cM = aK
	cN = aI
	ct = al
	cu = am
	goto a2
a6:
	if aL&-2 != H {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if l1 != f1 {
		goto F
	}
	cQ = i + 8
	goto a7
aQ:
	cT = cS
	I = s + 8
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f2 == l1 {
		goto a9
	}
	cV = 16
	cW = cT - cV
	if cW != 0 {
		cT = cW
		I = I + cV
		goto a8
	}
	goto aR
a9:
	f3 = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	goto C
aW:
	cZ = 0
	aO = cZ
	aP = aM
	aQ = cZ
	goto m
aX:
	c0 = aN
	goto aY
aS:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if f7 != 0 {
		goto aT
	}
	goto h
aU:
	aR = c2
	goto aV
o:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	goto B
p:
	a4 = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	a5 = base.I32_wrap_i64(aq)
	if a5 == 0 {
		goto ba
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1 < uint32(gp) {
		goto bb
	}
	dr = 0
bc:
	a6 = a5
	a7 = a4
	a8 = dr
	goto o
aK:
	c4 = -2
	c5 = l1 * -1640531527
	if uint32(c5) <= 1 {
		goto bd
	}
	J = c5 & c4
be:
	c6 = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if af == c6 {
		a6 = aS
		a7 = aS
		a8 = c6
		goto o
	}
	fF = *(*int64)(unsafe.Add(a, uint32(t)))
	c7 = base.I32_wrap_i64(fF) & 255
	aT = int32(uint32(J) >> (uint(c7) % 32))
	c8 = 2
	aU = af + aT<<(uint(c8)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aU
	c9 = 32 - c7
	da = af + int32(1)<<(uint(c9)%32)<<(uint(c8)%32) + aT<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = da
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto bf
	}
	if aV&-2 != J {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(da)))
	if l1 != gh {
		goto G
	}
	il = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = il
	goto p
bd:
	J = c4
	goto be
bf:
	ik = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aq = ik
	goto p
G:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gi)
	db = -1
	im = *(*int64)(unsafe.Add(a, uint32(j)))
	aW = af
	dc = aT
	aX = 1
	aY = aV
	dd = aU
	de = aS
	cv = fF
	cw = im
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if de != 0 {
		y = aW
		aZ = j
		ao = cv
		ap = cw
		a0 = 1
		goto H
	}
	if aY == 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = aY | 1
	io = *(*int64)(unsafe.Add(a, uint32(t)))
	gj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	y = gj
	aZ = j + 8
	ao = io
	ap = cw
	a0 = 0
H:
	a1 = (dc + aX) & int32(int64(db<<(uint(c9)%32))^int64(db))
	a2 = y + a1<<2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	if y != 0 {
		goto bi
	}
	df = 0
bj:
	dg = y + df<<2 + a1<<4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dg
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		goto bk
	}
	dh = aZ
bl:
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	ip = *(*int64)(unsafe.Add(a, uint32(dh)))
	aq = ip
	goto p
bh:
	in = *(*int64)(unsafe.Add(a, uint32(j)+8))
	y = aW
	aZ = j
	ao = cv
	ap = in
	a0 = 1
	goto H
bi:
	df = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	goto bj
I:
	aW = y
	dc = a1
	aX = aX + 1
	aY = a3
	dd = a2
	de = a0
	cv = ao
	cw = ap
	goto bg
bk:
	if a3&-2 != J {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dg)))
	if l1 != gk {
		goto I
	}
	dh = j + 8
	goto bl
aL:
	dk = dj
	K = t + 8
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl == l1 {
		goto bn
	}
	dm = 16
	dn = dk - dm
	if dn != 0 {
		dk = dn
		K = K + dm
		goto bm
	}
	goto aM
bn:
	gm = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	goto B
ba:
	dq = 0
	a6 = dq
	a7 = a4
	a8 = dq
	goto o
bb:
	dr = a5
	goto bc
aN:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gr != 0 {
		goto aO
	}
	goto i
q:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	goto A
r:
	bl = base.I32_wrap_i64(int64(uint64(at) >> 32))
	bm = base.I32_wrap_i64(at)
	if bm == 0 {
		goto bo
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1 < uint32(gF) {
		goto bp
	}
	dS = 0
bq:
	bn = bm
	bo = bl
	bp = dS
	goto q
aD:
	dv = -2
	dw = l1 * -1640531527
	if uint32(dw) <= 1 {
		goto br
	}
	L = dw & dv
bs:
	dx = 0
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ag == dx {
		bn = a9
		bo = a9
		bp = dx
		goto q
	}
	fG = *(*int64)(unsafe.Add(a, uint32(u)))
	dy = base.I32_wrap_i64(fG) & 255
	ba = int32(uint32(L) >> (uint(dy) % 32))
	dz = 2
	bb = ag + ba<<(uint(dz)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bb
	dA = 32 - dy
	dB = ag + int32(1)<<(uint(dA)%32)<<(uint(dz)%32) + ba<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dB
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		goto bt
	}
	if bc&-2 != L {
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if l1 != gy {
		goto J
	}
	ir = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = ir
	goto r
br:
	L = dv
	goto bs
bt:
	iq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	at = iq
	goto r
J:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gz)
	dC = -1
	is = *(*int64)(unsafe.Add(a, uint32(k)))
	bd = ag
	dD = ba
	be = 1
	bf = bc
	dE = bb
	dF = a9
	cx = fG
	cy = is
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dF != 0 {
		z = bd
		bg = k
		ar = cx
		as = cy
		bh = 1
		goto K
	}
	if bf == 1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf | 1
	iu = *(*int64)(unsafe.Add(a, uint32(u)))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = gA
	bg = k + 8
	ar = iu
	as = cy
	bh = 0
K:
	bi = (dD + be) & int32(int64(dC<<(uint(dA)%32))^int64(dC))
	bj = z + bi<<2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj
	if z != 0 {
		goto bw
	}
	dG = 0
bx:
	dH = z + dG<<2 + bi<<4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dH
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		goto by
	}
	dI = bg
bz:
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	iv = *(*int64)(unsafe.Add(a, uint32(dI)))
	at = iv
	goto r
bv:
	it = *(*int64)(unsafe.Add(a, uint32(k)+8))
	z = bd
	bg = k
	ar = cx
	as = it
	bh = 1
	goto K
bw:
	dG = int32(1) << (uint(32-base.I32_wrap_i64(ar)&255) % 32)
	goto bx
L:
	bd = z
	dD = bi
	be = be + 1
	bf = bk
	dE = bj
	dF = bh
	cx = ar
	cy = as
	goto bu
by:
	if bk&-2 != L {
		goto L
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if l1 != gB {
		goto L
	}
	dI = k + 8
	goto bz
aE:
	dL = dK
	N = u + 8
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if gC == l1 {
		goto bB
	}
	dN = 16
	dO = dL - dN
	if dO != 0 {
		dL = dO
		N = N + dN
		goto bA
	}
	goto aF
bB:
	gD = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(gD)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	goto A
bo:
	dR = 0
	bn = dR
	bo = bl
	bp = dR
	goto q
bp:
	dS = bm
	goto bq
aG:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gH != 0 {
		goto aH
	}
	goto j
aI:
	bq = dU
	goto aJ
s:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	goto z
t:
	bD = base.I32_wrap_i64(int64(uint64(aw) >> 32))
	bE = base.I32_wrap_i64(aw)
	if bE == 0 {
		goto bC
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1 < uint32(gY) {
		goto bD
	}
	ej = 0
bE:
	bF = bE
	bG = bD
	bH = ej
	goto s
aw:
	dW = -2
	dX = l1 * -1640531527
	if uint32(dX) <= 1 {
		goto bF
	}
	O = dX & dW
bG:
	dY = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ah == dY {
		bF = br
		bG = br
		bH = dY
		goto s
	}
	fH = *(*int64)(unsafe.Add(a, uint32(v)))
	dZ = base.I32_wrap_i64(fH) & 255
	bs = int32(uint32(O) >> (uint(dZ) % 32))
	d0 = 2
	bt = ah + bs<<(uint(d0)%32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	d1 = 32 - dZ
	d2 = ah + int32(1)<<(uint(d1)%32)<<(uint(d0)%32) + bs<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		goto bH
	}
	if bu&-2 != O {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d2)))
	if l1 != gR {
		goto M
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = iy
	goto t
bF:
	O = dW
	goto bG
bH:
	ix = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aw = ix
	goto t
M:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gS)
	d3 = -1
	iz = *(*int64)(unsafe.Add(a, uint32(l)))
	bv = ah
	d4 = bs
	bw = 1
	bx = bu
	d5 = bt
	d6 = br
	cz = fH
	cA = iz
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d6 != 0 {
		A = bv
		by = l
		au = cz
		av = cA
		bz = 1
		goto N
	}
	if bx == 1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = bx | 1
	iB = *(*int64)(unsafe.Add(a, uint32(v)))
	gT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	A = gT
	by = l + 8
	au = iB
	av = cA
	bz = 0
N:
	bA = (d4 + bw) & int32(int64(d3<<(uint(d1)%32))^int64(d3))
	bB = A + bA<<2
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bB
	if A != 0 {
		goto bK
	}
	d7 = 0
bL:
	d8 = A + d7<<2 + bA<<4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC != 0 {
		goto bM
	}
	d9 = by
bN:
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	iC = *(*int64)(unsafe.Add(a, uint32(d9)))
	aw = iC
	goto t
bJ:
	iA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	A = bv
	by = l
	au = cz
	av = iA
	bz = 1
	goto N
bK:
	d7 = int32(1) << (uint(32-base.I32_wrap_i64(au)&255) % 32)
	goto bL
O:
	bv = A
	d4 = bA
	bw = bw + 1
	bx = bC
	d5 = bB
	d6 = bz
	cz = au
	cA = av
	goto bI
bM:
	if bC&-2 != O {
		goto O
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d8)))
	if l1 != gU {
		goto O
	}
	d9 = l + 8
	goto bN
ax:
	ec = eb
	P = v + 8
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(P)))
	if gV == l1 {
		goto bP
	}
	ee = 16
	ef = ec - ee
	if ef != 0 {
		ec = ef
		P = P + ee
		goto bO
	}
	goto ay
bP:
	gW = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ed
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g))) = ed
	goto z
bC:
	ei = 0
	bF = ei
	bG = bD
	bH = ei
	goto s
bD:
	ej = bE
	goto bE
az:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if g0 != 0 {
		goto aA
	}
	goto k
aB:
	bI = el
	goto aC
ao:
	eo = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	Fn2623(m, l0, g7, 163, eo)
	a = m.M
	c = m.StepsLeft
	G = eo
	goto d
ap:
	he = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if he == 0 {
		S = B
		T = B
		U = B
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	er = 32 - eq
	if R != 0 {
		goto bQ
	}
	es = 0
bR:
	bJ = R + es<<2
	et = -2
	eu = l1 * -1640531527
	if uint32(eu) <= 1 {
		goto bS
	}
	ai = eu & et
bT:
	bK = int32(uint32(ai) >> (uint(eq) % 32))
	bL = bJ + bK<<4
	bM = R + bK<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		S = bL
		T = bM
		U = B
		goto e
	}
	if ai == bN&-2 {
		goto bU
	}
bV:
	ev = -1
	ew = int32(int64(ev<<(uint(er)%32)) ^ int64(ev))
	bO = ew & (bK + 1)
	ex = bJ + bO<<4
	bP = R + bO<<2
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ey == 0 {
		S = ex
		T = bP
		U = B
		goto e
	}
	ez = bO
	bQ = ex
	bR = 2
	bS = ey
	eA = bP
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ai == bS&-2 {
		goto bX
	}
bY:
	bT = (ez + bR) & ew
	eB = bJ + bT<<4
	bU = R + bT<<2
	eC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eC != 0 {
		ez = bT
		bQ = eB
		bR = bR + 1
		bS = eC
		eA = bU
		goto bW
	}
	S = eB
	T = bU
	U = B
e:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	goto y
bQ:
	es = int32(1) << (uint(er) % 32)
	goto bR
bS:
	ai = et
	goto bT
P:
	if 1 < uint32(eD) {
		goto bZ
	}
	eF = 0
b0:
	S = bV
	T = eE
	U = eF
	goto e
bU:
	hf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if l1 == hf {
		bV = bL
		eD = bN
		eE = bM
		goto P
	}
	goto bV
bX:
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if l1 == hg {
		bV = bQ
		eD = bS
		eE = eA
		goto P
	}
	goto bY
bZ:
	eF = bV
	goto b0
aq:
	V = C + 8
	eI = eH << 4
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if hh == l1 {
		goto b2
	}
	eJ = 16
	eK = eI - eJ
	if eK != 0 {
		V = V + eJ
		eI = eK
		goto b1
	}
	goto ar
b2:
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto y
as:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if hl != 0 {
		goto at
	}
	goto b
au:
	bW = eL
	goto av
u:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	goto x
v:
	b9 = base.I32_wrap_i64(int64(uint64(az) >> 32))
	ca = base.I32_wrap_i64(az)
	if ca == 0 {
		goto b3
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1 < uint32(hC) {
		goto b4
	}
	fd = 0
b5:
	cb = ca
	cc = b9
	cd = fd
	goto u
ah:
	eQ = -2
	eR = l1 * -1640531527
	if uint32(eR) <= 1 {
		goto b6
	}
	W = eR & eQ
b7:
	eS = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aj == eS {
		cb = bX
		cc = bX
		cd = eS
		goto u
	}
	fL = *(*int64)(unsafe.Add(a, uint32(w)))
	eT = base.I32_wrap_i64(fL) & 255
	bY = int32(uint32(W) >> (uint(eT) % 32))
	eU = 2
	bZ = aj + bY<<(uint(eU)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bZ
	eV = 32 - eT
	eW = aj + int32(1)<<(uint(eV)%32)<<(uint(eU)%32) + bY<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eW
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		goto b8
	}
	if b0&-2 != W {
		goto Q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if l1 != hv {
		goto Q
	}
	iE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iE
	goto v
b6:
	W = eQ
	goto b7
b8:
	iD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	az = iD
	goto v
Q:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(hw)
	eX = -1
	iF = *(*int64)(unsafe.Add(a, uint32(o)))
	b1 = aj
	eY = bY
	b2 = 1
	b3 = b0
	eZ = bZ
	e0 = bX
	cB = fL
	cC = iF
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e0 != 0 {
		D = b1
		b4 = o
		ax = cB
		ay = cC
		b5 = 1
		goto R
	}
	if b3 == 1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b3 | 1
	iH = *(*int64)(unsafe.Add(a, uint32(w)))
	hx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	D = hx
	b4 = o + 8
	ax = iH
	ay = cC
	b5 = 0
R:
	b6 = (eY + b2) & int32(int64(eX<<(uint(eV)%32))^int64(eX))
	b7 = D + b6<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b7
	if D != 0 {
		goto cb
	}
	e1 = 0
cc:
	e2 = D + e1<<2 + b6<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto cd
	}
	e3 = b4
ce:
	*(*int64)(unsafe.Add(a, uint32(o))) = ay
	iI = *(*int64)(unsafe.Add(a, uint32(e3)))
	az = iI
	goto v
ca:
	iG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	D = b1
	b4 = o
	ax = cB
	ay = iG
	b5 = 1
	goto R
cb:
	e1 = int32(1) << (uint(32-base.I32_wrap_i64(ax)&255) % 32)
	goto cc
S:
	b1 = D
	eY = b6
	b2 = b2 + 1
	b3 = b8
	eZ = b7
	e0 = b5
	cB = ax
	cC = ay
	goto b9
cd:
	if b8&-2 != W {
		goto S
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e2)))
	if l1 != hy {
		goto S
	}
	e3 = o + 8
	goto ce
ai:
	e6 = e5
	X = w + 8
cf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(X)))
	if hz == l1 {
		goto cg
	}
	e8 = 16
	e9 = e6 - e8
	if e9 != 0 {
		e6 = e9
		X = X + e8
		goto cf
	}
	goto aj
cg:
	hA = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e7
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h))) = e7
	goto x
b3:
	fc = 0
	cb = fc
	cc = b9
	cd = fc
	goto u
b4:
	fd = ca
	goto b5
l:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hN = Fn2726(m, eP, hL, b - -64, l1, l2, hM, l4)
	a = m.M
	c = m.StepsLeft
	if hN != 0 {
		goto c
	}
	goto a
ak:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if hE != 0 {
		goto al
	}
	goto l
am:
	ce = ff
	goto an
ag:
	hV = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	hW = Fn2726(m, cf+60, cf, b - -64, l1, 1, hV, l4)
	a = m.M
	c = m.StepsLeft
	if hW != 0 {
		goto c
	}
	goto a
ab:
	h3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if h3 == 0 {
		Z = E
		aa = E
		ab = E
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	fi = 32 - fh
	if Y != 0 {
		goto ch
	}
	fj = 0
ci:
	cg = Y + fj<<2
	fk = -2
	fl = l1 * -1640531527
	if uint32(fl) <= 1 {
		goto cj
	}
	ak = fl & fk
ck:
	ch = int32(uint32(ak) >> (uint(fh) % 32))
	ci = cg + ch<<4
	cj = Y + ch<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		Z = ci
		aa = cj
		ab = E
		goto f
	}
	if ak == ck&-2 {
		goto cl
	}
cm:
	fm = -1
	fn = int32(int64(fm<<(uint(fi)%32)) ^ int64(fm))
	cl = fn & (ch + 1)
	fo = cg + cl<<4
	cm = Y + cl<<2
	fp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fp == 0 {
		Z = fo
		aa = cm
		ab = E
		goto f
	}
	fq = cl
	cn = fo
	co = 2
	cp = fp
	fr = cm
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak == cp&-2 {
		goto co
	}
cp:
	cq = (fq + co) & fn
	fs = cg + cq<<4
	cr = Y + cq<<2
	ft = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ft != 0 {
		fq = cq
		cn = fs
		co = co + 1
		cp = ft
		fr = cr
		goto cn
	}
	Z = fs
	aa = cr
	ab = E
f:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	goto w
ch:
	fj = int32(1) << (uint(fi) % 32)
	goto ci
cj:
	ak = fk
	goto ck
T:
	if 1 < uint32(fu) {
		goto cq
	}
	fw = 0
cr:
	Z = cs
	aa = fv
	ab = fw
	goto f
cl:
	h4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if l1 == h4 {
		cs = ci
		fu = ck
		fv = cj
		goto T
	}
	goto cm
co:
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if l1 == h5 {
		cs = cn
		fu = cp
		fv = fr
		goto T
	}
	goto cp
cq:
	fw = cs
	goto cr
ac:
	ac = F + 8
	fz = fy << 4
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h6 == l1 {
		goto ct
	}
	fA = 16
	fB = fz - fA
	if fB != 0 {
		ac = ac + fA
		fz = fB
		goto cs
	}
	goto ad
ct:
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto w
ae:
	fD = fC
	goto af
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bw, bx, I, y, ay, by, bz, bA float64
	var bB, e, az, J, p, q, K, aA, bC, bD, bE, aB, aC, aD, L, aE int32
	var bF, bG, f, N, O, z, P, A, aF, r, s, Q, aG, bH, bI, bJ int32
	var aH, aI, aJ, R, t, h, i, u, aK, bK, bL, S, aL, aM, bM, aN int32
	var B, v, j, T, aO, bN, bO, bP, aP, aQ, aR, U, aS, bQ, bR, aT int32
	var aU, aV, w, aW, bS, bT, bU, aX, k, aY, aZ, bV, c, a0, C, V int32
	var bW, a1, a2, W, bX, bY, a3, X, l, a4, a5, bZ, Y, a6, a7, b0 int32
	var Z, aa, a8, ab, ac, b1, b2, a9, b3, b4, b5, D, g, ad, ba, bb int32
	var bc, b6, d, bd, E, ae, b7, be, bf, af, b8, b9, bg, ag, n, bh int32
	var bi, ca, ah, bj, bk, cb, ai, aj, bl, ak, al, cc, cd, F, G, am int32
	var bm, bn, ce, bo, an, bp, ao, bq, br, cf, cg, ch, o, ci, cj, ap int32
	var ck, cl, cm, aq, cn, bs, x, co, cp, cq, ar, bt, H, bu, cr, cs int32
	var ct, bv, cu, cv, as int32
	var at, au, av, aw int64
	ax = float64(0)
	bB = m.G0
	e = bB - 16
	m.G0 = e
	if 9 < uint32(l1-48) {
		f = l1
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(az) < uint32(J) {
		goto A
	}
B:
	aE = l0 - 184
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bG = bF | 1
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bG)
	D = -1
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(l3) < uint32(g) {
		goto C
	}
	ay = ax
D:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ay
	F = D
	G = 0
h:
	if F == -1 {
		bs = G
		goto i
	}
	am = F
	bm = 0
	bn = G
E:
	if uint32(am) <= 127 {
		goto F
	}
	bo = l0 + 92
	an = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(bp) <= uint32(an) {
		goto G
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao&64512 != 55296 {
		goto j
	}
	bq = an + 2
	if uint32(bp) <= uint32(bq) {
		goto j
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if br&64512 == 56320 {
		goto H
	}
j:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
k:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ch == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 65536 <= uint32(o) {
		goto I
	}
	if uint32(o) <= 127 {
		goto J
	}
	ap = 6
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(ap)%32)))+uint32(_consts[21]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o&63|ck<<(uint(ap)%32))+uint32(_consts[22]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl*ap)+uint32(_consts[23]))))
	aq = int32(uint32(cm&2) >> 1)
l:
	if aq&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
a:
	bv = l0 - 184
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	cv = cu | 4
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(cv)
	as = 0
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return as
i:
	x = l0 - 948
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x)+764)))
	cp = co | 2
	*(*uint8)(unsafe.Add(a, uint32(x)+764)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(x)+752))
	ar = 1
	bt = (cq + ar) & 3
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = bt
	bA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	H = x + bt<<5
	bu = 19
	*(*uint8)(unsafe.Add(a, uint32(H)+624)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bu)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(H)+648)) = bs
	*(*float64)(unsafe.Add(a, uint32(H)+640)) = bA
	*(*int64)(unsafe.Add(a, uint32(H)+628)) = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(cr+int32(uint32(cs-ct)>>(uint(ar)%32)))<<32
	as = ar
	goto m
n:
	m.StepsLeft = b - 1
	cn = Fn11143(m, l0, l2, l4, 948)
	a = m.M
	b = m.StepsLeft
	as = cn
	goto m
f:
	N = 0
	if f <= 100 {
		goto K
	}
	switch f - 101 {
	case 0:
		t = f
		h = N
		goto c
	default:
	case 9:
		goto L
	}
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b5 - 2
	D = f
	goto g
A:
	p = az
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = q
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32((K-48)&65535) <= 9 {
		goto O
	}
	if K != 95 {
		f = K
		goto f
	}
	if uint32(J) <= uint32(q) {
		goto P
	}
	aB = p + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if uint32((aC-48)&65535) < 10 {
		L = aB
		goto o
	}
	if aC != 95 {
		aD = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = q
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	if uint32(L) < uint32(J) {
		p = L
		goto N
	}
	goto B
O:
	L = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	aA = l0 - 184
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bD = bC | 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aD = bE
	goto p
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(b3) <= uint32(a9) {
		goto n
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	am = b4
	bm = 1
	bn = N
	goto E
q:
	aZ = e + 8
	bV = m.G0
	c = bV - 96
	m.G0 = c
	a0 = 1
	C = (k - l3) >> (uint(a0) % 32)
	if l3 == k {
		goto r
	}
	V = l3
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bW != 95 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 137438953472
	a2 = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	W = 0
	if 33 <= uint32(C) {
		goto S
	}
	a3 = 0
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3 + C
	if uint32(l3) < uint32(k) {
		goto U
	}
	a7 = W
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = at
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = at
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	m.StepsLeft = b - 1
	bw = Fn10893(m, c+56, b0, a7, c+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aZ))) = bw
	aa = 1
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == a2 {
		ac = aa
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	ac = aa
s:
	m.G0 = c + 96
	if ac != 0 {
		F = aX
		G = aY
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(b2)
	goto a
b:
	aW = l0 - 184
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	bT = bS | 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aX = -1
	k = bU
	aY = w
	goto q
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if t&-33 != 69 {
		aT = t
		aU = i
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(u) <= uint32(i) {
		goto X
	}
	S = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = S
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch aL - 43 {
	case 0, 2:
		goto Y
	default:
		aN = aL
		B = S
	}
Z:
	if 9 < uint32((aN-48)&65535) {
		goto aa
	}
	if uint32(u) <= uint32(B) {
		w = h
		goto b
	}
	v = B
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = v + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32((T-48)&65535) <= 9 {
		goto ac
	}
	if T != 95 {
		aT = T
		aU = j
		goto t
	}
	if uint32(u) <= uint32(j) {
		goto ad
	}
	aP = v + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aP
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if uint32((aQ-48)&65535) < 10 {
		U = aP
		goto u
	}
	if aQ != 95 {
		aR = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	if f == -1 {
		D = f
		goto g
	}
	if f != 46 {
		goto ae
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(z) <= uint32(O) {
		goto af
	}
	P = O + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P
	A = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if 9 < uint32((aF-48)&65535) {
		t = aF
		h = A
		goto c
	}
	if uint32(z) <= uint32(P) {
		w = A
		goto b
	}
	r = P
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32((Q-48)&65535) <= 9 {
		goto ah
	}
	if Q == 95 {
		goto ai
	}
	t = Q
	h = A
	goto c
ae:
	if f == 69 {
		t = f
		h = N
		goto c
	}
	goto M
af:
	w = 1
	goto b
aj:
	w = A
	goto b
w:
	if uint32(R) < uint32(z) {
		r = R
		goto ag
	}
	goto aj
ah:
	R = s
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aJ - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	if uint32(z) <= uint32(s) {
		goto ak
	}
	aH = r + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aH
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if uint32((aI-48)&65535) < 10 {
		R = aH
		goto w
	}
	if aI != 95 {
		aJ = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	aG = l0 - 184
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bI = bH | 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aJ = bJ
	goto x
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 245, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 2
	goto e
t:
	aV = aU - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	aX = aT
	k = aV
	aY = h
	goto q
X:
	aK = l0 - 184
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bL = bK | 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bL)
	goto e
al:
	aS = l0 - 184
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bR = bQ | 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bR)
	goto e
Y:
	if uint32(u) <= uint32(S) {
		goto al
	}
	aM = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aM
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	aN = bM
	B = aM
	goto Z
am:
	w = h
	goto b
u:
	if uint32(U) < uint32(u) {
		v = U
		goto ab
	}
	goto am
ac:
	U = j
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aR - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	aO = l0 - 184
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bO = bN | 1
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = bP
	goto v
an:
	m.StepsLeft = b - 1
	Fn10874(m, l, a5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	m.StepsLeft = b - 1
	bx = Fn10900(m, c+8, l3, C, c+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aZ))) = bx
	ac = a0
	goto s
R:
	a1 = V + 2
	if k != a1 {
		V = a1
		goto Q
	}
	goto r
S:
	m.StepsLeft = b - 1
	bX = Fn1773(m, c+8, C)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		aa = W
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = bY
	goto T
U:
	X = l3
	l = W
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if a4 != 95 {
		goto ap
	}
	Y = l
aq:
	a6 = X + 2
	if uint32(a6) < uint32(k) {
		X = a6
		l = Y
		goto ao
	}
	a7 = Y
	goto V
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a5) <= uint32(l) {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(bZ+l))) = uint8(a4)
	Y = l + 1
	goto aq
ar:
	bc = e + 8
	b6 = m.G0
	d = b6 - 96
	m.G0 = d
	bd = 1
	E = (g - l3) >> (uint(bd) % 32)
	if l3 == g {
		goto y
	}
	ae = l3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if b7 != 95 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 137438953472
	bf = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	af = 0
	if 33 <= uint32(E) {
		goto au
	}
	bg = 0
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg + E
	if uint32(l3) < uint32(g) {
		goto aw
	}
	bk = af
ax:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = av
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = av
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ai
	m.StepsLeft = b - 1
	by = Fn10893(m, d+56, cb, bk, d+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bc))) = by
	aj = 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl == bf {
		al = aj
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	al = aj
z:
	m.G0 = d + 96
	if al != 0 {
		F = D
		G = 0
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc)+73)) = uint8(cd)
	goto a
C:
	ad = l3
	I = ax
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ba == 95 {
		goto aA
	}
	y = base.F64_add(base.F64_mul(I, float64(10)), base.F64_convert_i32_s(ba-48))
aB:
	bb = ad + 2
	if uint32(bb) < uint32(g) {
		ad = bb
		I = y
		goto az
	}
	if base.F64_lt(y, float64(9.007199254740992e+15)) == 0 {
		goto ar
	}
	ay = y
	goto D
aA:
	y = I
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10874(m, n, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	m.StepsLeft = b - 1
	bz = Fn10900(m, d+8, l3, E, d+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bc))) = bz
	al = bd
	goto z
at:
	be = ae + 2
	if g != be {
		ae = be
		goto as
	}
	goto y
au:
	m.StepsLeft = b - 1
	b8 = Fn1773(m, d+8, E)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		aj = af
		goto ay
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = b9
	goto av
aw:
	ag = l3
	n = af
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bh != 95 {
		goto aE
	}
	ah = n
aF:
	bj = ag + 2
	if uint32(bj) < uint32(g) {
		ag = bj
		n = ah
		goto aD
	}
	bk = ah
	goto ax
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bi) <= uint32(n) {
		goto aC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(ca+n))) = uint8(bh)
	ah = n + 1
	goto aF
d:
	if bm == 0 {
		bs = bn
		goto i
	}
	goto n
F:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[24]))))
	if ce != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto k
H:
	cg = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(e))) = ao<<10 + br - 56613888
	goto k
I:
	m.StepsLeft = b - 1
	ci = Fn5146(m, o)
	a = m.M
	b = m.StepsLeft
	aq = ci
	goto l
J:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))))
	aq = cj
	goto l
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bw, bx, I, y, ay, by, bz, bA float64
	var bB, e, az, J, p, q, K, aA, bC, bD, bE, aB, aC, aD, L, aE int32
	var bF, bG, f, N, O, z, P, A, aF, r, s, Q, aG, bH, bI, bJ int32
	var aH, aI, aJ, R, t, h, i, u, aK, bK, bL, S, aL, aM, bM, aN int32
	var B, v, j, T, aO, bN, bO, bP, aP, aQ, aR, U, aS, bQ, bR, aT int32
	var aU, aV, w, aW, bS, bT, bU, aX, k, aY, aZ, bV, c, a0, C, V int32
	var bW, a1, a2, W, bX, bY, a3, X, l, a4, a5, bZ, Y, a6, a7, b0 int32
	var Z, aa, a8, ab, ac, b1, b2, a9, b3, b4, b5, D, g, ad, ba, bb int32
	var bc, b6, d, bd, E, ae, b7, be, bf, af, b8, b9, bg, ag, n, bh int32
	var bi, ca, ah, bj, bk, cb, ai, aj, bl, ak, al, cc, cd, F, G, am int32
	var bm, bn, ce, bo, an, bp, ao, bq, br, cf, cg, ch, o, ci, cj, ap int32
	var ck, cl, cm, aq, cn, bs, x, co, cp, cq, ar, bt, H, bu, cr, cs int32
	var ct, bv, cu, cv, as int32
	var at, au, av, aw int64
	ax = float64(0)
	bB = m.G0
	e = bB - 16
	m.G0 = e
	if 9 < uint32(l1-48) {
		f = l1
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(az) < uint32(J) {
		goto A
	}
B:
	aE = l0 - 172
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bG = bF | 1
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bG)
	D = -1
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(l3) < uint32(g) {
		goto C
	}
	ay = ax
D:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ay
	F = D
	G = 0
h:
	if F == -1 {
		bs = G
		goto i
	}
	am = F
	bm = 0
	bn = G
E:
	if uint32(am) <= 127 {
		goto F
	}
	bo = l0 + 92
	an = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(bp) <= uint32(an) {
		goto G
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao&64512 != 55296 {
		goto j
	}
	bq = an + 2
	if uint32(bp) <= uint32(bq) {
		goto j
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if br&64512 == 56320 {
		goto H
	}
j:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
k:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ch == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 65536 <= uint32(o) {
		goto I
	}
	if uint32(o) <= 127 {
		goto J
	}
	ap = 6
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(ap)%32)))+uint32(_consts[21]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o&63|ck<<(uint(ap)%32))+uint32(_consts[22]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl*ap)+uint32(_consts[23]))))
	aq = int32(uint32(cm&2) >> 1)
l:
	if aq&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
a:
	bv = l0 - 172
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	cv = cu | 4
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(cv)
	as = 0
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return as
i:
	x = l0 - 936
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x)+764)))
	cp = co | 2
	*(*uint8)(unsafe.Add(a, uint32(x)+764)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(x)+752))
	ar = 1
	bt = (cq + ar) & 3
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = bt
	bA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	H = x + bt<<5
	bu = 19
	*(*uint8)(unsafe.Add(a, uint32(H)+624)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bu)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(H)+648)) = bs
	*(*float64)(unsafe.Add(a, uint32(H)+640)) = bA
	*(*int64)(unsafe.Add(a, uint32(H)+628)) = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(cr+int32(uint32(cs-ct)>>(uint(ar)%32)))<<32
	as = ar
	goto m
n:
	m.StepsLeft = b - 1
	cn = Fn11143(m, l0, l2, l4, 936)
	a = m.M
	b = m.StepsLeft
	as = cn
	goto m
f:
	N = 0
	if f <= 100 {
		goto K
	}
	switch f - 101 {
	case 0:
		t = f
		h = N
		goto c
	default:
	case 9:
		goto L
	}
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b5 - 2
	D = f
	goto g
A:
	p = az
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = q
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32((K-48)&65535) <= 9 {
		goto O
	}
	if K != 95 {
		f = K
		goto f
	}
	if uint32(J) <= uint32(q) {
		goto P
	}
	aB = p + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if uint32((aC-48)&65535) < 10 {
		L = aB
		goto o
	}
	if aC != 95 {
		aD = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = q
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	if uint32(L) < uint32(J) {
		p = L
		goto N
	}
	goto B
O:
	L = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	aA = l0 - 172
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bD = bC | 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aD = bE
	goto p
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(b3) <= uint32(a9) {
		goto n
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	am = b4
	bm = 1
	bn = N
	goto E
q:
	aZ = e + 8
	bV = m.G0
	c = bV - 96
	m.G0 = c
	a0 = 1
	C = (k - l3) >> (uint(a0) % 32)
	if l3 == k {
		goto r
	}
	V = l3
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bW != 95 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 137438953472
	a2 = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	W = 0
	if 33 <= uint32(C) {
		goto S
	}
	a3 = 0
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3 + C
	if uint32(l3) < uint32(k) {
		goto U
	}
	a7 = W
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = at
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = at
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	m.StepsLeft = b - 1
	bw = Fn10893(m, c+56, b0, a7, c+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aZ))) = bw
	aa = 1
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == a2 {
		ac = aa
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	ac = aa
s:
	m.G0 = c + 96
	if ac != 0 {
		F = aX
		G = aY
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(b2)
	goto a
b:
	aW = l0 - 172
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	bT = bS | 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aX = -1
	k = bU
	aY = w
	goto q
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if t&-33 != 69 {
		aT = t
		aU = i
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(u) <= uint32(i) {
		goto X
	}
	S = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = S
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch aL - 43 {
	case 0, 2:
		goto Y
	default:
		aN = aL
		B = S
	}
Z:
	if 9 < uint32((aN-48)&65535) {
		goto aa
	}
	if uint32(u) <= uint32(B) {
		w = h
		goto b
	}
	v = B
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = v + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32((T-48)&65535) <= 9 {
		goto ac
	}
	if T != 95 {
		aT = T
		aU = j
		goto t
	}
	if uint32(u) <= uint32(j) {
		goto ad
	}
	aP = v + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aP
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if uint32((aQ-48)&65535) < 10 {
		U = aP
		goto u
	}
	if aQ != 95 {
		aR = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	if f == -1 {
		D = f
		goto g
	}
	if f != 46 {
		goto ae
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(z) <= uint32(O) {
		goto af
	}
	P = O + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = P
	A = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if 9 < uint32((aF-48)&65535) {
		t = aF
		h = A
		goto c
	}
	if uint32(z) <= uint32(P) {
		w = A
		goto b
	}
	r = P
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32((Q-48)&65535) <= 9 {
		goto ah
	}
	if Q == 95 {
		goto ai
	}
	t = Q
	h = A
	goto c
ae:
	if f == 69 {
		t = f
		h = N
		goto c
	}
	goto M
af:
	w = 1
	goto b
aj:
	w = A
	goto b
w:
	if uint32(R) < uint32(z) {
		r = R
		goto ag
	}
	goto aj
ah:
	R = s
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aJ - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	if uint32(z) <= uint32(s) {
		goto ak
	}
	aH = r + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aH
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if uint32((aI-48)&65535) < 10 {
		R = aH
		goto w
	}
	if aI != 95 {
		aJ = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	aG = l0 - 172
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bI = bH | 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aJ = bJ
	goto x
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 245, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 2
	goto e
t:
	aV = aU - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	aX = aT
	k = aV
	aY = h
	goto q
X:
	aK = l0 - 172
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bL = bK | 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bL)
	goto e
al:
	aS = l0 - 172
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bR = bQ | 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bR)
	goto e
Y:
	if uint32(u) <= uint32(S) {
		goto al
	}
	aM = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aM
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	aN = bM
	B = aM
	goto Z
am:
	w = h
	goto b
u:
	if uint32(U) < uint32(u) {
		v = U
		goto ab
	}
	goto am
ac:
	U = j
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aR - 2
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	aO = l0 - 172
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bO = bN | 1
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = bP
	goto v
an:
	m.StepsLeft = b - 1
	Fn10874(m, l, a5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	m.StepsLeft = b - 1
	bx = Fn10900(m, c+8, l3, C, c+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aZ))) = bx
	ac = a0
	goto s
R:
	a1 = V + 2
	if k != a1 {
		V = a1
		goto Q
	}
	goto r
S:
	m.StepsLeft = b - 1
	bX = Fn1773(m, c+8, C)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		aa = W
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = bY
	goto T
U:
	X = l3
	l = W
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if a4 != 95 {
		goto ap
	}
	Y = l
aq:
	a6 = X + 2
	if uint32(a6) < uint32(k) {
		X = a6
		l = Y
		goto ao
	}
	a7 = Y
	goto V
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a5) <= uint32(l) {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(bZ+l))) = uint8(a4)
	Y = l + 1
	goto aq
ar:
	bc = e + 8
	b6 = m.G0
	d = b6 - 96
	m.G0 = d
	bd = 1
	E = (g - l3) >> (uint(bd) % 32)
	if l3 == g {
		goto y
	}
	ae = l3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if b7 != 95 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 137438953472
	bf = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	af = 0
	if 33 <= uint32(E) {
		goto au
	}
	bg = 0
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg + E
	if uint32(l3) < uint32(g) {
		goto aw
	}
	bk = af
ax:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = av
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = av
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ai
	m.StepsLeft = b - 1
	by = Fn10893(m, d+56, cb, bk, d+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bc))) = by
	aj = 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl == bf {
		al = aj
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	al = aj
z:
	m.G0 = d + 96
	if al != 0 {
		F = D
		G = 0
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc)+73)) = uint8(cd)
	goto a
C:
	ad = l3
	I = ax
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ba == 95 {
		goto aA
	}
	y = base.F64_add(base.F64_mul(I, float64(10)), base.F64_convert_i32_s(ba-48))
aB:
	bb = ad + 2
	if uint32(bb) < uint32(g) {
		ad = bb
		I = y
		goto az
	}
	if base.F64_lt(y, float64(9.007199254740992e+15)) == 0 {
		goto ar
	}
	ay = y
	goto D
aA:
	y = I
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10874(m, n, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	m.StepsLeft = b - 1
	bz = Fn10900(m, d+8, l3, E, d+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bc))) = bz
	al = bd
	goto z
at:
	be = ae + 2
	if g != be {
		ae = be
		goto as
	}
	goto y
au:
	m.StepsLeft = b - 1
	b8 = Fn1773(m, d+8, E)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		aj = af
		goto ay
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = b9
	goto av
aw:
	ag = l3
	n = af
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bh != 95 {
		goto aE
	}
	ah = n
aF:
	bj = ag + 2
	if uint32(bj) < uint32(g) {
		ag = bj
		n = ah
		goto aD
	}
	bk = ah
	goto ax
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bi) <= uint32(n) {
		goto aC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(ca+n))) = uint8(bh)
	ah = n + 1
	goto aF
d:
	if bm == 0 {
		bs = bn
		goto i
	}
	goto n
F:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[24]))))
	if ce != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto k
H:
	cg = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(e))) = ao<<10 + br - 56613888
	goto k
I:
	m.StepsLeft = b - 1
	ci = Fn5146(m, o)
	a = m.M
	b = m.StepsLeft
	aq = ci
	goto l
J:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))))
	aq = cj
	goto l
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cn, l, f, F, at, G, au, av, i, n, aw, H, ax, ay, co, az int32
	var aA, t, I, j, u, aB, cp, aC, cq, cr, aD, aE, aF, d, e, J int32
	var cs, ct, aG, c, cu, s, aH, aI, v, aJ, w, aK, K, aL, aM, L int32
	var cv, aN, aO, aP, aQ, aR, x, N, O, aS, cw, aT, aU, aV, aW, P int32
	var Q, aX, cx, aY, cy, g, cz, aZ, a0, a1, R, a2, a3, y, S, a4 int32
	var T, U, a5, a6, a7, V, a8, a9, W, ba, X, Y, Z, cA, bb, bc int32
	var z, cB, bd, be, cC, cD, bf, bg, bh, cE, bi, bj, cF, aa, bk, bl int32
	var cG, ab, cH, A, ac, bm, bn, k, bo, cI, B, bp, bq, cJ, br, cK int32
	var bs, cL, bt, C, bu, cM, bv, bw, bx, by, bz, bA, o, p, bB, bC int32
	var ad, ae, bD, af, bE, bF, bG, ag, bH, bI, ah, bJ, bK, ai, aj, bL int32
	var bM, bN, bO, q, r, cN, cO, cP, ak, al, bP, bQ, bR, am, cQ, cR int32
	var bS, cS, an, cT, cU, bT, bU, cV, bV, bW, bX, bY, bZ, cW, b0, b1 int32
	var b2, ao, b3, cX, b4, b5, cY, b6, D, ap, b7, b8, b9, ca, cb, cc int32
	var cZ, cd, c0, c1, ce, cf, cg, ch, c2, ci, aq, c3, cj, c4, E, c5 int32
	var c6, h, ar, c7 int32
	var c8, c9, ck, cl, cm, da, db, dc, dd, de, df, dg, dh, di, as, dj int64
	_, _, _, _ = cV, cW, cY, c3
	cn = m.G0
	l = cn - 16
	m.G0 = l
	if l0 == 0 {
		goto g
	}
	F = l0
	G = l1
	f = F
	at = G
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+32))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == H&65535 {
		goto i
	}
	az = H
	aA = aw
j:
	if 44 < uint32(i) {
		goto k
	}
	t = az
	I = aA
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(au+i<<2+392)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if uint32(u) < uint32(aB) {
		goto m
	}
	if u == 0 {
		goto n
	}
	aC = j + aB
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cq)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(cr)
o:
	aD = j + u
	if aD != 0 {
		d = aD
		goto p
	}
n:
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn3394(m, au+208, i, aE)
	a = m.M
	b = m.StepsLeft
	if aF == aE {
		goto q
	}
	d = aF
p:
	e = I&65535 + f
	if n != 0 {
		goto r
	}
s:
	J = d & -1048576
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if cs == 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aG = ct & -4
u:
	if d == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(aG)))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	if cu == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	aH = -2
	aI = e * -480352335
	if uint32(aI) <= 1 {
		goto v
	}
	v = aI & aH
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	w = int32(uint32(v) >> (uint(aJ) % 32))
	aK = s + w<<2
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	if K == 0 {
		goto a
	}
	aL = 32 - aJ
	if s != 0 {
		goto x
	}
	aM = 0
y:
	L = s + aM<<2
	if v == K&-2 {
		goto z
	}
A:
	aN = -1
	aO = int32(int64(aN<<(uint(aL)%32)) ^ int64(aN))
	aP = aO & (w + 1)
	aQ = s + aP<<2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto a
	}
	x = aP
	N = 2
	O = aR
	aS = aQ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == O&-2 {
		goto C
	}
D:
	aT = (x + N) & aO
	aU = s + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		x = aT
		N = N + 1
		O = aV
		aS = aU
		goto B
	}
a:
	if 27 < uint32(i) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if cQ&16 == 0 {
		an = am
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(cR-16)))
	if bS&1 == 0 {
		an = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + int32(uint32(bS)>>18)&16376 + 32
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	an = cS
d:
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bT = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if bT == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	b = m.StepsLeft
b:
	bV = J - -64
	bW = 6
	bX = 16380
	bY = 256
	bZ = bV + int32(uint32(d)>>(uint(bW)%32))&bX - bY
	cW = 0
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)))))
	b1 = 1
	b2 = 3
	ao = int32(uint32(d) >> (uint(b2) % 32))
	b3 = e&-1048576 | 64
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b3+int32(uint32(e)>>(uint(bW)%32))&bX-bY)))))
	b4 = int32(uint32(e) >> (uint(b2) % 32))
	if int32(uint32(cX)>>(uint(b4)%32))&b1 != 0 {
		goto E
	}
	b5 = b0 & base.I32_rotl(int32(-2), ao)
F:
	cY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bZ))), uint32(b5))
	b6 = 131071
	D = 1
	ap = ao&b6 + D
	b7 = 3
	b8 = 32764
	b9 = 256
	ca = bV + int32(uint32(ap)>>(uint(b7)%32))&b8 - b9
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)))))
	cc = b4&b6 + D
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b3+int32(uint32(cc)>>(uint(b7)%32))&b8-b9)))))
	if int32(uint32(cZ)>>(uint(cc)%32))&D != 0 {
		goto G
	}
	cd = cb & base.I32_rotl(int32(-2), ap)
H:
	c0 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ca))), uint32(cd))
	c1 = d | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(c1))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dj - 1
	ce = n + I
	cf = 65535
	cg = ce & cf
	if base.B2i32(4095 < uint32(cg))|base.B2i32(cg != t&cf) == c0 {
		goto I
	}
	ci = t
	aq = ce
J:
	if aq&65535 != 4096 {
		t = ci
		I = aq
		goto l
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	c3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l3)+2144)), base.Ui32(int32(1))))
	if av != 0 {
		F = av
		G = f
		f = F
		at = G
		goto h
	}
	cj = f
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return cj
q:
	c6 = m.G0
	h = c6 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8572203
	ar = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, ar, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	c7 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, c7, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = ar
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c4 = m.G0
	E = c4 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	m.StepsLeft = b - 1
	c5 = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = c5
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cj = l1
	goto L
i:
	ax = int32(uint32(H) >> 16)
	ay = ax + n
	if ay&65535 == 4096 {
		goto K
	}
	co = *(*int32)(unsafe.Add(a, uint32(ax+f)))
	az = co
	aA = ay
	goto j
m:
	cp = u + n
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cp)
	goto o
r:
	base.MemoryCopy(m, d, e, n)
	goto s
t:
	aG = J + 32
	goto u
v:
	v = aH
	goto w
x:
	aM = int32(1) << (uint(aL) % 32)
	goto y
e:
	if uint32(P) < 2 {
		goto a
	}
	aX = L + aW<<4
	cx = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cx
	c8 = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	*(*int64)(unsafe.Add(a, uint32(l))) = c8
	if P&1 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
N:
	g = c + 1712
	cz = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1724)) = cz - aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	a1 = 32 - a0
	R = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	a2 = -2
	a3 = d * -480352335
	if uint32(a3) <= uint32(aZ) {
		goto O
	}
	y = a3 & a2
P:
	S = int32(uint32(y) >> (uint(a0) % 32))
	a4 = 2
	T = R + S<<(uint(a4)%32)
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) < uint32(a4) {
		goto Q
	}
	a6 = -1
	a7 = S
	V = 1
	a8 = T
	a9 = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 | W
	ba = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	X = (a7 + V) & int32(int64(a6<<(uint(a1)%32))^int64(a6))
	Y = ba + X<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(W) < uint32(Z) {
		a7 = X
		V = V + W
		a8 = Y
		a9 = Z
		goto R
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bb = Y
	bc = Z
	z = ba + int32(1)<<(uint(32-cA)%32)<<2 + X<<4
S:
	if bc == 1 {
		goto T
	}
	be = y
U:
	*(*int32)(unsafe.Add(a, uint32(bb))) = be
	c9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	cC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+1724))
	bf = 1
	bg = cD + bf
	*(*int32)(unsafe.Add(a, uint32(c)+1724)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1712)))
	bi = 32 - cE
	bj = bf << (uint(bi) % 32)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+1720))
	if cF != 0 {
		goto V
	}
	aa = 0
W:
	if uint32(bg+bh) < uint32(int32(uint32(aa*3)>>2)) {
		goto a
	}
	bk = 2
	if uint32(bh) < uint32(int32(uint32(aa)>>(uint(bk)%32))) {
		goto X
	}
	bl = bj
Y:
	m.StepsLeft = b - 1
	cG = Fn2954(m, g, bl)
	a = m.M
	b = m.StepsLeft
	if cG != 2 {
		goto a
	}
	ab = 0
	cH = m.G0
	A = cH - 16
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ck + 256
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac == ab {
		goto c
	}
	bm = 32 - base.I32_wrap_i64(ck)&255
	bn = int32(1) << (uint(bm) % 32)
	if 2 <= uint32(bm) {
		goto Z
	}
	C = ac
	bu = bn
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cM & -2
	bv = bu - 1
	if bv != 0 {
		C = C + 4
		bu = bv
		goto aa
	}
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bw == 0 {
		goto c
	}
	cl = *(*int64)(unsafe.Add(a, uint32(g)))
	bx = base.I32_wrap_i64(cl) & 255
	by = 32 - bx
	bz = by
	bA = bx
	o = bw
	p = ab
	bB = int32(1) << (uint(by) % 32)
	cm = cl
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 2
	ad = o + p<<(uint(bC)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	bD = 0
	if base.B2i32(uint32(bC) <= uint32(ae))&base.B2i32(ae&1 == bD) == bD {
		goto ad
	}
	af = int32(uint32(ae) >> (uint(bA) % 32))
	bE = o + af<<2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF&1 != 0 {
		goto ae
	}
	ai = af
	aj = bE
	bL = bF
af:
	if ai == p {
		goto f
	}
	bM = 2
	bN = o + bB<<(uint(bM)%32)
	bO = 4
	q = bN + p<<(uint(bO)%32)
	r = bN + ai<<(uint(bO)%32)
	if uint32(bM) <= uint32(bL) {
		goto ag
	}
	dg = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dh
f:
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	cO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	*(*int32)(unsafe.Add(a, uint32(aj))) = cN | 1
	di = *(*int64)(unsafe.Add(a, uint32(g)))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = cP
	al = p
	as = di
ah:
	if ak == 0 {
		goto c
	}
	bP = base.I32_wrap_i64(as) & 255
	bQ = 32 - bP
	bR = int32(1) << (uint(bQ) % 32)
	if uint32(al) < uint32(bR) {
		bz = bQ
		bA = bP
		o = ak
		p = al
		bB = bR
		cm = as
		goto ac
	}
c:
	goto a
z:
	cv = *(*int32)(unsafe.Add(a, uint32(L+w<<4)))
	if cv == e {
		aW = w
		P = K
		Q = aK
		goto e
	}
	goto A
C:
	cw = *(*int32)(unsafe.Add(a, uint32(L+x<<4)))
	if cw == e {
		aW = x
		P = O
		Q = aS
		goto e
	}
	goto D
M:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	cy = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = cy + aY
	goto N
O:
	y = a2
	goto P
Q:
	if R != 0 {
		goto ai
	}
	a5 = 0
aj:
	bb = T
	bc = U
	z = R + a5<<2 + S<<4
	goto S
ai:
	a5 = int32(1) << (uint(a1) % 32)
	goto aj
T:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+1728))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = cB - bd
	be = y | bd
	goto U
V:
	aa = bj
	goto W
X:
	bl = bk << (uint(bi) % 32)
	goto Y
Z:
	k = ac
	bo = bn & -4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	B = -2
	*(*int32)(unsafe.Add(a, uint32(k))) = cI & B
	bp = 4
	bq = k + bp
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ & B
	br = k + 8
	cK = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cK & B
	bs = k + 12
	cL = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cL & B
	bt = bo - bp
	if bt != 0 {
		k = k + 16
		bo = bt
		goto ak
	}
	goto ab
ad:
	ak = o
	al = p + 1
	as = cm
	goto ah
ae:
	bG = -1
	ag = 1
	bH = af
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	ah = (ag + bH) & int32(int64(bG<<(uint(bz)%32))^int64(bG))
	bJ = o + ah<<2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK&bI != 0 {
		ag = ag + bI
		bH = ah
		goto al
	}
	ai = ah
	aj = bJ
	bL = bK
	goto af
ag:
	da = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(A))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(r))) = df
	goto f
E:
	b5 = int32(int64(b0) | int64(b1<<(uint(ao)%32)))
	goto F
G:
	cd = int32(int64(cb) | int64(D<<(uint(ap)%32)))
	goto H
I:
	ch = int32(uint32(t) >> 16)
	c2 = *(*int32)(unsafe.Add(a, uint32(ch+f)))
	ci = c2
	aq = n + ch
	goto J
}
func Fn3780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cd, d, c, O, ce, cf, ao, cg, ch, ci, ap, j, cj, ck, p, cl int32
	var aq, cm, ar, as, at, cn, au, av, aw, ax, ay, co, cp, cq, cr, cs int32
	var q, az, ct, cu, aA, cv, r, aB, cw, aC, cx, aD, aE, cy, s, cz int32
	var P, cA, cB, l, cC, h, aF, cD, cE, cF, cG, cH, aG, t, cI, Q int32
	var cJ, y, cK, cL, aH, i, aI, cM, f, cN, aJ, aK, cO, cP, cQ, cR int32
	var cS, z, cT, aL, cU, cV, aM, R, aN, S, aO, aP, cW, aQ, aR, T int32
	var A, n, aS, cX, aT, aU, aV, cY, cZ, aW, u, aX, c0, c1, aY, aZ int32
	var a0, c2, c3, a1, a2, a3, a4, c4, U, a5, a6, a7, c5, g, c6, a8 int32
	var a9, c7, c8, c9, da, db, B, dc, ba, dd, de, bb, V, bc, W, bd int32
	var be, df, bf, bg, X, C, o, bh, dg, bi, bj, bk, dh, di, bl, v int32
	var bm, dj, dk, bn, bo, bp, dl, dm, bq, br, bs, bt, dn, Y, bu, bv int32
	var Z, bw, do, dp, k, dq, w, dr, bx, ds, by, bz, bA, dt, bB, bC int32
	var bD, bE, du, bF, dv, dw, dx, e, bG, aa, ab, dy, ac, dz, bH, dA int32
	var dB, dC, dD, dE, x, dF, ad, dG, D, dH, dI, dJ, bI, bJ, bK int32
	var dK, dL, bL, ae, E, dM, af, bM, F, bN, bO, ag, dN, dO, dP, dQ int64
	var dR, dS, ah, bP, G, dT, H, bQ, bR, bS, dU, dV, dW, dX, bT, ai int64
	var dY, bU, bV, dZ, I, bW, bX, bY, d0, d1, d2, d3, bZ, aj, d4, b0 int64
	var b1, d5, d6, b2, ak, J, d7, al, b3, K, b4, b5, am, d8, d9, b6 int64
	var ea, b7, eb, ec, b8, L, b9, ca, cb, ed, ee, ef, eg, an, cc, N int64
	_, _, _, _, _, _, _ = cl, cD, cH, dr, dz, dA, dE
	cd = m.G0
	d = cd - 16
	m.G0 = d
	c = l0 + 144
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if O == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+O-1))))
	if cf != 0 {
		goto d
	}
	ao = O
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	ap = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(ci+ao-ap))))
	*(*uint8)(unsafe.Add(a, uint32(cg+ch))) = uint8(j)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = cj + ap
	ck = m.G0
	p = ck - 16
	m.G0 = p
	m.StepsLeft = b - 1
	cl = Fn914(m, 25349928, p)
	a = m.M
	b = m.StepsLeft
	if uint32(j) < 127 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cs = m.G0
	q = cs - 16
	m.G0 = q
	switch int32(-14) {
	case 0:
		goto v
	case 1:
		l = 128
		goto e
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if az != 0 {
		goto w
	}
	aA = 127
x:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	r = cv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(r) {
		goto z
	}
	aB = r << 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[29]))))
	if cw == aA {
		l = r
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[30]))))
	if aC != 127 {
		r = aC
		goto y
	}
	m.StepsLeft = b - 1
	cx = Fn3719(m, 52)
	a = m.M
	b = m.StepsLeft
	aD = 66
	aE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aE == 0 {
		P = aD
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(cy+aE-1))))
	if base.B2i32(s == 0)|base.B2i32(s == 127) != 0 {
		P = aD
		goto j
	}
	if 127 <= uint32(s) {
		goto A
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[31]))))
	P = cz
j:
	m.StepsLeft = b - 1
	cA = Fn3719(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	m.StepsLeft = b - 1
	cB = Fn10873(m, 8451942, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = cB
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	cq = 128
	*(*uint8)(unsafe.Add(a, uint32(co+cp))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = cr + 1
	goto d
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ay != 0 {
		ao = ay
		goto t
	}
	goto B
D:
	ax = 0
	m.StepsLeft = b - 1
	Fn10874(m, ax, ax)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aw = 0
	m.StepsLeft = b - 1
	Fn10874(m, aw, aw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dK = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	dL = *(*int64)(unsafe.Add(a, uint32(p)))
	bL = dK + dL*1000000000
	aq = c - -64 + j<<3
	ae = *(*int64)(unsafe.Add(a, uint32(aq)))
	if uint64(bL) < uint64(ae) {
		goto F
	}
	E = bL
G:
	if j != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = E
	as = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if as == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = as - 1
	dM = *(*int64)(unsafe.Add(a, uint32(c)+64))
	af = dM
I:
	bM = 9223372036854775807
	F = E - af
	if uint64(bM) <= uint64(F) {
		goto J
	}
	bN = F
K:
	if 0 < F {
		goto L
	}
	bO = F
M:
	if uint64(af) < uint64(E) {
		goto N
	}
	ag = bO
O:
	at = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if at != 0 {
		goto P
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	av = c + j<<3
	dO = *(*int64)(unsafe.Add(a, uint32(av)+1104))
	*(*int64)(unsafe.Add(a, uint32(av)+1104)) = dO + ag
	m.G0 = p + 16
	goto C
F:
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(cm)
	E = ae
	goto G
H:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ar == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ar - 1
	af = ae
	goto I
J:
	bN = bM
	goto K
L:
	bO = int64(-9223372036854775807 - 1)
	goto M
N:
	ag = bN
	goto O
P:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	au = cn + at*2176 + j<<3 - 2072
	dN = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(au))) = dN + ag
	goto Q
R:
	cC = m.G0
	h = cC - 16
	m.G0 = h
	aF = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aF == 0 {
		goto S
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+aF-1))))
	m.StepsLeft = b - 1
	cH = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	dR = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	dS = *(*int64)(unsafe.Add(a, uint32(h)))
	ah = dR + dS*1000000000
	aG = 127
	t = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cG == aG {
		goto T
	}
	if t == 0 {
		aH = aG
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(cI+t-1))))
	if 127 <= uint32(Q) {
		aH = Q
		goto k
	}
	bP = *(*int64)(unsafe.Add(a, uint32(c - -64 + Q<<3)))
	if uint64(bP) <= uint64(ah) {
		goto U
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(cJ)
	y = t
	G = bP
f:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(cK+y))) = uint8(l)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cL + 1
	if 127 <= uint32(l) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c+l<<3)+64)) = G
	m.G0 = h + 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+3560))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+932))
	if aI != 0 {
		goto W
	}
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+936))
	if a7 == 0 {
		Z = 1
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+884))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	g = a7
	I = dZ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < I {
		aj = I
		goto m
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+43)))
	if c6&1 != 0 {
		aj = I
		goto m
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if a8 == 1 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto n
	}
	c7 = 0
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if c8 == c7 {
		goto n
	}
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+40)) = uint8(c9)
n:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	if da != 0 {
		goto g
	}
	if a8 == 0 {
		goto Z
	}
aa:
	bZ = 1000
	*(*int64)(unsafe.Add(a, uint32(l2))) = bZ
	aj = bZ
m:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[25]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[26]))))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc != W&65535 {
		bf = bc
		bg = W
		goto ab
	}
	bd = int32(uint32(W) >> 16)
	be = V + bd
	if be&65535 == 4096 {
		b0 = aj
		goto ac
	}
	df = *(*int32)(unsafe.Add(a, uint32(bd+g)))
	bf = be
	bg = df
ab:
	X = bf
	C = bg
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = g + X&65535
	bh = o&-1048576 | 64
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh+int32(uint32(o)>>6)&16380-256)))))
	bi = int32(uint32(o) >> 3)
	if int32(uint32(dg)>>(uint(bi)%32))&1 != 0 {
		goto a
	}
	bj = 1
	bk = bi&131071 + bj
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh+int32(uint32(bk)>>3)&32764-256)))))
	if int32(uint32(dh)>>(uint(bk)%32))&bj != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if di&8 != 0 {
		goto ae
	}
	bl = 76
af:
	v = *(*int32)(unsafe.Add(a, uint32(o+bl)+4))
	if v == 0 {
		goto a
	}
	bm = v&-1048576 | 64
	dj = 0
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm+int32(uint32(v)>>6)&16380-256)))))
	bn = int32(uint32(v) >> 3)
	if int32(uint32(dk)>>(uint(bn)%32))&1 == dj {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn5457(m, v&-8, l1, o)
	a = m.M
	b = m.StepsLeft
a:
	bq = X + V
	br = 65535
	bs = bq & br
	if base.B2i32(4095 < uint32(bs))|base.B2i32(bs != C&br) == 0 {
		goto ai
	}
	Y = bq
	bu = C
aj:
	if Y&65535 != 4096 {
		X = Y
		C = bu
		goto ad
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b0 = d4
ac:
	b1 = b0 - 46
	*(*int64)(unsafe.Add(a, uint32(l2))) = b1
	if g != c5 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(i)+936)) = 0
	Z = 1
l:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bw != 0 {
		goto am
	}
	k = 127
an:
	dq = m.G0
	w = dq - 16
	m.G0 = w
	m.StepsLeft = b - 1
	dr = Fn914(m, 25349928, w)
	a = m.M
	b = m.StepsLeft
	if uint32(k) < 127 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn10874(m, k, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn10874(m, r, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = q + 16
	goto R
v:
	l = 127
	goto e
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+az-1))))
	aA = cu
	goto x
A:
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn10874(m, aH, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	cD = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	dP = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	dQ = *(*int64)(unsafe.Add(a, uint32(h)))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	y = cE
	G = dP + dQ*1000000000
	goto f
T:
	y = t
	G = ah
	goto f
U:
	y = t
	G = ah
	goto f
o:
	Z = 0
	goto l
W:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+880))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = aI
	H = dT
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < H {
		ai = H
		goto p
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+43)))
	if cN&1 != 0 {
		ai = H
		goto p
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if aJ == 1 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto q
	}
	cO = 0
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if cP == cO {
		goto q
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+40)) = uint8(cQ)
q:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	if cR != 0 {
		goto h
	}
	if aJ == 0 {
		goto aq
	}
ar:
	bT = 1000
	*(*int64)(unsafe.Add(a, uint32(l2))) = bT
	ai = bT
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[25]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[26]))))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN != S&65535 {
		aQ = aN
		aR = S
		goto as
	}
	aO = int32(uint32(S) >> 16)
	aP = R + aO
	if aP&65535 == 4096 {
		bU = ai
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aO+f)))
	aQ = aP
	aR = cW
as:
	T = aQ
	A = aR
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = f + T&65535
	aS = n&-1048576 | 64
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(n)>>6)&16380-256)))))
	aT = int32(uint32(n) >> 3)
	if int32(uint32(cX)>>(uint(aT)%32))&1 != 0 {
		goto b
	}
	aU = 1
	aV = aT&131071 + aU
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS+int32(uint32(aV)>>3)&32764-256)))))
	if int32(uint32(cY)>>(uint(aV)%32))&aU != 0 {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cZ&8 != 0 {
		goto av
	}
	aW = 76
aw:
	u = *(*int32)(unsafe.Add(a, uint32(n+aW)+4))
	if u == 0 {
		goto b
	}
	aX = u&-1048576 | 64
	c0 = 0
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(u)>>6)&16380-256)))))
	aY = int32(uint32(u) >> 3)
	if int32(uint32(c1)>>(uint(aY)%32))&1 == c0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn5457(m, u&-8, l1, n)
	a = m.M
	b = m.StepsLeft
b:
	a1 = T + R
	a2 = 65535
	a3 = a1 & a2
	if base.B2i32(4095 < uint32(a3))|base.B2i32(a3 != A&a2) == 0 {
		goto az
	}
	U = a1
	a5 = A
aA:
	if U&65535 != 4096 {
		T = U
		A = a5
		goto au
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bU = dY
at:
	bV = bU - 63
	*(*int64)(unsafe.Add(a, uint32(l2))) = bV
	if f != cM {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+932)) = 0
	goto X
h:
	*(*int32)(unsafe.Add(a, uint32(i)+932)) = f
	goto o
aD:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cS = m.G0
	z = cS - 16
	m.G0 = z
	cT = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	aL = Fn918(m, cT, 1, z+8)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	bR = 1000000000
	bS = base.I64_div_u_s(bQ, bR)
	*(*int64)(unsafe.Add(a, uint32(d))) = bS
	dU = bQ - bS*bR
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(dU)
aF:
	m.G0 = z + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if cV != 0 {
		goto aD
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dW = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	dX = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(dV) <= uint64(dW+dX*1000000000) {
		goto h
	}
	goto ar
aE:
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(cU+40))) = aL
	goto aF
av:
	aW = 52
	goto aw
ax:
	aZ = 1
	a0 = aY&131071 + aZ
	c2 = 0
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(a0)>>3)&32764-256)))))
	if int32(uint32(c3)>>(uint(a0)%32))&aZ == c2 {
		goto b
	}
	goto ay
az:
	a4 = int32(uint32(A) >> 16)
	c4 = *(*int32)(unsafe.Add(a, uint32(a4+f)))
	U = R + a4
	a5 = c4
	goto aA
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != 0 {
		f = a6
		H = bV
		goto ap
	}
	goto aC
aG:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+936)) = g
	goto o
Z:
	db = m.G0
	B = db - 16
	m.G0 = B
	dc = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	ba = Fn918(m, dc, 1, B+8)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bW = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bX = 1000000000
	bY = base.I64_div_u_s(bW, bX)
	*(*int64)(unsafe.Add(a, uint32(d))) = bY
	d0 = bW - bY*bX
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(d0)
aI:
	m.G0 = B + 16
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if de != 0 {
		goto aG
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	d2 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	d3 = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(d1) <= uint64(d2+d3*1000000000) {
		goto g
	}
	goto aa
aH:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd+40))) = ba
	goto aI
ae:
	bl = 52
	goto af
ag:
	bo = 1
	bp = bn&131071 + bo
	dl = 0
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm+int32(uint32(bp)>>3)&32764-256)))))
	if int32(uint32(dm)>>(uint(bp)%32))&bo == dl {
		goto a
	}
	goto ah
ai:
	bt = int32(uint32(C) >> 16)
	dn = *(*int32)(unsafe.Add(a, uint32(bt+g)))
	Y = V + bt
	bu = dn
	goto aj
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bv != 0 {
		g = bv
		I = b1
		goto Y
	}
	goto al
am:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+bw-1))))
	k = dp
	goto an
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if du != 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if bF == 0 {
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+bF-1))))
	if dw != 128 {
		goto c
	}
	dx = m.G0
	e = dx - 16
	m.G0 = e
	bG = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if bG != 0 {
		goto aK
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bE = 0
	m.StepsLeft = b - 1
	Fn10874(m, bE, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bD = 0
	m.StepsLeft = b - 1
	Fn10874(m, bD, bD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d5 = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	d6 = *(*int64)(unsafe.Add(a, uint32(w)))
	b2 = d5 + d6*1000000000
	bx = c - -64 + k<<3
	ak = *(*int64)(unsafe.Add(a, uint32(bx)))
	if uint64(b2) < uint64(ak) {
		goto aN
	}
	J = b2
aO:
	if k != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = J
	bz = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bz == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bz - 1
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	al = d7
aQ:
	b3 = 9223372036854775807
	K = J - al
	if uint64(b3) <= uint64(K) {
		goto aR
	}
	b4 = K
aS:
	if 0 < K {
		goto aT
	}
	b5 = K
aU:
	if uint64(al) < uint64(J) {
		goto aV
	}
	am = b5
aW:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bA != 0 {
		goto aX
	}
aY:
	*(*int64)(unsafe.Add(a, uint32(bx))) = 0
	bC = c + k<<3
	d9 = *(*int64)(unsafe.Add(a, uint32(bC)+1104))
	*(*int64)(unsafe.Add(a, uint32(bC)+1104)) = d9 + am
	m.G0 = w + 16
	goto aJ
aN:
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ds)
	J = ak
	goto aO
aP:
	by = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if by == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = by - 1
	al = ak
	goto aQ
aR:
	b4 = b3
	goto aS
aT:
	b5 = int64(-9223372036854775807 - 1)
	goto aU
aV:
	am = b4
	goto aW
aX:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = dt + bA*2176 + k<<3 - 2072
	d8 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = d8 + am
	goto aY
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return Z
r:
	m.StepsLeft = b - 1
	Fn10874(m, bK, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aa = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aa
	if aa == 0 {
		goto s
	}
	ab = aa
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(dy+ab-1))))
	if uint32((ac-127)&255) < 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = ab - 1
	if ac != 0 {
		goto a0
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	dz = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ea = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	b7 = 9223372036854775807
	eb = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ec = *(*int64)(unsafe.Add(a, uint32(e)))
	b8 = eb + ec*1000000000
	L = b8 - b6
	if uint64(b7) <= uint64(L) {
		goto a1
	}
	b9 = L
a2:
	if 0 < L {
		goto a3
	}
	ca = L
a4:
	if uint64(b6) < uint64(b8) {
		goto a5
	}
	cb = ca
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = ea + cb
	bH = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bH == 0 {
		goto a7
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+bH-1))))
	m.StepsLeft = b - 1
	dE = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ef = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	eg = *(*int64)(unsafe.Add(a, uint32(e)))
	an = ef + eg*1000000000
	x = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dD == 127 {
		goto a8
	}
	if x == 0 {
		goto a9
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(dF+x-1))))
	if 127 <= uint32(ad) {
		bK = ad
		goto r
	}
	cc = *(*int64)(unsafe.Add(a, uint32(c - -64 + ad<<3)))
	if uint64(cc) <= uint64(an) {
		goto ba
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dG)
	D = x
	N = cc
i:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(dH+D))) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = N
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dJ + 1
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if bI != 0 {
		ab = bI
		goto aZ
	}
s:
	m.G0 = e + 16
	goto c
a0:
	m.StepsLeft = b - 1
	Fn3730(m, c, ac)
	a = m.M
	b = m.StepsLeft
	goto bb
a1:
	b9 = b7
	goto a2
a3:
	ca = int64(-9223372036854775807 - 1)
	goto a4
a5:
	cb = b9
	goto a6
a7:
	m.StepsLeft = b - 1
	dA = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	ed = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ee = *(*int64)(unsafe.Add(a, uint32(e)))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	D = dB
	N = ed + ee*1000000000
	goto i
a8:
	D = x
	N = an
	goto i
a9:
	bK = 127
	goto r
ba:
	D = x
	N = an
	goto i
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	var bv uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bw, c, bx, by, an, bz, bA, bB, h, bC, x, q, I, bD, r int32
	var y, bE, J, bF, i, ao, s, ap, bG, l, bH, t, aq, d, K, bI int32
	var L, bJ, ar, as, at, au, av, aw, bK, bL, ax, ay, bM, bN, j, az int32
	var f, aA, bO, bP, bQ, bR, bS, bT, bU, z, bV, bW, N, n, aB, g int32
	var O, bX, P, bY, aC, aD, aE, aF, aG, aH, bZ, b0, aI, aJ, b1, b2 int32
	var o, Q, R, b3, b4, S, aK, b5, b6, b7, b8, b9, ca, aL, cb, A int32
	var e, aM, cc, cd, aN, aO, T, aP, ce, aQ, B, U, aR, V, W, aS int32
	var aT, aU, X, aV, aW, Y, aX, Z, aa, ab, cf, aY, aZ, ac, cg, a0 int32
	var a1, ch, a2, C, D, ad, a3, k, ae, af, ci, ag, cj, a4, ck, a5 int32
	var a6, a7, a8, a9, cl, cm, ba, bb, cn, co, u, cp, cq, cr, ah, cs int32
	var bc, ai, bd, E, ct, be, bf, bg, bh, bi, cu, cv, cw, cx, cy, aj int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, ak, cI, bj, cJ, cK, bk, F int32
	var v, cL, bl, w, cM, bm, p, bn, cN, cO, bo, bp, cP, al, bq, br int32
	var cQ, cR, G, cS, bs, bt, cT, am, cU, cV, cW int32
	var bu, cX int64
	_, _, _, _ = b7, cr, cH, cW
	H = 0
	bw = m.G0
	c = bw - 32
	m.G0 = c
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if bx == H {
		goto n
	}
	an = 1
o:
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+20))))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bB
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto p
	}
	x = 0
q:
	q = h + x<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	I = q + x<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	if h == 0 {
		J = q
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(bD) {
		J = q
		goto i
	}
	r = x<<2 + h + 8
	y = h + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(r) {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bE) < 2 {
		r = r + 8
		y = y + 4
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	J = r
i:
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if J != I {
		goto t
	}
	bl = H
u:
	w = c + 8
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if cM != 1 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = cX + 256
	p = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	bo = 32 - cO
	bp = int32(1) << (uint(bo) % 32)
	cP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cP != 0 {
		goto v
	}
	al = 0
w:
	if uint32(bn+cN) < uint32(int32(uint32(al*3)>>2)) {
		goto f
	}
	bq = 2
	if uint32(bn) < uint32(int32(uint32(al)>>(uint(bq)%32))) {
		goto x
	}
	br = bp
y:
	m.StepsLeft = b - 1
	cQ = Fn3862(m, p, br)
	a = m.M
	b = m.StepsLeft
	if cQ != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3866(m, p)
	a = m.M
	b = m.StepsLeft
f:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+21)))
	if cR != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bs = cS << 2
	if 12 <= uint32(bs) {
		goto z
	}
	am = 4
A:
	cU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cU == 0 {
		goto g
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if int32(uint32(am)>>(uint(32-cV)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cW = Fn3862(m, G, am)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bA
	m.G0 = c + 32
	m.StepsLeft = b
	return bl & 1
n:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	an = base.B2i32(by == 6)
	goto o
p:
	x = int32(1) << (uint(32-bC) % 32)
	goto q
t:
	i = bz & 255
	ao = H
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = c + 8
	ap = 0
	bG = m.G0
	l = bG - 16
	m.G0 = l
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if uint32(bH) < 5 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bl = bj
	goto u
E:
	bj = ah | ao
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = cK + 4
	v = cJ + 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	if uint32(bk) <= uint32(v) {
		goto G
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cL) < 2 {
		F = F + 4
		v = v + 8
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != bk {
		ao = bj
		goto B
	}
	goto D
H:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	K = d & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if bI != 0 {
		goto I
	}
	L = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if t == L {
		goto J
	}
	as = base.B2i32(ar == 3)
K:
	if as != 1 {
		j = L
		goto b
	}
	at = int32(uint32(d) >> 3)
	au = int32(1) << (uint(at) % 32)
	av = K - -64
	aw = av + int32(uint32(d)>>6)&16380 - 256
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if au&bK != 0 {
		j = L
		goto b
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if bL&au != 0 {
		goto L
	}
	ax = 1
	ay = at&131071 + ax
	bM = 0
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(ay)>>3)&32764-256)))))
	j = base.B2i32(bN&(ax<<(uint(ay)%32)) != bM)
b:
	az = 0
	if d == az {
		n = az
		goto c
	}
	f = d
M:
	bv++
	if bv&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if bO&48 != 0 {
		n = f
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		n = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+672))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bS == bU {
		n = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if z != 0 {
		goto N
	}
O:
	n = 0
c:
	aB = aq + 4
	if n != d {
		goto P
	}
	g = 0
Q:
	if g == 0 {
		C = j
		D = ap
		goto j
	}
	O = g & -1048576
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if bX != 0 {
		goto R
	}
	P = 2
	bY = *(*int32)(unsafe.Add(a, uint32(O)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if t == P {
		goto S
	}
	aD = base.B2i32(aC == 3)
T:
	if aD != 1 {
		o = P
		goto d
	}
	aE = int32(uint32(g) >> 3)
	aF = int32(1) << (uint(aE) % 32)
	aG = O - -64
	aH = aG + int32(uint32(g)>>6)&16380 - 256
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if aF&bZ != 0 {
		o = P
		goto d
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if b0&aF != 0 {
		goto U
	}
	aI = 1
	aJ = aE&131071 + aI
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG+int32(uint32(aJ)>>3)&32764-256)))))
	o = base.B2i32(b2&(aI<<(uint(aJ)%32)) != b1)
d:
	if uint32(i) < uint32(o) {
		goto V
	}
	Q = o
W:
	if base.B2i32(uint32(Q) <= uint32(j))|base.B2i32(Q != t) != 0 {
		C = j
		D = ap
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	R = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if b3 == R {
		goto X
	}
	S = R
	aK = R
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, l1, l+12, 8397195)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto Z
	}
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b9 != ca {
		goto ab
	}
ac:
	C = t
	D = 1
j:
	ad = C & 255
	a3 = 0
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(ad == a3)|base.B2i32(k == a3) != 0 {
		ah = D
		goto k
	}
	if uint32(ad) < uint32(i) {
		goto ad
	}
	ae = i
ae:
	af = k & -1048576
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if ci != 0 {
		goto af
	}
	ag = 2
	cj = *(*int32)(unsafe.Add(a, uint32(af)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ck == ag {
		goto ag
	}
	a5 = base.B2i32(a4 == 3)
ah:
	if a5 != 1 {
		u = ag
		goto e
	}
	a6 = int32(uint32(k) >> 3)
	a7 = int32(1) << (uint(a6) % 32)
	a8 = af - -64
	a9 = a8 + int32(uint32(k)>>6)&16380 - 256
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if a7&cl != 0 {
		u = ag
		goto e
	}
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if cm&a7 != 0 {
		goto ai
	}
	ba = 1
	bb = a6&131071 + ba
	cn = 0
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8+int32(uint32(bb)>>3)&32764-256)))))
	u = base.B2i32(co&(ba<<(uint(bb)%32)) != cn)
e:
	if base.B2i32(t != ae)|base.B2i32(uint32(ae) <= uint32(u)) != 0 {
		ah = D
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, l1, aB, 8500832)
	a = m.M
	b = m.StepsLeft
	ah = 1
k:
	if base.B2i32(an == 0)|base.B2i32(uint32(i) <= uint32(C&255)) != 0 {
		goto h
	}
	if k != 0 {
		goto aj
	}
	ai = 0
ak:
	if g == 0 {
		goto a
	}
	bd = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	if E != 0 {
		goto al
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if int32(1)<<(uint(cw)%32)&12 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn3802(m, i, g, d)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto a
	}
	aj = 0
l:
	if aj != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cA = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20]))), uint32(cA))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if cB != 6 {
		goto h
	}
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+84)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if 5 <= uint32(cD) {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+52))
	m.StepsLeft = b - 1
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cE
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ak)
	cI = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+25)) = uint16(cI)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25400680
h:
	m.G0 = l + 16
	goto E
I:
	j = 2
	goto b
J:
	as = base.B2i32(int32(1)<<(uint(ar)%32)&140 != 0)
	goto K
L:
	j = 0
	goto b
N:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if bV&1 != 0 {
		goto am
	}
	N = z
an:
	if N != 0 {
		f = N
		goto M
	}
	goto O
am:
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	N = bW & -8
	goto an
P:
	g = n
	goto Q
R:
	o = 2
	goto d
S:
	aD = base.B2i32(int32(1)<<(uint(aC)%32)&140 != 0)
	goto T
U:
	o = 0
	goto d
V:
	Q = i
	goto W
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	S = l1
	aK = b4
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(S)+104)) = aK
	goto aa
ab:
	aL = l + 12
	cb = m.G0
	A = cb - 16
	m.G0 = A
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bu = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bu
	aM = base.I32_wrap_i64(bu)
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Fn2560(m, e, A+8)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aO = 32 - aN
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = -2
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	aQ = ce * -480352335
	if uint32(aQ) <= 1 {
		goto ao
	}
	B = aQ & aP
ap:
	U = int32(uint32(B) >> (uint(aN) % 32))
	aR = 2
	V = T + U<<(uint(aR)%32)
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) < uint32(aR) {
		goto aq
	}
	aT = -1
	aU = U
	X = 1
	aV = V
	aW = W
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW | Y
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = (aU + X) & int32(int64(aT<<(uint(aO)%32))^int64(aT))
	aa = aX + Z<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(Y) < uint32(ab) {
		aU = Z
		X = X + Y
		aV = aa
		aW = ab
		goto ar
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	aY = aa
	aZ = ab
	ac = aX + int32(1)<<(uint(32-cf)%32)<<2 + Z<<3
as:
	if aZ == 1 {
		goto at
	}
	a1 = B
au:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ch + a2
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(a2)
	m.G0 = A + 16
	goto ac
ao:
	B = aP
	goto ap
aq:
	if T != 0 {
		goto av
	}
	aS = 0
aw:
	aY = V
	aZ = W
	ac = T + aS<<2 + U<<3
	goto as
av:
	aS = int32(1) << (uint(aO) % 32)
	goto aw
at:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cg - a0
	a1 = B | a0
	goto au
ad:
	ae = ad
	goto ae
af:
	u = 2
	goto e
ag:
	a5 = base.B2i32(int32(1)<<(uint(a4)%32)&140 != 0)
	goto ah
ai:
	u = 0
	goto e
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cs != 0 {
		goto ax
	}
	bc = k
ay:
	ai = bc
	goto ak
ax:
	bc = 0
	goto ay
a:
	if ai == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cy = Fn3802(m, i, d, ai)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto m
	}
	aj = 0
	goto l
al:
	ct = *(*int32)(unsafe.Add(a, uint32(E)+240))
	if d == ct {
		goto a
	}
	be = d & -4096
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if bf == 25952916 {
		goto az
	}
	bh = bf
aA:
	bi = bh + int32(uint32(d)>>6)&60
	cu = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = int32(int64(cu) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(E)+240)) = d
	goto a
az:
	m.StepsLeft = b - 1
	bg = Fn3387(m, E+232, be)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto a
	}
	bh = bg
	goto aA
m:
	aj = 1
	goto l
v:
	al = bp
	goto w
x:
	br = bq << (uint(bo) % 32)
	goto y
z:
	bt = 1
	cT = base.I32_div_u_s(bs|2, int32(3))
	am = bt << (uint(0-base.I32_clz(cT-bt)) % 32)
	goto A
}
func Fn3866(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, az, d, y, Q, R, f, S, aA, p, T, U, aB, V, aC, W int32
	var aD, X, q, Y, aE, Z, aa, ab, ac, ad, g, ae, af, o, z, A int32
	var ag, B, ah, C, ai, aF, aj, ak, D, E, al, am, aG, an, c, e int32
	var aH, aI, aJ, aK, aL, ao, h, r, aM, F, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, ap, i, s, aY, G, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, j, t, a9, H, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, k, u, bk, I, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, J, bw, l, v, bx, K, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, n, w, bI, L, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aq int32
	var bT, ar, bU, as, bV, bW, N, O, at, au, av int32
	var aw, ax, ay, bX, P int64
	x = 0
	az = m.G0
	d = az - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw + 256
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == x {
		goto g
	}
	Q = 32 - base.I32_wrap_i64(aw)&255
	R = int32(1) << (uint(Q) % 32)
	if 2 <= uint32(Q) {
		goto i
	}
	q = y
	Y = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aE & -2
	Z = Y - 1
	if Z != 0 {
		q = q + 4
		Y = Z
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ab = base.I32_wrap_i64(ax) & 255
	ac = 32 - ab
	ad = int32(1) << (uint(ac) % 32)
	g = aa
	ae = ab
	af = ac
	o = x
	ay = ax
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 2
	A = g + ad<<(uint(z)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A + o<<3
	ag = g + o<<(uint(z)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 0
	if base.B2i32(uint32(z) <= uint32(B))&base.B2i32(B&1 == ah) == ah {
		goto m
	}
	C = int32(uint32(B) >> (uint(ae) % 32))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + C<<3
	ai = g + C<<2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aF&1 != 0 {
		goto n
	}
o:
	an = d + 8
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == e {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 2 <= uint32(aI) {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bw
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == J {
		goto b
	}
	v = l & -1048576
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if bx != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)+32))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if by == 0 {
		goto b
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bz)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bA == 1 {
		goto q
	}
r:
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, l, bH)
	a = m.M
	b = m.StepsLeft
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto a
	}
	w = n & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if bI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bJ == 0 {
		goto a
	}
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bK)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if bL == 1 {
		goto s
	}
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bQ, n, bS)
	a = m.M
	b = m.StepsLeft
a:
	aq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU
	*(*int32)(unsafe.Add(a, uint32(ar))) = bT
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bV | 1
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = bW
	O = o
	P = bX
t:
	if N == 0 {
		goto g
	}
	at = base.I32_wrap_i64(P) & 255
	au = 32 - at
	av = int32(1) << (uint(au) % 32)
	if uint32(O) < uint32(av) {
		ad = av
		g = N
		ae = at
		af = au
		o = O
		ay = P
		goto l
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	f = y
	S = R & -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(f))) = aA & p
	T = 4
	U = f + T
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB & p
	V = f + 8
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aC & p
	W = f + 12
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aD & p
	X = S - T
	if X != 0 {
		f = f + 16
		S = X
		goto u
	}
	goto k
m:
	N = g
	O = o + 1
	P = ay
	goto t
n:
	aj = -1
	ak = C
	D = 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (ak + D) & int32(int64(aj<<(uint(af)%32))^int64(aj))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + E<<3
	al = 1
	am = g + E<<2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aG&al != 0 {
		ak = E
		D = D + al
		goto v
	}
	goto o
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == ao {
		goto c
	}
	r = h & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if aM != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if aN == 0 {
		goto c
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aO)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if aP == 1 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aU, h, aW)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == ap {
		goto d
	}
	s = i & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aZ == 0 {
		goto d
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(a0)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if a1 == 1 {
		goto y
	}
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, a6, i, a8)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto e
	}
	t = j & -1048576
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a9 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if ba == 0 {
		goto e
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if bc == 1 {
		goto A
	}
B:
	bh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, j, bj)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == 0 {
		goto f
	}
	u = k & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bl == 0 {
		goto f
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bm)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bn == 1 {
		goto C
	}
D:
	bs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bs, k, bu)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	goto a
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS+172)))
	if aR != aT {
		goto c
	}
	goto x
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+172)))
	if a3 != a5 {
		goto d
	}
	goto z
A:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		goto e
	}
	goto B
C:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq+172)))
	if bp != br {
		goto f
	}
	goto D
q:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	if bC != bE {
		goto b
	}
	goto r
s:
	bM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+68))
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO+172)))
	if bN != bP {
		goto a
	}
	goto h
	goto h
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, G, c, at, e, H, au, l, av, aw, ax, ay, n, I, az, aA int32
	var aB, o, J, aC, K, aD, p, aE, q, aF, L, N, O, aG, aH, P int32
	var aI, r, aJ, d, aK, Q, aL, R, aM, S, T, aN, U, aO, s, aP int32
	var t, aQ, V, W, X, aR, f, aS, aT, aU, aV, u, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, v, a4, Y, a5, a6, Z, a7, w, a8, x, aa, a9 int32
	var ba, bb, y, ab, bc, ac, bd, z, be, A, bf, ad, ae, af, ag, bg int32
	var ah, ai, aj, bh, bi, B, ak, bj, bk, bl, h, bm, bn, bo, bp, al int32
	var C, bq, am, br, g, bs, D, bt, an, bu, i, bv, ao, bw, bx, by int32
	var j, bz, bA, bB, bC, ap, E, bD, aq, bE, k, bF, ar, bG, bH, F int32
	as = m.G0
	G = 16
	c = as - G
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(at-G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(l != 25515568)&base.B2i32(l != 25515592) == 0 {
		goto o
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aH&48 == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Z != 0 {
		goto q
	}
	w = 0
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a9 = base.B2i32(uint32(aa) <= uint32(x))
	if uint32(aa) <= uint32(x) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(c) <= uint32(ba) {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = bb
s:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+832)))
	if bg&1 == 0 {
		goto f
	}
	ah = 0
	m.StepsLeft = b - 1
	ai = Fn2487(m, l0, l1, ah)
	a = m.M
	b = m.StepsLeft
	if ai == ah {
		goto f
	}
	g = base.B2i32(ai == 1)
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bs - 1
	F = g
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return F
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	F = ar
	goto g
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bF - 1
	ar = k
	goto h
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+832)))
	if bt&1 != 0 {
		goto t
	}
	i = D
u:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = 16
	bw = *(*int32)(unsafe.Add(a, uint32(bv-ao)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	j = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ap = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l0, bB, bC-ao)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = i
	if i != 0 {
		goto v
	}
	aq = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aq
	if E == 0 {
		k = ap
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+792))
	*(*int32)(unsafe.Add(a, uint32(E)+792)) = bE - 1
	k = ap
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aw&96 != 0 {
		m.StepsLeft = b - 1
		aG = Fn5155(m, l0, l1, 1, l2)
		a = m.M
		b = m.StepsLeft
		ar = aG
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	az = base.B2i32(uint32(I) <= uint32(n))
	if uint32(I) <= uint32(n) {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if !(uint32(c) <= uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		D = aB
		goto i
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if o != 0 {
		goto y
	}
z:
	p = 1
j:
	if az == 0 {
		goto A
	}
B:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1304)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(L)
	N = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, N, L)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(O < 2)|base.B2i32(O == 3) == 0 {
		goto C
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(aF)
	k = N
	goto b
y:
	J = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(aC)+568))
	if K == 0 {
		p = J
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if aD != K {
		p = J
		goto j
	}
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+92+p<<2)))
	if uint32(aE) < uint32(c) {
		D = o
		goto i
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	P = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + P
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	r = c + P
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Q = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = base.B2i32(uint32(aL) <= uint32(Q))
	if R == 0 {
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S != 0 {
		goto G
	}
H:
	s = 1
k:
	if R == 0 {
		goto I
	}
J:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1304)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(V)
	W = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, W, V)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(X < 2)|base.B2i32(X == 3) == 0 {
		goto K
	}
L:
	*(*uint8)(unsafe.Add(a, uint32(t)+1304)) = uint8(aQ)
	v = W
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a4 - Y
	m.G0 = d + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	F = v & Y
	goto g
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25436380
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aS == 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.StepsLeft = b - 1
	u = m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l0, r, 25513652, 4, 1, d+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(u)
	if u != 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if aW&1 != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < aX {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aY != 0 {
		goto d
	}
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aZ-16))) = -523986010112
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	v = a0
	goto l
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aM) < uint32(d) {
		goto m
	}
	goto F
G:
	T = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+568))
	if U == 0 {
		s = T
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S)+296))
	if aO != U {
		s = T
		goto k
	}
	goto H
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+92+s<<2)))
	if uint32(aP) < uint32(d) {
		goto m
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto L
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l0, r, l1)
	a = m.M
	b = m.StepsLeft
	v = a3
	goto l
M:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aT)
	goto d
c:
	if u != 0 {
		goto d
	}
	goto N
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	w = a7
	goto r
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y != 0 {
		goto O
	}
P:
	z = 1
n:
	if a9 == 0 {
		goto Q
	}
R:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1304)))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+1304)) = uint8(ad)
	ae = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, ae, ad)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(af < 2)|base.B2i32(af == 3) == 0 {
		goto S
	}
T:
	*(*uint8)(unsafe.Add(a, uint32(A)+1304)) = uint8(bf)
	g = ae
	goto a
O:
	ab = 2
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+568))
	if ac == 0 {
		z = ab
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+296))
	if bd != ac {
		z = ab
		goto n
	}
	goto P
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l0+92+z<<2)))
	if uint32(be) < uint32(c) {
		ag = y
		goto s
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto T
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 2933 {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = 16
	bj = *(*int32)(unsafe.Add(a, uint32(aj-ak)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	al = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, bo, bp-ak)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = B
	if B != 0 {
		goto V
	}
	am = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = am
	if C == 0 {
		g = al
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = br - 1
	g = al
	goto a
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	bi = Fn5396(m, l0, bh, aj-16)
	a = m.M
	b = m.StepsLeft
	g = bi
	goto a
V:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	am = bq
	goto W
t:
	m.StepsLeft = b - 1
	an = Fn2487(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		i = bu
		goto u
	}
	k = base.B2i32(an == 1)
	goto b
v:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = bD
	goto w
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bP, c, ay, bQ, bR, bS, F, G, az, bT, H, aA, I, bU, J, aB int32
	var aC, bV, aD, e, i, aE, bW, f, l, bX, bY, bZ, b0, b1, b2, aF int32
	var b3, b4, b5, b6, g, n, b7, b8, o, p, K, b9, aG, ca, L, aH int32
	var aI, cb, N, q, cc, O, aJ, P, cd, r, aK, aL, aM, Q, aN, R int32
	var aO, S, ce, aP, T, aQ, cf, cg, U, aR, ch, ci, cj, aS, ck, s int32
	var cl, cm, cn, aT, aU, V, aV, aW, co, aX, W, aY, aZ, X, a0, Y int32
	var cp, a1, t, cq, cr, d, cs, ct, cu, Z, a2, cv, cw, cx, cy, j int32
	var a3, cz, aa, a4, a5, cA, cB, cC, cD, cE, a6, a7, cF, cG, cH, k int32
	var ab, a8, a9, ba, bb, cI, bc, ac, bd, ad, ae, be, af, cJ, bf, u int32
	var bg, cK, ag, bh, ah, cL, ai, bi, bj, cM, cN, cO, v, w, aj, cP int32
	var bk, cQ, ak, bl, bm, cR, al, x, cS, am, bn, an, cT, y, bo, bp int32
	var bq, ao, br, ap, bs, aq, cU, bt, ar, bu, cV, cW, as, bv, cX, cY int32
	var cZ, bw, c0, z, c1, c2, c3, bx, by, c4, c5, c6, bz, c7, c8, c9 int32
	var bA, bB, A, da, db, bC, dc, at, B, bD, C, dd, de, bE, df, bF int32
	var D, dg, dh, di, bG, dj, dk, dl, dm, bH, dn, do, au, E, bI, dp int32
	var dq, dr, bJ, ds, bK, dt, du, dv, dw, dx, h, av, dy int32
	var dz, dA, dB, dC, dD, bL, dE, dF, dG, bM, dH, aw, dI, dJ, dK, dL int64
	var dM, bN, dN, dO, dP, bO, dQ, ax, dR, dS, dT, dU int64
	_ = dU
	bP = m.G0
	c = bP - 464
	m.G0 = c
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dD
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = bL
	dE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dE
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = ay
	if base.I32_wrap_i64(bL) != 0 {
		goto n
	}
	F = ay
o:
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = dG
	G = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if uint32(G) < uint32(F) {
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32, int32))(m, l0+176, c+424)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(c)+440))
	F = bS
	goto o
q:
	dx = m.G0
	h = dx - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8532761
	av = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, av, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	dy = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, dy, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = av
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
p:
	az = G + 1
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = az
	bT = *(*int32)(unsafe.Add(a, uint32(c)+368))
	H = bT
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	I = H + aA
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = I
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bU&aA != 0 {
		H = I
		goto s
	}
	if uint32(F) <= uint32(az) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = G + 2
	J = I
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = J + aB
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = aC
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bV&aB != 0 {
		J = aC
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aD == 0 {
		goto b
	}
	e = c + 368
	i = 0
	aE = 16
	bW = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	f = int32(uint32(bW) >> (uint(aE) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == i {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if uint32(bY) <= uint32(bX) {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	g = bZ
f:
	if uint32(f) < uint32(g) {
		goto u
	}
	n = g
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	b8 = m.G0
	o = b8 - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(e)+72))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+43)))
	if b9&4 != 0 {
		goto w
	}
	N = K
x:
	if uint32(p) <= uint32(N) {
		goto c
	}
	q = N + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	O = cc
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	P = O + aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cd&aJ != 0 {
		O = P
		goto y
	}
	if uint32(n) < uint32(i) {
		goto z
	}
	r = 0
A:
	if uint32(r) < uint32(i) {
		goto B
	}
	T = r
C:
	if uint32(T) < uint32(n) {
		goto D
	}
E:
	m.G0 = o + 16
	if uint32(g) < uint32(f) {
		goto F
	}
G:
	if uint32(g) <= uint32(f) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if uint32(cr) <= uint32(cq) {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn4957(m, c+96, l1, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4946(m, d)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(d)+240))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+40))
	cu = m.G0
	Z = cu - 272
	m.G0 = Z
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if uint32(cw) <= uint32(cv) {
		goto h
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx+172)))
	m.StepsLeft = b - 1
	j = Fn4957(m, Z, cy, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4946(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = 0
	cz = *(*int32)(unsafe.Add(a, uint32(j)+244))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	a4 = 4
	if base.B2i32(uint32(aa-76) < uint32(a4))|base.B2i32(uint32(aa-201) < uint32(a4)) == a3 {
		goto H
	}
	a5 = a3
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25432296
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+268)))
	if 3 <= uint32(cA) {
		goto J
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	a6 = a5
K:
	m.G0 = Z + 272
	dI = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(c))) = dM
	bN = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bN
	dN = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dN
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a7
	if base.I32_wrap_i64(bN) != 0 {
		goto L
	}
	k = a7
M:
	dO = *(*int64)(unsafe.Add(a, uint32(d)+204))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(d)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dP
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a8 = ct<<5>>31 - g - a6 + k - 3
	if a8 != 0 {
		goto N
	}
	u = ab
O:
	if uint32(k) <= uint32(u) {
		goto a
	}
	bg = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cK
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	ah = ag + bh
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cL&bh != 0 {
		ag = ah
		goto P
	}
	if uint32(k) <= uint32(bg) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u + 2
	ai = ah
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = ai + bi
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cM&bi != 0 {
		ai = bj
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+240))
	cO = m.G0
	v = cO - 16
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+43)))
	if cP&4 != 0 {
		goto R
	}
	al = aj
S:
	if uint32(w) <= uint32(al) {
		goto d
	}
	x = al + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	am = cS
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	an = am + bn
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cT&bn != 0 {
		am = an
		goto T
	}
	if uint32(g) < uint32(f) {
		goto U
	}
	y = 0
V:
	if uint32(y) < uint32(f) {
		goto W
	}
	ar = y
X:
	if uint32(ar) < uint32(g) {
		goto Y
	}
Z:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = 25432296
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+268)))
	if 3 <= uint32(c4) {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
b:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if dm != 0 {
		goto aa
	}
ab:
	m.G0 = c + 464
	m.StepsLeft = b
	return
e:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch b0 {
	case 0, 1:
		aF = l
		goto i
	default:
	case 7:
		goto ac
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	g = b6
	goto f
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	g = int32(uint32(b4) >> 7)
	goto f
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+120))
	aF = b2 + 20
	goto i
u:
	n = f
	goto v
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(p) <= uint32(K) {
		goto c
	}
	aG = K + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aG
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	L = ca
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	aI = L + aH
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cb&aH != 0 {
		L = aI
		goto ad
	}
	N = aG
	goto x
z:
	r = i
	goto A
B:
	if uint32(p) < uint32(q) {
		goto ae
	}
	aK = p
af:
	aL = P
	aM = r
	Q = q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aK {
		goto c
	}
	aN = Q + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aN
	R = aL
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	S = R + aO
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ce&aO != 0 {
		R = S
		goto ah
	}
	aP = aM + 1
	if aP != i {
		aL = S
		aM = aP
		Q = aN
		goto ag
	}
	T = i
	goto C
ae:
	aK = q
	goto af
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8532761)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aQ = n - T
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(cg) <= uint32(cf) {
		goto c
	}
	U = o + 4
	m.StepsLeft = b - 1
	Fn4698(m, U, e)
	a = m.M
	b = m.StepsLeft
	aR = 0
	m.StepsLeft = b - 1
	ch = Fn4941(m, e, U, aR)
	a = m.M
	b = m.StepsLeft
	if ch == aR {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	dH = Fn4943(m, e, o+4, 0)
	a = m.M
	b = m.StepsLeft
	aw = dH
j:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(cl+cm<<3))) = aw
	cn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cn + aT
	aU = aQ - aT
	if aU != 0 {
		aQ = aU
		goto aj
	}
	goto E
ak:
	bM = -523986010112
	ci = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ci == 0 {
		aw = bM
		goto j
	}
	m.StepsLeft = b - 1
	cj = Fn4942(m, e, l3)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto ai
	}
	aS = 0
	m.StepsLeft = b - 1
	ck = Fn4941(m, e, U, aS)
	a = m.M
	b = m.StepsLeft
	if ck == aS {
		aw = bM
		goto j
	}
	goto al
F:
	V = *(*int32)(unsafe.Add(a, uint32(c)+392))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if uint32(aV) < uint32(V) {
		goto am
	}
	aW = aV
an:
	co = *(*int32)(unsafe.Add(a, uint32(c)+368))
	aX = co
	W = V
	aY = n
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aW {
		goto a
	}
	aZ = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = aZ
	X = aX
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	Y = X + a0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = Y
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cp&a0 != 0 {
		X = Y
		goto ap
	}
	a1 = aY + 1
	if a1 != f {
		aX = Y
		W = aZ
		aY = a1
		goto ao
	}
	goto G
am:
	aW = V
	goto an
g:
	bz = f + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if c7 == 7 {
		goto aq
	}
	bA = t
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if (g-f)&1 != 0 {
		goto as
	}
	at = f
at:
	if bz == g {
		goto b
	}
	B = at<<3 + bB + 32
	bD = g - at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+28))
	de = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bE = 3
	dS = *(*int64)(unsafe.Add(a, uint32(B-8)))
	*(*int64)(unsafe.Add(a, uint32(dd+de<<(uint(bE)%32)))) = dS
	df = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = df + bF
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(dg+dh<<(uint(bE)%32)))) = dT
	di = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = di + bF
	bG = bD - 2
	if bG != 0 {
		B = B + 16
		bD = bG
		goto au
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a6 = base.B2i32(cE&3 == 1)
	goto K
H:
	a5 = base.B2i32(uint32((aa+125)&255) < 5)
	goto I
L:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+176))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32, int32))(m, d+176, c+56)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k = cH
	goto M
N:
	a9 = 0
	ba = k - ab
	if uint32(ba) <= uint32(k) {
		goto av
	}
	bb = a9
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = cI
	ac = a9
	bd = ab
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == bb {
		goto a
	}
	ad = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	ae = bc
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	af = ae + be
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cJ&be != 0 {
		ae = af
		goto ay
	}
	bf = ac + 1
	if uint32(bf) < uint32(a8) {
		bc = af
		ac = bf
		bd = ad
		goto ax
	}
	u = ad
	goto O
av:
	bb = ba
	goto aw
d:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(w) <= uint32(aj) {
		goto d
	}
	bk = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cQ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 1
	bm = ak + bl
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cR&bl != 0 {
		ak = bm
		goto az
	}
	al = bk
	goto S
U:
	y = f
	goto V
W:
	if uint32(w) < uint32(x) {
		goto aA
	}
	bo = w
aB:
	bp = an
	bq = y
	ao = x
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == bo {
		goto d
	}
	br = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = br
	ap = bp
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	aq = ap + bs
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cU&bs != 0 {
		ap = aq
		goto aD
	}
	bt = bq + 1
	if bt != f {
		bp = aq
		bq = bt
		ao = br
		goto aC
	}
	ar = f
	goto X
aA:
	bo = x
	goto aB
aE:
	m.StepsLeft = b - 1
	Fn6691(m, 8532761)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bu = g - ar
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(cW) <= uint32(cV) {
		goto d
	}
	as = v + 4
	m.StepsLeft = b - 1
	Fn4698(m, as, c)
	a = m.M
	b = m.StepsLeft
	bv = 0
	m.StepsLeft = b - 1
	cX = Fn4941(m, c, as, bv)
	a = m.M
	b = m.StepsLeft
	if cX == bv {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	dQ = Fn4943(m, c, v+4, 0)
	a = m.M
	b = m.StepsLeft
	ax = dQ
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(c1+c2<<3))) = ax
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = c3 + bx
	by = bu - bx
	if by != 0 {
		bu = by
		goto aF
	}
	goto Z
aG:
	bO = -523986010112
	cY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cY == 0 {
		ax = bO
		goto k
	}
	m.StepsLeft = b - 1
	cZ = Fn4942(m, c, l3)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto aE
	}
	bw = 0
	m.StepsLeft = b - 1
	c0 = Fn4941(m, c, as, bw)
	a = m.M
	b = m.StepsLeft
	if c0 == bw {
		ax = bO
		goto k
	}
	goto aH
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+120))
	bA = c9 + 20
	goto ar
as:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(A)+28))
	db = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bC = 3
	dR = *(*int64)(unsafe.Add(a, uint32(bB+24+f<<(uint(bC)%32))))
	*(*int64)(unsafe.Add(a, uint32(da+db<<(uint(bC)%32)))) = dR
	dc = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dc + 1
	at = bz
	goto at
aa:
	bH = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+392))
	do = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if uint32(do) <= uint32(dn) {
		goto a
	}
	au = c + 96
	E = c + 368
	m.StepsLeft = b - 1
	Fn4698(m, au, E)
	a = m.M
	b = m.StepsLeft
	bI = 0
	m.StepsLeft = b - 1
	dp = Fn4941(m, E, au, bI)
	a = m.M
	b = m.StepsLeft
	if dp == bI {
		goto aJ
	}
l:
	m.StepsLeft = b - 1
	dU = Fn4943(m, c+368, c+96, 0)
	a = m.M
	b = m.StepsLeft
m:
	bK = bH + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+52))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if uint32(bK) < uint32(dw) {
		bH = bK
		goto aI
	}
	goto ab
aJ:
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dq == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	dr = Fn4942(m, E, l3)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		goto q
	}
	bJ = 0
	m.StepsLeft = b - 1
	ds = Fn4941(m, E, au, bJ)
	a = m.M
	b = m.StepsLeft
	if ds == bJ {
		goto m
	}
	goto l
	goto l
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cH, c, aN, I, aO, aP, aQ, aR, aS, aT, aU, v, cI, e, w, cJ int32
	var U, aV, cK, aW, aX, cL, V, cM, x, aY, W, aZ, a0, cN, cO, a1 int32
	var cP, cQ, cR, cS, k, cT, X, a2, a3, cU, a4, cV, Y, a5, a6, cW int32
	var cX, a7, a8, cY, J, Z, a9, cZ, aa, c0, h, y, c1, f, z, c2 int32
	var ab, ba, c3, bb, bc, c4, ac, c5, A, bd, ad, be, bf, c6, c7, bg int32
	var c8, c9, da, db, l, dc, ae, bh, bi, dd, bj, de, af, bk, bl, df int32
	var dg, bm, bn, dh, K, ag, bo, di, ah, dj, i, dk, o, B, dl, dm int32
	var ai, bp, bq, br, bs, aj, ak, dn, bt, bu, L, N, bv, bw, bx, by int32
	var bz, bA, al, bB, bC, r, am, O, do, bD, dp, bE, dq, dr, an, ao int32
	var bF, ap, aq, bG, ds, bH, bI, dt, du, ar, s, dv, bJ, bK, dw, bL int32
	var bM, dx, bN, bO, bP, bQ, as, dy, dz, dA, dB, dC, dD, dE, dF, P int32
	var at, au, dG, bR, dH, C, bS, bT, bU, av, aw, bV, bW, ax, ay, az int32
	var bX, t, bY, bZ, dI, b0, D, b1, Q, R, b2, b3, b4, b5, b6, b7 int32
	var aA, b8, b9, u, aB, S, dJ, ca, dK, cb, dL, dM, aC, aD, cc, aE int32
	var aF, cd, dN, ce, cf, dO, dP, cg, dQ, E, dR, aG, F, dS, aH, ch int32
	var dT, ci, cj, dU, dV, dW, d, p, G, dX, ck, dY, aI, cl, cm, dZ int32
	var d0, aJ, d1, H, d2, d3, d4, T, cn, co, d5, cp, d6, j, cq, cr int32
	var cs, d7, d8, d9, ct, aK, ea, cu, cv, cw, eb, ec, ed, cx, ee, cy int32
	var cz, ef, eg, eh, ei, n, ej, ek, el, em, en, cA, cB, eo, cC, ep int32
	var cD, aL, cE, q, eq, er, es, et, eu, aM, cF, ev, ew, cG, g int32
	_, _, _, _ = ej, ek, el, ew
	cH = m.G0
	c = cH - 32
	m.G0 = c
	if uint32(l2) <= 2 {
		goto B
	}
	if 24 < uint32(l2) {
		goto C
	}
	if 8 < uint32(l2) {
		goto D
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1312)))
	if uint32(l3) < uint32(cI) {
		goto E
	}
	m.StepsLeft = b - 1
	c0 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	h = c0
j:
	if h != 0 {
		goto F
	}
	g = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
C:
	if l3 != 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1308)))
	if du != 1 {
		goto d
	}
	ar = (l2 + 7) & -8
	if 1024 < uint32(ar) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	bK = bJ + ar
	if uint32(dv) < uint32(bK) {
		goto G
	}
	bN = bJ
	bO = bK
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	bV = bN
	bW = 1
I:
	ax = bV
	ay = bW
	az = 0
p:
	bX = l2
	t = ax
	bY = ay
	bZ = az
J:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dI
	b0 = 0
	if bZ != 0 {
		q = b0
		goto e
	}
	if l1 != 0 {
		goto K
	}
	D = 2
L:
	if uint32(l2) <= uint32(l2) {
		goto M
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if uint32(l2) <= uint32(l2) {
		goto O
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = bp
	ak = bq
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dn)
	bt = aj + 2
	if uint32(bt) < uint32(br) {
		aj = bt
		ak = ak + 1
		goto P
	}
	g = bs
	goto a
F:
	dl = 1104
	dm = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(dl))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	if l2 == dm {
		g = h
		goto a
	}
	if l1 != 0 {
		goto Q
	}
	ai = 2
R:
	bp = ai
	bq = h + 8
	br = ai + l2<<1
	bs = h
	goto q
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1312)))
	if uint32(l3) < uint32(c1) {
		goto S
	}
	m.StepsLeft = b - 1
	dj = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	i = dj
k:
	if i == 0 {
		goto T
	}
	dk = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(dk))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	if l1 != 0 {
		goto U
	}
	o = 2
V:
	B = i + 8
	if 15 < uint32(l2) {
		goto N
	}
	bp = o
	bq = B
	br = o + l2<<1
	bs = i
	goto q
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 != 0 {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	if aU == 0 {
		goto b
	}
	g = aU
	goto a
W:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[33])))
	if l2 == 1 {
		goto X
	}
	if 127 < uint32(I) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[35]))))
	if aP == 255 {
		goto b
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 127 < uint32(aQ) {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35]))))
	if aR == 255 {
		goto b
	}
	aS = aO + aP<<8 + aR<<2
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto b
	}
	g = aT
	goto a
X:
	if 255 < uint32(I) {
		goto b
	}
	aS = aO + I<<2 + 16384
	goto Y
E:
	e = v + 1448
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	aV = U + 24
	if uint32(aV) <= uint32(cJ) {
		goto Z
	}
	V = 2
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aY = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if aY == 99 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cP != 0 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cQ+832, aY)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, _consts[36]))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cR))))
	if cS != 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = X + 8
	a3 = X + 24
	if uint32(a3) <= uint32(cT) {
		goto ab
	}
	m.StepsLeft = b - 1
	cV = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cV != 99 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = Y + 8
	a6 = Y + 24
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cW) < uint32(a6) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	*(*int32)(unsafe.Add(a, uint32(Y))) = V | e
	cX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = cX + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	if a7 != 200 {
		J = a5
		goto g
	}
	a8 = a5
ac:
	Z = k
	a9 = a8
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = e
	aa = a9
r:
	h = aa
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	*(*int32)(unsafe.Add(a, uint32(U))) = e | 2
	cK = *(*int32)(unsafe.Add(a, uint32(v)+1464))
	aW = cK + 1
	*(*int32)(unsafe.Add(a, uint32(v)+1464)) = aW
	aX = U + 8
	if aW != 200 {
		h = aX
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1456)) = cL
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = e
	h = aX
	goto j
g:
	aa = J
	goto r
aa:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = W + 8
	a0 = W + 24
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(cN) < uint32(a0) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	*(*int32)(unsafe.Add(a, uint32(W))) = V | e
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a1
	if a1 != 200 {
		J = aZ
		goto g
	}
	Z = x
	a9 = aZ
	goto ad
ae:
	aa = 0
	goto r
f:
	m.StepsLeft = b - 1
	cY = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	J = cY
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	*(*int32)(unsafe.Add(a, uint32(X))) = V | e
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = cU + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	if a4 == 200 {
		a8 = a2
		goto ac
	}
	J = a2
	goto g
S:
	f = y + 1448
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = ab + 40
	if uint32(ba) <= uint32(c2) {
		goto af
	}
	ac = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bd = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if bd == 99 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c8 != 0 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, c9+832, bd)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, _consts[36]))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c5+da))))
	if db != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = ae + 8
	bi = ae + 40
	if uint32(bi) <= uint32(dc) {
		goto ah
	}
	m.StepsLeft = b - 1
	de = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if de != 99 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = af + 8
	bl = af + 40
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(df) < uint32(bl) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	*(*int32)(unsafe.Add(a, uint32(af))) = ac | f
	dg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = dg + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bm
	if bm != 200 {
		K = bk
		goto i
	}
	bn = bk
ai:
	ag = l
	bo = bn
aj:
	di = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = f
	ah = bo
s:
	i = ah
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	*(*int32)(unsafe.Add(a, uint32(ab))) = f | 2
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+1464))
	bb = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+1464)) = bb
	bc = ab + 8
	if bb != 200 {
		i = bc
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1456)) = c4
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = f
	i = bc
	goto k
i:
	ah = K
	goto s
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	be = ad + 8
	bf = ad + 40
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(c6) < uint32(bf) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | f
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bg
	if bg != 200 {
		K = be
		goto i
	}
	ag = A
	bo = be
	goto aj
ak:
	ah = 0
	goto s
h:
	m.StepsLeft = b - 1
	dh = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	K = dh
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac | f
	dd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = dd + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	if bj == 200 {
		bn = bh
		goto ai
	}
	K = bh
	goto i
T:
	g = 0
	goto a
U:
	o = l1
	goto V
Q:
	ai = l1
	goto R
al:
	g = i
	goto a
O:
	bu = int32(uint32(l2) >> 5)
	if bu != 0 {
		goto am
	}
an:
	if l2&16 != 0 {
		goto ao
	}
ap:
	bA = l2 & 15
	if bA == 0 {
		goto t
	}
	al = l2 & 1073741808
	bB = l2 & 3
	bC = 0
	if 4 <= uint32(bA) {
		goto aq
	}
	ao = bC
ar:
	bF = 1
	ap = o + (l2<<(uint(bF)%32)&2147483616 + ao<<(uint(bF)%32))
	aq = B + (ao + al)
	bG = bB
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ds)
	bH = 1
	bI = bG - bH
	if bI != 0 {
		ap = ap + 2
		aq = aq + bH
		bG = bI
		goto as
	}
t:
	goto al
am:
	L = o
	N = B
	bv = bu
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, L, N)
	a = m.M
	b = m.StepsLeft
	bw = 32
	m.StepsLeft = b - 1
	Fn321(m, L+bw, N+16)
	a = m.M
	b = m.StepsLeft
	bx = bv - 1
	if bx != 0 {
		L = L - -64
		N = N + bw
		bv = bx
		goto at
	}
	goto an
ao:
	by = 4
	bz = int32(uint32(l2)>>(uint(by)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, o+bz<<5, B+bz<<(uint(by)%32))
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	r = o + al<<1
	am = bC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = am + (B + al)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(do)
	bD = 2
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(r+bD))))
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(dp)
	bE = 4
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(r+bE))))
	*(*uint8)(unsafe.Add(a, uint32(O+bD))) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	*(*uint8)(unsafe.Add(a, uint32(O+3))) = uint8(dr)
	an = am + bE
	if l2&12 != an {
		r = r + 8
		am = an
		goto au
	}
	if bB == 0 {
		goto t
	}
	ao = an
	goto ar
d:
	if uint32(l2) <= 513 {
		goto av
	}
	if 4294967287 <= uint32(l2) {
		goto aw
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	bS = 1
	bT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(bS))
	bU = C + 8
	*(*uint8)(unsafe.Add(a, uint32(bU+l2))) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l2 + bS
	ax = bU
	ay = 3
	az = bT
	goto p
G:
	m.StepsLeft = b - 1
	dw = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if dw != 99 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = bL + ar
	dx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(dx) < uint32(bM) {
		goto d
	}
	bN = bL
	bO = bM
	goto H
l:
	bX = av
	t = aw
	bY = 0
	bZ = 1
	goto J
av:
	bP = 2
	m.StepsLeft = b - 1
	bQ = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		ax = bQ
		ay = bP
		az = 0
		goto p
	}
	as = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+172)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+968))
	if dC != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3511(m, dy+832)
	a = m.M
	b = m.StepsLeft
	switch as {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if at != 0 {
		bV = at
		bW = bP
		goto I
	}
	av = as
	aw = 1
	goto l
u:
	goto aB
m:
	at = 0
	goto u
n:
	if P != 0 {
		at = P
		goto u
	}
	if l0 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto m
ay:
	m.StepsLeft = b - 1
	dF = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	P = dF
	goto n
aA:
	m.StepsLeft = b - 1
	dE = Fn1064(m, as, l2)
	a = m.M
	b = m.StepsLeft
	P = dE
	goto n
az:
	m.StepsLeft = b - 1
	dD = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	P = dD
	goto n
aw:
	au = 1
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dG + au
	bR = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bR, au)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dH - 1
	av = bR
	aw = au
	goto l
ax:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	av = 0
	aw = 1
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch es - 2 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
		g = q
		goto a
	}
K:
	D = l1
	goto L
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1073741823 <= uint32(dO) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1312)))
	if uint32(l3) < uint32(dR) {
		goto aG
	}
	m.StepsLeft = b - 1
	dW = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	d = dW
o:
	if d != 0 {
		goto aH
	}
aI:
	if d == 0 {
		goto aJ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if d0 != 0 {
		goto aK
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ej = 48
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	el = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(ei)))
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	en = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(em) < uint32(en) {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	cB = n + 60
	eo = *(*int32)(unsafe.Add(a, uint32(cA)+968))
	if eo != 0 {
		goto c
	}
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+48)))))
	ep = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if cD == -1 {
		goto aL
	}
	aL = cD
aM:
	if uint32(cC) < uint32(aL) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, cA+832, n, 5, cC, aL)
	a = m.M
	b = m.StepsLeft
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(cE)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	q = d
	goto e
M:
	b1 = int32(uint32(l2) >> 5)
	if b1 != 0 {
		goto aN
	}
aO:
	if l2&16 != 0 {
		goto aP
	}
aQ:
	b7 = l2 & 15
	if b7 == 0 {
		goto v
	}
	aA = l2 & 1073741808
	b8 = l2 & 3
	b9 = 0
	if 4 <= uint32(b7) {
		goto aR
	}
	aD = b9
aS:
	cc = 1
	aE = D + (l2<<(uint(cc)%32)&2147483616 + aD<<(uint(cc)%32))
	aF = t + (aD + aA)
	cd = b8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(dN)
	ce = 1
	cf = cd - ce
	if cf != 0 {
		aE = aE + 2
		aF = aF + ce
		cd = cf
		goto aT
	}
v:
	goto aE
aN:
	Q = D
	R = t
	b2 = b1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, Q, R)
	a = m.M
	b = m.StepsLeft
	b3 = 32
	m.StepsLeft = b - 1
	Fn321(m, Q+b3, R+16)
	a = m.M
	b = m.StepsLeft
	b4 = b2 - 1
	if b4 != 0 {
		Q = Q - -64
		R = R + b3
		b2 = b4
		goto aU
	}
	goto aO
aP:
	b5 = 4
	b6 = int32(uint32(l2)>>(uint(b5)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, D+b6<<5, t+b6<<(uint(b5)%32))
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	u = D + aA<<1
	aB = b9
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aB + (t + aA)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dJ)
	ca = 2
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(u+ca))))
	*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(dK)
	cb = 4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(u+cb))))
	*(*uint8)(unsafe.Add(a, uint32(S+ca))) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(dM)
	aC = aB + cb
	if l2&12 != aC {
		u = u + 8
		aB = aC
		goto aV
	}
	if b8 == 0 {
		goto v
	}
	aD = aC
	goto aS
aF:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dP + cg
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, cg)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dQ - 1
	q = b0
	goto e
aG:
	aG = E + 1448
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	ch = aH + 24
	if !(uint32(ch) <= uint32(dS)) {
		m.StepsLeft = b - 1
		dV = Fn3395(m, l0, 2, 44, 16, aG)
		a = m.M
		b = m.StepsLeft
		d = dV
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG | 2
	dT = *(*int32)(unsafe.Add(a, uint32(E)+1464))
	ci = dT + 1
	*(*int32)(unsafe.Add(a, uint32(E)+1464)) = ci
	cj = aH + 8
	if ci != 200 {
		d = cj
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(E)+1456)) = dU
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = aG
	d = cj
	goto o
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	p = *(*int32)(unsafe.Add(a, uint32(c+28)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	dX = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dX|base.B2i32(ck != 1) == 0 {
		goto aX
	}
	if ck == 3 {
		goto aY
	}
	cl = 1040
aZ:
	cm = cl
a0:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(cm))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dZ
	goto aI
aX:
	dY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	aI = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto aW
	}
	if G != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	cm = 1040
	goto a0
a1:
	base.MemoryCopy(m, aI, dY, G)
	goto a2
aY:
	cl = 5136
	goto aZ
aJ:
	q = 0
	goto e
aK:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	switch d1 - 2 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		goto c
	}
w:
	ef = 1040
	eg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(ef))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	q = eg
	goto e
a4:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cq = j + 868
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+872))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+876))
	if cs == d7 {
		goto a5
	}
	ct = cs
a6:
	aK = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j)+872)) = aK
	if aK != 0 {
		goto a7
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn10874(m, cy, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d4 = m.G0
	T = d4 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d2
	cn = T + 12
	m.StepsLeft = b - 1
	co = Fn3682(m, H+40, cn, cn)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+64))
	cp = d5 + d3
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = cp
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if uint32(cp) <= uint32(d6<<3) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3683(m, H)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = T + 16
	if co == 0 {
		goto w
	}
	goto c
y:
	if cz != 0 {
		goto c
	}
	goto w
a5:
	m.StepsLeft = b - 1
	d8 = Fn2418(m, cq, 1)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		d9 = *(*int32)(unsafe.Add(a, uint32(j)+872))
		ct = d9
		goto a6
	}
	cz = 0
	goto y
a7:
	ea = *(*int32)(unsafe.Add(a, uint32(cq)))
	cu = ea + aK<<3
	cv = 8
	cw = cr - cv
	*(*int32)(unsafe.Add(a, uint32(cu-4))) = cw
	*(*int32)(unsafe.Add(a, uint32(cu-cv))) = d
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cw)))))
	if 1 < uint32(eb) {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(cr-4)))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+64))
	cx = ec + ed + 8
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = cx
	ee = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(cx) <= uint32(ee<<3) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3683(m, j)
	a = m.M
	b = m.StepsLeft
z:
	cz = 1
	goto y
aL:
	aL = ep
	goto aM
A:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	g = q
	goto a
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = eu - 8
	cF = 1
	ev = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(cF)))
	if ev != cF {
		g = q
		goto a
	}
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	cG = aM
	goto A
aC:
	et = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = et
	goto A
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var S, bO, b, bP, bQ, bR, f, am, h, bS, bT, an, bU, bV, bW, bX int32
	var j, ao, bY, bZ, ap, b0, b1, b2, b3, b4, b5, b6, b7, b8, r, aq int32
	var ar, as, T, b9, at, ca, n, cb, au, av, B, cc, cd, U, C, aw int32
	var ax, V, ay, az, D, k, aA, E, s, F, ce, G, W, aB, aC, aD int32
	var d, X, cf, cg, c, ch, ci, aE, Y, cj, ck, cl, aF, cm, cn, Z int32
	var co, aG, aH, aI, aJ, cp, cq, aa, cr, aK, aL, aM, aN, cs, ct, ab int32
	var cu, aO, aP, aQ, ac, cv, aR, aS, aT, aU, cw, cx, H, cy, aV, aW int32
	var aX, cz, aY, aZ, a0, a1, cA, cB, ad, cC, a2, a3, a4, I, cD, a5 int32
	var a6, a7, cE, a8, a9, ba, bb, cF, cG, t, cH, bc, bd, be, cI, bf int32
	var bg, bh, cJ, bi, bj, bk, bl, cK, cL, i, bm, cM, cN, cO, cP, bn int32
	var bo, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, u, ae, c0, v, bp int32
	var bq, af, br, J, c1, w, ag, bs, ah, c2, K, x, c3, ai, bt, bu int32
	var c4, L, N, aj, g, bv, p, c5, c6, bw, c7, c8, c9, da, l, bx int32
	var db, dc, by, dd, de, df, dg, dh, di, dj, dk, dl, y, bz, bA, bB int32
	var ak, dm, bC, dn, bD, do, dp, dq, bE, bF, dr, ds, dt, du, z, dv int32
	var dw, bG int32
	var bH, bI, q, O, dx, o, A, bJ, bK int64
	var P, bL, Q, bM, dy, dz, al, R, bN float64
	S = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+4)))
	if bR&16 == S {
		s = S
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if am != 0 {
		n = am
		goto e
	}
	h = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS-16))))
	if bT&8 != 0 {
		j = h
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bH&-4294967296 == -515396075520 {
		j = h
		goto b
	}
	an = base.I32_wrap_i64(bH)
	if an == 0 {
		j = h
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(an+40)))
	if base.B2i32(bI&8 == 0) == 0 {
		goto r
	}
	if bI&16 == 0 {
		j = h
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bU != 0 {
		j = h
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bV != 0 {
		j = h
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bW != 0 {
		j = 1
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = base.B2i32(bX != 0)
b:
	ao = j
s:
	if ao != 0 {
		n = h
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY-16))))
	if bZ&8 == 0 {
		n = h
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 != 25489056 {
		n = h
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if b3 == 0 {
		n = h
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	b6 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	r = *(*int32)(unsafe.Add(a, uint32(b8)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto t
	}
	aq = 25494368
	if uint32(r) < uint32(aq) {
		goto u
	}
	ar = aq
v:
	if uint32(r) < 25494080 {
		goto w
	}
	as = ar
x:
	T = base.I32_div_s(r-as, int32(24))
	if base.B2i32(14 < uint32(T))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(T)%32))&1 == 0) != 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[37])))
	at = b9
z:
	ca = base.I32_div_u_s(b5-b6, at)
	n = ca
e:
	if base.B2i32(uint32(n-l4) < uint32(l3))|base.B2i32(uint32(n) < uint32(l4)) != 0 {
		s = S
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au-12)))
	if uint32(l3) < uint32(av) {
		goto A
	}
	B = av
B:
	if B == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+40)))
	U = au
	C = 0
D:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int64)(unsafe.Add(a, uint32(U)))
	O = q & -4294967296
	if 18446743536838639616 <= uint64(q) {
		goto E
	}
	if O == -541165879296 {
		goto F
	}
	az = 0
	if 18446743528248705023 < uint64(q) {
		k = az
		goto c
	}
	P = base.F64_reinterpret_i64(q)
	if base.F64_gt(P, float64(0)) == 0 {
		k = az
		goto c
	}
	if base.F64_ge(P, float64(255)) != 0 {
		k = 255
		goto c
	}
	D = base.I32_trunc_sat_f64_u(P)
	bL = base.F64_sub(P, base.F64_convert_i32_u(D))
	if base.F64_eq(bL, float64(0.5)) != 0 {
		goto G
	}
	k = base.F64_gt(bL, float64(0.5)) + D
c:
	*(*uint8)(unsafe.Add(a, uint32(C+(cd+l4)))) = uint8(k)
	aA = C + 1
	if B != aA {
		U = U + 8
		C = aA
		goto D
	}
	E = B
l:
	if l3 == E {
		bG = 1
		goto H
	}
	s = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	F = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	if uint32(l3) <= uint32(s) {
		goto I
	}
	G = b + 16
	W = l0 + 48
	aB = 1
	aC = b + 52
	aD = b + 32
	d = s
	X = s<<(uint(aB)%32) | aB
J:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	if 0 <= d {
		goto K
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto L
	}
	if uint32(d) <= 99999999 {
		goto M
	}
	ad = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto N
	}
	t = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(t)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cH)
	bc = d - ad*100000000
	bd = 1000000
	be = base.I32_div_u_s(bc, bd)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(be<<(uint(t)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cI)
	bf = bc - be*bd
	bg = 10000
	bh = base.I32_div_u_s(bf, bg)
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(t)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cJ)
	bi = bf - bh*bg
	bj = 65535
	bk = 100
	bl = base.I32_div_u_s(bi&bj, bk)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<(uint(t)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cK)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32((bi-bl*bk)&bj<<(uint(t)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cL)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bm = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bm == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
P:
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bn = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	if bn != 0 {
		goto Q
	}
R:
	m.StepsLeft = e - 1
	cQ = Fn6978(m, l0, l2, aD, aC, G)
	a = m.M
	e = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cQ != 0 {
		goto m
	}
	z = 0
g:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	bG = z
H:
	m.G0 = b + 80
	m.StepsLeft = e
	return bG
r:
	ao = 1
	goto s
y:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
t:
	at = 1
	goto z
u:
	ar = 25494080
	goto v
w:
	as = 25493792
	goto x
A:
	B = l3
	goto B
C:
	E = 0
	goto l
E:
	if base.B2i32(O == -532575944704)|base.B2i32(O == -523986010112) != 0 {
		k = 0
		goto c
	}
	if O != -515396075520 {
		E = C
		goto l
	}
	k = base.B2i32(base.I32_wrap_i64(q) != 0)
	goto c
F:
	aw = base.I32_wrap_i64(q)
	ax = 0
	if ax < aw {
		goto S
	}
	V = ax
T:
	if 255 <= V {
		goto U
	}
	ay = V
V:
	k = ay
	goto c
S:
	V = aw
	goto T
U:
	ay = 255
	goto V
G:
	k = D&1 + D
	goto c
I:
	z = 1
	goto g
n:
	z = 0
	goto g
O:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	du = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	goto P
L:
	if uint32(d) <= 9999 {
		goto W
	}
	Z = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto X
	}
	aa = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(aa)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cr)
	aK = d - Z*10000
	aL = 65535
	aM = 100
	aN = base.I32_div_u_s(aK&aL, aM)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<(uint(aa)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cs)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32((aK-aN*aM)&aL<<(uint(aa)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ct)
	i = b + 76
	goto a
W:
	if uint32(d) <= 99 {
		goto Y
	}
	aE = d & 65535
	Y = base.I32_div_u_s(aE, int32(100))
	if uint32(d) <= 999 {
		goto Z
	}
	aF = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(aF)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((d-Y*100)&65535<<(uint(aF)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cn)
	i = b + 74
	goto a
Y:
	if !(uint32(d) <= 9) {
		ci = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ci)
		i = b + 72
		goto a
	}
	ch = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	i = b + 71
	goto a
Z:
	cj = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cj)
	ck = base.I32_rem_u_s(aE, int32(100))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<1)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cl)
	i = b + 73
	goto a
X:
	co = Z | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(co)
	aG = base.I32_rem_u_s(d, int32(10000))
	aH = 100
	aI = base.I32_div_u_s(aG, aH)
	aJ = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(aJ)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32((aG-aI*aH)&65535<<(uint(aJ)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cq)
	i = b + 75
	goto a
M:
	ab = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		H = 1
		cy = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(H)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cy)
		aV = d - ab*1000000
		aW = 10000
		aX = base.I32_div_u_s(aV, aW)
		cz = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(H)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cz)
		aY = aV - aX*aW
		aZ = 65535
		a0 = 100
		a1 = base.I32_div_u_s(aY&aZ, a0)
		cA = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(H)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cA)
		cB = int32(*(*uint16)(unsafe.Add(a, uint32((aY-a1*a0)&aZ<<(uint(H)%32))+uint32(_consts[9]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cB)
		i = b + 78
		goto a
	}
	cu = ab + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cu)
	aO = base.I32_rem_u_s(d, int32(1000000))
	aP = 10000
	aQ = base.I32_div_u_s(aO, aP)
	ac = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(ac)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cv)
	aR = aO - aQ*aP
	aS = 65535
	aT = 100
	aU = base.I32_div_u_s(aR&aS, aT)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(ac)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32((aR-aU*aT)&aS<<(uint(ac)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cx)
	i = b + 77
	goto a
N:
	cC = ad | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cC)
	a2 = base.I32_rem_u_s(d, int32(100000000))
	a3 = 1000000
	a4 = base.I32_div_u_s(a2, a3)
	I = 1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(I)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cD)
	a5 = a2 - a4*a3
	a6 = 10000
	a7 = base.I32_div_u_s(a5, a6)
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(I)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cE)
	a8 = a5 - a7*a6
	a9 = 65535
	ba = 100
	bb = base.I32_div_u_s(a8&a9, ba)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(I)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cF)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32((a8-bb*ba)&a9<<(uint(I)%32))+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cG)
	i = b + 79
	goto a
m:
	u = b + 24
	ae = 0
	c0 = m.G0
	v = c0 - 16
	m.G0 = v
	o = *(*int64)(unsafe.Add(a, uint32(G)))
	A = o & -4294967296
	if 18446743536838639616 <= uint64(o) {
		goto aa
	}
	if A == -541165879296 {
		goto ab
	}
	if 18446743528248705023 < uint64(o) {
		w = ae
		goto h
	}
	Q = base.F64_reinterpret_i64(o)
	if base.F64_gt(Q, float64(0)) == 0 {
		w = ae
		goto h
	}
	if base.F64_ge(Q, float64(255)) != 0 {
		w = 255
		goto h
	}
	J = base.I32_trunc_sat_f64_u(Q)
	bM = base.F64_sub(Q, base.F64_convert_i32_u(J))
	if base.F64_eq(bM, float64(0.5)) != 0 {
		goto ac
	}
	w = base.F64_gt(bM, float64(0.5)) + J
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(w)
i:
	aj = 1
o:
	m.G0 = v + 16
	if aj == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bv != 0 {
		goto ad
	}
	p = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5-16))))
	if c6&8 != 0 {
		l = p
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bJ&-4294967296 == -515396075520 {
		l = p
		goto d
	}
	bw = base.I32_wrap_i64(bJ)
	if bw == 0 {
		l = p
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(bw+40)))
	if base.B2i32(bK&8 == 0) == 0 {
		goto ae
	}
	if bK&16 == 0 {
		l = p
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if c7 != 0 {
		l = p
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if c8 != 0 {
		l = p
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c9 != 0 {
		l = 1
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	l = base.B2i32(da != 0)
d:
	bx = l
af:
	if bx != 0 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db-16))))
	if dc&8 == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(by)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df != 25489056 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if dg == 0 {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(by+16)))
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh)+8))))
	dj = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = *(*int32)(unsafe.Add(a, uint32(dl)))
	if base.B2i32(uint32(y) < 25493792)|base.B2i32(25494656 <= uint32(y)) != 0 {
		goto ag
	}
	bz = 25494368
	if uint32(y) < uint32(bz) {
		goto ah
	}
	bA = bz
ai:
	if uint32(y) < 25494080 {
		goto aj
	}
	bB = bA
ak:
	ak = base.I32_div_s(y-bB, int32(24))
	if base.B2i32(14 < uint32(ak))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ak)%32))&1 == 0) != 0 {
		goto al
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[37])))
	bC = dm
am:
	dn = base.I32_div_u_s(di-dj, bC)
	bD = dn
an:
	if uint32(bD) <= uint32(l4+d) {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+40)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(dp+l4+d))) = uint8(dq)
f:
	bE = 1
	bF = d + bE
	if l3 != bF {
		d = bF
		X = X + 2
		goto J
	}
	z = bE
	goto g
ao:
	m.StepsLeft = e - 1
	cV = m.T0[bo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aD, aC, G)
	a = m.M
	e = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	if cV != 0 {
		goto m
	}
	z = 0
	goto g
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if bo != 0 {
		goto ao
	}
	goto R
ap:
	if A == -489626271744 {
		goto aq
	}
	m.StepsLeft = e - 1
	c4 = Fn1672(m, l0, G, v+8)
	a = m.M
	e = m.StepsLeft
	if c4 != 0 {
		goto p
	}
	aj = 0
	goto o
aa:
	if base.B2i32(A == -532575944704)|base.B2i32(A == -523986010112) != 0 {
		w = ae
		goto h
	}
	if A != -515396075520 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(base.B2i32(base.I32_wrap_i64(o) != 0))
	goto i
ab:
	bp = base.I32_wrap_i64(o)
	bq = 0
	if bq < bp {
		goto ar
	}
	af = bq
as:
	if 255 <= af {
		goto at
	}
	br = af
au:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(br)
	goto i
ar:
	af = bp
	goto as
at:
	br = 255
	goto au
ac:
	c1 = J&1 + J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c1)
	goto i
p:
	R = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if base.F64_gt(R, float64(0)) == 0 {
		goto av
	}
	if base.F64_ge(R, float64(255)) != 0 {
		goto aw
	}
	L = base.I32_trunc_sat_f64_u(R)
	bN = base.F64_sub(R, base.F64_convert_i32_u(L))
	if base.F64_eq(bN, float64(0.5)) != 0 {
		goto ax
	}
	N = base.F64_gt(bN, float64(0.5)) + L
j:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	goto i
aq:
	ag = base.I32_wrap_i64(o)
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bs&16 == 0 {
		goto ay
	}
	K = ag
	x = bs
az:
	if x&2048 != 0 {
		al = base.F64_convert_i32_u(int32(uint32(x) >> 16))
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if x&64 != 0 {
		goto aA
	}
	ai = c3
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if x&1024 != 0 {
		goto aC
	}
	m.StepsLeft = e - 1
	dz = Fn1803(m, ai, bt)
	a = m.M
	e = m.StepsLeft
	al = dz
q:
	*(*float64)(unsafe.Add(a, uint32(v+8))) = al
	bu = 1
aD:
	if bu != 0 {
		goto p
	}
	aj = 0
	goto o
ay:
	m.StepsLeft = e - 1
	ah = Fn5955(m, ag, l0)
	a = m.M
	e = m.StepsLeft
	if ah != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
		K = ah
		x = c2
		goto az
	}
	bu = 0
	goto aD
aA:
	ai = K + 8
	goto aB
aC:
	m.StepsLeft = e - 1
	dy = Fn1801(m, ai, bt)
	a = m.M
	e = m.StepsLeft
	al = dy
	goto q
av:
	N = 0
	goto j
aw:
	N = 255
	goto j
ax:
	N = L&1 + L
	goto j
ad:
	bD = bv
	goto an
ae:
	bx = 1
	goto af
al:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bC = 1
	goto am
ah:
	bA = 25494080
	goto ai
aj:
	bB = 25493792
	goto ak
}
func Fn6258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var U, c, d, V, bp, W, bq, r, br, bs, bt, bu, bv, bw, X, Y int32
	var Z, aa, ab, s, ac, t, bx, ad, ae, af, e, f, ag, by, ah, bz int32
	var u, bA, bB, bC, bD, bE, bF, ai, aj, ak, al, am, v, an, w, bG int32
	var ao, ap, aq, g, h, ar, bH, as, bI, at, bJ, au, bK, x, bL, bM int32
	var bN, bO, av, aw, ax, ay, az, y, aA, z, bP, aB, aC, aD, i, j int32
	var aE, bQ, aF, bR, aG, bS, aH, bT, A, bU, bV, bW, bX, aI, aJ, aK int32
	var aL, aM, B, aN, C, bY, aO, aP, D, E, aQ, aR, aS, k, aT, aU int32
	var aV, aW, F, aX, l, G, aY, aZ, a0, a1, H, a2, a3, a4, a5, I int32
	var J, a6, n, K, a7, a8, a9, ba, L, bb, N, bc, bd, O, P, be int32
	var o, Q, bf, bg, bh, bi, R, bj, S, bk, bl int32
	var T, bm, p, bn, q, bo int64
	var bZ float32
	switch l1 {
	case 0, 1, 8:
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	default:
	case 11:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	O = l0
	P = l2
	be = l3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(P)))
	o = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if uint32(o) < 1023 {
		S = 0
		goto b
	}
	if 1082 < uint32(o) {
		S = 0
		goto b
	}
	Q = (o - 1023) & 65535
	bf = 52
	if 1076 <= uint32(o) {
		goto l
	}
	bo = int64(uint64(q) >> (uint(base.I64_extend_i32_u(bf-Q)) % 64))
m:
	bg = base.I32_wrap_i64(bo)
	bh = 1
	bi = bh << (uint(Q) % 32)
	if uint32(o) < 1031 {
		goto n
	}
	R = bg
o:
	if q < 0 {
		goto p
	}
	bj = R
q:
	S = bj
b:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(S)
	bl = be - bk
	if bl != 0 {
		O = O + bk
		P = P + 8
		be = bl
		goto k
	}
	goto a
h:
	I = l0
	J = l2
	a6 = l3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*float32)(unsafe.Add(a, uint32(J)))
	p = base.I64_reinterpret_f64(base.F64_promote_f32(bZ))
	n = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if uint32(n) < 1023 {
		N = 0
		goto c
	}
	if 1082 < uint32(n) {
		N = 0
		goto c
	}
	K = (n - 1023) & 65535
	a7 = 52
	if 1076 <= uint32(n) {
		goto s
	}
	bn = int64(uint64(p) >> (uint(base.I64_extend_i32_u(a7-K)) % 64))
t:
	a8 = base.I32_wrap_i64(bn)
	a9 = 1
	ba = a9 << (uint(K) % 32)
	if uint32(n) < 1031 {
		goto u
	}
	L = a8
v:
	if p < 0 {
		goto w
	}
	bb = L
x:
	N = bb
c:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(N)
	bd = a6 - bc
	if bd != 0 {
		I = I + bc
		J = J + 4
		a6 = bd
		goto r
	}
	goto a
j:
	D = l0
	E = l2
	aQ = l3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aS = aR << 16 & -2147483648
	k = aR & 32767
	if k != 0 {
		goto z
	}
	F = aS
A:
	aX = 0
	l = int32(uint32(F)>>20) & 2047
	if base.B2i32(uint32(l) < 1023)|base.B2i32(1082 < uint32(l)) == aX {
		goto B
	}
	a3 = aX
C:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(a3)
	a5 = aQ - a4
	if a5 != 0 {
		D = D + a4
		E = E + 2
		aQ = a5
		goto y
	}
	goto a
d:
	aD = l3 & 7
	if 8 <= uint32(l3) {
		goto D
	}
	aL = l0
	aM = l2
E:
	B = aL
	aN = aD
	C = aM
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bY)
	aO = 1
	aP = aN - aO
	if aP != 0 {
		B = B + aO
		aN = aP
		C = C + 2
		goto F
	}
	goto a
e:
	aq = l3 & 7
	if 8 <= uint32(l3) {
		goto G
	}
	ay = l0
	az = l2
H:
	y = ay
	aA = aq
	z = az
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bP)
	aB = 1
	aC = aA - aB
	if aC != 0 {
		y = y + aB
		aA = aC
		z = z + 2
		goto I
	}
	goto a
f:
	af = l3 & 7
	if 8 <= uint32(l3) {
		goto J
	}
	al = l0
	am = l2
K:
	v = al
	an = af
	w = am
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bG)
	ao = 1
	ap = an - ao
	if ap != 0 {
		v = v + ao
		an = ap
		w = w + 4
		goto L
	}
	goto a
g:
	U = l3 & 7
	if 8 <= uint32(l3) {
		goto M
	}
	aa = l0
	ab = l2
N:
	s = aa
	ac = U
	t = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bx)
	ad = 1
	ae = ac - ad
	if ae != 0 {
		s = s + ad
		ac = ae
		t = t + 4
		goto O
	}
	goto a
M:
	c = l0
	d = l2
	V = l3 & -8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
	W = 4
	bq = *(*int32)(unsafe.Add(a, uint32(d+W)))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bq)
	r = 8
	br = *(*int32)(unsafe.Add(a, uint32(d+r)))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(bw)
	X = c + r
	Y = d + 32
	Z = V - r
	if Z != 0 {
		c = X
		d = Y
		V = Z
		goto P
	}
	if U == 0 {
		goto a
	}
	aa = X
	ab = Y
	goto N
J:
	e = l0
	f = l2
	ag = l3 & -8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(by)
	ah = 4
	bz = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(bz)
	u = 8
	bA = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(e+ah))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(bF)
	ai = e + u
	aj = f + 32
	ak = ag - u
	if ak != 0 {
		e = ai
		f = aj
		ag = ak
		goto Q
	}
	if af == 0 {
		goto a
	}
	al = ai
	am = aj
	goto K
G:
	g = l0
	h = l2
	ar = l3 & -8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bH)
	as = 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+as))))
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(bI)
	at = 4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+at))))
	*(*uint8)(unsafe.Add(a, uint32(g+as))) = uint8(bJ)
	au = 6
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h+au))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(bK)
	x = 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	*(*uint8)(unsafe.Add(a, uint32(g+at))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	*(*uint8)(unsafe.Add(a, uint32(g+au))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(bO)
	av = g + x
	aw = h + 16
	ax = ar - x
	if ax != 0 {
		g = av
		h = aw
		ar = ax
		goto R
	}
	if aq == 0 {
		goto a
	}
	ay = av
	az = aw
	goto H
D:
	i = l0
	j = l2
	aE = l3 & -8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bQ)
	aF = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j+aF))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(bR)
	aG = 4
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j+aG))))
	*(*uint8)(unsafe.Add(a, uint32(i+aF))) = uint8(bS)
	aH = 6
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(j+aH))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(bT)
	A = 8
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
	*(*uint8)(unsafe.Add(a, uint32(i+aG))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(j+10))))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j+12))))
	*(*uint8)(unsafe.Add(a, uint32(i+aH))) = uint8(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j+14))))
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(bX)
	aI = i + A
	aJ = j + 16
	aK = aE - A
	if aK != 0 {
		i = aI
		j = aJ
		aE = aK
		goto S
	}
	if aD == 0 {
		goto a
	}
	aL = aI
	aM = aJ
	goto E
z:
	aT = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(k)))%32)) | int64(aS))
	if uint32(k) <= 1023 {
		goto T
	}
	aV = k
	aW = aT
U:
	F = aW + aV<<10
	goto A
T:
	aU = base.I32_clz(k) - 21
	aV = k << (uint(aU) % 32)
	aW = aT - aU<<20
	goto U
B:
	T = base.I64_extend_i32_u(F) << 32
	G = (l - 1023) & 65535
	aY = 52
	if 1076 <= uint32(l) {
		goto V
	}
	bm = int64(uint64(T) >> (uint(base.I64_extend_i32_u(aY-G)) % 64))
W:
	aZ = base.I32_wrap_i64(bm)
	a0 = 1
	a1 = a0 << (uint(G) % 32)
	if uint32(l) < 1031 {
		goto X
	}
	H = aZ
Y:
	if T < 0 {
		goto Z
	}
	a2 = H
aa:
	a3 = a2
	goto C
V:
	bm = T << (uint(base.I64_extend_i32_u(G-aY)) % 64)
	goto W
X:
	H = int32(int64(aZ&(a1-a0)) + int64(a1))
	goto Y
Z:
	a2 = 0 - H
	goto aa
s:
	bn = p << (uint(base.I64_extend_i32_u(K-a7)) % 64)
	goto t
u:
	L = int32(int64(a8&(ba-a9)) + int64(ba))
	goto v
w:
	bb = 0 - L
	goto x
l:
	bo = q << (uint(base.I64_extend_i32_u(Q-bf)) % 64)
	goto m
n:
	R = int32(int64(bg&(bi-bh)) + int64(bi))
	goto o
p:
	bj = 0 - R
	goto q
}
func Fn6259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, d, W, bq, X, br, r, bs, Y, bt, Z, bu, bv, bw, bx int32
	var aa, ab, ac, ad, ae, s, t, af, by, ag, ah, e, f, ai, bz, aj int32
	var bA, u, bB, ak, bC, al, bD, bE, bF, bG, am, an, ao, ap, aq, v int32
	var w, ar, bH, as, at, g, h, au, bI, av, bJ, aw, bK, ax, bL, x int32
	var bM, bN, bO, bP, ay, az, aA, aB, aC, y, z, aD, bQ, aE, aF, A int32
	var B, C, aG, bR, aH, aI, aJ, aK, aL, aM, aN, i, j, aO, bS, aP int32
	var bT, aQ, bU, aR, bV, D, bW, bX, bY, bZ, aS, E, F, aT, aU, aV int32
	var k, aW, aX, aY, aZ, G, a0, l, H, a1, a2, a3, a4, I, a5, a6 int32
	var a7, a8, J, K, a9, n, L, ba, bb, bc, bd, N, be, O, bf, P int32
	var Q, bg, o, R, bh, bi, bj, bk, S, bl, T, bm int32
	var U, bn, p, bo, q, bp int64
	var b0 float32
	switch l1 {
	case 0:
		goto d
	case 1, 8:
		goto e
	case 2, 3:
		goto a
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	default:
	case 11:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	P = l0
	Q = l2
	bg = l3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(Q)))
	o = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if uint32(o) < 1023 {
		T = 0
		goto b
	}
	if 1090 < uint32(o) {
		T = 0
		goto b
	}
	R = (o - 1023) & 65535
	bh = 52
	if 1076 <= uint32(o) {
		goto l
	}
	bp = int64(uint64(q) >> (uint(base.I64_extend_i32_u(bh-R)) % 64))
m:
	bi = base.I32_wrap_i64(bp)
	bj = 1
	bk = bj << (uint(R) % 32)
	if uint32(o) < 1039 {
		goto n
	}
	S = bi
o:
	if q < 0 {
		goto p
	}
	bl = S
q:
	T = bl
b:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(T)
	bm = bg - 1
	if bm != 0 {
		P = P + 2
		Q = Q + 8
		bg = bm
		goto k
	}
	goto a
h:
	J = l0
	K = l2
	a9 = l3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*float32)(unsafe.Add(a, uint32(K)))
	p = base.I64_reinterpret_f64(base.F64_promote_f32(b0))
	n = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if uint32(n) < 1023 {
		O = 0
		goto c
	}
	if 1090 < uint32(n) {
		O = 0
		goto c
	}
	L = (n - 1023) & 65535
	ba = 52
	if 1076 <= uint32(n) {
		goto s
	}
	bo = int64(uint64(p) >> (uint(base.I64_extend_i32_u(ba-L)) % 64))
t:
	bb = base.I32_wrap_i64(bo)
	bc = 1
	bd = bc << (uint(L) % 32)
	if uint32(n) < 1039 {
		goto u
	}
	N = bb
v:
	if p < 0 {
		goto w
	}
	be = N
x:
	O = be
c:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(O)
	bf = a9 - 1
	if bf != 0 {
		J = J + 2
		K = K + 4
		a9 = bf
		goto r
	}
	goto a
j:
	E = l0
	F = l2
	aT = l3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aV = aU << 16 & -2147483648
	k = aU & 32767
	if k != 0 {
		goto z
	}
	G = aV
A:
	a0 = 0
	l = int32(uint32(G)>>20) & 2047
	if base.B2i32(uint32(l) < 1023)|base.B2i32(1090 < uint32(l)) == a0 {
		goto B
	}
	a6 = a0
C:
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(a6)
	a8 = aT - 1
	if a8 != 0 {
		E = E + a7
		F = F + a7
		aT = a8
		goto y
	}
	goto a
d:
	A = (l3 - l1) & 7
	if A == 0 {
		goto D
	}
	B = l0
	C = l2
	aG = A
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(bR)
	aH = 1
	aI = C + aH
	aJ = B + 2
	aK = aG - aH
	if aK != 0 {
		B = aJ
		C = aI
		aG = aK
		goto E
	}
	aL = aJ
	aM = aI
	aN = l1 + A
F:
	if 4294967288 < uint32(l1-l3) {
		goto a
	}
	i = aL
	j = aM
	aO = l3 - aN
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bS)
	aP = 2
	bT = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+aP))) = uint16(bT)
	aQ = 4
	bU = int32(*(*int8)(unsafe.Add(a, uint32(j+aP))))
	*(*uint16)(unsafe.Add(a, uint32(i+aQ))) = uint16(bU)
	aR = 6
	bV = int32(*(*int8)(unsafe.Add(a, uint32(j+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+aR))) = uint16(bV)
	D = 8
	bW = int32(*(*int8)(unsafe.Add(a, uint32(j+aQ))))
	*(*uint16)(unsafe.Add(a, uint32(i+D))) = uint16(bW)
	bX = int32(*(*int8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(bX)
	bY = int32(*(*int8)(unsafe.Add(a, uint32(j+aR))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(bY)
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(bZ)
	aS = aO - D
	if aS != 0 {
		i = i + 16
		j = j + D
		aO = aS
		goto G
	}
	goto a
e:
	at = l3 & 7
	if 8 <= uint32(l3) {
		goto H
	}
	aB = l0
	aC = l2
I:
	y = aB
	z = aC
	aD = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bQ)
	aE = 1
	aF = aD - aE
	if aF != 0 {
		y = y + 2
		z = z + aE
		aD = aF
		goto J
	}
	goto a
f:
	ah = l3 & 7
	if 8 <= uint32(l3) {
		goto K
	}
	ap = l0
	aq = l2
L:
	v = ap
	w = aq
	ar = ah
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bH)
	as = ar - 1
	if as != 0 {
		v = v + 2
		w = w + 4
		ar = as
		goto M
	}
	goto a
g:
	V = l3 & 7
	if 8 <= uint32(l3) {
		goto N
	}
	ad = l0
	ae = l2
O:
	s = ad
	t = ae
	af = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(by)
	ag = af - 1
	if ag != 0 {
		s = s + 2
		t = t + 4
		af = ag
		goto P
	}
	goto a
N:
	c = l0
	d = l2
	W = l3 & -8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bq)
	X = 4
	br = *(*int32)(unsafe.Add(a, uint32(d+X)))
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(br)
	r = 8
	bs = *(*int32)(unsafe.Add(a, uint32(d+r)))
	*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(bs)
	Y = 12
	bt = *(*int32)(unsafe.Add(a, uint32(d+Y)))
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(bt)
	Z = 16
	bu = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*uint16)(unsafe.Add(a, uint32(c+r))) = uint16(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint16)(unsafe.Add(a, uint32(c+Y))) = uint16(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(bx)
	aa = c + Z
	ab = d + 32
	ac = W - r
	if ac != 0 {
		c = aa
		d = ab
		W = ac
		goto Q
	}
	if V == 0 {
		goto a
	}
	ad = aa
	ae = ab
	goto O
K:
	e = l0
	f = l2
	ai = l3 & -8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bz)
	aj = 4
	bA = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(bA)
	u = 8
	bB = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*uint16)(unsafe.Add(a, uint32(e+aj))) = uint16(bB)
	ak = 12
	bC = *(*int32)(unsafe.Add(a, uint32(f+ak)))
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(bC)
	al = 16
	bD = *(*int32)(unsafe.Add(a, uint32(f+al)))
	*(*uint16)(unsafe.Add(a, uint32(e+u))) = uint16(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint16)(unsafe.Add(a, uint32(e+ak))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(bG)
	am = e + al
	an = f + 32
	ao = ai - u
	if ao != 0 {
		e = am
		f = an
		ai = ao
		goto R
	}
	if ah == 0 {
		goto a
	}
	ap = am
	aq = an
	goto L
H:
	g = l0
	h = l2
	au = l3 & -8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bI)
	av = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+av))) = uint16(bJ)
	aw = 4
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h+av))))
	*(*uint16)(unsafe.Add(a, uint32(g+aw))) = uint16(bK)
	ax = 6
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+ax))) = uint16(bL)
	x = 8
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+aw))))
	*(*uint16)(unsafe.Add(a, uint32(g+x))) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h+ax))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(bP)
	ay = g + 16
	az = h + x
	aA = au - x
	if aA != 0 {
		g = ay
		h = az
		au = aA
		goto S
	}
	if at == 0 {
		goto a
	}
	aB = ay
	aC = az
	goto I
D:
	aL = l0
	aM = l2
	aN = l1
	goto F
z:
	aW = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(k)))%32)) | int64(aV))
	if uint32(k) <= 1023 {
		goto T
	}
	aY = k
	aZ = aW
U:
	G = aZ + aY<<10
	goto A
T:
	aX = base.I32_clz(k) - 21
	aY = k << (uint(aX) % 32)
	aZ = aW - aX<<20
	goto U
B:
	U = base.I64_extend_i32_u(G) << 32
	H = (l - 1023) & 65535
	a1 = 52
	if 1076 <= uint32(l) {
		goto V
	}
	bn = int64(uint64(U) >> (uint(base.I64_extend_i32_u(a1-H)) % 64))
W:
	a2 = base.I32_wrap_i64(bn)
	a3 = 1
	a4 = a3 << (uint(H) % 32)
	if uint32(l) < 1039 {
		goto X
	}
	I = a2
Y:
	if U < 0 {
		goto Z
	}
	a5 = I
aa:
	a6 = a5
	goto C
V:
	bn = U << (uint(base.I64_extend_i32_u(H-a1)) % 64)
	goto W
X:
	I = int32(int64(a2&(a4-a3)) + int64(a4))
	goto Y
Z:
	a5 = 0 - I
	goto aa
s:
	bo = p << (uint(base.I64_extend_i32_u(L-ba)) % 64)
	goto t
u:
	N = int32(int64(bb&(bd-bc)) + int64(bd))
	goto v
w:
	be = 0 - N
	goto x
l:
	bp = q << (uint(base.I64_extend_i32_u(R-bh)) % 64)
	goto m
n:
	S = int32(int64(bi&(bk-bj)) + int64(bk))
	goto o
p:
	bl = 0 - S
	goto q
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, d, W, bm, X, bn, r, bo, Y, bp, Z, bq, br, bs, bt int32
	var aa, ab, ac, ad, ae, s, t, af, bu, ag, ah, e, f, ai, bv, aj int32
	var bw, u, bx, ak, by, al, bz, bA, bB, bC, am, an, ao, ap, aq, v int32
	var w, ar, bD, as, at, g, h, au, bE, av, bF, x, bG, bH, bI, bJ int32
	var bK, bL, aw, ax, ay, az, aA, y, z, aB, bM, aC, aD, A, B, C int32
	var aE, bN, aF, aG, aH, aI, aJ, aK, aL, i, j, aM, bO, aN, bP, D int32
	var bQ, bR, bS, bT, bU, bV, aO, E, F, aP, aQ, aR, k, aS, aT, aU int32
	var aV, G, aW, l, H, aX, aY, aZ, a0, I, a1, a2, a3, J, K, a4 int32
	var n, L, a5, a6, a7, a8, N, a9, O, ba, bb, P, Q, bc, o, R int32
	var bd, be, bf, bg, S, bh, T, bi int32
	var U, bj, p, bk, q, bl int64
	var bW float32
	switch l1 {
	case 0:
		goto d
	case 1, 8:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4, 5:
		goto a
	case 6:
		goto h
	case 7:
		goto i
	default:
	case 11:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	P = l0
	Q = l2
	bc = l3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(Q)))
	o = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if uint32(o) < 1023 {
		T = 0
		goto b
	}
	if 1106 < uint32(o) {
		T = 0
		goto b
	}
	R = (o - 1023) & 65535
	bd = 52
	if 1076 <= uint32(o) {
		goto l
	}
	bl = int64(uint64(q) >> (uint(base.I64_extend_i32_u(bd-R)) % 64))
m:
	be = base.I32_wrap_i64(bl)
	bf = 1
	bg = bf << (uint(R) % 32)
	if uint32(o) < 1055 {
		goto n
	}
	S = be
o:
	if q < 0 {
		goto p
	}
	bh = S
q:
	T = bh
b:
	*(*int32)(unsafe.Add(a, uint32(P))) = T
	bi = bc - 1
	if bi != 0 {
		P = P + 4
		Q = Q + 8
		bc = bi
		goto k
	}
	goto a
h:
	J = l0
	K = l2
	a4 = l3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*float32)(unsafe.Add(a, uint32(K)))
	p = base.I64_reinterpret_f64(base.F64_promote_f32(bW))
	n = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if uint32(n) < 1023 {
		O = 0
		goto c
	}
	if 1106 < uint32(n) {
		O = 0
		goto c
	}
	L = (n - 1023) & 65535
	a5 = 52
	if 1076 <= uint32(n) {
		goto s
	}
	bk = int64(uint64(p) >> (uint(base.I64_extend_i32_u(a5-L)) % 64))
t:
	a6 = base.I32_wrap_i64(bk)
	a7 = 1
	a8 = a7 << (uint(L) % 32)
	if uint32(n) < 1055 {
		goto u
	}
	N = a6
v:
	if p < 0 {
		goto w
	}
	a9 = N
x:
	O = a9
c:
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = O
	bb = a4 - 1
	if bb != 0 {
		J = J + ba
		K = K + ba
		a4 = bb
		goto r
	}
	goto a
j:
	E = l0
	F = l2
	aP = l3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aR = aQ << 16 & -2147483648
	k = aQ & 32767
	if k != 0 {
		goto z
	}
	G = aR
A:
	aW = 0
	l = int32(uint32(G)>>20) & 2047
	if base.B2i32(uint32(l) < 1023)|base.B2i32(1106 < uint32(l)) == aW {
		goto B
	}
	a2 = aW
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	a3 = aP - 1
	if a3 != 0 {
		E = E + 4
		F = F + 2
		aP = a3
		goto y
	}
	goto a
d:
	A = (l3 - l1) & 7
	if A == 0 {
		goto D
	}
	B = l0
	C = l2
	aE = A
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	aF = 1
	aG = C + aF
	aH = B + 4
	aI = aE - aF
	if aI != 0 {
		B = aH
		C = aG
		aE = aI
		goto E
	}
	aJ = aH
	aK = aG
	aL = l1 + A
F:
	if 4294967288 < uint32(l1-l3) {
		goto a
	}
	i = aJ
	j = aK
	aM = l3 - aL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	aN = 4
	bP = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	*(*int32)(unsafe.Add(a, uint32(i+aN))) = bP
	D = 8
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(i+D))) = bQ
	bR = int32(*(*int8)(unsafe.Add(a, uint32(j+3))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bR
	bS = int32(*(*int8)(unsafe.Add(a, uint32(j+aN))))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bS
	bT = int32(*(*int8)(unsafe.Add(a, uint32(j+5))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = bT
	bU = int32(*(*int8)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = bU
	bV = int32(*(*int8)(unsafe.Add(a, uint32(j+7))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bV
	aO = aM - D
	if aO != 0 {
		i = i + 32
		j = j + D
		aM = aO
		goto G
	}
	goto a
e:
	at = l3 & 7
	if 8 <= uint32(l3) {
		goto H
	}
	az = l0
	aA = l2
I:
	y = az
	z = aA
	aB = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	aC = 1
	aD = aB - aC
	if aD != 0 {
		y = y + 4
		z = z + aC
		aB = aD
		goto J
	}
	goto a
f:
	ah = l3 & 7
	if 8 <= uint32(l3) {
		goto K
	}
	ap = l0
	aq = l2
L:
	v = ap
	w = aq
	ar = ah
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	as = ar - 1
	if as != 0 {
		v = v + 4
		w = w + 2
		ar = as
		goto M
	}
	goto a
g:
	V = l3 & 7
	if 8 <= uint32(l3) {
		goto N
	}
	ad = l0
	ae = l2
O:
	s = ad
	t = ae
	af = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	ag = af - 1
	if ag != 0 {
		s = s + 4
		t = t + 2
		af = ag
		goto P
	}
	goto a
N:
	c = l0
	d = l2
	W = l3 & -8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	X = 4
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c+X))) = bn
	r = 8
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d+X))))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = bo
	Y = 12
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c+Y))) = bp
	Z = 16
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d+r))))
	*(*int32)(unsafe.Add(a, uint32(c+Z))) = bq
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = br
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d+Y))))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bs
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d+14))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bt
	aa = c + 32
	ab = d + Z
	ac = W - r
	if ac != 0 {
		c = aa
		d = ab
		W = ac
		goto Q
	}
	if V == 0 {
		goto a
	}
	ad = aa
	ae = ab
	goto O
K:
	e = l0
	f = l2
	ai = l3 & -8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	aj = 4
	bw = int32(*(*int16)(unsafe.Add(a, uint32(f+2))))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = bw
	u = 8
	bx = int32(*(*int16)(unsafe.Add(a, uint32(f+aj))))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = bx
	ak = 12
	by = int32(*(*int16)(unsafe.Add(a, uint32(f+6))))
	*(*int32)(unsafe.Add(a, uint32(e+ak))) = by
	al = 16
	bz = int32(*(*int16)(unsafe.Add(a, uint32(f+u))))
	*(*int32)(unsafe.Add(a, uint32(e+al))) = bz
	bA = int32(*(*int16)(unsafe.Add(a, uint32(f+10))))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bA
	bB = int32(*(*int16)(unsafe.Add(a, uint32(f+ak))))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bB
	bC = int32(*(*int16)(unsafe.Add(a, uint32(f+14))))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bC
	am = e + 32
	an = f + al
	ao = ai - u
	if ao != 0 {
		e = am
		f = an
		ai = ao
		goto R
	}
	if ah == 0 {
		goto a
	}
	ap = am
	aq = an
	goto L
H:
	g = l0
	h = l2
	au = l3 & -8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	av = 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(g+av))) = bF
	x = 8
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(g+x))) = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+av))))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*int32)(unsafe.Add(a, uint32(g+28))) = bL
	aw = g + 32
	ax = h + x
	ay = au - x
	if ay != 0 {
		g = aw
		h = ax
		au = ay
		goto S
	}
	if at == 0 {
		goto a
	}
	az = aw
	aA = ax
	goto I
D:
	aJ = l0
	aK = l2
	aL = l1
	goto F
z:
	aS = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(k)))%32)) | int64(aR))
	if uint32(k) <= 1023 {
		goto T
	}
	aU = k
	aV = aS
U:
	G = aV + aU<<10
	goto A
T:
	aT = base.I32_clz(k) - 21
	aU = k << (uint(aT) % 32)
	aV = aS - aT<<20
	goto U
B:
	U = base.I64_extend_i32_u(G) << 32
	H = (l - 1023) & 65535
	aX = 52
	if 1076 <= uint32(l) {
		goto V
	}
	bj = int64(uint64(U) >> (uint(base.I64_extend_i32_u(aX-H)) % 64))
W:
	aY = base.I32_wrap_i64(bj)
	aZ = 1
	a0 = aZ << (uint(H) % 32)
	if uint32(l) < 1055 {
		goto X
	}
	I = aY
Y:
	if U < 0 {
		goto Z
	}
	a1 = I
aa:
	a2 = a1
	goto C
V:
	bj = U << (uint(base.I64_extend_i32_u(H-aX)) % 64)
	goto W
X:
	I = int32(int64(aY&(a0-aZ)) + int64(a0))
	goto Y
Z:
	a1 = 0 - I
	goto aa
s:
	bk = p << (uint(base.I64_extend_i32_u(L-a5)) % 64)
	goto t
u:
	N = int32(int64(a6&(a8-a7)) + int64(a8))
	goto v
w:
	a9 = 0 - N
	goto x
l:
	bl = q << (uint(base.I64_extend_i32_u(R-bd)) % 64)
	goto m
n:
	S = int32(int64(be&(bg-bf)) + int64(bg))
	goto o
p:
	bh = 0 - S
	goto q
}
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, c, aH, K, f, aI, aJ, L, aK, N, aL, aM, O, aN, aO, j int32
	var e, g, aP, aQ, P, v, aR, Q, R, aS, S, w, aT, x, aU, aV int32
	var T, U, aW, V, y, aX, W, X, aY, z, aZ, a0, Y, k, Z, aa int32
	var A, ab, B, a1, ac, ad, ae, a2, l, d, a3, a4, af, C, a5, ag int32
	var a6, a7, a8, a9, ba, ah, ai, bb, aj, h, n, ak, D, al, i, o int32
	var bc, am, an, ao, ap, aq, p, ar, as, at, E, au, av, F, q, r int32
	var s, bd, aw, ax, ay, G, az, aA, t, aB, aC, be, H, I, J, aD int32
	var u, bf, aE, bg, aF, bh, bi, bj int32
	var bk, bl, bm int64
	_, _, _, _ = aR, aT, aX, aZ
	aG = m.G0
	c = aG - 1024
	m.G0 = c
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aH != 1 {
		goto b
	}
	K = 7
	f = l1 & K
	if f == K {
		goto i
	}
	L = f
j:
	if L == 2 {
		goto k
	}
l:
	if f == 7 {
		goto m
	}
	O = f
n:
	if O == 4 {
		goto o
	}
p:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aO == 1 {
		goto q
	}
	l = 0
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 7 {
		goto s
	}
	af = f
t:
	switch af {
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
	default:
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 12:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8610817
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 1024
	m.StepsLeft = b
	return 1
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[11])))
	L = aJ
	goto j
k:
	aK = *(*int32)(unsafe.Add(a, uint32(l1&-8)))
	N = 33032
	if aK&N == N {
		goto b
	}
	goto l
m:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[11])))
	O = aM
	goto n
o:
	aN = *(*int32)(unsafe.Add(a, uint32(l1&-8)+4))
	if uint32(aN) < 15 {
		goto b
	}
	goto p
f:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bj)
	goto b
q:
	j = m.G0
	e = j + -64
	m.G0 = e
	g = l0 + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aP == 1 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q != 0 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x != 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != -1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2
	W = 16
	X = j + -48
	aY = m.G0
	z = aY - W
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	m.StepsLeft = b - 1
	aZ = Fn996(m, c, 1024, 8452465, X)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + W
c:
	m.G0 = e - -64
	m.StepsLeft = b - 1
	a0 = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	Y = a0 + 1
	if Y < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, Y<<1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	Z = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa != 0 {
		goto K
	}
	ae = Z
L:
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(k+ae<<1))) = uint16(a2)
	l = k
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	aQ = m.G0
	P = 16
	v = aQ - P
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	m.StepsLeft = b - 1
	aR = Fn996(m, c, 1024, 8452092, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + P
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	R = j + -16
	aS = m.G0
	S = 16
	w = aS - S
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = R
	m.StepsLeft = b - 1
	aT = Fn996(m, c, 1024, 8452054, R)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + S
	goto c
I:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32))(m, x, g, l2, c, 1024)
	a = m.M
	b = m.StepsLeft
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l2
	U = j + -32
	aW = m.G0
	V = 16
	y = aW - V
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	m.StepsLeft = b - 1
	aX = Fn996(m, c, 1024, 8539394, U)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + V
	goto c
K:
	A = Z
	ab = aa
	B = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.I32_extend8_s(ab)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(a1)
	ac = A + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A+(c|1)))))
	if ad != 0 {
		A = ac
		ab = ad
		B = B + 2
		goto M
	}
	ae = ac
	goto L
a:
	bk = *(*int64)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == bb {
		goto N
	}
	aE = ai
O:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = bg + aE<<4
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh + 1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25488912
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25456096
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25513152
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25457416
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25455536
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25489232
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25489168
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25488976
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25515932
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
u:
	C = l1 & -8
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if a7&16 == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+328))
	if ah == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, c, C)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25488088
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25493372
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 & -8
	goto a
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[11])))
	af = a4
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 25491372
	goto a
P:
	if l != 0 {
		goto Q
	}
R:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bi)
	goto b
N:
	aj = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != d+16 {
		goto S
	}
	ak = 0
	m.StepsLeft = b - 1
	D = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if D == ak {
		u = ak
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al == 0 {
		goto h
	}
	i = h
	o = D
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	am = 8
	bl = *(*int64)(unsafe.Add(a, uint32(i+am)))
	*(*int64)(unsafe.Add(a, uint32(o+am))) = bl
	an = 16
	ao = i + an
	if uint32(ao) < uint32(h+al<<4) {
		i = ao
		o = o + an
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aq
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if ar != 0 {
		goto V
	}
W:
	as = p + 16
	if uint32(as) < uint32(aq+ap<<4) {
		p = as
		goto U
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = D
X:
	aD = 1
Y:
	u = aD
d:
	if u == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = bf
	goto O
e:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto X
Z:
	E = 1
	au = 0
	av = n << 5
	F = n<<(uint(E)%32) | base.B2i32(15 < uint32(E<<(uint(au-base.I32_clz(av-E))%32)-av))
	m.StepsLeft = b - 1
	q = Fn1061(m, F<<4)
	a = m.M
	b = m.StepsLeft
	if q == au {
		aD = aj
		goto Y
	}
	r = aj
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = h + r
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aw = r + q
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd
	ax = 8
	bm = *(*int64)(unsafe.Add(a, uint32(s+ax)))
	*(*int64)(unsafe.Add(a, uint32(aw+ax))) = bm
	ay = 16
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = G + az<<4
	if uint32(s+ay) < uint32(aA) {
		r = r + ay
		goto aa
	}
	if az == 0 {
		goto ab
	}
	t = G
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if aB != 0 {
		goto ad
	}
ae:
	aC = t + 16
	if uint32(aC) < uint32(aA) {
		t = aC
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	H = be
	I = q
	J = F
	goto e
af:
	m.StepsLeft = b - 1
	at = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		H = h
		I = at
		J = 1
		goto e
	}
	u = 0
	goto d
S:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == 0 {
		goto af
	}
	if uint32(n) < 67108864 {
		goto Z
	}
	u = 0
	goto d
V:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto W
ab:
	H = G
	I = q
	J = F
	goto e
ad:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a9, e, R, S, ba, T, U, V, f, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, v, G, w, x, aw, H, bb, ax, ay, y, p, bc int32
	var az, aA, bd, I, be, bf, bg, bh, aB, bi, z, J, A, bj, aC, K int32
	var aD, bk, aE, bl, k, aF, bm, q, B, aG, i, l, r, aH, L, aI int32
	var aJ, aK, aL, N, aM, aN, C, s, aO, D, aP, t, bn, bo, O, aQ int32
	var aR, aS, bp, h, j, u, n, o, bq, br, aT, aU, bs, P, aV, bt int32
	var Q, bu, bv, bw, bx, aW, by, aX, bz, bA, aY, bB, aZ, bC, a0, bD int32
	var a1, bE, a2, bF, a3, bG, a4, bH, a5, bI, a6, bJ, g, bK, bL, a7 int32
	var bM, E, bN, a8, bO, F, bP, d int32
	c = l2
	a9 = m.G0
	e = a9 - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(c)
	R = l0 + 44
	S = l0 + 4
	switch l3 {
	case 0:
		goto e
	case 1, 3:
		goto f
	case 2:
		goto g
	default:
	}
	aX = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = bz + bA
	if c == aX {
		g = aY
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aZ = bB + aY
	if c == 2 {
		g = aZ
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = bC + aZ
	if c == 3 {
		g = a0
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = bD + a0
	if c == 4 {
		g = a1
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = bE + a1
	if c == 5 {
		g = a2
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = bF + a2
	if c == 6 {
		g = a3
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a4 = bG + a3
	if c == 7 {
		g = a4
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a5 = bH + a4
	if c == 8 {
		g = a5
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a6 = bI + a5
	if c == 9 {
		g = a6
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = bJ + a6
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = aX
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	a8 = 10
	bO = m.G0
	F = bO - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	m.StepsLeft = b - 1
	bP = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bP
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = 0
	goto a
j:
	a7 = 10
	bM = m.G0
	E = bM - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	m.StepsLeft = b - 1
	bN = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bN
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+73)) = uint8(bL)
	d = 0
	goto a
e:
	z = l3
	J = l4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bj == 0 {
		goto m
	}
	aC = 0
	K = A + 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC + 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bk != 0 {
		aC = aD
		K = K + 2
		goto n
	}
	aE = aD
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A + aE<<1
	bl = m.G0
	k = bl - 16
	m.G0 = k
	aF = e + 4
	bm = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	B = bm - q
	if 2 <= uint32(B) {
		goto p
	}
	D = 0
q:
	aP = z << 2
	m.StepsLeft = b - 1
	t = Fn1061(m, D+1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = int32(uint32(B) >> 1)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	if q != 0 {
		goto s
	}
	O = 2
t:
	aQ = k + 12
	aR = 8
	aS = k + aR
	bp = m.G0
	h = bp - 16
	m.G0 = h
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fn322(m, h+aR, O, j, t, u)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != j {
		goto u
	}
	aT = n
	aU = j
v:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = h + 16
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(t+D))) = uint8(bs)
w:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = t
	m.G0 = k + 16
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P == 0 {
		goto i
	}
	if z == 10 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aP+S))) = P
	aV = aP + R
	m.StepsLeft = b - 1
	bt = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt
	Q = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	bv = bu | Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+86)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw + bx
	aW = z + Q
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(aW) < uint32(by) {
		z = aW
		J = J + 4
		goto l
	}
	d = Q
	goto a
g:
	v = 0
	G = l4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	x = Fn1018(m, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto y
	}
	aw = x
	H = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ax = aw + int32(uint32(bb)>>7)
	ay = H + 1
	if uint32(ay) < uint32(x+w) {
		aw = ax
		H = ay
		goto z
	}
	y = ax
A:
	m.StepsLeft = b - 1
	p = Fn1061(m, y+1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	m.StepsLeft = b - 1
	Fn317(m, w, e+4, p, e+12)
	a = m.M
	b = m.StepsLeft
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(y+p))) = uint8(bc)
	if v == 10 {
		goto j
	}
	az = v << 2
	*(*int32)(unsafe.Add(a, uint32(S+az))) = p
	aA = az + R
	m.StepsLeft = b - 1
	bd = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd
	I = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	bf = be | I
	*(*uint8)(unsafe.Add(a, uint32(l0)+86)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + bh
	aB = v + I
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(aB) < uint32(bi) {
		v = aB
		G = G + 4
		goto x
	}
	d = I
	goto a
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	m.StepsLeft = b - 1
	U = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U
	V = ba + U
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	f = 1
	if c == f {
		d = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	m.StepsLeft = b - 1
	X = Fn1018(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X
	Y = V + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	if uint32(c) < 3 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	m.StepsLeft = b - 1
	aa = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aa
	ab = Y + aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	if c == 3 {
		d = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	m.StepsLeft = b - 1
	ad = Fn1018(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ad
	ae = ab + ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	if uint32(c) < 5 {
		d = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	m.StepsLeft = b - 1
	ag = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ag
	ah = ae + ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	if c == 5 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	m.StepsLeft = b - 1
	aj = Fn1018(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aj
	ak = ah + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	if uint32(c) < 7 {
		d = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al
	m.StepsLeft = b - 1
	am = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	an = ak + am
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	if c == 7 {
		d = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	m.StepsLeft = b - 1
	ap = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ap
	aq = an + ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	if uint32(c) < 9 {
		d = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	m.StepsLeft = b - 1
	as = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = as
	at = aq + as
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	if c == 9 {
		d = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = au
	m.StepsLeft = b - 1
	av = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = at + av
	d = f
	goto a
y:
	y = 0
	goto A
m:
	aE = 0
	goto o
p:
	aG = q + B&-2
	i = q
	l = int32(uint32(B) >> 1)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(r) < 128 {
		C = i
		s = l
		goto c
	}
	if r&63488 != 55296 {
		goto C
	}
	aH = 56320
	if r&aH != aH {
		goto D
	}
E:
	C = i
	s = l + 2
c:
	aO = C + 2
	if uint32(aO) < uint32(aG) {
		i = aO
		l = s
		goto B
	}
	D = s
	goto q
F:
	C = i
	s = l + 2
	goto c
d:
	N = int32(uint32(aK) >> 11)
	aM = aL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM + 1
	if N != 0 {
		N = int32(uint32(N) >> 5)
		aM = aN
		goto G
	}
	C = aJ
	s = aN
	goto c
C:
	aJ = i
	aK = r
	aL = l
	goto d
H:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aI&64512 != 56320 {
		goto F
	}
	aJ = L
	aK = r<<10 + aI - 56613888
	aL = l - 1
	goto d
D:
	L = i + 2
	if L != aG {
		goto H
	}
	goto E
r:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(bo)
	goto w
s:
	O = q
	goto t
I:
	m.StepsLeft = b - 1
	Fn226(m, n, u, u, 21522396)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn226(m, o, j, j, 21522412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(j) < uint32(o) {
		goto J
	}
	if uint32(u) < uint32(n) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn323(m, h, O+o<<1, j-o, t+n, u-n)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = bq + n
	aU = br + o
	goto v
}
func Fn6654(m *base.Module, l0 int32, l1 int32) {
	var bQ uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, d, ao, bS, bT, bU, bV, bW, bX, B, bY, ap, aq, ar, bZ, as int32
	var f, q, at, b0, r, b1, b2, au, av, N, b3, b4, b5, b6, b7, b8 int32
	var b9, aw, ca, cb, cc, cd, ce, cf, cg, ch, ci, h, ax, cj, n, C int32
	var D, O, ay, az, y, aA, P, ck, aB, aC, E, cl, aD, cm, cn, Q int32
	var co, cp, cq, cr, cs, s, aE, ct, cu, R, aF, aG, t, o, aH, cv int32
	var aI, aJ, cw, cx, aK, cy, cz, aL, cA, cB, cC, cD, S, cE, cF, aM int32
	var cG, cH, l, T, cI, cJ, F, cK, aN, aO, aP, G, aQ, u, cL, cM int32
	var cN, cO, cP, aR, aS, U, cQ, cR, cS, cT, cU, cV, cW, aT, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, aU, c6, i, c7, c8, aV, V, W, c9 int32
	var aW, aX, aY, aZ, a0, g, v, a1, da, e, db, dc, a2, a3, X, dd int32
	var de, df, dg, dh, di, dj, a4, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, a5, dv, a6, a7, a8, c, dw, a9, dx, Y, dy, dz, dA, ba int32
	var bb, bc, bd, be, dB, z, dC, bf, bg, bh, dD, bi, j, bj, bk, bl int32
	var w, bm, dE, dF, Z, bn, bo, x, p, bp, k, aa, H, bq, dG, br int32
	var bs, I, dH, bt, bu, bv, bw, ab, ac, ad, ae, af, dI, ag, J, dJ int32
	var ah, ai, dK, bx, aj, by, dL, dM, dN, dO, bz, dP, bA, dQ, K, dR int32
	var dS, bB, bC, dT, dU, bD, dV, dW, bE, dX, dY, dZ, d0, ak, d1, d2 int32
	var bF, d3, bG, d4, L, d5 int32
	var bH, al, bI, bJ, d6, bK, bL, A, am, bM, bN, bO int64
	var bP, an float64
	_, _, _, _, _, _, _ = cs, cE, cG, dt, dJ, d1, d3
	bR = m.G0
	d = bR - 32
	m.G0 = d
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ao {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if ao == 3 {
		goto y
	}
i:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = 0
	d4 = m.G0
	L = d4 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	m.StepsLeft = b - 1
	d5 = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = d5
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+776))
	ap = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	aq = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	m.StepsLeft = b - 1
	ar = Fn1044(m, ap)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto z
	}
	cv = m.G1
	aI = 40
	*(*int32)(unsafe.Add(a, uint32(cv+aI))) = ar
	aJ = 8530256
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw+aI)))
	m.StepsLeft = b - 1
	aK = Fn927(m, cx)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	if cy < 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cz = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aL = cz
B:
	cA = *(*int32)(unsafe.Add(a, _consts[13]))
	cB = *(*int32)(unsafe.Add(a, _consts[14]))
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if cC == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	cD = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	cE = Fn985(m, aJ, cD, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, S)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	cF = Fn1018(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	cG = Fn985(m, aK, cF, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cB
	*(*int32)(unsafe.Add(a, _consts[13])) = cA
	if base.B2i32(aL == 0) == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW&-1048576)+4))
	B = bX
	goto e
x:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bU
	goto e
w:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	B = bT
	goto e
y:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bV
	goto e
F:
	dS = m.G1
	bB = 40
	*(*int32)(unsafe.Add(a, uint32(dS+bB))) = ai
	bC = 8530192
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT+bB)))
	m.StepsLeft = b - 1
	bD = Fn927(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	if dV < 0 {
		goto G
	}
	m.StepsLeft = b - 1
	dW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bE = dW
H:
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	dY = *(*int32)(unsafe.Add(a, _consts[14]))
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if dZ == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	d0 = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	d1 = Fn985(m, bC, d0, 1, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ak)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	d2 = Fn1018(m, bD)
	a = m.M
	b = m.StepsLeft
	bF = 25925896
	m.StepsLeft = b - 1
	d3 = Fn985(m, bD, d2, 1, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = dY
	*(*int32)(unsafe.Add(a, _consts[13])) = dX
	if base.B2i32(bE == 0) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dQ = m.G0
	K = dQ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	m.StepsLeft = b - 1
	dR = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = dR
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = 0
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = H & 128
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	br = H & 15
	if br == aa {
		ac = aa
		ad = aa
		goto k
	}
	bs = m.G1
	I = bs + 52
	dH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dH != bt&1073741823 {
		ah = 63
		goto l
	}
	if H&3 != 1 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bu == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bu - 1
	ai = 0
M:
	if ai != 0 {
		goto F
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dK != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq != bA {
		goto P
	}
Q:
	m.G0 = d + 32
	m.StepsLeft = b
	return
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if aN == 0 {
		goto m
	}
	aO = l0 + 328
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	G = aP
	aQ = aP + aN<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	if cN != 4 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch cO {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		goto i
	}
V:
	cJ = m.G0
	F = cJ - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	m.StepsLeft = b - 1
	cK = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = cK
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cH = m.G0
	l = cH - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8513152
	T = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, T, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	cI = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, cI, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = T
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+376)))
	if bZ != 1 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if as == 0 {
		goto p
	}
	f = 0
	q = as
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = f << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = *(*int32)(unsafe.Add(a, uint32(at+b0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch b1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
		goto i
	}
ac:
	goto p
b:
	aH = t + 1
	if uint32(aH) < uint32(o) {
		f = aH
		q = o
		goto X
	}
	goto ac
f:
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if ax == cj {
		goto ad
	}
	aD = ax
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, uint32(cm+aD<<2))) = r
	cn = *(*int32)(unsafe.Add(a, uint32(h)+112))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = cn + Q
	co = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(co-32)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp&-1048576)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+776))
	cs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cr)+444)), base.Ui32(Q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s-Q != f {
		goto af
	}
	R = s
ag:
	if R == 0 {
		goto d
	}
	aF = 1
	aG = R - aF
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aG
	t = f - aF
	o = aG
	goto b
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(r+24)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg-32)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch&-1048576)+4))
	if cf != ci {
		t = f
		o = q
		goto b
	}
	goto f
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(r+24)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8-32)))
	aw = b9 & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ca != cb {
		t = f
		o = q
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if cc == ce {
		goto f
	}
	t = f
	o = q
	goto b
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(r+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5-32)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6&-1048576)+32))
	if b4 == b7 {
		goto f
	}
	t = f
	o = q
	goto b
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = r + 24
	av = au
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(av)))
	if N == au {
		t = f
		o = q
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N-32)))
	if b3 != b2 {
		av = N
		goto ah
	}
	goto f
ad:
	n = h + 108
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == h+120 {
		y = 2
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if D == 0 {
		y = 1
		goto r
	}
	if 268435455 < uint32(D) {
		goto ai
	}
	O = 1
	ay = 3
	az = D << (uint(ay) % 32)
	y = D<<(uint(O)%32) | base.B2i32(uint32(ay) < uint32(O<<(uint(0-base.I32_clz(az-O))%32)-az))
r:
	aA = y << 2
	if h+120 == C {
		goto aj
	}
	m.StepsLeft = b - 1
	aC = Fn1064(m, C, aA)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
al:
	E = 1
n:
	if E == 0 {
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	aD = cl
	goto ae
ai:
	E = 0
	goto n
aj:
	m.StepsLeft = b - 1
	P = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = ck << 2
	if aB != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	goto al
am:
	E = 0
	goto n
an:
	base.MemoryCopy(m, P, C, aB)
	goto ao
ak:
	E = 0
	goto n
af:
	if s == 0 {
		goto d
	}
	if uint32(s) <= uint32(f) {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(aE+s<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(aE+at))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	R = cu
	goto ag
A:
	aL = 0
	goto B
D:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto E
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a0 == 0 {
		goto j
	}
	g = 0
	v = a0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = g << 2
	da = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = *(*int32)(unsafe.Add(a, uint32(a1+da)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch db {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	default:
		goto i
	}
au:
	goto m
a:
	aZ = G + 4
	if aZ != aQ {
		G = aZ
		goto q
	}
	goto au
g:
	bH = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bH
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c6 = m.G0
	i = c6 - 32
	m.G0 = i
	al = *(*int64)(unsafe.Add(a, uint32(d+24)))
	if al == bH {
		goto av
	}
	bI = 0
	if bI < al {
		goto aw
	}
	bJ = bI
ax:
	bP = base.F64_div(base.F64_convert_i64_u(bJ), float64(1e+09))
	an = float64(1000)
	d6 = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(bP, an), an), an)), int64(1000000000))
	m.StepsLeft = b - 1
	c8 = Fn914(m, 25349928, i+16)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		goto ay
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if 1000000000 <= aV {
		goto az
	}
	V = aV + base.I32_wrap_i64(d6)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	bK = base.I64_trunc_sat_f64_s(bP)
	bL = *(*int64)(unsafe.Add(a, uint32(i)+16))
	A = bL + bK
	W = base.B2i32(bK < 0) ^ base.B2i32(A < bL)
	if 1000000000 <= V {
		goto aA
	}
	if W != 0 {
		goto s
	}
	bO = A
aB:
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	m.StepsLeft = b - 1
	aW = Fn1039(m, aO, aU, i)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto t
	}
	if aW != 73 {
		goto aC
	}
t:
	m.G0 = i + 32
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if aY != 0 {
		G = aX
		aQ = aX + aY<<2
		goto q
	}
	goto m
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3-32)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4&-1048576)+32))
	if c2 != c5 {
		goto a
	}
	goto g
T:
	cV = *(*int32)(unsafe.Add(a, uint32(u+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV-32)))
	aT = cW & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cX != cY {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if cZ == c1 {
		goto g
	}
	goto a
U:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(u+24)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS-32)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT&-1048576)+4))
	if cR != cU {
		goto a
	}
	goto g
R:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = u + 24
	aS = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if U == aR {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U-32)))
	if cQ != cP {
		aS = U
		goto aD
	}
	goto g
aC:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	c7 = Fn1040(m, aO, aU)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bJ = al
	goto ax
aA:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V - 1000000000
	am = A + 1
	c9 = base.B2i32(am < A)
	if W|c9 != 0 {
		goto s
	}
	if am < A {
		goto aE
	}
	bM = am
aF:
	if W != 0 {
		goto aG
	}
	bN = bM
aH:
	bO = bN
	goto aB
aE:
	bM = 0
	goto aF
aG:
	bN = 1
	goto aH
c:
	bp = x + 1
	if uint32(bp) < uint32(p) {
		g = bp
		v = p
		goto ap
	}
	goto j
h:
	dt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bY)+444)), base.Ui32(int32(1))))
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(du))) = a5
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dv
	a6 = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = e + 24
	if a7 != a8 {
		goto aI
	}
aJ:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j != 0 {
		goto aK
	}
aL:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w-1 != g {
		goto aM
	}
	Z = w
aN:
	if Z == 0 {
		goto d
	}
	bn = 1
	bo = Z - bn
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bo
	x = g - bn
	p = bo
	goto c
at:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq-32)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr&-1048576)+4))
	if dp != ds {
		x = g
		p = v
		goto c
	}
	goto h
as:
	di = *(*int32)(unsafe.Add(a, uint32(e+24)))
	dj = *(*int32)(unsafe.Add(a, uint32(di-32)))
	a4 = dj & -1048576
	dk = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dk != dl {
		x = g
		p = v
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if dm == do {
		goto h
	}
	x = g
	p = v
	goto c
ar:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(e+24)))
	dg = *(*int32)(unsafe.Add(a, uint32(df-32)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg&-1048576)+32))
	if de == dh {
		goto h
	}
	x = g
	p = v
	goto c
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = e + 24
	a3 = a2
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(a3)))
	if X == a2 {
		x = g
		p = v
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(X-32)))
	if dd != dc {
		a3 = X
		goto aO
	}
	goto h
aI:
	c = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a9 = c - 32
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if Y&3 != 0 {
		goto u
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+37)))
	if dy != 3 {
		goto u
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+37)) = uint8(dz)
u:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2632)))
	if dA != 0 {
		goto aQ
	}
aR:
	if dw != 0 {
		goto aS
	}
	z = a9
aT:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1904)))
	if dC != 0 {
		goto aU
	}
aV:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi != a8 {
		c = bi
		goto aP
	}
	goto aJ
aQ:
	m.StepsLeft = b - 1
	Fn4367(m, c+2596)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+2576))
	if ba != 8 {
		goto aW
	}
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+2436))
	if bb != c+2448 {
		goto aY
	}
aZ:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+2168))
	if bc != c+2180 {
		goto a0
	}
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+2092))
	if bd != c+2104 {
		goto a2
	}
a3:
	be = *(*int32)(unsafe.Add(a, uint32(c)+1944))
	if be != c+1956 {
		goto a4
	}
a5:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2632)) = uint8(dB)
	goto aR
aW:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto a5
aS:
	z = 0
	goto aT
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+1856))
	if bf != 4 {
		goto a6
	}
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	if bg != z+1408 {
		goto a8
	}
a9:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+860))
	if bh != z+904 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn4725(m, c+16)
	a = m.M
	b = m.StepsLeft
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1904)) = uint8(dD)
	goto aV
a6:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto bb
aK:
	m.StepsLeft = b - 1
	Fn2610(m, j)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	if bj != 0 {
		goto bc
	}
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	if bk != 0 {
		goto be
	}
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if bl != 0 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto aL
bc:
	m.StepsLeft = b - 1
	Fn2133(m, bj)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2133(m, bk)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2133(m, bl)
	a = m.M
	b = m.StepsLeft
	goto bh
aM:
	if w == 0 {
		goto d
	}
	if uint32(w) <= uint32(g) {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dE = *(*int32)(unsafe.Add(a, uint32(bm+w<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(bm+a1))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Z = dF
	goto aN
l:
	ai = ah
	goto M
k:
	ae = k + 4
bi:
	bQ++
	if bQ&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	dI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(ac)))
	if af != dI {
		goto bi
	}
	ag = 0
	if base.B2i32(br == ag)|base.B2i32(bq == ag) == ag {
		goto bj
	}
bk:
	J = 0
	if base.B2i32(dG == J)&base.B2i32(J <= af) != 0 {
		ah = J
		goto l
	}
	dJ = base.AtomicNotify(m, ae, int32(0), int32(1))
	ah = J
	goto l
o:
	if bq != 0 {
		goto bl
	}
bm:
	bv = bt << 1 & (H << 29) >> 31 & 2147483647
	bw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab
	if ab == bs+124 {
		ac = bv
		ad = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = bw
	ac = bv
	ad = I
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = k + 16
	goto bm
bj:
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = 0
	goto bk
N:
	bx = 0
	aj = bx
	by = bx
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+aj)))
	dN = *(*int32)(unsafe.Add(a, _consts[38]))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+324))
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32))(m, dM)
	a = m.M
	b = m.StepsLeft
	bz = by + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bz) < uint32(dP) {
		aj = aj + 4
		by = bz
		goto bn
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto Q
G:
	bE = 0
	goto H
J:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b, aq, y, z, A, ar, as, at, B, h, d, j, au, av, k int32
	var aw, l, ax, C, ay, az, aA, aB, aC, n, D, aD, o, aE, aF, E int32
	var F, G, aG, aH, aI, H, I, aJ, aK, J, aL, aM, aN, aO, aP, aQ int32
	var K, p, L, aR, q, aS, N, aT, aU, aV, O, aW, P, aX, aY, aZ int32
	var a0, Q, a1, R, a2, S, T, a3, r, U, a4, a5, a6, a7, V, a8 int32
	var W, a9, s, f, ba, bb, t, bc, bd, be, bf, u, bg, bh, X, Y int32
	var bi, bj, bk, Z, aa, ab, bl, bm, bn, ac, bo, bp, bq, br, ad, bs int32
	var ae, i, bt, af, bu, ag, ah, bv, ai, bw, e, v, bx, by, bz, bA int32
	var bB, g, bC, bD int32
	var aj, bE, w, bF, ak, al, bG, x, am, an, ao, bH, bI int64
	_ = a8
	ap = m.G0
	b = ap - 144
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16 | y
	aj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25515788
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	z = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	B = at | y
	h = b + 40
	d = A
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&16 == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av&8 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if l == 0 {
		n = k
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ax == 0 {
		n = k
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if C == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	m.StepsLeft = c - 1
	aA = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, az, B, d)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = aC
g:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D != 0 {
		d = D
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
k:
	m.StepsLeft = c - 1
	bB = Fn6867(m, l0, b+32, l1, l2)
	a = m.M
	c = m.StepsLeft
	g = bB
c:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	m.G0 = b + 144
	m.StepsLeft = c
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE | -498216206336
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	E = b + 68
	F = b + 80
	G = b + 140
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	aJ = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, G, F, E, h)
	a = m.M
	c = m.StepsLeft
	J = aJ
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	K = 0
	if J == K {
		g = K
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if w&-17179869184 == -532575944704 {
		goto k
	}
	if w&-4294967296 != -498216206336 {
		goto d
	}
	p = base.I32_wrap_i64(w)
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aS&48 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if O == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if aW != 0 {
		goto e
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	if l1 == 3 {
		goto n
	}
	S = P
	T = 8463970
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(S) | -498216206336
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, b+80, b+140)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto p
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	g = 0
	goto c
h:
	m.StepsLeft = c - 1
	aK = Fn6978(m, l0, G, F, E, h)
	a = m.M
	c = m.StepsLeft
	J = aK
	goto l
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[40])))
	if l1 == 4 {
		goto r
	}
	V = 316
s:
	a8 = base.B2i32(l1 == 3)
	if l1 == 3 {
		goto t
	}
	W = V
u:
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(a7+W))))
	ak = bF | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 92
	al = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	f = b + 72
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(ba-16))) = bG
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bb-8))) = x
	if x&-4294967296 != -498216206336 {
		goto f
	}
	t = base.I32_wrap_i64(x)
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+6)))
	if bf&2 == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	if am&-4294967296 != -498216206336 {
		goto a
	}
	u = base.I32_wrap_i64(am)
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	if base.B2i32(X != 25515568)&base.B2i32(X != 25515592) != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(u+16)))
	if an&96 != 0 {
		goto a
	}
	Y = base.I32_wrap_i64(an)
	if Y&128|base.B2i32(Y&7 == 6) != 0 {
		goto a
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(u+32))))
	if ao == 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao))+8)))
	if bi&14 == 0 {
		goto f
	}
a:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+56)))
	Z = *(*int32)(unsafe.Add(a, uint32(bk)+840))
	if Z != 0 {
		goto v
	}
	aa = t
w:
	*(*int64)(unsafe.Add(a, uint32(bj-8))) = base.I64_extend_i32_u(aa) | -498216206336
f:
	m.StepsLeft = c - 1
	ab = Fn5155(m, l0, f, 0, s)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto x
	}
y:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if ab == 0 {
		g = s
		goto c
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if bI<<32 != -498216206336 {
		g = 1
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	if l1 == 3 {
		goto z
	}
	ag = ac
	ah = 8463970
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(ag) | -498216206336
	if l1 != 0 {
		goto B
	}
	ai = 8507813
C:
	bw = m.G0
	e = bw - 16
	m.G0 = e
	m.StepsLeft = c - 1
	v = Fn6416(m, l0, 1, b+80, b+140)
	a = m.M
	c = m.StepsLeft
	if v != 0 {
		goto D
	}
E:
	m.G0 = e + 16
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
F:
	goto i
m:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+132))
	m.StepsLeft = c - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, N, p)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		goto d
	}
	goto e
n:
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = c - 1
	a1 = Fn1018(m, Q)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	m.StepsLeft = c - 1
	R = Fn6707(m, l0, Q, a1, b+72)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	if R == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = a2
	T = 8493787
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 != 0 {
		goto G
	}
	U = 8507813
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	m.StepsLeft = c - 1
	Fn11038(m, l0, 17, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
	goto q
G:
	U = T
	goto H
r:
	V = 2128
	goto s
t:
	W = 2124
	goto u
v:
	aa = Z
	goto w
x:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = *(*int64)(unsafe.Add(a, uint32(bl-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bH
	goto y
z:
	ad = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.G0
	ae = 16
	i = bs - ae
	m.G0 = i
	m.StepsLeft = c - 1
	bt = Fn1018(m, ad)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	af = Fn6707(m, l0, ad, bt, i+8)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + ae
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	if af == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = bu
	ah = 8493787
	goto A
B:
	ai = ah
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	m.StepsLeft = c - 1
	Fn1071(m, l0, 18, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto E
}
func Fn6961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bG, b, bH, bI, aO, bJ, bK, bL, R, aP, aQ, bM, g, A, aR, aS int32
	var S, bN, d, bO, B, bP, aT, aU, aV, bQ, bR, bS, T, bT, bU, bV int32
	var bW, bX, aW, C, aX, U, bY, bZ, b0, b1, V, W, q, b2, X, b3 int32
	var aY, b4, aZ, Y, a0, b5, b6, Z, b7, aa, a1, ab, b8, ac, a2, b9 int32
	var ad, ca, cb, a3, cc, a4, a5, D, ae, af, cd, a6, ce, r, a7, cf int32
	var e, cg, E, ch, a8, a9, ba, ci, cj, ck, ag, cl, cm, cn, co, cp int32
	var bb, F, bc, ah, cq, cr, cs, ct, ai, aj, G, bd, cu, be, cv, s int32
	var cw, k, h, H, cx, ak, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var al, am, cI, t, cJ, cK, cL, cM, cN, bf, an, bg, bh, ao, bi, cO int32
	var cP, I, cQ, cR, ap, cS, aq, bj, ar, cT, as, bk, bl, cU, bm, at int32
	var cV, bn, cW, cX, cY, u, cZ, l, v, J, c0, au, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, av, db, w, dc, dd, bo, bp, de, bq, br int32
	var bs, df, dg, dh, x, di, n, y, K, dj, aw, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, ax, du, z, dv, dw, dx, i, dy, dz, ay, dA int32
	var L, dB, dC, dD, az, dE, aA, bt, aB, dF, aC, bu, dG, N, dH, dI int32
	var dJ, dK, bv, dL, dM, dN, f, dO, dP, dQ, aD, dR, O, dS, dT, dU int32
	var aE, dV, aF, bw, aG, dW, aH, bx, dX, P, dY, dZ, d0, d1, aI, d2 int32
	var d3, aJ, by, bz, d4, d5, bA, Q, d6, d7, bB, d8, bC, aK, bD, d9 int32
	var j, ea, eb, bE, aL, bF, ec int32
	var ed, ee, ef, o, aM, eg, p, aN, eh, ei int64
	_, _ = cR, eb
	bG = m.G0
	b = bG - 112
	m.G0 = b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI&-2 == 2 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bL)))
	if R == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aP == 0 {
		bC = 0
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if R != aQ {
		bC = aQ
		goto s
	}
i:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bM + 1
	g = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = A + 60
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	if ed<<32 != -523986010112 {
		goto B
	}
	a3 = A + 16
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	a4 = *(*int32)(unsafe.Add(a, uint32(A+48)))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	if ef<<32 != -523986010112 {
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	switch a5 {
	case 0:
		D = 8402578
		goto g
	case 1:
		goto C
	case 2:
		goto D
	case 3, 6, 7:
		goto E
	case 4:
		goto F
	case 5:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8587333
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = b + 16
	d9 = m.G0
	j = d9 - 32
	m.G0 = j
	ea = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[41])), base.Ui32(aK), base.Ui32(int32(1))))
	if ea == aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d8 - 1
	m.G0 = b + 112
	m.StepsLeft = c
	return bB
B:
	aS = 32
	S = 0
	bN = m.G0
	d = bN - aS
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	bO = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = c - 1
	B = Fn6851(m, l0, 25380976, 8637760, d+16)
	a = m.M
	c = m.StepsLeft
	if B == S {
		goto H
	}
	aT = B + 16
	*(*int64)(unsafe.Add(a, uint32(aT))) = -541165879296
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aU&512 != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	U = aT
K:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(aS|bY) | -541165879288
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = b0
	W = bZ
	q = b1
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	X = 0
	if q == X {
		ad = X
		goto v
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if b3&1 != 0 {
		goto L
	}
	m.StepsLeft = c - 1
	b9 = Fn1951(m, l0, b+84, 8637704)
	a = m.M
	c = m.StepsLeft
	if b9 == 0 {
		ad = X
		goto v
	}
k:
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ee | -498216206336
	ad = 1
v:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	bB = ad
	goto t
H:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	V = bP
	W = l0 + 12
	q = S
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	T = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bT
	m.StepsLeft = c - 1
	bU = Fn1962(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	aW = 0
	if bU != 0 {
		goto M
	}
	C = aW
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	if C == 0 {
		V = aX
		W = T
		q = aW
		goto u
	}
	U = C + 16
	goto K
I:
	if aU&1024 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+832)))
	if bQ&1 != 0 {
		goto l
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+961)))
	if bR != 0 {
		goto l
	}
	goto J
M:
	C = bV
	goto N
L:
	aY = 0
	b4 = m.G0
	aZ = 16
	Y = b4 - aZ
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aY
	a0 = 1
	m.StepsLeft = c - 1
	b5 = Fn6547(m, l0, a0, 682, a0, aY)
	a = m.M
	c = m.StepsLeft
	m.G0 = Y + aZ
	if b5 != 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if b6 < 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Z = l0 + 1104
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Z == b7 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ab = l0 + 1128
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ab == b8 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto k
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aa + 3936
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+3940)) = Z
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ac + 3816
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+3820)) = ab
	goto R
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	bB = Q
	goto t
m:
	cd = *(*int32)(unsafe.Add(a, uint32(af)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(cd)+152))
	if a6 != 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	a7 = 32
	cf = m.G0
	e = cf - a7
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	cg = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = c - 1
	E = Fn6851(m, l0, 25380976, 8637760, e+16)
	a = m.M
	c = m.StepsLeft
	if E == r {
		goto T
	}
	a8 = E + 16
	*(*int64)(unsafe.Add(a, uint32(a8))) = -541165879296
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if a9&512 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ck
	ah = a8
W:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = base.I64_extend_i32_u(a7|cq) | -541165879288
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = cs
	aj = cr
	G = ct
w:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	if G != 0 {
		goto X
	}
	bf = bd
	an = 0
	bg = g
Y:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	if an != 0 {
		goto Z
	}
	aJ = r
	by = bh
	bz = g
aa:
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25516972
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bA == 4 {
		Q = aJ
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	Q = aJ
	goto h
j:
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+160))
	if ae == 0 {
		af = a3
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	af = ae + 16
	goto m
E:
	if a5&254 != 6 {
		af = a3
		goto m
	}
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	m.StepsLeft = c - 1
	Fn11038(m, l0, 655, b, 3)
	a = m.M
	c = m.StepsLeft
	Q = 0
	goto h
C:
	D = 8530910
	goto g
F:
	D = 8492814
	goto g
D:
	D = 8495187
	goto g
S:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(a6) | -498216206336
	Q = 1
	goto h
T:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	ai = ch
	aj = l0 + 12
	G = r
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	m.StepsLeft = c - 1
	cm = Fn1962(m, l0, e+24)
	a = m.M
	c = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	bb = 0
	if cm != 0 {
		goto ab
	}
	F = bb
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	if F == 0 {
		ai = bc
		aj = ag
		G = bb
		goto w
	}
	ah = F + 16
	goto W
U:
	if a9&1024 == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+832)))
	if ci&1 != 0 {
		goto n
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+961)))
	if cj != 0 {
		goto n
	}
	goto V
ab:
	F = cn
	goto ac
X:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = 48
	cv = *(*int32)(unsafe.Add(a, uint32(cu+be)))
	s = cv + 152
	cw = m.G0
	k = cw - 16
	m.G0 = k
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		goto d
	}
	H = h & -1048576
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	if cx != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)+32))
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if cy == 0 {
		goto d
	}
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cz)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if cA == 1 {
		goto ad
	}
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, cF, h, cH)
	a = m.M
	c = m.StepsLeft
d:
	al = *(*int32)(unsafe.Add(a, uint32(b+be)))
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if am == 0 {
		goto x
	}
	if h != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	m.StepsLeft = c - 1
	Fn1422(m, am, am+128, k+8, 20)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = k + 16
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bf = cL
	an = cM
	bg = cN
	goto Y
ad:
	cB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+68))
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD+172)))
	if cC != cE {
		goto d
	}
	goto ae
x:
	if h == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if cJ != 1 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if s == cK {
		goto ah
	}
	m.StepsLeft = c - 1
	Fn1413(m, t+128, k+12)
	a = m.M
	c = m.StepsLeft
	goto a
af:
	cI = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cI != 0 {
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = 0
	goto a
Z:
	ao = b + 108
	bi = 0
	m.StepsLeft = c - 1
	cO = Fn6962(m, l0, ao, b+88, bi, b+60)
	a = m.M
	c = m.StepsLeft
	if cO == bi {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(bv+60))))
	if eh<<32 == -523986010112 {
		goto aj
	}
ak:
	dN = m.G0
	f = dN - 32
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+48)))
	aD = *(*int32)(unsafe.Add(a, uint32(dQ)+152))
	if aD != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = aI
	by = d2
	bz = d3
	goto aa
p:
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ei | -498216206336
	aI = 1
	goto o
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 52
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	I = b + 48
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cQ {
		goto am
	}
an:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl != 0 {
		goto ao
	}
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	br = bq + 48
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(bq+60))))
	if eg<<32 == -523986010112 {
		goto aq
	}
ar:
	dg = 7
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	x = dh + 24
	di = m.G0
	n = di - 16
	m.G0 = n
	p = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(p) < 18446743571198377984 {
		goto e
	}
	y = base.I32_wrap_i64(p)
	K = y & -1048576
	dj = *(*int32)(unsafe.Add(a, uint32(K)))
	if dj != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)+32))
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if dk == 0 {
		goto e
	}
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(dl)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto e
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if dm == 1 {
		goto as
	}
at:
	dr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, dr, y, dt)
	a = m.M
	c = m.StepsLeft
e:
	aN = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aN
	if uint64(aN) < 18446743571198377984 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aN)&-1048576)))
	if ax == 0 {
		goto y
	}
	if 18446743571198377984 <= uint64(p) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	m.StepsLeft = c - 1
	Fn1422(m, ax, ax, n+8, 19)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = n + 16
z:
	dx = m.G0
	i = dx - 16
	m.G0 = i
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(dz)+152))
	if ay != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = c - 1
	cR = Fn6741(m, l0, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ap = l0 + 1104
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ap == cS {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ar = l0 + 1128
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ar == cT {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto an
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aq + 3936
	bj = *(*int32)(unsafe.Add(a, uint32(aq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3940)) = ap
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = as + 3816
	bk = *(*int32)(unsafe.Add(a, uint32(as)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+3820)) = ar
	goto aA
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = bl << 2
	at = cU
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	bn = cV + 48
	cW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cX = 7
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(bn)))
	u = cY + 24
	cZ = m.G0
	l = cZ - 16
	m.G0 = l
	o = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(o) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(o)
	J = v & -1048576
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if c0 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)+32))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if c1 == 0 {
		goto f
	}
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(c2)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if c3 == 1 {
		goto aC
	}
aD:
	c8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, c8, v, da)
	a = m.M
	c = m.StepsLeft
f:
	aM = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aM
	if uint64(aM) < 18446743571198377984 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)&-1048576)))
	if av == 0 {
		goto A
	}
	if 18446743571198377984 <= uint64(o) {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	m.StepsLeft = c - 1
	Fn1422(m, av, av, l+8, 19)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = l + 16
	bo = 4
	bp = bm - bo
	if bp != 0 {
		bm = bp
		at = at + bo
		goto aB
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if de != 0 {
		goto z
	}
	goto ap
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+172)))
	if c5 != c7 {
		goto f
	}
	goto aD
A:
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if dc != 1 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if u == dd {
		goto aG
	}
	m.StepsLeft = c - 1
	Fn1413(m, w, l+12)
	a = m.M
	c = m.StepsLeft
	goto c
aE:
	db = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if db != 0 {
		goto c
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
	goto c
aq:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if df == 7 {
		goto z
	}
	goto ar
as:
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+68))
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp+172)))
	if do != dq {
		goto e
	}
	goto at
y:
	if uint64(p) < 18446743571198377984 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dv != 1 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == dw {
		goto aH
	}
	m.StepsLeft = c - 1
	Fn1413(m, z, n+12)
	a = m.M
	c = m.StepsLeft
	goto b
au:
	du = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if du != 0 {
		goto b
	}
	goto av
aH:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto b
aI:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if N != 0 {
		goto p
	}
	aI = 0
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	L = 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+16))))
	if dB&L != 0 {
		goto aJ
	}
	m.StepsLeft = c - 1
	dG = Fn1950(m, l0, i+12, I, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	N = dG
q:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	m.G0 = i + 16
	goto aI
aJ:
	m.StepsLeft = c - 1
	dC = Fn6404(m, l0, 681, 0)
	a = m.M
	c = m.StepsLeft
	if dC != 0 {
		N = L
		goto q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dD < 2 {
		N = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	az = l0 + 1104
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if az == dE {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aB = l0 + 1128
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aB == dF {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	N = L
	goto q
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aA + 3936
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+3940)) = az
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aC + 3816
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+3820)) = aB
	goto aN
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if dM&254 != 6 {
		goto p
	}
	goto ak
aO:
	if P != 0 {
		goto p
	}
	aI = 0
	goto o
al:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	O = 1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aD+16))))
	if dS&O != 0 {
		goto aP
	}
	m.StepsLeft = c - 1
	dX = Fn1951(m, l0, f+12, f+24)
	a = m.M
	c = m.StepsLeft
	P = dX
r:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	m.G0 = f + 32
	goto aO
aP:
	m.StepsLeft = c - 1
	dT = Fn6404(m, l0, 682, 0)
	a = m.M
	c = m.StepsLeft
	if dT != 0 {
		P = O
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dU < 2 {
		P = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aE = l0 + 1104
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aE == dV {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aG = l0 + 1128
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aG == dW {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	P = O
	goto r
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aF + 3936
	bw = *(*int32)(unsafe.Add(a, uint32(aF)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+3940)) = aE
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aH + 3816
	bx = *(*int32)(unsafe.Add(a, uint32(aH)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+3820)) = aG
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[10])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 1024
	m.StepsLeft = c - 1
	eb = Fn10906(m, j+16, 8532912, bD)
	a = m.M
	c = m.StepsLeft
	bE = 1023
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bE) <= uint32(aL) {
		goto aW
	}
	bF = aL
aX:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[42]))) = uint8(ec)
	if 1024 <= uint32(aL) {
		goto aV
	}
	m.G0 = j + 32
	goto aU
aW:
	bF = bE
	goto aX
}
func Fn7148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var bi uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, bj, E, bk, ac, ad, ae, bl, bm, af, ag, l, ah, bn, bo int32
	var ai, bp, bq, i, br, bs, aj, ak, bt, j, bu, al, bv, k, bw, am int32
	var an, ao, bx, d, ap, aq, ar, by, c, as, bz, at, bA, bB, au, bC int32
	var av, aw, o, bD, F, p, G, q, ax, bE, bF, r, s, bG, bH, ay int32
	var az, aA, aB, e, H, t, aC, bI, aD, aE, u, bJ, aF, aG, aH, aI int32
	var I, J, K, L, N, bK, O, v, bL, P, Q, bM, aJ, R, aK, bN int32
	var bO, bP, bQ, aL, bR, aM, bS, aN, aO, bT, bU, aP, bV, bW, aQ, bX int32
	var bY, bZ, b0, S, b1, b2, aR, b3, b4, aS, aT, b5, b6, aU, b7, b8 int32
	var aV, b9, ca, cb, cc, T, cd, ce, aW, cf, cg, U, ch, V, ci, g int32
	var w, f, cj, aX, h, n, aY, W, aZ, x, y, a0, a1, a2, X, a3 int32
	var a4, a5, Y, z, a6, a7, a8, a9, ba, bb, A, ck, bc, bd, Z, cl int32
	var be, B, cm, bf, bg, cn, C, co, bh, cp, D, cq int32
	var cr, cs, ct, cu int64
	_, _, _, _, _ = bL, b1, b3, cd, cf
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(3 < uint32(ab))|base.B2i32(ab == 2) == aa {
		goto j
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	switch bm {
	case 0:
		af = 25954036
		goto d
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597716
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = 0
	cp = m.G0
	D = cp - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	m.StepsLeft = b - 1
	cq = Fn10873(m, 8584077, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = cq
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = 0
	cn = m.G0
	C = cn - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	m.StepsLeft = b - 1
	co = Fn10873(m, 8584077, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = co
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
	if E == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = bk + E<<3
	ad = ac - 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = l2
	*(*int32)(unsafe.Add(a, uint32(ac-8))) = l2
	ae = l2 + (l4 - l3)
	if uint32(ae) < uint32(l2) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	goto k
d:
	ag = l4 - l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+3980))
	if l != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+3972))
	if U == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+3968))
	V = *(*int32)(unsafe.Add(a, uint32(ch+U<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+3980)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+3972)) = U - 1
	ci = *(*int32)(unsafe.Add(a, uint32(V)+80))
	g = V
	w = ci
e:
	f = g + 76
	cj = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if w == cj {
		goto s
	}
	bc = w
t:
	bd = 1
	Z = bc + bd
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Z
	if Z == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	be = 4
	B = cl + Z<<(uint(be)%32)
	*(*int32)(unsafe.Add(a, uint32(B-be))) = l2
	*(*int32)(unsafe.Add(a, uint32(B-8))) = l1
	*(*int32)(unsafe.Add(a, uint32(B-12))) = l4
	*(*int32)(unsafe.Add(a, uint32(B-16))) = l3
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+3984))
	*(*int32)(unsafe.Add(a, uint32(l0)+3984)) = cm + ag
	bf = bd
u:
	m.StepsLeft = b
	return bf
l:
	af = 25954040
	goto d
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+80))
	if ah == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+3984))
	if uint32(bo+ag) <= uint32(bn) {
		g = l
		w = ah
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		goto w
	}
	i = l
x:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3880)))
	if br == 0 {
		goto y
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = m.G0
	d = bx - 32
	m.G0 = d
	ap = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	aq = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	m.StepsLeft = b - 1
	ar = Fn1044(m, ap)
	a = m.M
	b = m.StepsLeft
	if ar == am {
		goto z
	}
	bS = m.G1
	aN = 40
	*(*int32)(unsafe.Add(a, uint32(bS+aN))) = ar
	aO = 8530256
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+aN)))
	m.StepsLeft = b - 1
	aP = Fn927(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	if bV < 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aQ = bW
B:
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if bZ == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b0 = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	b1 = Fn985(m, aO, b0, 1, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, S)
	a = m.M
	b = m.StepsLeft
C:
	m.StepsLeft = b - 1
	b2 = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	aR = 25925896
	m.StepsLeft = b - 1
	b3 = Fn985(m, aP, b2, 1, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bY
	*(*int32)(unsafe.Add(a, _consts[13])) = bX
	if base.B2i32(aQ == 0) == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g = l
	w = 0
	goto e
w:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if bp == 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(l0)+3980))
		i = bq
		goto x
	}
	m.StepsLeft = b
	return 0
y:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if aj != 0 {
		goto F
	}
	al = i + 24
	bv = m.G0
	k = bv - 1888
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+1864)) = al
	m.StepsLeft = b - 1
	Fn2613(m, k+1868, al)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw+164))) = k + 1856
	*(*int64)(unsafe.Add(a, uint32(k)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 0
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if aj != 1 {
		goto G
	}
	ak = i + 24
	bt = m.G0
	j = bt - 1888
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+1864)) = ak
	m.StepsLeft = b - 1
	Fn2613(m, j+1868, ak)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu+164))) = j + 1856
	*(*int64)(unsafe.Add(a, uint32(j)+1856)) = 0
	m.StepsLeft = b - 1
	Fn4353(m, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if aB == 0 {
		bf = am
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+3980)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+3884))
	*(*int32)(unsafe.Add(a, uint32(l0)+3884)) = cg + 1
	goto q
I:
	b4 = m.G1
	aS = 40
	*(*int32)(unsafe.Add(a, uint32(b4+aS))) = Q
	aT = 8530192
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+aS)))
	m.StepsLeft = b - 1
	aU = Fn927(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b7 < 0 {
		goto J
	}
	m.StepsLeft = b - 1
	b8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aV = b8
K:
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ca = *(*int32)(unsafe.Add(a, _consts[14]))
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if cb == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	cc = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	cd = Fn985(m, aT, cc, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, T)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	ce = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	cf = Fn985(m, aU, ce, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ca
	*(*int32)(unsafe.Add(a, _consts[13])) = b9
	if base.B2i32(aV == 0) == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 5 <= uint32(ao) {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[43])))
	c = an + by
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as == bz {
		goto P
	}
	au = as
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bC+au<<2))) = i
	av = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = aw + av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bD|base.B2i32(o == 0) != 0 {
		goto f
	}
	F = 4
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != F {
		goto R
	}
	if p == 4 {
		q = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = p
g:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bE
	if aw == ax {
		goto f
	}
	r = q
	s = q + o<<2 - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	ay = 4
	az = r + ay
	aA = s - ay
	if uint32(az) < uint32(aA) {
		r = az
		s = aA
		goto T
	}
f:
	m.StepsLeft = b - 1
	Fn6647(m, an, d+12)
	a = m.M
	b = m.StepsLeft
	aB = av
U:
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	H = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = t & 128
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = t & 15
	if aD == H {
		J = H
		K = H
		goto a
	}
	aE = m.G1
	u = aE + 52
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bJ != aF&1073741823 {
		P = 63
		goto b
	}
	if t&3 != 1 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aG == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG - 1
	Q = 0
V:
	if Q != 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bM != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != aM {
		goto Y
	}
Z:
	m.G0 = d + 32
	goto H
P:
	at = 3
	m.StepsLeft = b - 1
	bA = Fn11080(m, c+12, 1, 4, 2, at, at, 268435455)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		aB = aa
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = bB
	goto Q
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto S
R:
	if p != 4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	q = F
	goto g
b:
	Q = P
	goto V
a:
	L = e + 4
ab:
	bi++
	if bi&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(N), base.Ui32(J)))
	if N != bK {
		goto ab
	}
	O = 0
	if base.B2i32(aD == O)|base.B2i32(aC == O) == O {
		goto ac
	}
ad:
	v = 0
	if base.B2i32(bI == v)&base.B2i32(v <= N) != 0 {
		P = v
		goto b
	}
	bL = base.AtomicNotify(m, L, int32(0), int32(1))
	P = v
	goto b
h:
	if aC != 0 {
		goto ae
	}
af:
	aH = aF << 1 & (t << 29) >> 31 & 2147483647
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aI))) = I
	if I == aE+124 {
		J = aH
		K = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = aI
	J = aH
	K = u
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = e + 16
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto ad
W:
	aJ = 0
	R = aJ
	aK = aJ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+R)))
	bP = *(*int32)(unsafe.Add(a, _consts[38]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+324))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, bO)
	a = m.M
	b = m.StepsLeft
	aL = aK + 1
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(aL) < uint32(bR) {
		R = R + 4
		aK = aL
		goto ag
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto Z
A:
	aQ = 0
	goto B
D:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto E
J:
	aV = 0
	goto K
M:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto N
r:
	m.StepsLeft = b - 1
	Fn7147(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
s:
	aX = 0
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h != g+88 {
		goto ah
	}
	aY = 0
	m.StepsLeft = b - 1
	W = Fn1061(m, 256)
	a = m.M
	b = m.StepsLeft
	if W == aY {
		A = aY
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(f))) = W
ak:
	bb = 1
al:
	A = bb
c:
	if A == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+80))
	bc = ck
	goto t
i:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	goto ak
an:
	X = 1
	a3 = 0
	a4 = n << 5
	a5 = n<<(uint(X)%32) | base.B2i32(15 < uint32(X<<(uint(a3-base.I32_clz(a4-X))%32)-a4))
	m.StepsLeft = b - 1
	Y = Fn1061(m, a5<<4)
	a = m.M
	b = m.StepsLeft
	if Y == a3 {
		bb = aX
		goto al
	}
	z = aX
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = z + Y
	a7 = z + h
	ct = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = cu
	a8 = z + 16
	if uint32(h+a8) < uint32(h+n<<4) {
		z = a8
		goto ao
	}
	a9 = Y
	ba = a5
	goto i
ap:
	m.StepsLeft = b - 1
	a2 = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		a9 = a2
		ba = 1
		goto i
	}
	A = 0
	goto c
ah:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n == 0 {
		goto ap
	}
	if uint32(n) < 67108864 {
		goto an
	}
	A = 0
	goto c
ai:
	x = W
	y = h
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(x))) = cs
	a0 = 16
	a1 = y + a0
	if uint32(a1) < uint32(h+aZ<<4) {
		x = x + a0
		y = a1
		goto aq
	}
	goto aj
am:
	m.StepsLeft = b
	return 0
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a3, b, ab, a4, e, ac, ad, ae, F, a5, a6, a7, j, af, a8, ag int32
	var a9, ba, bb, bc, bd, be, f, G, bf, ah, bg, ai, aj, bh, bi, ak int32
	var al, bj, bk, l, i, bl, bm, bn, H, bo, am, bp, bq, s, g, o int32
	var br, k, t, an, ao, ap, aq, ar, p, bs, bt, I, bu, as, at, au int32
	var q, d, av, bv, y, aw, J, ax, ay, K, az, aA, L, r, N, bw int32
	var bx, O, z, aB, by, A, aC, B, aD, C, P, aE, bz, bA, Q, bB int32
	var R, bC, bD, aF, bE, bF, bG, aG, h, aH, bH, D, bI, n, aI, E int32
	var bJ, S, bK, bL, T, bM, aJ, aK, bN, bO, U, bP, aL, aM, bQ, V int32
	var bR, bS, bT, u, bU, bV, aN, bW, bX, aO, bY, bZ, b0, b1, b2, b3 int32
	var aP, b4, b5, aQ, b6, b7, b8, b9, aR, ca, cb, cc, cd, ce, v, aS int32
	var cf, aT, cg, ch, W, ci, aU, cj, ck, aV, cl, w, cm, cn, aW, aX int32
	var aY, X, co, cp, aZ, x, cq, cr, a0, Y, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, a1, cC, cD, Z int32
	var a2, cE, cF, cG, cH, cI, aa int64
	a3 = m.G0
	b = a3 - 368
	m.G0 = b
	if l1 == 0 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if a2&-4294967296 != -498216206336 {
		goto r
	}
	F = base.I32_wrap_i64(a2)
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 25520392 {
		goto s
	}
	j = F
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if a8&48 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a9 != 25437567 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+672))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bb == bd {
		goto w
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if be != 0 {
		l = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if f == 0 {
		l = f
		goto a
	}
	G = f & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if bf != 0 {
		l = f
		goto a
	}
	ah = G - -64
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(f)>>6)&16380-256)))))
	ai = int32(uint32(f) >> 3)
	if int32(uint32(bg)>>(uint(ai)%32))&1 != 0 {
		l = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if bh != 0 {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bi == 1 {
		l = f
		goto a
	}
	ak = 1
	al = ai&131071 + ak
	bj = 0
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(al)>>3)&32764-256)))))
	if int32(uint32(bk)>>(uint(al)%32))&ak == bj {
		l = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	l = f
a:
	i = l
e:
	if i != 0 {
		goto y
	}
z:
	if i != 0 {
		goto A
	}
B:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l0 + 12
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bo
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, H, 3)
	a = m.M
	c = m.StepsLeft
	a1 = H
C:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	Z = a1
g:
	m.G0 = b + 368
	m.StepsLeft = c
	return Z
q:
	ab = 0
	a4 = m.G0
	e = a4 - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	ac = e + 96
	m.StepsLeft = c - 1
	Fn1068(m, ac, e+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	ad = e + 48
	m.StepsLeft = c - 1
	Fn1068(m, ad, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8431865
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + 144
	Z = ab
	goto g
r:
	ae = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, ae, 3)
	a = m.M
	c = m.StepsLeft
	Z = ae
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l0 + 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 344
	s = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = s
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bq
	o = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	br = m.G0
	k = br - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	t = k + 8
	m.StepsLeft = c - 1
	an = Fn6707(m, l0, 8523187, 4, t)
	a = m.M
	c = m.StepsLeft
	if an == g {
		p = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = c - 1
	ao = Fn6707(m, l0, 8514814, 5, t)
	a = m.M
	c = m.StepsLeft
	if ao == 0 {
		p = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = c - 1
	ap = Fn6707(m, l0, 8396298, 6, t)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		p = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = c - 1
	aq = Fn6707(m, l0, 8497014, 3, t)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		p = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = aq
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = c - 1
	ar = Fn6707(m, l0, 8508224, 4, t)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		p = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = ar
	p = 1
b:
	m.G0 = k + 16
	if p == 0 {
		Y = g
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+16)))
	I = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 192 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	as = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	at = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	au = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	q = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if 9 <= uint32(q) {
		goto D
	}
	R = q
E:
	if R != 0 {
		goto F
	}
G:
	X = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.StepsLeft = c - 1
	aZ = Fn1191(m, l0, co, cp, X)
	a = m.M
	c = m.StepsLeft
	if aZ == X {
		x = X
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aZ) | -498216206336
	x = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8637672
	cq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if a0 == at {
		Y = x
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
	Y = x
i:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	a1 = Y
	goto C
s:
	am = F
	goto h
u:
	i = j
	goto e
v:
	i = j
	goto e
w:
	i = j
	goto e
x:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	i = f
	goto e
y:
	if i != j {
		j = i
		goto t
	}
	goto z
A:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 25520392 {
		am = i
		goto h
	}
	goto B
D:
	d = b + 208
	av = b + 232
	if q == 1 {
		goto H
	}
I:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = 1
	if q == aw {
		goto J
	}
	K = q + y
	if base.B2i32(uint32(K) < uint32(q))|base.B2i32(134217727 < uint32(K)) != 0 {
		L = 0
		goto j
	}
	az = 1
	aA = 3
	L = int32(uint32(az<<(uint(0-base.I32_clz(K<<(uint(aA)%32)-az))%32)) >> (uint(aA) % 32))
j:
	r = L
k:
	if r == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bx != av {
		goto L
	}
	O = r
M:
	m.StepsLeft = c - 1
	z = Fn163(m, d, O)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto N
	}
O:
	Q = base.B2i32(z != 0)
l:
	if Q == 0 {
		x = g
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+16))
	R = bB
	goto E
L:
	m.StepsLeft = c - 1
	B = Fn163(m, d, r)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto P
	}
Q:
	Q = base.B2i32(B != 0)
	goto l
H:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bv == av {
		O = 16
		goto M
	}
	goto I
J:
	if y == 0 {
		L = aw
		goto j
	}
	if 134217727 < uint32(y) {
		r = 0
		goto k
	}
	J = 1
	ax = y << (uint(J) % 32)
	ay = ax << 3
	r = base.B2i32(7 < uint32(J<<(uint(0-base.I32_clz(ay-J))%32)-ay)) | ax
	goto k
K:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&1 != 0 {
		goto R
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+74)) = uint8(bw)
S:
	Q = 0
	goto l
R:
	m.StepsLeft = c - 1
	Fn6732(m, N&-2)
	a = m.M
	c = m.StepsLeft
	goto S
N:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = 0
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = A + aB
	if !(uint32(aC) < uint32(aB+by<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
		goto O
	}
	cE = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(A+z))) = cE
	A = A + 8
	goto T
P:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = 0
	P = aD
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = C + aD
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aE) < uint32(P+bz<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, P)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
		goto Q
	}
	cF = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(C+B))) = cF
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = C + 8
	P = bA
	goto U
F:
	bC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+364))
	aF = 16
	bE = *(*int32)(unsafe.Add(a, uint32(bD+aF)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+288))
	aG = b + 56
	h = bC
	aH = R * 28
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	D = bH + 48
	bI = m.G0
	n = bI - 16
	m.G0 = n
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI != 0 {
		goto W
	}
	E = 1
X:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(bJ != 1)|base.B2i32(S != 14) != 0 {
		goto m
	}
	cG = *(*int64)(unsafe.Add(a, uint32(E)))
	cH = *(*int64)(unsafe.Add(a, uint32(E+6)))
	if base.B2i32(cG^3275078153205408119|(cH^7453010373645643123) == 0) == 0 {
		goto m
	}
	U = 2
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bP
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aL != 0 {
		goto Z
	}
	aM = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aM
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = cI
	V = 0
	m.StepsLeft = c - 1
	bR = Fn7074(m, n, U, bQ, V, V)
	a = m.M
	c = m.StepsLeft
	if bR == V {
		aa = 0
		goto n
	}
	aa = base.I64_extend_i32_u(U) | 4294967296
n:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = aa
	m.G0 = n + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+188)))
	if bS != 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + aF | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.StepsLeft = c - 1
	aN = Fn6724(m, l0, bU, bV)
	a = m.M
	c = m.StepsLeft
	if aN == u {
		w = u
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = bW + bX<<4
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[40])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+1176))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(aN) | -489626271744
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = c - 1
	aP = Fn6724(m, l0, b2, b3)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		w = u
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = b4 + b5<<4
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[40])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+1212))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(aQ))) = base.I64_extend_i32_u(aP) | -489626271744
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	ca = *(*int32)(unsafe.Add(a, uint32(h+24)))
	switch ca {
	case 0:
		goto ab
	case 1:
		v = b + 316
		goto d
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604752
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto G
W:
	E = aI
	goto X
m:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	if bK != 1 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if T == 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	bM = Fn1018(m, T)
	a = m.M
	c = m.StepsLeft
	aJ = T
	aK = bM
ah:
	if aK != S {
		goto p
	}
	m.StepsLeft = c - 1
	bN = Fn1011(m, E, aJ, S)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		U = 3
		goto Y
	}
p:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bO != 1 {
		aa = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8585018
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aJ = 1
	aK = 0
	goto ah
Z:
	aM = aL
	goto aa
o:
	aX = 28
	aY = aH - aX
	if aY != 0 {
		h = h + aX
		aH = aY
		goto V
	}
	goto af
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25362088
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG != aW {
		goto ai
	}
aj:
	if w != 0 {
		goto o
	}
	x = 0
	goto f
d:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if aS == 0 {
		w = u
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = cf + aR<<4
	cg = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(aT))) = base.I64_extend_i32_u(aS) | -489626271744
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ch + 1
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	ci = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	aU = Fn5438(m, l0, b+32, b)
	a = m.M
	c = m.StepsLeft
	if aU == W {
		w = W
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(cj+ck<<3))) = base.I64_extend_i32_u(aU) | -498216206336
	aV = 1
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cl + aV
	w = aV
	goto c
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40])))
	v = ce + 2120
	goto d
ae:
	v = b + 340
	goto d
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[40])))
	v = cc + 732
	goto d
ac:
	v = b + 328
	goto d
ai:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	goto aj
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bq, b, aC, br, bs, bt, H, I, bu, aD, J, u, bv, s, bw, bx int32
	var by, bz, bA, bB, bC, K, bD, v, bE, g, bF, w, bG, aE, aF, aG int32
	var bH, bI, bJ, L, bK, bL, bM, bN, bO, aH, x, aI, N, bP, bQ, bR int32
	var bS, O, P, y, z, aJ, j, aK, aL, aM, aN, bT, Q, aO, bU, bV int32
	var aP, bW, aQ, bX, R, bY, bZ, S, T, b0, k, b1, b2, p, b3, U int32
	var aR, b4, V, b5, W, aS, b6, X, aT, aU, b7, b8, Y, b9, ca, cb int32
	var cc, cd, d, Z, aa, ce, aV, aW, cf, cg, aX, ch, ci, cj, ck, cl int32
	var cm, cn, A, co, cp, cq, ab, cr, cs, ac, ad, ct, l, cu, cv, q int32
	var cw, ae, aY, cx, af, cy, ag, aZ, cz, ah, a0, a1, cA, cB, ai, cC int32
	var cD, cE, cF, cG, e, aj, ak, cH, a2, a3, cI, cJ, a4, cK, cL, cM int32
	var cN, cO, cP, cQ, B, cR, cS, al, cT, am, cU, cV, h, a5, a6, a7 int32
	var a8, cW, an, cX, i, cY, cZ, a9, c0, c1, c2, c3, c4, c5, c6, C int32
	var ao, c7, c8, ap, aq, c9, n, da, db, r, dc, ar, ba, dd, as, de int32
	var at, bb, df, au, bc, bd, dg, dh, av, di, dj, dk, dl, dm, f, aw int32
	var ax, dn, be, bf, do, dp, bg, dq, dr, ds, dt, du, dv, dw, D, dx int32
	var dy, bh, dz, dA, t, dB, dC, dD, dE, dF, dG, o, dH, dI, bi, dJ int32
	var dK, bj, dL, dM, bk, bl, bm, bn int32
	var dN, E, dO, ay, dP, dQ, F, dR, az, dS, dT, aA, bo, bp, dU, dV int64
	var G, dW, aB, dX, dY, dZ int64
	bq = m.G0
	b = bq - 272
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	br = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	if br == 0 {
		H = 8581897
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bs != 1 {
		H = 8449195
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+304))
	if bt != 0 {
		goto p
	}
	H = 8510501
j:
	I = 0
	bu = m.G0
	aD = 16
	J = bu - aD
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	m.StepsLeft = c - 1
	Fn6549(m, l0, H, 1, I)
	a = m.M
	c = m.StepsLeft
	m.G0 = J + aD
	bn = I
q:
	m.G0 = b + 272
	m.StepsLeft = c
	return bn
p:
	u = 0
	bv = m.G0
	s = bv - 16
	m.G0 = s
	bw = *(*int32)(unsafe.Add(a, _consts[45]))
	if bw == u {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, _consts[46]))
	if bx == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[47]))
	if by == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	if bz == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	if bB < 3 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bC == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	m.StepsLeft = c - 1
	K = Fn5133(m, 8526784, u)
	a = m.M
	c = m.StepsLeft
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, bD, 3, 8452465, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = s + 16
	v = 0
	bE = m.G0
	g = bE - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	bF = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = c - 1
	w = Fn6851(m, l0, 25380976, 8637760, g+16)
	a = m.M
	c = m.StepsLeft
	if w == v {
		goto r
	}
	aE = w + 16
	*(*int64)(unsafe.Add(a, uint32(aE))) = -541165879296
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aF&512 != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bJ
	N = aE
u:
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(v|bP) | -541165879288
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = bR
	P = bQ
	y = bS
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	m.G0 = g + 32
	z = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 244
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	if y != 0 {
		goto v
	}
	bk = u
	bl = aJ
	bm = z
w:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	bn = bk
	goto q
r:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	O = bG
	P = l0 + 12
	y = v
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bK
	m.StepsLeft = c - 1
	bL = Fn1962(m, l0, g+24)
	a = m.M
	c = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	aH = 0
	if bL != 0 {
		goto x
	}
	x = aH
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aI
	if x == 0 {
		O = aI
		P = L
		y = aH
		goto k
	}
	N = x + 16
	goto u
s:
	if aF&1024 == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+832)))
	if bH&1 != 0 {
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+961)))
	if bI != 0 {
		goto d
	}
	goto t
x:
	x = bM
	goto y
v:
	j = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	aK = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(base.B2i32(dN == -506806140923))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 34359738368
	aL = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM
	aN = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 25362108
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aO = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8637788
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(Q)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+340))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if aP == Q {
		goto z
	}
	aQ = 25355324
	m.StepsLeft = c - 1
	bX = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, aQ, 3, b+184, aQ, b+80, 25355312, b+63)
	a = m.M
	c = m.StepsLeft
	if bX == 0 {
		goto A
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	if cq != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8495000
	ab = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 121, b, 1)
	a = m.M
	c = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cr < 2 {
		o = ab
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l0 + 52
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cs
	ac = b + 264
	ad = 0
	ct = m.G0
	l = ct - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 12
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cu
	m.StepsLeft = c - 1
	cv = Fn6741(m, l0, ac)
	a = m.M
	c = m.StepsLeft
	if cv == ad {
		ai = ad
		goto m
	}
	q = l0 + 1128
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == cw {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cx
	af = l0 + 1104
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if af == cy {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if q == cz {
		goto F
	}
G:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = a1
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cA == a1 {
		ai = 1
		goto m
	}
	m.StepsLeft = c - 1
	cB = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	ai = cB
m:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	m.G0 = l + 16
	if ai == 0 {
		goto H
	}
	cG = m.G0
	e = cG - 96
	m.G0 = e
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	if base.I32_wrap_i64(F)&aj != 0 {
		B = aj
		goto e
	}
	if base.B2i32(F&8 == 0) == 0 {
		goto I
	}
	a2 = 32
	dR = *(*int64)(unsafe.Add(a, uint32(ak+a2)))
	a3 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dR
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cI
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	az = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cJ
	dS = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = dS
	m.StepsLeft = c - 1
	cK = Fn5157(m, l0, e+a2, 8637704, e+40, e+16, a4)
	a = m.M
	c = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	B = cK
e:
	m.G0 = e + 96
	cR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if B == 0 {
		o = ab
		goto a
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dT | -498216206336
	o = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8637672
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO != bi {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 25362068
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	bj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aM != bj {
		goto L
	}
M:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bk = o
	bl = dM
	bm = dL
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 48
	am = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	if l1 == al {
		goto N
	}
	aA = *(*int64)(unsafe.Add(a, uint32(aK)))
	if aA&-4294967296 != -498216206336 {
		goto O
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(aA)
	if l1 == 1 {
		goto P
	}
	a7 = l2 + 24
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(a7)))
	bp = bo & -4294967296
	if bp != -523986010112 {
		goto R
	}
S:
	if uint32(l1) <= 2 {
		goto T
	}
	a8 = l2 + 32
U:
	dU = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 16
	m.StepsLeft = c - 1
	cW = Fn7287(m, l0, b+264, b+24, j, 1, b+44)
	a = m.M
	c = m.StepsLeft
	if cW != 0 {
		goto V
	}
	an = 0
	cX = m.G0
	i = cX - 16
	m.G0 = i
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cY < 2 {
		C = an
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cZ
	a9 = i + 8
	m.StepsLeft = c - 1
	c0 = Fn5187(m, l0, a9)
	a = m.M
	c = m.StepsLeft
	if c0 == 0 {
		goto W
	}
	m.StepsLeft = c - 1
	c3 = Fn1981(m, l0, j, a9)
	a = m.M
	c = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	if c3 == 0 {
		C = an
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+232)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(c6-16))) = dV | -498216206336
	C = 1
f:
	m.G0 = i + 16
	bh = C
X:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	t = bh
c:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	o = t
	goto a
z:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bW)
	goto l
A:
	R = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bY < 2 {
		o = R
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l0 + 52
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	S = b + 264
	T = 0
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1
	m.StepsLeft = c - 1
	b2 = Fn6741(m, l0, S)
	a = m.M
	c = m.StepsLeft
	if b2 == T {
		Y = T
		goto n
	}
	p = l0 + 1128
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == b3 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b4
	V = l0 + 1104
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if V == b5 {
		goto aa
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == b6 {
		goto ac
	}
ad:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aU
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if b7 == aU {
		Y = 1
		goto n
	}
	m.StepsLeft = c - 1
	b8 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	Y = b8
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	m.G0 = k + 16
	if Y == 0 {
		goto ae
	}
	cd = m.G0
	d = cd - 96
	m.G0 = d
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int64)(unsafe.Add(a, uint32(aa+16)))
	if base.I32_wrap_i64(E)&Z != 0 {
		A = Z
		goto g
	}
	if base.B2i32(E&8 == 0) == 0 {
		goto af
	}
	aV = 32
	dO = *(*int64)(unsafe.Add(a, uint32(aa+aV)))
	aW = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dO
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	ay = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cg
	dP = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dP
	m.StepsLeft = c - 1
	ch = Fn5157(m, l0, d+aV, 8637704, d+40, d+16, aX)
	a = m.M
	c = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	A = ch
g:
	m.G0 = d + 96
	co = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if A == 0 {
		o = R
		goto a
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dQ | -498216206336
	o = 1
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = U + 3816
	aR = *(*int32)(unsafe.Add(a, uint32(U)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = p
	*(*int32)(unsafe.Add(a, uint32(U)+3820)) = p
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = W + 3936
	aS = *(*int32)(unsafe.Add(a, uint32(W)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+3940)) = V
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = X + 3816
	aT = *(*int32)(unsafe.Add(a, uint32(X)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = p
	*(*int32)(unsafe.Add(a, uint32(X)+3820)) = p
	goto ad
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	o = R
	goto a
af:
	if E&16 != 0 {
		A = Z
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = E&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ce = Fn1950(m, l0, j, S, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	A = ce
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ae + 3816
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aY
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = q
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ag + 3936
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+3940)) = af
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ah + 3816
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = q
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = q
	goto G
H:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	o = ab
	goto a
I:
	if F&16 != 0 {
		B = aj
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(ak+16))) = F&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cH = Fn1950(m, l0, j, ac, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	B = cH
	goto e
V:
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dZ | -498216206336
	bh = 1
	goto X
h:
	ao = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if c7 < 2 {
		t = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -523986010112
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c8
	ap = b + 264
	aq = 0
	c9 = m.G0
	n = c9 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 12
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = da
	m.StepsLeft = c - 1
	db = Fn6741(m, l0, ap)
	a = m.M
	c = m.StepsLeft
	if db == aq {
		av = aq
		goto o
	}
	r = l0 + 1128
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if r == dc {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dd
	as = l0 + 1104
	de = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if as == de {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	df = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if r == df {
		goto ak
	}
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bd
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dg == bd {
		av = 1
		goto o
	}
	m.StepsLeft = c - 1
	dh = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	av = dh
o:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	m.G0 = n + 16
	if av == 0 {
		goto am
	}
	dm = m.G0
	f = dm - 96
	m.G0 = f
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	if base.I32_wrap_i64(G)&aw != 0 {
		D = aw
		goto i
	}
	if base.B2i32(G&8 == 0) == 0 {
		goto an
	}
	be = 32
	dW = *(*int64)(unsafe.Add(a, uint32(ax+be)))
	bf = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dW
	do = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = do
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bf
	aB = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dp
	dX = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dX
	m.StepsLeft = c - 1
	dq = Fn5157(m, l0, f+be, 8637704, f+40, f+16, bg)
	a = m.M
	c = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	du = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	D = dq
i:
	m.G0 = f + 96
	dx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if D == 0 {
		t = ao
		goto c
	}
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dY | -498216206336
	t = 1
	goto c
N:
	cV = m.G0
	h = cV - 144
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	a5 = h + 96
	m.StepsLeft = c - 1
	Fn1068(m, a5, h+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	a6 = h + 48
	m.StepsLeft = c - 1
	Fn1068(m, a6, h+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(h))) = 8502773
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a5
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, h)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + 144
	goto h
O:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 385, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto h
ao:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 388, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto h
P:
	a7 = 8637704
	goto Q
R:
	if bp != -498216206336 {
		goto ao
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(bo)
	goto S
T:
	a8 = 8637704
	goto U
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	C = an
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ar + 3816
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = r
	*(*int32)(unsafe.Add(a, uint32(ar)+3820)) = r
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = at + 3936
	bb = *(*int32)(unsafe.Add(a, uint32(at)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3940)) = as
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = au + 3816
	bc = *(*int32)(unsafe.Add(a, uint32(au)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	*(*int32)(unsafe.Add(a, uint32(au)+3820)) = r
	goto al
am:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	t = ao
	goto c
an:
	if G&16 != 0 {
		D = aw
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = G&4294967278 | -541165879280
	m.StepsLeft = c - 1
	dn = Fn1950(m, l0, j, ap, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	D = dn
	goto i
J:
	m.StepsLeft = c - 1
	Fn1062(m, bi)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	m.StepsLeft = c - 1
	Fn1062(m, bj)
	a = m.M
	c = m.StepsLeft
	goto M
}
func Fn7437(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, c, d, e, f, F, n, w, p, x, G, q, o, y, H, I int32
	var s, t, J, K, j, L, z, N, O, A, B, C, k, P, u, D int32
	var Q, E, r int32
	var aW, aX, aY, R, S, T, aZ, U, V, W, a0, X, Y, Z, a1, aa int64
	var ab, ac, a2, ad, ae, af, a3, ag, ah, ai, a4, aj, ak, al, a5, am int64
	var an, ao, a6, ap, aq, ar, a7, as, at, au, a8, av, aw, ax, a9, ay int64
	var az, aA, ba, aB, aC, aD, bb, aE, aF, aG, bc, aH, aI, aJ, bd, aK int64
	var aL, aM, be, g, h, i, bf, bg, bh, bi, aN, aO, aP, aQ, aR, aS int64
	var l, aT, aU, bj, bk, bl, bm, aV int64
	v = 0
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+528))
	if base.B2i32(aW == 0) == v {
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+520))
	if base.B2i32(aX == 0) == 0 {
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	if base.B2i32(aY == 0) == 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+488))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+496))
	T = *(*int64)(unsafe.Add(a, uint32(l0)+504))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(R|(S|(T|aZ)) == 0) == 0 {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+464))
	W = *(*int64)(unsafe.Add(a, uint32(l0)+472))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+448))
	if base.B2i32(U|(V|(W|a0)) == 0) == 0 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+424))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+432))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+440))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+416))
	if base.B2i32(X|(Y|(Z|a1)) == 0) == 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+392))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+400))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+408))
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+384))
	if base.B2i32(aa|(ab|(ac|a2)) == 0) == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+360))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+368))
	af = *(*int64)(unsafe.Add(a, uint32(l0)+376))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+352))
	if base.B2i32(ad|(ae|(af|a3)) == 0) == 0 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+336))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+344))
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+320))
	if base.B2i32(ag|(ah|(ai|a4)) == 0) == 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+296))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+304))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+312))
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+288))
	if base.B2i32(aj|(ak|(al|a5)) == 0) == 0 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+264))
	an = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+280))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if base.B2i32(am|(an|(ao|a6)) == 0) == 0 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+232))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+240))
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(ap|(aq|(ar|a7)) == 0) == 0 {
		goto q
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	au = *(*int64)(unsafe.Add(a, uint32(l0)+216))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	if base.B2i32(as|(at|(au|a8)) == 0) == 0 {
		goto r
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	if base.B2i32(av|(aw|(ax|a9)) == 0) == 0 {
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	az = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if base.B2i32(ay|(az|(aA|ba)) == 0) == 0 {
		goto t
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(aB|(aC|(aD|bb)) == 0) == 0 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if base.B2i32(aE|(aF|(aG|bc)) == 0) == 0 {
		goto v
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(aH|(aI|(aJ|bd)) == 0) == 0 {
		goto w
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	if aK|(aL|(aM|be)) == 0 {
		r = v
		goto b
	}
	c = v
	d = 3
	e = 1
	g = aM
	h = aK
	i = aL
	f = 2
a:
	if g != 0 {
		n = d
		goto c
	}
	if i != 0 {
		n = f
		goto c
	}
	if h == 0 {
		goto x
	}
	F = e
y:
	n = F
c:
	w = 0
	p = l0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(p+24)))
	bg = *(*int64)(unsafe.Add(a, uint32(p+16)))
	bh = *(*int64)(unsafe.Add(a, uint32(p+8)))
	bi = *(*int64)(unsafe.Add(a, uint32(p)))
	if bf|(bg|(bh|bi)) == 0 {
		goto A
	}
	G = w
B:
	q = G
	o = n
	y = -1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = l0 + q<<3
	aN = *(*int64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(aN == 0) == 0 {
		goto D
	}
	if o <= q {
		k = y
		goto e
	}
	I = q + 1
	aO = *(*int64)(unsafe.Add(a, uint32(l0+I<<3)))
	if aO != 0 {
		j = I
		l = aO
		goto d
	}
	s = q + 2
	t = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if aP != 0 {
		j = s
		l = aP
		goto d
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(t+24)))
	if aQ != 0 {
		goto F
	}
	J = t + 32
	aR = *(*int64)(unsafe.Add(a, uint32(J)))
	if aR != 0 {
		goto G
	}
	K = s + 4
	aS = *(*int64)(unsafe.Add(a, uint32(t+40)))
	if aS == 0 {
		s = K
		t = J
		goto E
	}
	j = K - 1
	l = aS
d:
	if uint64(l) <= 4294967295 {
		goto H
	}
	aT = l >> 32
	if j == o {
		goto I
	}
	L = o
J:
	aU = l & 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0+j<<3))) = aU
	if aU == 0 {
		goto K
	}
	z = j
L:
	if 66 <= j {
		goto M
	}
	N = j + 1
	O = l0 + N<<3
	bk = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = bk + aT
	A = N
	B = L
	C = z
N:
	if A <= B {
		q = A
		o = B
		y = C
		goto C
	}
	k = C
e:
	P = 0
	if k < P {
		r = P
		goto b
	}
	if k == 0 {
		goto O
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0+k<<3)))
	if bl != -1 {
		goto P
	}
	u = k<<3 + l0 - 8
	D = k
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(u+8))) = 0
	bm = *(*int64)(unsafe.Add(a, uint32(u)))
	aV = bm - 4294967296
	*(*int64)(unsafe.Add(a, uint32(u))) = aV
	Q = 1
	E = D - Q
	if D == Q {
		r = E
		goto b
	}
	if aV == -1 {
		u = u - 8
		D = E
		goto Q
	}
	r = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 2046
	m.StepsLeft = b
	return r
f:
	n = 66
	goto c
g:
	n = 65
	goto c
h:
	n = 64
	goto c
i:
	c = 60
	d = 63
	e = 61
	g = T
	h = R
	i = S
	f = 62
	goto a
j:
	c = 56
	d = 59
	e = 57
	g = W
	h = U
	i = V
	f = 58
	goto a
k:
	c = 52
	d = 55
	e = 53
	g = Z
	h = X
	i = Y
	f = 54
	goto a
l:
	c = 48
	d = 51
	e = 49
	g = ac
	h = aa
	i = ab
	f = 50
	goto a
m:
	c = 44
	d = 47
	e = 45
	g = af
	h = ad
	i = ae
	f = 46
	goto a
n:
	c = 40
	d = 43
	e = 41
	g = ai
	h = ag
	i = ah
	f = 42
	goto a
o:
	c = 36
	d = 39
	e = 37
	g = al
	h = aj
	i = ak
	f = 38
	goto a
p:
	c = 32
	d = 35
	e = 33
	g = ao
	h = am
	i = an
	f = 34
	goto a
q:
	c = 28
	d = 31
	e = 29
	g = ar
	h = ap
	i = aq
	f = 30
	goto a
r:
	c = 24
	d = 27
	e = 25
	g = au
	h = as
	i = at
	f = 26
	goto a
s:
	c = 20
	d = 23
	e = 21
	g = ax
	h = av
	i = aw
	f = 22
	goto a
t:
	c = 16
	d = 19
	e = 17
	g = aA
	h = ay
	i = az
	f = 18
	goto a
u:
	c = 12
	d = 15
	e = 13
	g = aD
	h = aB
	i = aC
	f = 14
	goto a
v:
	c = 8
	d = 11
	e = 9
	g = aG
	h = aE
	i = aF
	f = 10
	goto a
w:
	c = 4
	d = 7
	e = 5
	g = aJ
	h = aH
	i = aI
	f = 6
	goto a
x:
	F = c
	goto y
A:
	x = w + 4
	if x <= n-3 {
		w = x
		p = p + 32
		goto z
	}
	G = x
	goto B
D:
	j = q
	l = aN
	goto d
G:
	j = s + 2
	l = aR
	goto d
F:
	j = s + 1
	l = aQ
	goto d
H:
	A = j + 1
	B = o
	C = j
	goto N
I:
	if aT != -1 {
		L = o + 1
		goto J
	}
	k = o
	goto e
K:
	z = y
	goto L
M:
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if 4503599627370495 < uint64(bj&4503599627370495) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = 9223372036854775807
R:
	k = z
	goto e
O:
	r = k
	goto b
P:
	r = k
	goto b
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aM, b, aN, w, f, S, T, U, aO, aP, aQ, aR, aS, V, x int32
	var aT, W, aU, X, Y, l, aV, y, aW, j, aX, Z, aa, r, aY, z int32
	var ab, aZ, o, s, a0, A, a1, a2, a3, a4, a5, a6, a7, a8, a9, ac int32
	var ba, ad, bb, B, C, D, E, ae, bc, bd, af, ag, ah, ai, be, F int32
	var bf, bg, aj, t, e, ak, p, u, bh, G, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, d, al, n, am, bs, bt, an, H, I, J, ao, bu int32
	var bv, bw, bx, by, ap, K, bz, aq, bA, ar, as, bB, bC, q, at, bD int32
	var bE, bF, bG, au, bH, av, aw, bI, bJ, L, bK, g, ax, ay, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, az, bT, h, aA, aB, bU, aC, bV, bW, bX int32
	var i, aD, aE, bY, aF, aG, bZ, b0, b1, b2, b3, k, b4, b5, N, O int32
	var P, Q, b6, b7, aH, b8, b9, aI int32
	var ca, aJ, aK, R, aL, cb, cc, cd, ce, cf int64
	v = 0
	aM = m.G0
	b = aM - 144
	m.G0 = b
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca != -506806140923 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = b + 60
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	S = b + 68
	T = l2 + 16
	U = *(*int32)(unsafe.Add(a, uint32(T+l1<<3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U != aO {
		goto k
	}
	V = w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	aT = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	m.StepsLeft = c - 1
	W = Fn6851(m, l0, 25524968, S, b+72)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if W == x {
		Q = v
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 | 1
	X = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	if l1 != 0 {
		goto m
	}
	Y = 8637704
n:
	l = b + 84
	m.StepsLeft = c - 1
	aV = Fn7583(m, l0, Y, l)
	a = m.M
	c = m.StepsLeft
	if aV != 0 {
		goto o
	}
	F = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25380808
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != aj {
		goto q
	}
r:
	if F == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(F) | -498216206336
	e = 0
	ak = t + 16
	aK = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(aK) < 18446743571198377984 {
		goto c
	}
	p = base.I32_wrap_i64(aK)
	u = p & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if bh != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if bi == 0 {
		goto c
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(bj)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if bk == 1 {
		goto t
	}
u:
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, bp, p, br)
	a = m.M
	c = m.StepsLeft
c:
	R = *(*int64)(unsafe.Add(a, uint32(b+72)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = R
	if uint64(R) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&-1048576)))
	if d == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if al != t {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(e) < uint32(n) {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+196))
	an = bt + n
	if uint32(an) < uint32(e) {
		goto e
	}
	H = 1
	I = an
w:
	if uint32(e) < uint32(n) {
		goto x
	}
	J = n
y:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = J
	if uint32(H) < uint32(I) {
		goto z
	}
	ao = H
A:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ao - J
B:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	if uint32(l1) <= 1 {
		goto C
	}
	K = l2 + 24
D:
	aL = *(*int64)(unsafe.Add(a, uint32(K)))
	if aL&-4294967296 != -498216206336 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ar = base.I32_wrap_i64(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	if ar == 0 {
		N = as
		O = f
		P = e
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 2
	cb = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	q = b + 44
	at = b + 140
	m.StepsLeft = c - 1
	bD = Fn7685(m, l0, q, bC+1032, b+8, 540, at)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		k = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25524412
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 3
	cc = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	m.StepsLeft = c - 1
	bG = Fn7685(m, l0, q, bF+1740, b, 540, at)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		k = e
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(au) <= 2 {
		goto F
	}
	av = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(aw)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[40])))
	L = b + 132
	bK = m.G0
	g = bK - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25524444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 6
	cd = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cd
	m.StepsLeft = c - 1
	ax = Fn7685(m, l0, q, bJ+1888, g+8, 540, g+28)
	a = m.M
	c = m.StepsLeft
	if ax == aw {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(ay) <= 5 {
		goto H
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bN == 0 {
		goto f
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(bO)
f:
	m.G0 = g + 32
	if ax == 0 {
		k = e
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+133)))
	if bP == 0 {
		goto I
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[40])))
	az = 540
	bT = m.G0
	h = bT - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25524500
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 2
	ce = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ce
	m.StepsLeft = c - 1
	aA = Fn7685(m, l0, q, bS+az, h+8, az, h+28)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		goto J
	}
K:
	m.G0 = h + 32
	if aA == 0 {
		k = e
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	bX = m.G0
	i = bX - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25524524
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 2
	cf = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cf
	m.StepsLeft = c - 1
	aD = Fn7685(m, l0, q, bW+988, i+8, 540, i+28)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		goto L
	}
M:
	m.G0 = i + 32
	if aD == 0 {
		k = e
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b)+76)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	*(*int64)(unsafe.Add(a, uint32(aG+32))) = base.I64_extend_i32_u(bZ|b0<<2|b1<<6|b2<<7|b3<<8) | -541165879296
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aG) | -498216206336
	k = 1
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = b5
	O = b4
	P = k
h:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	Q = P
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	aH = Q
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	aI = aH
O:
	m.G0 = b + 144
	m.StepsLeft = c
	return aI
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8445898
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+32, 1)
	a = m.M
	c = m.StepsLeft
	aI = v
	goto O
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	m.StepsLeft = c - 1
	aP = Fn6852(m, l0, b+80, 51, S)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aP == 0 {
		aH = v
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	V = aS
	goto l
m:
	Y = T
	goto n
o:
	y = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = c - 1
	j = Fn1181(m, l0, aW, y, y)
	a = m.M
	c = m.StepsLeft
	if j == y {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = aX - 16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(r) < uint32(aa) {
		goto P
	}
	ad = Z
Q:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = r
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bb == 0 {
		goto i
	}
	B = 0
	C = B
	D = B
	E = B
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ae-16)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bd+C)))
	*(*int64)(unsafe.Add(a, uint32(ae+D))) = base.I64_extend_i32_u(af) | -489626271744
	ag = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if ag != 0 {
		goto S
	}
T:
	ai = E + 1
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ai) < uint32(be) {
		C = C + 4
		D = D + 8
		E = ai
		goto R
	}
i:
	F = j
	goto p
P:
	aY = m.G1
	z = r << 3
	ab = aa - r
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int64)(unsafe.Add(a, uint32(aZ+z)))
	if uint64(aJ) < 18446743571198377984 {
		goto d
	}
	o = base.I32_wrap_i64(aJ)
	s = o & -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if a1 == 0 {
		goto d
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if a3 == 1 {
		goto V
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, a7, o, a9)
	a = m.M
	c = m.StepsLeft
d:
	ac = ab - 1
	if ac != 0 {
		z = z + 8
		ab = ac
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = ba - 16
	goto Q
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(aY+172)))
	if a5 != a6 {
		goto d
	}
	goto W
S:
	ah = 1
	m.StepsLeft = c - 1
	Fn1174(m, ag, j, ah, E+int32(uint32(bc)>>21), ah)
	a = m.M
	c = m.StepsLeft
	goto T
q:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto r
s:
	Q = 0
	goto g
t:
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bm != bo {
		goto c
	}
	goto u
X:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto B
e:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bu != 1 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if bv != 0 {
		goto a
	}
	if al != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = t
	bx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	by = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bx) < uint32(by) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
v:
	am = 1
	if uint32(am) < uint32(n) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = am
	I = bs + n
	goto w
x:
	J = e
	goto y
z:
	ao = I
	goto A
Y:
	m.StepsLeft = c - 1
	bw = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		goto X
	}
	goto Z
C:
	K = 8637704
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	m.StepsLeft = c - 1
	bz = Fn6542(m, l0, K, b+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8445898
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if aq != 0 {
		goto aa
	}
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 36
	N = bA
	O = f
	P = e
	goto h
aa:
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
	goto ab
F:
	bH = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[50])))
	av = bH
	goto G
H:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[51]))))
	bM = bL | 256
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(bM)
	goto f
I:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 547, 0, 1)
	a = m.M
	c = m.StepsLeft
	k = e
	goto b
J:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(aB) <= 1 {
		goto ac
	}
	aC = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aC
	goto K
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[52])))
	aC = bU
	goto ad
L:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if uint32(aE) <= 1 {
		goto ae
	}
	aF = 1
af:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aF
	goto M
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[53])))
	aF = bY
	goto af
}
func Fn7515(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b4, c, ag, O, b, i, ah, b5, b6, ai, aj, ak, b7, al, b8, b9 int32
	var am, an, ca, ao, ap, cb, aq, ar, as, cc, at, au, av, cd, aw, ax int32
	var ce, ay, az, cf, aA, aB, cg, aC, aD, aE, ch, aF, aG, ci, aH, aI int32
	var cj, aJ, ck, aK, cl, cm, aL, cn, co, aM, cp, aN, aO, aP, aQ, aR int32
	var aS, D, cq, cr, cs, ct, aT, aU, aV, aW, cu, E, cv, aX, cw, o int32
	var cx, cy, aY, j, cz, cA, cB, cC, cD, cE, cF, cG, cH, F, cI, aZ int32
	var P, a0, cJ, a1, a2, cK, cL, cM, cN, cO, p, u, a3, v, G, cP int32
	var Q, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, f, a4, q, a5, c0 int32
	var c1, a6, R, S, T, a7, c2, c3, c4, c5, c6, l, c7, U, H, r int32
	var c8, c9, da, n, db, dc, dd, de, df, dg, dh, di, w, dj, dk, dl int32
	var dm, I, a8, dn, do, x, a9, ba, y, J, dp, V, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, g, bb, s, bc, dA, dB, bd, W, X, Y int32
	var be, dC, dD, dE, dF, dG, bf, bg, K, z, bh, A, L, dH, Z, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, h, bi, t, bj, dS, dT, bk int32
	var aa, ab, ac, bl, dU, dV, dW, dX, dY, dZ, e, bm, d0, d1, bn, B int32
	var d2, d3, d4, d5, d6, d7, bo int32
	var bp, bq, C, br, bs, bt, N, bu, bv, bw, k, d8, d9, bx, ad, ea int64
	var by, ae, bz, af, eb, ec, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2 int64
	var b3 float64
	b4 = m.G0
	c = b4 - 240
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(ag+16)))
	bq = bp & -4294967296
	if bq != -489626271744 {
		goto v
	}
	bo = 1
w:
	m.G0 = c + 240
	m.StepsLeft = d
	return bo
v:
	C = *(*int64)(unsafe.Add(a, uint32(ag+48)))
	if C&-4294967296 == -523986010112 {
		goto x
	}
	b = c + 116
	i = base.I32_wrap_i64(C)
	ah = 3
	b5 = i & ah
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b5)
	b6 = int32(uint32(i)>>2) & ah
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(b6)
	ai = 4
	aj = int32(uint32(i)>>(uint(ai)%32)) & 7
	if aj == ai {
		goto y
	}
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+9)) = uint16(ak)
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ak)
z:
	al = int32(uint32(i)>>7) & 3
	if al == 2 {
		goto A
	}
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(base.B2i32(al != 0))
B:
	am = int32(uint32(i)>>9) & 7
	if am == 4 {
		goto C
	}
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(an)
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(an)
D:
	ao = int32(uint32(i)>>12) & 7
	if ao == 4 {
		goto E
	}
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ap)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ap)
F:
	aq = 3
	ar = int32(uint32(i)>>15) & aq
	if ar == aq {
		goto G
	}
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+37)) = uint16(as)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(as)
H:
	at = 3
	au = int32(uint32(i)>>17) & at
	if au == at {
		goto I
	}
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+45)) = uint16(av)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(av)
J:
	aw = int32(uint32(i)>>19) & 3
	if aw == 2 {
		goto K
	}
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+53)) = uint16(ax)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(ax)
L:
	ay = int32(uint32(i)>>21) & 7
	if ay == 5 {
		goto M
	}
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+61)) = uint16(az)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(az)
N:
	aA = int32(uint32(i)>>24) & 3
	if aA == 2 {
		goto O
	}
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+69)) = uint16(aB)
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aB)
P:
	aC = 3
	aD = int32(uint32(i)>>26) & aC
	if aD == aC {
		goto Q
	}
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+77)) = uint16(aE)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aE)
R:
	aF = int32(uint32(i)>>28) & 3
	if aF == 2 {
		goto S
	}
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+85)) = uint16(aG)
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(aG)
T:
	aH = int32(uint32(i) >> 30)
	if aH == 2 {
		goto U
	}
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+93)) = uint16(aI)
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(aI)
V:
	bs = int64(uint64(C)>>32) & 3
	if bs == 2 {
		goto W
	}
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+101)) = uint16(aJ)
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ck)
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(bs)
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(aJ)
X:
	aK = base.I32_wrap_i64(int64(uint64(C)>>34)) & 3
	if aK != 0 {
		goto Y
	}
	cm = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(cm)
Z:
	bt = int64(uint64(C)>>36) & 7
	if bt == 6 {
		goto aa
	}
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+113)) = uint16(aL)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cn)
	*(*uint32)(unsafe.Add(a, uint32(b)+108)) = uint32(bt)
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(aL)
n:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l0 + 12
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = co
	if bq != -523986010112 {
		goto ab
	}
	aM = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aM
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = c - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aN
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25524844
	aO = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(aP+32)))
	if bu&-4294967296 == -523986010112 {
		D = 0
		goto o
	}
	aQ = 0
	aR = base.I32_wrap_i64(bu)
	if aR == aQ {
		D = aQ
		goto o
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	D = aS
o:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if cq != 0 {
		goto ad
	}
	bv = *(*int64)(unsafe.Add(a, uint32(c)+120))
	if bv&1095216660480 == 0 {
		aV = D
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[40])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+base.I32_wrap_i64(bv)<<2+752)))
	aT = ct
af:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aT
	aU = D | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(aU)
	aV = aU
ae:
	bw = *(*int64)(unsafe.Add(a, uint32(aP+24)))
	if bw&-4294967296 == -523986010112 {
		goto p
	}
	aW = base.I32_wrap_i64(bw)
	if aW == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aW
	cu = aV | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(cu)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+42)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+34)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+50)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+26)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25524864
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+58)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+49)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = k
	d8 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d8
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cv)
	aX = c + 16
	m.StepsLeft = d - 1
	cw = Fn7593(m, l0, 1, c+112, c+72, 97, E, aX)
	a = m.M
	d = m.StepsLeft
	if cw == E {
		B = E
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != 0 {
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(cN)+316)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = d9 | -489626271744
	p = cL
q:
	u = 2
	a3 = p + 32
	bx = *(*int64)(unsafe.Add(a, uint32(a3)))
	if uint64(bx) < 18446743571198377984 {
		goto e
	}
	v = base.I32_wrap_i64(bx)
	G = v & -1048576
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if cP != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if cQ == 0 {
		goto e
	}
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cR)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if cS == 1 {
		goto ah
	}
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[11])))
	m.StepsLeft = d - 1
	Fn3508(m, cX, v, cZ)
	a = m.M
	d = m.StepsLeft
e:
	ad = *(*int64)(unsafe.Add(a, uint32(c+232)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if f == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if a4 != p {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(q) {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a6 = c1 + q
	if uint32(a6) < uint32(u) {
		goto k
	}
	R = 3
	S = a6
ak:
	if uint32(u) < uint32(q) {
		goto al
	}
	T = q
am:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = T
	if uint32(R) < uint32(S) {
		goto an
	}
	a7 = R
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a7 - T
ap:
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l == 0 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c7 != 3 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H&64 != 0 {
		goto aq
	}
	r = U
ar:
	if H&1024 == 0 {
		goto as
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if dh^12648|(di^49) != 0 {
		goto at
	}
au:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4294967296
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a8 != 0 {
		goto av
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[40])))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(do)+316)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ea | -489626271744
aw:
	x = 1
	a9 = c + 232
	ba = I + 24
	by = *(*int64)(unsafe.Add(a, uint32(ba)))
	if uint64(by) < 18446743571198377984 {
		goto g
	}
	y = base.I32_wrap_i64(by)
	J = y & -1048576
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	if dp != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if dq == 0 {
		goto g
	}
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(dr)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto g
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if ds == 1 {
		goto ax
	}
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy<<2)+uint32(_consts[11])))
	m.StepsLeft = d - 1
	Fn3508(m, dx, y, dz)
	a = m.M
	d = m.StepsLeft
g:
	ae = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = ae
	if uint64(ae) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae)&-1048576)))
	if g == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bb != I {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(x) < uint32(s) {
		goto az
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bd = dB + s
	if uint32(bd) < uint32(x) {
		goto l
	}
	W = 2
	X = bd
aA:
	if uint32(x) < uint32(s) {
		goto aB
	}
	Y = s
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = Y
	if uint32(W) < uint32(X) {
		goto aD
	}
	be = W
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = be - Y
aF:
	bf = 0
	m.StepsLeft = d - 1
	bg = Fn7588(m, aX, l0)
	a = m.M
	d = m.StepsLeft
	if bg == bf {
		B = bf
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = base.I64_extend_i32_u(bg) | -489626271744
	z = 0
	bh = K + 16
	bz = *(*int64)(unsafe.Add(a, uint32(bh)))
	if uint64(bz) < 18446743571198377984 {
		goto h
	}
	A = base.I32_wrap_i64(bz)
	L = A & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(L)))
	if dH != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(L)+32))
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if dI == 0 {
		goto h
	}
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(dJ)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if dK == 1 {
		goto aG
	}
aH:
	dP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[11])))
	m.StepsLeft = d - 1
	Fn3508(m, dP, A, dR)
	a = m.M
	d = m.StepsLeft
h:
	af = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = af
	if uint64(af) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(af)&-1048576)))
	if h == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bi != K {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(z) < uint32(t) {
		goto aI
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bk = dT + t
	if uint32(bk) < uint32(z) {
		goto m
	}
	aa = 1
	ab = bk
aJ:
	if uint32(z) < uint32(t) {
		goto aK
	}
	ac = t
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ac
	if uint32(aa) < uint32(ab) {
		goto aM
	}
	bl = aa
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bl - ac
aO:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = c + 116
	eb = int64(*(*int8)(unsafe.Add(a, uint32(e))))
	ec = int64(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bA = *(*int64)(unsafe.Add(a, uint32(e)+4))
	if bA&1095216660480 == 0 {
		goto aP
	}
	bB = bA << 32 >> 28
aQ:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if uint32(bm) < 256 {
		goto aR
	}
	bC = base.I64_extend_i32_u(bm<<7) & 128
aS:
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if bD&1095216660480 == 0 {
		goto aT
	}
	bE = bD << 32 >> 23
aU:
	bF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if bF&1095216660480 == 0 {
		goto aV
	}
	bG = bF << 32 >> 20
aW:
	bH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if bH&1095216660480 == 0 {
		goto aX
	}
	bI = bH << 32 >> 17
aY:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if bJ&1095216660480 == 0 {
		goto aZ
	}
	bK = bJ << 32 >> 15
a0:
	bL = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if bL&1095216660480 == 0 {
		goto a1
	}
	bM = bL << 32 >> 13
a2:
	bN = *(*int64)(unsafe.Add(a, uint32(e)+56))
	if bN&1095216660480 == 0 {
		goto a3
	}
	bO = bN << 32 >> 11
a4:
	bP = *(*int64)(unsafe.Add(a, uint32(e)+64))
	if bP&1095216660480 == 0 {
		goto a5
	}
	bQ = bP << 32 >> 8
a6:
	bR = *(*int64)(unsafe.Add(a, uint32(e)+72))
	if bR&1095216660480 == 0 {
		goto a7
	}
	bS = bR << 32 >> 6
a8:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if bT&1095216660480 == 0 {
		goto a9
	}
	bU = bT << 32 >> 4
ba:
	bV = *(*int64)(unsafe.Add(a, uint32(e)+88))
	if bV&1095216660480 == 0 {
		goto bb
	}
	bW = bV << 32 >> 2
bc:
	bX = *(*int64)(unsafe.Add(a, uint32(e)+96))
	if bX&1095216660480 == 0 {
		goto bd
	}
	bY = bX << 32
be:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+105)))
	if d1 != 0 {
		goto bf
	}
	bn = 0
bg:
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+108))
	if bZ&1095216660480 == 0 {
		goto bh
	}
	b0 = bZ << 36
bi:
	b1 = eb | ec<<2 | bB | bC | bE | bG | bI | bK | bM | bO | bQ | bS | bU | bW | bY | base.I64_extend8_s(base.I64_extend_i32_u(bn))<<34 | b0
	b3 = base.F64_reinterpret_i64(b1)
	if base.F64_ne(b3, b3) != 0 {
		goto bj
	}
	b2 = b1
bk:
	*(*int64)(unsafe.Add(a, uint32(dZ+48))) = b2
	B = 1
i:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	bo = B
	goto w
x:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = br
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(O)
	base.MemoryFill(m, c+132, O, int32(90))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = br
	goto n
y:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	goto z
A:
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(b8)
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto X
Y:
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aK)
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	goto n
ab:
	aM = base.I32_wrap_i64(bp)
	goto ac
ad:
	aT = 0
	goto af
a:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = base.I64_extend_i32_u(o) | -489626271744
	p = cO
	goto q
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cx != 7 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY&64 != 0 {
		goto bl
	}
	j = cy
bm:
	if aY&1024 == 0 {
		goto bn
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = *(*int32)(unsafe.Add(a, uint32(j+3)))
	if cG^1634497385|(cH^1667853665) != 0 {
		goto a
	}
bo:
	F = 0
	cI = m.G0
	aZ = 16
	P = cI - aZ
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = F
	a0 = 1
	m.StepsLeft = d - 1
	cJ = Fn6547(m, l0, a0, 556, a0, F)
	a = m.M
	d = m.StepsLeft
	m.G0 = P + aZ
	if cJ == 0 {
		B = F
		goto i
	}
	a1 = 0
	m.StepsLeft = d - 1
	a2 = Fn5977(m, l0, 8537249, 12, a1)
	a = m.M
	d = m.StepsLeft
	if a2 == a1 {
		B = F
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = base.I64_extend_i32_u(a2) | -489626271744
	p = cK
	goto q
bl:
	j = o + 8
	goto bm
bn:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if cz != 105 {
		goto a
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if cA != 115 {
		goto a
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cB != 108 {
		goto a
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if cC != 97 {
		goto a
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if cD != 109 {
		goto a
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if cE != 105 {
		goto a
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	if cF == 99 {
		goto bo
	}
	goto a
ah:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV+172)))
	if cU != cW {
		goto e
	}
	goto ai
bp:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ap
k:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if c2 != 1 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if c3 != 0 {
		goto b
	}
	if a4 != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = p
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(c5) < uint32(c6) {
		goto b
	}
	m.StepsLeft = d - 1
	Fn3388(m, f, 21)
	a = m.M
	d = m.StepsLeft
	goto b
aj:
	a5 = 3
	if uint32(a5) < uint32(q) {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	R = a5
	S = c0 + q
	goto ak
al:
	T = u
	goto am
an:
	a7 = S
	goto ao
bq:
	m.StepsLeft = d - 1
	c4 = Fn1126(m, f+160, f+188)
	a = m.M
	d = m.StepsLeft
	if c4 == 0 {
		goto bp
	}
	goto br
f:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4294967299
	goto j
aq:
	r = l + 8
	goto ar
r:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4294967298
	goto j
bs:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if dl^12904|(dm^51) != 0 {
		goto f
	}
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4294967297
	goto j
at:
	if H&64 != 0 {
		goto bt
	}
	w = U
bu:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if dj^12648|(dk^50) != 0 {
		goto bs
	}
	goto s
as:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if c8 != 104 {
		goto t
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if c9 != 49 {
		goto t
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if da == 49 {
		goto au
	}
t:
	if H&64 != 0 {
		goto bv
	}
	n = U
bw:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if db != 104 {
		goto u
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if dc != 49 {
		goto u
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if dd == 50 {
		goto s
	}
u:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if de != 104 {
		goto f
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if df != 50 {
		goto f
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if dg == 51 {
		goto r
	}
	goto f
bv:
	n = l + 8
	goto bw
bt:
	w = l + 8
	goto bu
av:
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = base.I64_extend_i32_u(a8) | -489626271744
	goto aw
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+68))
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv+172)))
	if du != dw {
		goto g
	}
	goto ay
bx:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aF
l:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dC != 1 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if dD != 0 {
		goto c
	}
	if bb != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = I
	dF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dF) < uint32(dG) {
		goto c
	}
	m.StepsLeft = d - 1
	Fn3388(m, g, 21)
	a = m.M
	d = m.StepsLeft
	goto c
az:
	bc = 2
	if uint32(bc) < uint32(s) {
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	W = bc
	X = dA + s
	goto aA
aB:
	Y = x
	goto aC
aD:
	be = X
	goto aE
by:
	m.StepsLeft = d - 1
	dE = Fn1126(m, g+160, g+188)
	a = m.M
	d = m.StepsLeft
	if dE == 0 {
		goto bx
	}
	goto bz
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+68))
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN+172)))
	if dM != dO {
		goto h
	}
	goto aH
bA:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aO
m:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if dU != 1 {
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if dV != 0 {
		goto d
	}
	if bi != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = K
	dX = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dX) < uint32(dY) {
		goto d
	}
	m.StepsLeft = d - 1
	Fn3388(m, h, 21)
	a = m.M
	d = m.StepsLeft
	goto d
aI:
	bj = 1
	if uint32(bj) < uint32(t) {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aa = bj
	ab = dS + t
	goto aJ
aK:
	ac = z
	goto aL
aM:
	bl = ab
	goto aN
bB:
	m.StepsLeft = d - 1
	dW = Fn1126(m, h+160, h+188)
	a = m.M
	d = m.StepsLeft
	if dW == 0 {
		goto bA
	}
	goto bC
aP:
	bB = 64
	goto aQ
aR:
	bC = 256
	goto aS
aT:
	bE = 2048
	goto aU
aV:
	bG = 16384
	goto aW
aX:
	bI = 98304
	goto aY
aZ:
	bK = 393216
	goto a0
a1:
	bM = 1048576
	goto a2
a3:
	bO = 10485760
	goto a4
a5:
	bQ = 33554432
	goto a6
a7:
	bS = 201326592
	goto a8
a9:
	bU = 536870912
	goto ba
bb:
	bW = 2147483648
	goto bc
bd:
	bY = 8589934592
	goto be
bf:
	bn = d0
	goto bg
bh:
	b0 = 412316860416
	goto bi
bj:
	b2 = 9221120237041090560
	goto bk
}
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dN, b, dO, T, aT, U, f, aU, aV, aW, aX, dP, dQ, V, aY, W int32
	var aZ, dR, dS, dT, a0, X, a1, dU, dV, dW, a2, dX, dY, a3, k, a4 int32
	var a5, Y, a6, G, Z, dZ, aa, a7, ab, a8, a9, ba, bb, bc, bd, be int32
	var bf, ac, d0, d1, bg, bh, d2, bi, bj, d3, d4, d5, d6, bk, d, w int32
	var bl, bm, bn, bo, bp, d7, d8, d9, bq, ad, br, bs, ea, eb, ec, bt int32
	var ae, bu, ed, ee, ef, eg, bv, af, bw, bx, by, bz, eh, ei, ej, bA int32
	var ag, bB, bC, ek, el, em, ah, bD, en, eo, ep, eq, bE, ai, bF, bG int32
	var bH, bI, er, es, et, bJ, aj, bK, bL, eu, ev, ew, A, bM, ex, ey int32
	var ez, ak, bN, eA, eB, eC, eD, bO, al, H, am, bP, bQ, bR, eE, eF int32
	var eG, bS, eH, bT, bU, eI, eJ, eK, eL, bV, an, ao, I, ap, aq, ar int32
	var bW, as, bX, bY, bZ, eM, eN, eO, b0, b1, eP, b2, b3, at, b4, au int32
	var b5, av, b6, b7, eQ, eR, b8, aw, eS, b9, ca, eT, eU, eV, cb, ax int32
	var eW, cc, cd, eX, ce, eY, cf, ay, cg, eZ, e0, e1, e2, ch, az, ci int32
	var cj, ck, e3, e4, cl, aA, cm, cn, e5, e6, e7, l, co, n, x, e8 int32
	var e9, fa, fb, cp, fc, fd, fe, ff, fg, fh, cq, cr, cs, ct, fi, aB int32
	var g, aC, fj, cu, fk, fl, cv, B, fm, fn, cw, fo, cx, fp, fq, fr int32
	var cy, J, r, i, fs, ft, fu, cz, aD, K, cA, cB, cC, aE, aF, fv int32
	var cD, fw, fx, fy, cE, cF, fz, fA, o, cG, L, fB, fC, fD, cH, fE int32
	var fF, fG, fH, cI, fI, fJ, p, y, fK, fL, fM, fN, cJ, fO, fP, fQ int32
	var fR, fS, fT, cK, cL, cM, cN, aG, h, aH, fU, cO, fV, fW, cP, C int32
	var fX, fY, cQ, fZ, cR, f0, f1, f2, cS, N, s, j, f3, f4, f5, cT int32
	var aI, O, cU, cV, cW, aJ, aK, f6, cX, f7, f8, f9, cY, cZ, ga, gb int32
	var q, c0, P, gc, gd, ge, c1, gf, gg, gh, gi, c2, gj, gk, gl, gm int32
	var c3, c4, gn, gp, gq, gr, D, gs, c5, c6, gt, c7, gu, gv, gw, e int32
	var gx, c8, c9, da int32
	var Q, aL, db, dc, aM, gy, dd, R, S, aN, de, gz, gA, E, df, dg int64
	var aO, dh, di, dj, t, dk, dl, gB, aP, gC, dm, dn, do, gD, dp, gE int64
	var u, dq, dr, aQ, ds, dt, F, aR, du, dv, dw, aS, v, dx, z, dy int64
	var dz, dA, dB, dC, dD, dE, dF, gF, dG, dH, dI, dJ, dK, dL, dM, gG int64
	_ = dQ
	dN = m.G0
	b = dN - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 25954168
	dO = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(dO)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 163208757249
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 | 1
	T = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	aT = b + 48
	U = m.G0
	f = U + -64
	m.G0 = f
	aU = l7 - 5
	if uint32(aU) < 7 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = l1 + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	do = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	if do != gD {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != dR {
		goto h
	}
	m.StepsLeft = c - 1
	dS = Fn8290(m, l0, l1, b+40)
	a = m.M
	c = m.StepsLeft
	if dS != 0 {
		goto p
	}
	e = 0
a:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	switch gx - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
d:
	m.G0 = b + 192
	m.StepsLeft = c
	return e
s:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8602406
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	aL = 1000000000
	db = Q * aL
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = db + base.I64_extend_i32_s(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dc
	aM = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(base.B2i32(uint64(dc) < uint64(db))) + (base.I64_extend_i32_s(aV>>31) + Q>>63&-1000000000 + int64(uint64(int64(uint64(Q)>>(uint(aM)%64))*aL+int64(uint64(Q&4294967295*aL)>>(uint(aM)%64)))>>(uint(aM)%64)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	gy = *(*int64)(unsafe.Add(a, uint32(aU<<3)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(f))) = gy * base.I64_extend_i32_u(l6)
	if 9 <= uint32(l8) {
		goto s
	}
	aW = U + -32
	aX = U + -48
	dP = *(*int32)(unsafe.Add(a, uint32(l8<<2)+uint32(_consts[57])))
	m.StepsLeft = c - 1
	Fn8051(m, aW, aX, f, dP)
	a = m.M
	c = m.StepsLeft
	dd = 0
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	S = *(*int64)(unsafe.Add(a, uint32(f)+32))
	aN = R * S
	if aN != dd {
		goto t
	}
	de = dd
u:
	gz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	E = 32
	df = int64(uint64(R) >> (uint(E) % 64))
	dg = int64(uint64(S) >> (uint(E) % 64))
	aO = 4294967295
	dh = R & aO
	di = S & aO
	dj = int64(uint64(dh*di)>>(uint(E)%64)) + dh*dg
	t = gz*S + R*gA + df*dg + int64(uint64(dj)>>(uint(E)%64)) + int64(uint64(di*df+dj&aO)>>(uint(E)%64))
	dQ = base.B2i32(t < 0)
	if t < 0 {
		goto v
	}
	dk = t
w:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dk
	if t < 0 {
		goto x
	}
	dl = aN
y:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dl
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, aW, aX, f)
	a = m.M
	c = m.StepsLeft
	gB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	aP = t >> 63
	gC = *(*int64)(unsafe.Add(a, uint32(f)+48))
	dm = aP ^ gC - aP
	V = base.I32_wrap_i64(dm)
	if V < 0 {
		goto z
	}
	aY = V
A:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aY
	dn = 63
	*(*int64)(unsafe.Add(a, uint32(aT))) = aP ^ gB + int64(uint64(t)>>(uint(dn)%64)) + dm<<32>>(uint(dn)%64)
	m.G0 = f - -64
	goto o
t:
	de = -1
	goto u
v:
	dk = de - t
	goto w
x:
	dl = 0 - aN
	goto y
z:
	aY = V + 1000000000
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8592659
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = b + 4
	a4 = b + 48
	dq = 1000000000
	dr = base.I64_div_s(u, dq)
	aQ = u - dr*dq
	a5 = base.I32_wrap_i64(aQ)
	if aQ < 0 {
		goto E
	}
	Y = a5
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	G = a6 + Y
	if base.B2i32(Y < 0) == base.B2i32(G < a6) {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = gE
	goto g
h:
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	dp = *(*int64)(unsafe.Add(a, uint32(dT+32)))
	if dp&-4294967296 == -541165879296 {
		goto H
	}
	m.StepsLeft = c - 1
	a0 = Fn8282(m, l0, W)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		goto I
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	dU = base.I32_div_s(aZ, int32(1000000))
	dV = *(*int32)(unsafe.Add(a, uint32(a1)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+24))
	m.StepsLeft = c - 1
	m.T0[dW].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, a1, base.F64_convert_i64_s(base.I64_extend_i32_s(dU)+do*1000), X, b+4, b+40, b+188)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a2 <= X {
		goto J
	}
	if a2 == 7 {
		goto K
	}
	a3 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, a3, 1)
	a = m.M
	c = m.StepsLeft
	e = a3
	goto a
H:
	u = base.I64_extend32_s(dp) * 60000000000
	goto g
I:
	e = 0
	goto a
J:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = base.I64_extend_i32_s(dX+dY) * 1000000
	goto g
K:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
L:
	m.StepsLeft = c - 1
	Fn8295(m, b+68, k)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d3 == 1 {
		goto M
	}
	d5 = 84
	*(*uint16)(unsafe.Add(a, uint32(bj+bi<<1))) = uint16(d5)
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6 + bk
	d = b + 68
	w = b + 16
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = base.I32_div_s(bl, int32(10))
	bn = bm + 48
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if d7 == bk {
		goto O
	}
	d8 = bn & 255
	*(*uint16)(unsafe.Add(a, uint32(bp+bo<<1))) = uint16(d8)
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = 1
	ad = d9 + bq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	br = bl - bm*10 + 48
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ea == bq {
		goto Q
	}
	eb = br & 255
	*(*uint16)(unsafe.Add(a, uint32(bs+ad<<1))) = uint16(eb)
R:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = 1
	ae = ec + bt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ed == bt {
		goto S
	}
	ef = 58
	*(*uint16)(unsafe.Add(a, uint32(bu+ae<<1))) = uint16(ef)
T:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = 1
	af = eg + bv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bx = base.I32_div_s(bw, int32(10))
	by = bx + 48
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eh == bv {
		goto U
	}
	ei = by & 255
	*(*uint16)(unsafe.Add(a, uint32(bz+af<<1))) = uint16(ei)
V:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = 1
	ag = ej + bA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	bB = bw - bx*10 + 48
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ek == bA {
		goto W
	}
	el = bB & 255
	*(*uint16)(unsafe.Add(a, uint32(bC+ag<<1))) = uint16(el)
X:
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = em + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	if l2&255 == 254 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	en = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if en == 1 {
		goto Y
	}
	ep = 58
	*(*uint16)(unsafe.Add(a, uint32(bD+ah<<1))) = uint16(ep)
Z:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = 1
	ai = eq + bE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bG = base.I32_div_s(bF, int32(10))
	bH = bG + 48
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if er == bE {
		goto aa
	}
	es = bH & 255
	*(*uint16)(unsafe.Add(a, uint32(bI+ai<<1))) = uint16(es)
ab:
	et = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = 1
	aj = et + bJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	bK = bF - bG*10 + 48
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eu == bJ {
		goto ac
	}
	ev = bK & 255
	*(*uint16)(unsafe.Add(a, uint32(bL+aj<<1))) = uint16(ev)
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = ew + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	bM = l2 & 255
	if bM == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ak = ex + (ey*1000 + ez*1000000)
	if bM == 255 {
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eI == 1 {
		goto af
	}
	eK = 46
	*(*uint16)(unsafe.Add(a, uint32(bU+A<<1))) = uint16(eK)
ag:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = eL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bV
	ao = ak
	ap = 100000000
	ar = bV
	as = 0
	an = ao
	I = ap
	aq = ar
	bW = as
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = base.I32_div_s(an, I)
	bY = bX + 48
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eM == 1 {
		goto ai
	}
	eN = bY & 255
	*(*uint16)(unsafe.Add(a, uint32(bZ+aq<<1))) = uint16(eN)
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = 1
	b1 = eO + b0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b1
	eP = base.I32_div_s(I, int32(10))
	b2 = bW + b0
	b3 = 255
	if uint32(b2&b3) < uint32(l2&b3) {
		ao = an - I*bX
		ap = eP
		ar = b1
		as = b2
		an = ao
		I = ap
		aq = ar
		bW = as
		goto ah
	}
e:
	if l5 != 1 {
		goto ak
	}
al:
	l = b + 72
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	switch l4 {
	case 0:
		goto am
	case 1:
		goto i
	case 2:
		goto an
	default:
		goto B
	}
j:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Y = a5 + 1000000000
	goto F
G:
	ds = aQ>>63 + dr
	dt = *(*int64)(unsafe.Add(a, uint32(a4)))
	F = dt + ds
	Z = base.B2i32(ds < 0) ^ base.B2i32(F < dt)
	if 1000000000 <= G {
		goto ao
	}
	if Z != 0 {
		goto j
	}
	dw = F
	aa = G
ap:
	a7 = 1000000
	ab = base.I32_div_s(aa, a7)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	a8 = aa - ab*a7
	a9 = 1000
	ba = base.I32_div_s(a8, a9)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = a8 - ba*a9
	aS = 1000
	v = base.I64_extend_i32_s(ab) + dw*aS
	dx = base.I64_div_s(v, aS)
	z = 63
	dy = 60
	dz = base.I64_rem_s((v-dx*aS)>>(uint(z)%64)+dx, dy)
	bb = 60
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = base.I32_wrap_i64(dz>>(uint(z)%64))&bb + base.I32_wrap_i64(dz)
	dA = 60000
	dB = base.I64_div_s(v, dA)
	dC = base.I64_rem_s((v-dB*dA)>>(uint(z)%64)+dB, dy)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = base.I32_wrap_i64(dC>>(uint(z)%64))&bb + base.I32_wrap_i64(dC)
	dD = 3600000
	dE = base.I64_div_s(v, dD)
	dF = base.I64_rem_s((v-dE*dD)>>(uint(z)%64)+dE, int64(24))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = base.I32_wrap_i64(dF>>(uint(z)%64))&24 + base.I32_wrap_i64(dF)
	gF = base.I64_div_u_s(v+46387767571200000, int64(86400000))
	bc = 3
	bd = base.I32_wrap_i64(gF)<<2 | bc
	be = 146097
	bf = base.I32_div_u_s(bd, be)
	dG = base.I64_extend_i32_u(bd-bf*be|bc) * 2939745
	ac = base.I32_wrap_i64(dG)
	d0 = base.B2i32(3598247879 < uint32(ac))
	*(*int32)(unsafe.Add(a, uint32(k))) = bf*100 + base.I32_wrap_i64(int64(uint64(dG)>>32)) + d0 - 1468000
	d1 = base.I32_div_u_s(ac, int32(11758980))
	bg = d1*2141 + 132377
	if 3598247879 < uint32(ac) {
		goto aq
	}
	bh = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = int32(uint32(bg)>>16) + bh
	d2 = base.I32_div_u_s(bg&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d2 + 1
	goto L
ao:
	aR = F + 1
	dZ = base.B2i32(aR < F)
	if Z|dZ != 0 {
		goto j
	}
	if aR < F {
		goto as
	}
	du = aR
at:
	if Z != 0 {
		goto au
	}
	dv = du
av:
	dw = dv
	aa = G - 1000000000
	goto ap
as:
	du = 0
	goto at
au:
	dv = 1
	goto av
aq:
	bh = -11
	goto ar
M:
	d4 = 84
	*(*uint8)(unsafe.Add(a, uint32(bi+bj))) = uint8(d4)
	goto N
O:
	*(*uint8)(unsafe.Add(a, uint32(bo+bp))) = uint8(bn)
	goto P
Q:
	*(*uint8)(unsafe.Add(a, uint32(ad+bs))) = uint8(br)
	goto R
S:
	ee = 58
	*(*uint8)(unsafe.Add(a, uint32(ae+bu))) = uint8(ee)
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(af+bz))) = uint8(by)
	goto V
W:
	*(*uint8)(unsafe.Add(a, uint32(ag+bC))) = uint8(bB)
	goto X
Y:
	eo = 58
	*(*uint8)(unsafe.Add(a, uint32(ah+bD))) = uint8(eo)
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(ai+bI))) = uint8(bH)
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(aj+bL))) = uint8(bK)
	goto ad
ae:
	if ak == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eA == 1 {
		goto aw
	}
	eC = 46
	*(*uint16)(unsafe.Add(a, uint32(bN+A<<1))) = uint16(eC)
ax:
	eD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = eD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bO
	al = ak
	H = 100000000
	am = bO
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = base.I32_div_s(al, H)
	bQ = bP + 48
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eE == 1 {
		goto az
	}
	eF = bQ & 255
	*(*uint16)(unsafe.Add(a, uint32(bR+am<<1))) = uint16(eF)
aA:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = eG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bS
	eH = base.I32_div_s(H, int32(10))
	bT = al - H*bP
	if bT != 0 {
		al = bT
		H = eH
		am = bS
		goto ay
	}
	goto e
aw:
	eB = 46
	*(*uint8)(unsafe.Add(a, uint32(bN+A))) = uint8(eB)
	goto ax
az:
	*(*uint8)(unsafe.Add(a, uint32(am+bR))) = uint8(bQ)
	goto aA
af:
	eJ = 46
	*(*uint8)(unsafe.Add(a, uint32(A+bU))) = uint8(eJ)
	goto ag
ai:
	*(*uint8)(unsafe.Add(a, uint32(aq+bZ))) = uint8(bY)
	goto aj
ak:
	if u <= 0 {
		goto aB
	}
	dH = 1
aC:
	dI = 60000000000
	dJ = base.I64_div_s(u, dI)
	dK = (u - dJ*dI) << 1
	dL = dK >> 63
	if 59999999999 < uint64(dK^dL-dL) {
		goto aD
	}
	dM = 0
aE:
	at = base.I32_wrap_i64(dM + dJ)
	b4 = at >> 31
	au = at ^ b4 - b4
	b5 = base.I32_div_u_s(au, int32(60))
	if 0 <= at {
		goto aF
	}
	av = 45
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eQ == 1 {
		goto aH
	}
	*(*uint16)(unsafe.Add(a, uint32(b7+b6<<1))) = uint16(av)
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = 1
	aw = eR + b8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	eS = base.I32_div_u_s(au, int32(600))
	b9 = eS + 48
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eT == b8 {
		goto aJ
	}
	eU = b9 & 255
	*(*uint16)(unsafe.Add(a, uint32(ca+aw<<1))) = uint16(eU)
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cb = 1
	ax = eV + cb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	eW = base.I32_rem_u_s(b5, int32(10))
	cc = eW | 48
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eX == cb {
		goto aL
	}
	*(*uint16)(unsafe.Add(a, uint32(cd+ax<<1))) = uint16(cc)
aM:
	ce = au - b5*60
	eY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = 1
	ay = eY + cf
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eZ == cf {
		goto aN
	}
	e1 = 58
	*(*uint16)(unsafe.Add(a, uint32(cg+ay<<1))) = uint16(e1)
aO:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = 1
	az = e2 + ch
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	ci = base.I32_div_u_s(ce&255, int32(10))
	cj = ci | 48
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if e3 == ch {
		goto aP
	}
	*(*uint16)(unsafe.Add(a, uint32(ck+az<<1))) = uint16(cj)
aQ:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = 1
	aA = e4 + cl
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	cm = ce - ci*10 | 48
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if e5 == cl {
		goto aR
	}
	e6 = cm & 255
	*(*uint16)(unsafe.Add(a, uint32(cn+aA<<1))) = uint16(e6)
aS:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e7 + 1
	goto al
aB:
	dH = 4294967295
	goto aC
aD:
	dM = dH
	goto aE
aF:
	av = 43
	goto aG
aH:
	*(*uint8)(unsafe.Add(a, uint32(b6+b7))) = uint8(av)
	goto aI
aJ:
	*(*uint8)(unsafe.Add(a, uint32(aw+ca))) = uint8(b9)
	goto aK
aL:
	*(*uint8)(unsafe.Add(a, uint32(ax+cd))) = uint8(cc)
	goto aM
aN:
	e0 = 58
	*(*uint8)(unsafe.Add(a, uint32(cg+ay))) = uint8(e0)
	goto aO
aP:
	*(*uint8)(unsafe.Add(a, uint32(az+ck))) = uint8(cj)
	goto aQ
aR:
	*(*uint8)(unsafe.Add(a, uint32(cn+aA))) = uint8(cm)
	goto aS
i:
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = c - 1
	gm = Fn8299(m, b+68, gG, l3)
	a = m.M
	c = m.StepsLeft
	if gm == 0 {
		goto aT
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if c3 == c4 {
		goto aU
	}
	if 1073741823 <= uint32(c3-c4) {
		goto aV
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gu == 1 {
		goto aW
	}
	m.StepsLeft = c - 1
	gw = Fn5138(m, b+68, c7, 0)
	a = m.M
	c = m.StepsLeft
	e = gw
	goto a
f:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gl + 1
	goto i
an:
	p = *(*int32)(unsafe.Add(a, uint32(co+16)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fK == 1 {
		goto aX
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(fR-y) <= 1 {
		goto aY
	}
	cK = y
aZ:
	cL = cK + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	if uint32(cL) < uint32(y) {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM != 0 {
		goto a0
	}
	cN = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(y<<1+cN))) = 2162779
a2:
	aG = 0
	h = b + 68
	aH = b + 72
	fU = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if fU != 1 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&1024 != 0 {
		goto a3
	}
	m.StepsLeft = c - 1
	f1 = Fn5134(m, h)
	a = m.M
	c = m.StepsLeft
	if f1 != 0 {
		goto k
	}
	q = 0
b:
	if q == 0 {
		e = aG
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gc == 1 {
		goto a4
	}
	if P == c0 {
		goto a5
	}
	c2 = P
a6:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gk = 93
	*(*uint16)(unsafe.Add(a, uint32(gj+c2<<1))) = uint16(gk)
	goto f
am:
	n = *(*int32)(unsafe.Add(a, uint32(co+16)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e8 == 1 {
		goto a7
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == ff {
		goto a8
	}
	cq = x
a9:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	if uint32(cr) < uint32(x) {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cs != 0 {
		goto ba
	}
	ct = 2
bb:
	fi = 91
	*(*uint16)(unsafe.Add(a, uint32(x<<1+ct))) = uint16(fi)
bc:
	aB = 0
	g = b + 68
	aC = b + 72
	fj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if fj != 1 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if cu&1024 != 0 {
		goto bd
	}
	m.StepsLeft = c - 1
	fq = Fn5134(m, g)
	a = m.M
	c = m.StepsLeft
	if fq != 0 {
		goto l
	}
	o = 0
c:
	if o == 0 {
		e = aB
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB == 1 {
		goto be
	}
	if L == cG {
		goto bf
	}
	cI = L
bg:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fJ = 93
	*(*uint16)(unsafe.Add(a, uint32(fI+cI<<1))) = uint16(fJ)
	goto f
a7:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(e9) < uint32(x+1) {
		goto bh
	}
	cp = x
bi:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fd = 91
	*(*uint8)(unsafe.Add(a, uint32(cp+fc))) = uint8(fd)
	fe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe + 1
	goto bc
bh:
	m.StepsLeft = c - 1
	fa = Fn1105(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if fa != 0 {
		fb = *(*int32)(unsafe.Add(a, uint32(b)+84))
		cp = fb
		goto bi
	}
	e = 0
	goto a
a8:
	m.StepsLeft = c - 1
	fg = Fn1106(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if fg != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(b)+84))
		cq = fh
		goto a9
	}
	e = 0
	goto a
ba:
	ct = cs
	goto bb
l:
	fr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if cy&64 != 0 {
		goto bj
	}
	J = fr
bk:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cy&1024 != 0 {
		goto bl
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fw) < uint32(i+r) {
		goto bm
	}
	cE = r
bn:
	cF = i << 1
	if cF != 0 {
		goto bo
	}
bp:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fA + i
bq:
	o = 1
	goto c
bd:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(fl) < uint32(cv+B) {
		goto br
	}
	cw = cv
bs:
	if B != 0 {
		goto bt
	}
bu:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fp + B
	o = 1
	goto c
br:
	m.StepsLeft = c - 1
	fm = Fn1105(m, aC, B)
	a = m.M
	c = m.StepsLeft
	if fm != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(g)+16))
		cw = fn
		goto bs
	}
	o = 0
	goto c
bt:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cu&64 != 0 {
		goto bv
	}
	cx = fk
bw:
	base.MemoryCopy(m, fo+cw, cx, B)
	goto bu
bv:
	cx = n + 8
	goto bw
bj:
	J = n + 8
	goto bk
bx:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	fs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fs-r) < uint32(i) {
		goto by
	}
	cz = r
bz:
	aD = cz + i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	if uint32(aD) < uint32(r) {
		goto bx
	}
	if J != 0 {
		goto bA
	}
	K = 1
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cA != 0 {
		goto bC
	}
	cB = 2
bD:
	cC = r<<1 + cB
	if uint32(i) <= 15 {
		goto bE
	}
	m.StepsLeft = c - 1
	Fn315(m, K, i, cC, aD-r)
	a = m.M
	c = m.StepsLeft
	o = 1
	goto c
by:
	m.StepsLeft = c - 1
	ft = Fn1106(m, aC, i)
	a = m.M
	c = m.StepsLeft
	if ft != 0 {
		fu = *(*int32)(unsafe.Add(a, uint32(g)+16))
		cz = fu
		goto bz
	}
	o = 0
	goto c
bA:
	K = J
	goto bB
bC:
	cB = cA
	goto bD
bE:
	if i == 0 {
		goto bF
	}
	aE = cC
	aF = K
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(fv)
	cD = aF + 1
	if uint32(cD) < uint32(K+i) {
		aE = aE + 2
		aF = cD
		goto bG
	}
	goto bq
bF:
	o = 1
	goto c
bm:
	m.StepsLeft = c - 1
	fx = Fn1106(m, aC, i)
	a = m.M
	c = m.StepsLeft
	if fx != 0 {
		fy = *(*int32)(unsafe.Add(a, uint32(g)+16))
		cE = fy
		goto bn
	}
	o = 0
	goto c
bo:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, fz+cE<<1, J, cF)
	goto bp
be:
	if L == cG {
		goto bH
	}
	cH = L
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fF = 93
	*(*uint8)(unsafe.Add(a, uint32(cH+fE))) = uint8(fF)
	goto f
bH:
	m.StepsLeft = c - 1
	fC = Fn1105(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if fC == 0 {
		e = aB
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cH = fD
	goto bI
bf:
	m.StepsLeft = c - 1
	fG = Fn1106(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if fG == 0 {
		e = aB
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cI = fH
	goto bg
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(fL) < uint32(y+2) {
		goto bJ
	}
	cJ = y
bK:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fP = 8539
	*(*uint16)(unsafe.Add(a, uint32(cJ+fO))) = uint16(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fQ + 2
	goto a2
bJ:
	m.StepsLeft = c - 1
	fM = Fn1105(m, l, 2)
	a = m.M
	c = m.StepsLeft
	if fM != 0 {
		fN = *(*int32)(unsafe.Add(a, uint32(b)+84))
		cJ = fN
		goto bK
	}
	e = 0
	goto a
aY:
	m.StepsLeft = c - 1
	fS = Fn1106(m, l, 2)
	a = m.M
	c = m.StepsLeft
	if fS != 0 {
		fT = *(*int32)(unsafe.Add(a, uint32(b)+84))
		cK = fT
		goto aZ
	}
	e = 0
	goto a
a0:
	cN = cM
	goto a1
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if cS&64 != 0 {
		goto bL
	}
	N = f2
bM:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cS&1024 != 0 {
		goto bN
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(f7) < uint32(j+s) {
		goto bO
	}
	cY = s
bP:
	cZ = j << 1
	if cZ != 0 {
		goto bQ
	}
bR:
	gb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gb + j
bS:
	q = 1
	goto b
a3:
	fV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(fW) < uint32(cP+C) {
		goto bT
	}
	cQ = cP
bU:
	if C != 0 {
		goto bV
	}
bW:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f0 + C
	q = 1
	goto b
bT:
	m.StepsLeft = c - 1
	fX = Fn1105(m, aH, C)
	a = m.M
	c = m.StepsLeft
	if fX != 0 {
		fY = *(*int32)(unsafe.Add(a, uint32(h)+16))
		cQ = fY
		goto bU
	}
	q = 0
	goto b
bV:
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cO&64 != 0 {
		goto bX
	}
	cR = fV
bY:
	base.MemoryCopy(m, fZ+cQ, cR, C)
	goto bW
bX:
	cR = p + 8
	goto bY
bL:
	N = p + 8
	goto bM
bZ:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(f3-s) < uint32(j) {
		goto b0
	}
	cT = s
b1:
	aI = cT + j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	if uint32(aI) < uint32(s) {
		goto bZ
	}
	if N != 0 {
		goto b2
	}
	O = 1
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cU != 0 {
		goto b4
	}
	cV = 2
b5:
	cW = s<<1 + cV
	if uint32(j) <= 15 {
		goto b6
	}
	m.StepsLeft = c - 1
	Fn315(m, O, j, cW, aI-s)
	a = m.M
	c = m.StepsLeft
	q = 1
	goto b
b0:
	m.StepsLeft = c - 1
	f4 = Fn1106(m, aH, j)
	a = m.M
	c = m.StepsLeft
	if f4 != 0 {
		f5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
		cT = f5
		goto b1
	}
	q = 0
	goto b
b2:
	O = N
	goto b3
b4:
	cV = cU
	goto b5
b6:
	if j == 0 {
		goto b7
	}
	aJ = cW
	aK = O
b8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(f6)
	cX = aK + 1
	if uint32(cX) < uint32(O+j) {
		aJ = aJ + 2
		aK = cX
		goto b8
	}
	goto bS
b7:
	q = 1
	goto b
bO:
	m.StepsLeft = c - 1
	f8 = Fn1106(m, aH, j)
	a = m.M
	c = m.StepsLeft
	if f8 != 0 {
		f9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
		cY = f9
		goto bP
	}
	q = 0
	goto b
bQ:
	ga = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, ga+cY<<1, N, cZ)
	goto bR
a4:
	if P == c0 {
		goto b9
	}
	c1 = P
ca:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gg = 93
	*(*uint8)(unsafe.Add(a, uint32(c1+gf))) = uint8(gg)
	goto f
b9:
	m.StepsLeft = c - 1
	gd = Fn1105(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if gd == 0 {
		e = aG
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c1 = ge
	goto ca
a5:
	m.StepsLeft = c - 1
	gh = Fn1106(m, l, 1)
	a = m.M
	c = m.StepsLeft
	if gh == 0 {
		e = aG
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c2 = gi
	goto a6
aT:
	e = 0
	goto a
aU:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[40])))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+448))
	e = gr
	goto a
aV:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+160))
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = gs + c5
	c6 = 0
	m.StepsLeft = c - 1
	Fn11038(m, D, 129, c6, c5)
	a = m.M
	c = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = gt - 1
	e = c6
	goto a
aW:
	m.StepsLeft = c - 1
	gv = Fn5137(m, b+68, c7, 0)
	a = m.M
	c = m.StepsLeft
	e = gv
	goto a
m:
	m.StepsLeft = c - 1
	Fn1062(m, da)
	a = m.M
	c = m.StepsLeft
	goto d
r:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c9 == T {
		goto d
	}
	da = c9
	goto m
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c8 != T {
		da = c8
		goto m
	}
	goto d
	goto d
}
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, q, D, E, F, aI, aJ, aK, aL, aM, aN, G, aO, H int32
	var I, J, r, K, aP, aQ, s, L, N, t, aR, aS, aT, O, P, Q int32
	var aU, R, S, T, U, V, W, aV, u, aW, X, Y, aX, aY, Z, aa int32
	var v, ab, l, aZ, w, i, x, ac, ad, g, ae, a0, af, ag, j, ah int32
	var a1, a2, ai, y, aj, a3, a4, a5, ak, a6, a7, al, am, an, h, ao int32
	var a8, a9, ap, z, aq, ba, bb, bc, ar, bd, be, as, at, au, A, bf int32
	var bg, bh, d int32
	var n, B, bi, bj, bk, bl, av, aw, ax, C, bm, ay, o, p, az, bn int64
	var aA, aB, bo, k, aC, aD, aE, aF, aG, aH, bp, bq int64
	e = m.G0
	c = e + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f+271820) < 547580 {
		goto b
	}
	if f < 0 {
		goto g
	}
	if f != 275760 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == 9 {
		goto h
	}
	if G < 10 {
		goto b
	}
c:
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 755, H, 1)
	a = m.M
	b = m.StepsLeft
	d = H
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
b:
	I = 2
	if l2|base.B2i32(l6 != I) != 0 {
		goto i
	}
	J = 0
j:
	if J == 0 {
		goto k
	}
	s = 0
	L = 1
	if base.B2i32(base.B2i32(l2 == s)&base.B2i32(l6 == L) == s)&base.B2i32(l2 != L) == s {
		goto l
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	ae = e + -56
	m.StepsLeft = b - 1
	a0 = Fn8284(m, l0, l4, l1, ae)
	a = m.M
	b = m.StepsLeft
	if a0 == g {
		d = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if af == 0 {
		goto d
	}
	ag = af << 4
	if l7 == 1 {
		goto m
	}
	j = ae
	ah = ag
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	az = *(*int64)(unsafe.Add(a, uint32(a1+32)))
	if az&-4294967296 == -541165879296 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bn = *(*int64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ai = Fn8282(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		d = g
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	a3 = base.I32_div_s(a2, int32(1000000))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aj, base.F64_convert_i64_s(base.I64_extend_i32_s(a3)+bn*1000), y, e+-4, e+-8, e+-12)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if y < ak {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aA = base.I64_extend_i32_s(a6+a7) * 1000000
q:
	if aA != l3 {
		goto r
	}
	A = j
s:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = bf
	bp = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = bp
	d = 1
	goto a
g:
	if f != -271821 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(q == 4)&base.B2i32(D == 19) == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aN != 0 {
		goto b
	}
	goto c
t:
	E = 4
	if q == E {
		goto u
	}
	F = base.B2i32(E < q)
v:
	if F != 0 {
		goto b
	}
	goto c
u:
	F = base.B2i32(19 < D)
	goto v
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 14 <= aO {
		goto c
	}
	goto b
i:
	J = base.B2i32(l2 != I)
	goto j
k:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	K = e + -56
	m.StepsLeft = b - 1
	aP = Fn8284(m, l0, l4, l1, K)
	a = m.M
	b = m.StepsLeft
	if aP == r {
		d = r
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn8292(m, l0, K, l4, l1, l5, l8)
	a = m.M
	b = m.StepsLeft
	d = aQ
	goto a
d:
	if l6 == 3 {
		goto w
	}
	m.StepsLeft = b - 1
	bh = Fn8292(m, l0, e+-56, l4, l1, l5, l8)
	a = m.M
	b = m.StepsLeft
	d = bh
	goto a
x:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = bg
	bq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = bq
	d = 1
	goto a
m:
	h = e + -56
	ao = ag
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aB = *(*int64)(unsafe.Add(a, uint32(a8+32)))
	if aB&-4294967296 != -541165879296 {
		goto z
	}
	k = base.I64_extend32_s(aB) * 60000000000
A:
	if k == l3 {
		A = h
		goto s
	}
	if k <= 0 {
		goto B
	}
	aC = 1
C:
	aD = 60000000000
	aE = base.I64_div_s(k, aD)
	aF = (k - aE*aD) << 1
	aG = aF >> 63
	if 59999999999 < uint64(aF^aG-aG) {
		goto D
	}
	aH = 0
E:
	if (aH+aE)*60000000000 == l3 {
		goto x
	}
	at = 16
	au = ao - at
	if au != 0 {
		h = h + at
		ao = au
		goto y
	}
	goto d
F:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = base.I64_rem_s(l3, int64(1000000000))
	N = base.I32_wrap_i64(B)
	if B < 0 {
		goto G
	}
	t = N
H:
	bi = int64(*(*int32)(unsafe.Add(a, uint32(l1)+24)))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	bl = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = base.I32_rem_s(f, int32(100))
	if aT != 0 {
		goto I
	}
	O = 15
J:
	if O&f != 0 {
		goto K
	}
	P = 25534708
L:
	Q = 4
	aU = *(*int32)(unsafe.Add(a, uint32(aS<<2+P-Q)))
	R = f - 1969
	S = base.I32_div_s(R, Q)
	T = f - 1601
	U = 400
	V = base.I32_div_s(T, U)
	W = f - 1901
	aV = base.I32_div_s(W, int32(-100))
	u = 31
	aW = base.I32_rem_s(W, int32(100))
	av = bi + (bj*60000 + bk*3600000 + bl*1000) + base.I64_extend_i32_s(aR+(aU+(S+(V+f*365+aV)+(T-V*U)>>(uint(u)%32)+int32(uint32(aW)>>(uint(u)%32))+(R-S<<2)>>(uint(u)%32)))-719051)*86400000
	aw = 1000
	ax = base.I64_div_s(av, aw)
	C = av - ax*aw
	X = base.I32_wrap_i64(C)
	if C < 0 {
		goto M
	}
	Y = X
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Z = aX + aY*1000
	aa = 0
	if aa < Z {
		goto O
	}
	v = aa
P:
	if 999999 <= v {
		goto Q
	}
	ab = v
R:
	l = Y*1000000 + ab
	aZ = base.B2i32(999999999 < uint32(l))
	if 999999999 < uint32(l) {
		goto S
	}
	w = l
T:
	i = w - t
	if base.B2i32(0 < t) != base.B2i32(i < w) {
		goto F
	}
	bm = base.I64_div_s(l3, int64(-1000000000))
	ay = 63
	o = base.I64_extend_i32_s(i>>31) + (base.I64_extend_i32_u(aZ) + (bm + int64(uint64(B)>>(uint(ay)%64)) + ax + C>>(uint(ay)%64)))
	if -8640000000000 <= o {
		goto U
	}
V:
	ad = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 730, ad, 1)
	a = m.M
	b = m.StepsLeft
	d = ad
	goto a
G:
	t = N + 1000000000
	goto H
I:
	O = 3
	goto J
K:
	P = 25534656
	goto L
M:
	Y = X + 1000
	goto N
O:
	v = Z
	goto P
Q:
	ab = 999999
	goto R
S:
	w = l - 1000000000
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(l8)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l8))) = o
	d = 1
	goto a
U:
	if i < 0 {
		goto X
	}
	x = i
Y:
	if o == 8640000000000 {
		goto Z
	}
	ac = base.B2i32(o < 8640000000001)
aa:
	if ac != 0 {
		goto W
	}
	goto V
X:
	x = i + 1000000000
	goto Y
Z:
	ac = base.B2i32(x == 0)
	goto aa
r:
	am = 16
	an = ah - am
	if an != 0 {
		j = j + am
		ah = an
		goto n
	}
	goto d
p:
	if ak == 7 {
		goto ab
	}
	al = 4
ac:
	switch al - 2 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	case 4:
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aA = base.I64_extend32_s(az) * 60000000000
	goto q
ab:
	al = 2
	goto ac
e:
	d = g
	goto a
ad:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	m.StepsLeft = b - 1
	Fn6732(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
ae:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	goto e
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bo = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	ap = Fn8282(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		d = g
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ba = base.I32_div_s(a9, int32(1000000))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aq, base.F64_convert_i64_s(base.I64_extend_i32_s(ba)+bo*1000), z, e+-4, e+-8, e+-12)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ar <= z {
		goto ag
	}
	if ar == 7 {
		goto ah
	}
	as = 4
ai:
	switch as - 2 {
	case 0:
		goto aj
	default:
	case 2:
		goto ak
	case 4:
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	be = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k = base.I64_extend_i32_s(bd+be) * 1000000
	goto A
ah:
	as = 2
	goto ai
f:
	d = g
	goto a
aj:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
al:
	m.StepsLeft = b - 1
	Fn6732(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
ak:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	goto f
B:
	aC = -1
	goto C
D:
	aH = aC
	goto E
w:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 762, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bQ, c, bR, ad, aB, I, aC, aD, bS, aE, w, x, aF, aG, aH int32
	var aI, aJ, J, aK, aL, bT, aM, bU, ae, aN, aO, bV, af, aP, aQ, K int32
	var bW, bX, bY, aR, L, ag, ah, ai, bZ, b0, b1, aj, b2, aS, b3, aT int32
	var aU, t, g, e, aV, b4, k, b5, ak, aW, aX, aY, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, h, aZ, ci, l, cj, al, a0, a1 int32
	var a2, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, d, N, a3 int32
	var am, q, i, u, cw, C, cx, cy, an, a4, ao, a5, cz, a6, cA, cB int32
	var cC, cD, cE, a7, cF, cG, cH, cI, cJ, cK, f, cL, a8, cM, cN, O int32
	var a9, ap, ba, bb, cO, cP, aq, P, bc, Q, cQ, bd, ar, be, R, bf int32
	var bg, cR, cS, bh, cT, S, T, bi, as, y, bj, U, cU, bk, at, bl int32
	var V, bm, bn, cV, cW, cX, z, bo, bp, cY, bq, br, cZ, bs, bt, D int32
	var A, c0, v, c1, bu, c2, W, c3, c4, bv, bw, n, bx, E, au, X int32
	var by, Y, bz, Z, bA, av, c5, bB, bC, aa, ab, c6, aw, c7, bD, bE int32
	var ac, ax, F, ay, bF, bG, r, az, aA, bH, bI, c8, bJ, bK, bL, c9 int32
	var bM, bN, j, p, da, bO, o, s, db, bP, G, H int32
	var dc int64
	_ = c5
	B = 0
	bQ = m.G0
	c = bQ - 192
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B < bR {
		G = c
		H = B
		goto f
	}
	ad = 0
	if l1|base.B2i32(l2 == ad) != 0 {
		goto x
	}
	aB = ad
y:
	if aB == 0 {
		goto z
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 141
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 132
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8397678
	dc = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	m.StepsLeft = b - 1
	Fn8629(m, l0, c+aC, c+16, c+188)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aD
	bS = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if base.B2i32(aD != 3)|base.B2i32(I < bS) != 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+132))
	w = aE
	x = 3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x < 0 {
		goto A
	}
	if x == 0 {
		goto o
	}
	aG = 1
	aH = x - aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aJ = w + aG
	if aI == 0 {
		w = aJ
		x = aH
		goto n
	}
	J = aI
	aK = aJ
	aL = aH
B:
	if base.I32_extend8_s(J) < 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>3)&28)+uint32(_consts[58])))
	if int32(uint32(bT)>>(uint(J)%32))&1 != 0 {
		w = aK
		x = aL
		goto n
	}
m:
	aM = 0
	m.StepsLeft = b - 1
	Fn8518(m, c+72, l0, aM, l3)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aM < bU {
		j = c
		p = B
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 4774
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aN = 95
	m.StepsLeft = b - 1
	aO = Fn1014(m, ae, aN)
	a = m.M
	b = m.StepsLeft
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bV == aN {
		goto C
	}
	af = 0
D:
	if af == 0 {
		goto p
	}
	aP = af - ae
	aQ = 0
	if aQ < aP {
		goto E
	}
	K = aQ
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bW <= K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = K
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+K))) = uint8(bX)
p:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bY != 0 {
		goto G
	}
	aR = 2
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aR
	bo = aR
	bp = 0
H:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bq = 95
	m.StepsLeft = b - 1
	br = Fn1014(m, cY, bq)
	a = m.M
	b = m.StepsLeft
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cZ == bq {
		goto I
	}
	bs = 0
J:
	if bs == 0 {
		ac = bo
		ax = bp
		goto h
	}
	bt = 16
	D = c + bt
	A = 0
	c0 = m.G0
	v = c0 - bt
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 25
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A < c1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25543276
	if l0 != 0 {
		n = l0
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	if bu == 0 {
		goto K
	}
	W = bu
L:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	switch c3 {
	case 0:
		n = 8637602
		goto g
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = G + 192
	m.StepsLeft = b
	return H
x:
	aB = base.B2i32(ad <= l2)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	G = c
	H = B
	goto f
c:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(o)+140)))
	if db == 0 {
		G = o
		H = s
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if bP == 25542640 {
		G = o
		H = s
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	G = o
	H = s
	goto f
b:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if da == 0 {
		o = j
		s = p
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if bO == 25542640 {
		o = j
		s = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	o = j
	s = p
	goto c
q:
	bG = 0
	r = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if base.B2i32(bG < ay)|base.B2i32(l2 <= r) == bG {
		goto O
	}
	bJ = ay
P:
	bK = 0
	if base.B2i32(r < bK)|base.B2i32(bK < bJ) != 0 {
		j = F
		p = r
		goto b
	}
	if r < l2 {
		goto Q
	}
	if l2 == r {
		goto R
	}
	bM = 15
S:
	bN = bM
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bN
	j = F
	p = r
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	F = c
	ay = ac
	bF = ax
	goto q
U:
	if z != 0 {
		ac = z
		ax = y
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bE != 0 {
		F = c
		ay = bE
		bF = y
		goto q
	}
	ac = z
	ax = y
	goto h
G:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = t
	g = c + 188
	m.StepsLeft = b - 1
	e = Fn8848(m, t, 8453086, 25796128, 2, g)
	a = m.M
	b = m.StepsLeft
	aV = 25796145
	b4 = m.G0
	k = b4 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV
	if g == t {
		h = e
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < b5 {
		h = e
		goto d
	}
	if e == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(ak&-268435456 != 536870912)&base.B2i32(ak&-536870912 != 1073741824) == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
	h = e
d:
	m.G0 = k + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ci = m.G0
	l = ci - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	if g == 0 {
		d = h
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cj {
		d = h
		goto e
	}
	if e == 0 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(al&-268435456 != 536870912)&base.B2i32(al&-536870912 != 1073741824) == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
	d = h
e:
	m.G0 = l + 16
	N = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < N {
		as = N
		y = t
		goto r
	}
	if d == 0 {
		S = N
		T = t
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if a3 <= 0 {
		S = N
		T = t
		goto s
	}
	am = t
	q = B
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	u = c + 188
	cw = m.G0
	C = cw - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	if u == i {
		f = i
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < cx {
		f = i
		goto a
	}
	if d == 0 {
		goto aa
	}
	if q < 0 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cy <= q {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a4 = int32(uint32(an) >> 28)
	if 14 < uint32(a4) {
		f = i
		goto a
	}
	ao = int32(1) << (uint(a4) % 32)
	if ao&16579 == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cD = Fn8839(m, i, d, u)
	a = m.M
	b = m.StepsLeft
	f = cD
a:
	m.G0 = C + 16
	cL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	a8 = 0
	m.StepsLeft = b - 1
	cM = Fn8857(m, f, 8463365, a8, c+16)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cN <= a8 {
		goto ac
	}
	m.StepsLeft = b - 1
	cP = Fn8857(m, f, 8525354, c+128, c+188)
	a = m.M
	b = m.StepsLeft
	aq = 2
	P = cP
u:
	if f == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bc != 0 {
		goto ad
	}
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = 0
	if base.B2i32(ar == be)|base.B2i32(ar == 25542640) == be {
		goto af
	}
ag:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = 0
	if base.B2i32(R == 25542640)|base.B2i32(R == bf)|base.B2i32(R == f+20) == bf {
		goto ah
	}
ai:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bg
	cR = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(cR != 19700503) != 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if cS != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
j:
	switch aq {
	case 0, 4:
		goto aj
	default:
	}
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+188))
	S = cT
	T = P
s:
	if base.B2i32(0 < S)|T != 0 {
		as = S
		y = T
		goto r
	}
	bi = 2
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = bi
	as = bi
	y = 0
r:
	if d != 0 {
		goto al
	}
	z = as
am:
	if z <= 0 {
		goto U
	}
	bo = z
	bp = y
	goto H
o:
	if 4 <= uint32(l2) {
		goto an
	}
ao:
	aj = 3
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b2 {
		o = c
		s = aj
		goto c
	}
	if 4 <= l2 {
		goto ap
	}
	if l2 == 3 {
		goto aq
	}
	aT = 15
ar:
	aU = aT
as:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	o = c
	s = aj
	goto c
A:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aF == 0 {
		goto o
	}
	J = aF
	aK = w + 1
	aL = x
	goto B
C:
	af = aO
	goto D
E:
	K = aP
	goto F
an:
	L = aE
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((ag-97)&255) < 26 {
		goto au
	}
	ah = ag
av:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ah)
	if ah&255 != 0 {
		L = L + 1
		goto at
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(b1)
	goto ao
au:
	ah = ag - 32
	goto av
ap:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(aS)
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b3 == -124 {
		aU = aS
		goto as
	}
	o = c
	s = aj
	goto c
aq:
	aT = -124
	goto ar
V:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	h = e
	goto d
W:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = k + 8
	m.StepsLeft = b - 1
	aY = Fn8891(m, aW+20, ak, k+4, aX)
	a = m.M
	b = m.StepsLeft
	if aY == -1 {
		goto aw
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ch = Fn8846(m, aW, aY, ce, -1, cf, cg, 0, e, g)
	a = m.M
	b = m.StepsLeft
	h = ch
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	h = e
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if b6 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	b7 = Fn8856(m, e, aX, k+12, g)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < b8 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cd = Fn8846(m, b7, b9, ca, -1, cb, cc, 0, e, g)
	a = m.M
	b = m.StepsLeft
	h = cd
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = h
	goto e
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = l + 8
	m.StepsLeft = b - 1
	a2 = Fn8891(m, a0+20, al, l+4, a1)
	a = m.M
	b = m.StepsLeft
	if a2 == -1 {
		goto ax
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cu = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cv = Fn8846(m, a0, a2, cs, -1, ct, cu, 0, h, g)
	a = m.M
	b = m.StepsLeft
	d = cv
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	d = h
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if ck == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cl = Fn8856(m, e, a1, l+12, g)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cm {
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cr = Fn8846(m, cl, cn, co, -1, cp, cq, 0, h, g)
	a = m.M
	b = m.StepsLeft
	d = cr
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	f = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	f = i
	goto a
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = 12
	m.StepsLeft = b - 1
	cF = Fn8892(m, cE+20, an, q, C+a7)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d+a7)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	cK = Fn8846(m, cG, cF, cH, q, cI, cJ, 0, i, u)
	a = m.M
	b = m.StepsLeft
	f = cK
	goto a
ab:
	if ao&52 != 0 {
		goto ay
	}
	if ao&768 == 0 {
		f = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cz = Fn8894(m, a5+20, an, q)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	cA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	cC = Fn8846(m, a5, cz, a6, q, cA, cB, a6, i, u)
	a = m.M
	b = m.StepsLeft
	f = cC
	goto a
ac:
	O = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[61]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(O+cM))))
	if ap == 0 {
		goto aA
	}
	if a9 == ap {
		O = O + 2
		goto az
	}
aA:
	ba = ap - a9
	if ba == 0 {
		goto aB
	}
aC:
	if ba != 0 {
		goto aD
	}
	bb = 0
aE:
	m.StepsLeft = b - 1
	cO = Fn8857(m, f, 8525354, c+128, c+188)
	a = m.M
	b = m.StepsLeft
	aq = bb
	P = cO
	goto u
aB:
	if am != 0 {
		aq = 4
		P = am
		goto u
	}
	goto aC
aD:
	bb = 2
	goto aE
ad:
	Q = bc
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cQ - 1
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bd != 0 {
		Q = bd
		goto aF
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	bh = q + 1
	if bh != a3 {
		am = P
		q = bh
		goto Z
	}
	goto ak
al:
	if d == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj != 0 {
		goto aG
	}
aH:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = 0
	if base.B2i32(at == bl)|base.B2i32(at == 25542640) == bl {
		goto aI
	}
aJ:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = 0
	if base.B2i32(V == 25542640)|base.B2i32(V == bm)|base.B2i32(V == d+20) == bm {
		goto aK
	}
aL:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn
	cV = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(cV != 19700503) != 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cW != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
k:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	z = cX
	goto am
aG:
	U = bj
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)+64))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = cU - 1
	bk = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bk != 0 {
		U = bk
		goto aM
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto aL
I:
	bs = br
	goto J
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aw = Fn8564(m, c6, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if c7 == 0 {
		j = c
		p = aw
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bD == 25542640 {
		j = c
		p = aw
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	j = c
	p = aw
	goto b
i:
	m.G0 = v + 16
	goto aN
g:
	m.StepsLeft = b - 1
	bx = Fn1022(m, n, 95)
	a = m.M
	b = m.StepsLeft
	E = bx - n
	if bx != 0 {
		goto aO
	}
	au = 0
aP:
	if au <= 0 {
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((X-65)&255) < 26 {
		goto aQ
	}
	by = X
aR:
	if base.B2i32(X == 0)|base.B2i32(by != 117) != 0 {
		aa = E
		ab = A
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((Y-65)&255) < 26 {
		goto aS
	}
	bz = Y
aT:
	if base.B2i32(Y == 0)|base.B2i32(bz != 110) != 0 {
		aa = E
		ab = A
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if uint32((Z-65)&255) < 26 {
		goto aU
	}
	bA = Z
aV:
	if base.B2i32(Z == 0)|base.B2i32(bA != 100) != 0 {
		aa = E
		ab = A
		goto l
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	c5 = base.B2i32(av == 95)
	if av == 95 {
		goto aW
	}
	bB = E
aX:
	if av == 95 {
		goto aY
	}
	bC = 0
aZ:
	aa = bB
	ab = bC
l:
	m.StepsLeft = b - 1
	Fn8467(m, v+4, n+ab, aa)
	a = m.M
	b = m.StepsLeft
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	m.StepsLeft = b - 1
	c2 = Fn8475(m, v+12)
	a = m.M
	b = m.StepsLeft
	W = c2
	goto L
M:
	n = W + 19
	goto g
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if bv != 0 {
		goto a0
	}
	bw = 8637602
a1:
	n = bw
	goto g
a0:
	bw = bv
	goto a1
aO:
	au = E
	goto aP
aQ:
	by = X | 32
	goto aR
aS:
	bz = Y | 32
	goto aT
aU:
	bA = Z | 32
	goto aV
aW:
	bB = au - 3
	goto aX
aY:
	bC = 3
	goto aZ
O:
	az = l1
	aA = bF
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bH)
	bI = 2
	if bH != 0 {
		az = az + bI
		aA = aA + bI
		goto a2
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = c8
	goto P
Q:
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+r<<1))) = uint16(bL)
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c9 == -124 {
		bN = bL
		goto T
	}
	j = F
	p = r
	goto b
R:
	bM = -124
	goto S
}
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aC, aD, i, j, k, aE, aF, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, aG int32
	var J, K, L, aH, aI, f, N, O, P, Q, g, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, aJ, ac, ad, ae, aK, aL, h, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, b, d int32
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aC {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		b = 0
	}
a:
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = c
	return 1
i:
	if l2 < 0 {
		goto j
	}
	ac = l2
k:
	if ac != 2 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ae = 255
	if base.B2i32(10 <= uint32((ad-48)&ae))&base.B2i32(25 < uint32((ad&-33-65)&ae)) != 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((aK&223-91)&255) <= 229 {
		goto d
	}
	d = 1
	goto b
h:
	if l2 < 0 {
		goto l
	}
	J = l2
m:
	if J != 2 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = 255
	if base.B2i32(10 <= uint32((K-48)&L))&base.B2i32(25 < uint32((K&-33-65)&L)) != 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 229 < uint32((aH&223-91)&255) {
		b = 1
		goto a
	}
e:
	if l2 < 0 {
		goto n
	}
	f = l2
o:
	if 5 < uint32(f-3) {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = 255
	if base.B2i32(uint32((N-48)&O) < 10)|base.B2i32(uint32((N&-33-65)&O) <= 25) == 0 {
		goto c
	}
	if f == 1 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Q = 255
	if base.B2i32(uint32((P-48)&Q) < 10)|base.B2i32(uint32((P&-33-65)&Q) <= 25) == 0 {
		goto c
	}
	g = 2
	if f == g {
		d = g
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	S = 255
	if base.B2i32(uint32((R-48)&S) < 10)|base.B2i32(uint32((R&-33-65)&S) <= 25) == 0 {
		goto c
	}
	if f == 3 {
		d = g
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	U = 255
	if base.B2i32(uint32((T-48)&U) < 10)|base.B2i32(uint32((T&-33-65)&U) <= 25) == 0 {
		goto c
	}
	if f == 4 {
		d = g
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	W = 255
	if base.B2i32(uint32((V-48)&W) < 10)|base.B2i32(uint32((V&-33-65)&W) <= 25) == 0 {
		goto c
	}
	if f == 5 {
		d = g
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	Y = 255
	if base.B2i32(uint32((X-48)&Y) < 10)|base.B2i32(uint32((X&-33-65)&Y) <= 25) == 0 {
		goto c
	}
	if f == 6 {
		d = g
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aa = 255
	if base.B2i32(uint32((Z-48)&aa) < 10)|base.B2i32(uint32((Z&-33-65)&aa) <= 25) == 0 {
		goto c
	}
	if f == 7 {
		d = g
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32((ab-48)&255) < 10 {
		d = g
		goto b
	}
	if 26 <= uint32((ab&-33-65)&255) {
		b = 0
		goto a
	}
	d = g
	goto b
g:
	if l2 < 0 {
		goto q
	}
	i = l2
r:
	if i != 2 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = 255
	if base.B2i32(10 <= uint32((j-48)&k))&base.B2i32(25 < uint32((j&-33-65)&k)) != 0 {
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if !(uint32((aE&223-91)&255) <= 229) {
		d = 1
		goto b
	}
f:
	if l2 < 0 {
		goto s
	}
	e = l2
t:
	if 5 < uint32(e-3) {
		b = 0
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = 255
	o = base.B2i32(uint32((l-48)&n) < 10) | base.B2i32(uint32((l&223-65)&n) < 26)
	if base.B2i32(o == 0)|base.B2i32(e == 1) != 0 {
		b = o
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = 255
	r = base.B2i32(uint32((p-48)&q) < 10) | base.B2i32(uint32((p&223-65)&q) < 26)
	if base.B2i32(r == 0)|base.B2i32(e == 2) != 0 {
		b = r
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	t = 255
	u = base.B2i32(uint32((s-48)&t) < 10) | base.B2i32(uint32((s&223-65)&t) < 26)
	if base.B2i32(u == 0)|base.B2i32(e == 3) != 0 {
		b = u
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	w = 255
	x = base.B2i32(uint32((v-48)&w) < 10) | base.B2i32(uint32((v&223-65)&w) < 26)
	if base.B2i32(x == 0)|base.B2i32(e == 4) != 0 {
		b = x
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	z = 255
	A = base.B2i32(uint32((y-48)&z) < 10) | base.B2i32(uint32((y&223-65)&z) < 26)
	if base.B2i32(A == 0)|base.B2i32(e == 5) != 0 {
		b = A
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	C = 255
	D = base.B2i32(uint32((B-48)&C) < 10) | base.B2i32(uint32((B&223-65)&C) < 26)
	if base.B2i32(D == 0)|base.B2i32(e == 6) != 0 {
		b = D
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	F = 255
	G = base.B2i32(uint32((E-48)&F) < 10) | base.B2i32(uint32((E&223-65)&F) < 26)
	if base.B2i32(G == 0)|base.B2i32(e == 7) != 0 {
		b = G
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	I = 255
	m.StepsLeft = c
	return base.B2i32(uint32((H-48)&I) < 10) | base.B2i32(uint32((H&223-65)&I) < 26)
q:
	m.StepsLeft = c - 1
	aD = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	i = aD
	goto r
s:
	m.StepsLeft = c - 1
	aF = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	e = aF
	goto t
l:
	m.StepsLeft = c - 1
	aG = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	J = aG
	goto m
n:
	m.StepsLeft = c - 1
	aI = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	f = aI
	goto o
p:
	d = 2
	goto b
d:
	if l2 < 0 {
		goto u
	}
	h = l2
v:
	if 5 < uint32(h-3) {
		b = 0
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ag = 255
	ah = base.B2i32(uint32((af-48)&ag) < 10) | base.B2i32(uint32((af&223-65)&ag) < 26)
	if base.B2i32(ah == 0)|base.B2i32(h == 1) != 0 {
		b = ah
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aj = 255
	ak = base.B2i32(uint32((ai-48)&aj) < 10) | base.B2i32(uint32((ai&223-65)&aj) < 26)
	if base.B2i32(ak == 0)|base.B2i32(h == 2) != 0 {
		b = ak
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	am = 255
	an = base.B2i32(uint32((al-48)&am) < 10) | base.B2i32(uint32((al&223-65)&am) < 26)
	if base.B2i32(an == 0)|base.B2i32(h == 3) != 0 {
		b = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ap = 255
	aq = base.B2i32(uint32((ao-48)&ap) < 10) | base.B2i32(uint32((ao&223-65)&ap) < 26)
	if base.B2i32(aq == 0)|base.B2i32(h == 4) != 0 {
		b = aq
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	as = 255
	at = base.B2i32(uint32((ar-48)&as) < 10) | base.B2i32(uint32((ar&223-65)&as) < 26)
	if base.B2i32(at == 0)|base.B2i32(h == 5) != 0 {
		b = at
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	av = 255
	aw = base.B2i32(uint32((au-48)&av) < 10) | base.B2i32(uint32((au&223-65)&av) < 26)
	if base.B2i32(aw == 0)|base.B2i32(h == 6) != 0 {
		b = aw
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ay = 255
	az = base.B2i32(uint32((ax-48)&ay) < 10) | base.B2i32(uint32((ax&223-65)&ay) < 26)
	if base.B2i32(az == 0)|base.B2i32(h == 7) != 0 {
		b = az
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aB = 255
	b = base.B2i32(uint32((aA-48)&aB) < 10) | base.B2i32(uint32((aA&223-65)&aB) < 26)
	goto a
j:
	m.StepsLeft = c - 1
	aJ = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	ac = aJ
	goto k
u:
	m.StepsLeft = c - 1
	aL = Fn1018(m, l1)
	a = m.M
	c = m.StepsLeft
	h = aL
	goto v
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, ci, c, aq, d, cj, ck, ar, cl, cm, as, cn, O, co, at, au int32
	var av, cp, j, cq, cr, aw, cs, ct, ax, cu, P, cv, ay, az, aA, cw int32
	var k, cx, cy, cz, cA, cB, aB, cC, cD, cE, aC, cF, aD, w, cG, i int32
	var aE, Q, aF, R, aG, cH, S, n, C, cI, cJ, aH, T, aI, U, cK int32
	var cL, aJ, aK, aL, cM, aM, cN, V, W, aN, aO, x, cO, aP, aQ, aR int32
	var cP, aS, cQ, aT, aU, cR, cS, cT, aV, cU, aW, cV, aX, cW, cX, aY int32
	var cY, aZ, cZ, a0, X, Y, a1, c0, a2, c1, a3, c2, a4, c3, c4, c5 int32
	var c6, a5, c7, a6, c8, a7, l, c9, da, db, dc, dd, de, df, a8, dg int32
	var dh, di, a9, dj, ba, dk, bb, E, y, dl, e, dm, bc, bd, o, Z int32
	var be, aa, bf, dn, bg, bh, do, ab, ac, dp, bi, dq, dr, bj, bk, F int32
	var ds, dt, du, bl, G, bm, bn, bo, bp, p, z, dv, f, dw, bq, br int32
	var q, ad, bs, ae, bt, dx, bu, bv, dy, af, ag, dz, bw, dA, dB, bx int32
	var by, H, dC, dD, dE, bz, I, bA, bB, bC, bD, r, A, dF, g, dG int32
	var bE, bF, s, ah, bG, ai, bH, dH, bI, bJ, dI, aj, ak, dJ, bK, dK int32
	var dL, bL, bM, J, dM, dN, dO, bN, K, bO, bP, bQ, bR, t, B, dP int32
	var h, dQ, bS, bT, u, al, bU, am, bV, dR, bW, bX, dS, an, ao, dT int32
	var bY, dU, dV, bZ, b0, L, dW, dX, dY, b1, N, b2, b3, b4, b5, v int32
	var dZ, D, d0, d1, d2, d3, b6, d4, b7, d5, b8, d6, d7, b9, d8, ca int32
	var d9, cb, ea, eb, cc, ec, cd, ed, ce, ee, ef, cf, eg, cg, eh, ch int32
	var ei, ej, ek, el, em, en, eo, ep, eq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ck, cm, cp, cr, ct, cw, cy, cA, cD, cF, cR, da, dc, df, dg
	ap = 0
	ci = m.G0
	c = ci - 384
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+262)) = uint8(ap)
	aq = c + 320
	m.StepsLeft = b - 1
	Fn9731(m, aq, l1+456)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9731(m, c+256, l1+584)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9731(m, c+192, l1+108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9731(m, c+128, l1+236)
	a = m.M
	b = m.StepsLeft
	d = l1 + 520
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+460)))
	if cj&1 == ap {
		goto x
	}
	ar = l0 + 4
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+524)))
	if cl&1 == 0 {
		goto y
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if as&1 != 0 {
		goto z
	}
	O = base.I32_extend16_s(as)
	if O&16 != 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O < 0 {
		goto A
	}
	at = O >> 5
B:
	au = at
C:
	av = 0
	m.StepsLeft = b - 1
	cp = Fn8759(m, ar, 0, au, 25885980, av, av)
	a = m.M
	b = m.StepsLeft
n:
	j = l1 + 648
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+588)))
	if cq&1 == 0 {
		goto D
	}
	aw = l0 + 68
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	if cs&1 == 0 {
		goto E
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if ax&1 != 0 {
		goto F
	}
	P = base.I32_extend16_s(ax)
	if P&16 != 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if P < 0 {
		goto G
	}
	ay = P >> 5
H:
	az = ay
I:
	aA = 0
	m.StepsLeft = b - 1
	cw = Fn8759(m, aw, 0, az, 25885980, aA, aA)
	a = m.M
	b = m.StepsLeft
o:
	k = l1 + 172
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	if cx&1 == 0 {
		goto J
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if cz&1 == 0 {
		goto K
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+524)))
	aB = cB & 1
	if aB != 0 {
		goto L
	}
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aC = 0
	m.StepsLeft = b - 1
	cF = Fn8749(m, c, 25885982, aC, 1)
	a = m.M
	b = m.StepsLeft
	aD = -64
	w = c - aD
	cG = m.G0
	i = cG + aD
	m.G0 = i
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	aF = Q >> 5
	if Q < aC {
		goto M
	}
	R = aF
N:
	aG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if S < aG {
		goto O
	}
	n = S >> 5
P:
	C = R + n
	if base.B2i32(R < aG) != base.B2i32(C < n) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if C == 2147483647 {
		goto p
	}
	if C <= 28 {
		goto R
	}
	if 2147483636 < uint32(C) {
		goto p
	}
	aH = (C<<1 + 23) & -16
	m.StepsLeft = b - 1
	T = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto p
	}
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aI
	U = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T + U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = int32(uint32(aH-U) >> (uint(aI) % 32))
v:
	if n == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S&2 != 0 {
		goto T
	}
	aJ = cL
U:
	aK = 0
	if aK < n {
		goto V
	}
	aL = aK
W:
	m.StepsLeft = b - 1
	cM = Fn8749(m, i, aJ, n>>31&n, aL)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = cM
	W = aM
	aN = cN
	aO = aM >> 5
X:
	if W < 0 {
		goto Y
	}
	x = aO
Z:
	if x != 0 {
		goto aa
	}
	aS = V
ab:
	cQ = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(cQ)
	aT = 25837860
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	aU = 0
	m.StepsLeft = b - 1
	cR = Fn8750(m, w, aS, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cS&4 == aU {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aV = cT - 4
	cU = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cU - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = cV - 4
	if aX == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = i - -64
ac:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cW&4 == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aY = cX - 4
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cY - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	a0 = cZ - 4
	if a0 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
q:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(X)
	Y = base.I32_extend16_s(X)
	if X&2 != 0 {
		goto ad
	}
	ei = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ei
	if Y < 0 {
		goto ae
	}
af:
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(c4)
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
h:
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c5&4 == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = c6 - 4
	c7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = c8 - 4
	if a7 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
a:
	l = l1 + 300
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if c9&1 == 0 {
		goto ag
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if db&1 == 0 {
		goto ah
	}
	dd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	de = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+652)))
	if de&1 == 0 {
		goto ai
	}
aj:
	a8 = 0
	m.StepsLeft = b - 1
	dg = Fn8750(m, l0+196, c - -64, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dh&4 == a8 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a9 = di - 4
	dj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dj - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = dk - 4
	if bb == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
f:
	E = 1
	y = 0
	dl = m.G0
	e = dl - 48
	m.G0 = e
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bc < y {
		goto ak
	}
	bd = bc >> 5
al:
	if bd == 0 {
		p = y
		goto b
	}
	o = 0
	Z = y
	be = y
	aa = y
	bf = y
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto an
	}
	switch aa {
	case 0:
		goto ao
	default:
	case 2:
		goto ap
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = be
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	ej = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ek
	m.StepsLeft = b - 1
	Fn9733(m, e+32, e, d, l2)
	a = m.M
	b = m.StepsLeft
	F = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < ds {
		p = F
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	du = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bm = 0
	bn = 5
	if base.B2i32(bm <= G)|base.B2i32(uint32(G+bn) < uint32(bn)) == bm {
		goto aq
	}
	if 0 <= bl {
		o = bl
		Z = F
		be = G
		aa = dt
		bf = du
		goto am
	}
	p = F
b:
	m.G0 = e + 48
	if p != 0 {
		D = E
		goto j
	}
	z = 0
	dv = m.G0
	f = dv - 48
	m.G0 = f
	dw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if bq < z {
		goto ar
	}
	br = bq >> 5
as:
	if br == 0 {
		r = z
		goto c
	}
	q = 0
	ad = z
	bs = z
	ae = z
	bt = z
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto au
	}
	switch ae {
	case 0:
		goto av
	default:
	case 2:
		goto aw
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	el = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = el
	em = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = em
	m.StepsLeft = b - 1
	Fn9733(m, f+32, f, j, l2)
	a = m.M
	b = m.StepsLeft
	H = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < dC {
		r = H
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	I = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bA = 0
	bB = 5
	if base.B2i32(bA <= I)|base.B2i32(uint32(I+bB) < uint32(bB)) == bA {
		goto ax
	}
	if 0 <= bz {
		q = bz
		ad = H
		bs = I
		ae = dD
		bt = dE
		goto at
	}
	r = H
c:
	m.G0 = f + 48
	if r != 0 {
		D = E
		goto j
	}
	A = 0
	dF = m.G0
	g = dF - 48
	m.G0 = g
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if bE < A {
		goto ay
	}
	bF = bE >> 5
az:
	if bF == 0 {
		t = A
		goto d
	}
	s = 0
	ah = A
	bG = A
	ai = A
	bH = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto aB
	}
	switch ai {
	case 0:
		goto aC
	default:
	case 2:
		goto aD
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	en = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eo
	m.StepsLeft = b - 1
	Fn9733(m, g+32, g, k, l2)
	a = m.M
	b = m.StepsLeft
	J = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < dM {
		t = J
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	K = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bO = 0
	bP = 5
	if base.B2i32(bO <= K)|base.B2i32(uint32(K+bP) < uint32(bP)) == bO {
		goto aE
	}
	if 0 <= bN {
		s = bN
		ah = J
		bG = K
		ai = dN
		bH = dO
		goto aA
	}
	t = J
d:
	m.G0 = g + 48
	if t != 0 {
		D = E
		goto j
	}
	B = 0
	dP = m.G0
	h = dP - 48
	m.G0 = h
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bS < B {
		goto aF
	}
	bT = bS >> 5
aG:
	if bT == 0 {
		v = B
		goto e
	}
	u = 0
	al = B
	bU = B
	am = B
	bV = B
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto aI
	}
	switch am {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	}
m:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bU
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = am
	ep = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eq
	m.StepsLeft = b - 1
	Fn9733(m, h+32, h, l, l2)
	a = m.M
	b = m.StepsLeft
	L = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L < dW {
		v = L
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	N = *(*int32)(unsafe.Add(a, uint32(h)+44))
	b2 = 0
	b3 = 5
	if base.B2i32(b2 <= N)|base.B2i32(uint32(N+b3) < uint32(b3)) == b2 {
		goto aL
	}
	if 0 <= b1 {
		u = b1
		al = L
		bU = N
		am = dX
		bV = dY
		goto aH
	}
	v = L
e:
	m.G0 = h + 48
	if v != 0 {
		D = E
		goto j
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	D = dZ
j:
	d0 = D & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(d0)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(d1)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if d2&4 == 0 {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b6 = d3 - 4
	d4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b7 != 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b8 = d5 - 4
	if b8 == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25837860
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if d6&4 == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	b9 = d7 - 4
	d8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if ca != 0 {
		goto s
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cb = d9 - 4
	if cb == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 25837860
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if ea&4 == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cc = eb - 4
	ec = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ec - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+272))
	ce = ed - 4
	if ce == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 25837860
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+324)))
	if ee&4 == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+336))
	cf = ef - 4
	eg = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eg - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+336))
	ch = eh - 4
	if ch == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = c + 384
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	ck = Fn8750(m, l0+4, aq, 0)
	a = m.M
	b = m.StepsLeft
	goto n
y:
	m.StepsLeft = b - 1
	cm = Fn8750(m, ar, d, 0)
	a = m.M
	b = m.StepsLeft
	goto n
z:
	cn = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cn)
	au = 0
	goto C
A:
	at = co
	goto B
D:
	m.StepsLeft = b - 1
	cr = Fn8750(m, l0+68, c+256, 0)
	a = m.M
	b = m.StepsLeft
	goto o
E:
	m.StepsLeft = b - 1
	ct = Fn8750(m, aw, j, 0)
	a = m.M
	b = m.StepsLeft
	goto o
F:
	cu = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(cu)
	az = 0
	goto I
G:
	ay = cv
	goto H
J:
	m.StepsLeft = b - 1
	cy = Fn8750(m, l0+132, c+192, 0)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	m.StepsLeft = b - 1
	cA = Fn8750(m, l0+132, k, 0)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	m.StepsLeft = b - 1
	cD = Fn8749(m, c - -64, 25885982, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ac
M:
	R = aE
	goto N
O:
	n = cH
	goto P
Q:
	cI = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	goto g
p:
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto v
R:
	cJ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cJ)
	goto v
S:
	V = i
	W = Q
	aN = aE
	aO = aF
	goto X
T:
	aJ = c + 6
	goto U
V:
	aL = n
	goto W
Y:
	x = aN
	goto Z
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W&2 != 0 {
		goto aM
	}
	aP = cO
aN:
	aQ = 0
	if aQ < x {
		goto aO
	}
	aR = aQ
aP:
	m.StepsLeft = b - 1
	cP = Fn8749(m, V, aP, x>>31&x, aR)
	a = m.M
	b = m.StepsLeft
	aS = cP
	goto ab
aM:
	aP = l1 + 526
	goto aN
aO:
	aR = x
	goto aP
ad:
	if l0 == c-68 {
		goto w
	}
	a1 = Y >> 5 << 1
	if a1 == 0 {
		goto w
	}
	base.MemoryCopy(m, l0+138, c+70, a1)
w:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	if Y&4 == 0 {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a2 = c0 - 4
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a4 = c2 - 4
	if a4 == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto h
ae:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c3
	goto af
ag:
	m.StepsLeft = b - 1
	da = Fn8750(m, l0+196, c+128, 0)
	a = m.M
	b = m.StepsLeft
	goto f
ah:
	m.StepsLeft = b - 1
	dc = Fn8750(m, l0+196, l, 0)
	a = m.M
	b = m.StepsLeft
	goto f
ai:
	m.StepsLeft = b - 1
	df = Fn8750(m, c - -64, j, 0)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	bd = dm
	goto al
an:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bg < 0 {
		goto aQ
	}
	bh = bg >> 5
aR:
	if 0 < bh {
		goto i
	}
	p = Z
	goto b
aQ:
	bh = dn
	goto aR
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bj < 0 {
		goto aS
	}
	bk = bj >> 5
aT:
	if bk <= o {
		p = Z
		goto b
	}
	goto i
ap:
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ab < 0 {
		goto aU
	}
	ac = ab >> 5
aV:
	if base.B2i32(uint32(ac) <= uint32(o))|base.B2i32(o != ac-1) != 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&2 != 0 {
		goto aW
	}
	bi = dp
aX:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+bi))))
	if dq != 39 {
		goto i
	}
	p = 0
	goto b
aU:
	ac = do
	goto aV
aW:
	bi = l1 + 526
	goto aX
aS:
	bk = dr
	goto aT
aq:
	bo = G + 15
	bp = 0
	if base.B2i32(9 < uint32(bo))|base.B2i32(int32(1)<<(uint(bo)%32)&993 == bp) == bp {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	p = 1
	goto b
ar:
	br = dw
	goto as
au:
	dx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if bu < 0 {
		goto aZ
	}
	bv = bu >> 5
a0:
	if 0 < bv {
		goto k
	}
	r = ad
	goto c
aZ:
	bv = dx
	goto a0
av:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if bx < 0 {
		goto a1
	}
	by = bx >> 5
a2:
	if by <= q {
		r = ad
		goto c
	}
	goto k
aw:
	dy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if af < 0 {
		goto a3
	}
	ag = af >> 5
a4:
	if base.B2i32(uint32(ag) <= uint32(q))|base.B2i32(q != ag-1) != 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if af&2 != 0 {
		goto a5
	}
	bw = dz
a6:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+bw))))
	if dA != 39 {
		goto k
	}
	r = 0
	goto c
a3:
	ag = dy
	goto a4
a5:
	bw = l1 + 654
	goto a6
a1:
	by = dB
	goto a2
ax:
	bC = I + 15
	bD = 0
	if base.B2i32(9 < uint32(bC))|base.B2i32(int32(1)<<(uint(bC)%32)&993 == bD) == bD {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	r = 1
	goto c
ay:
	bF = dG
	goto az
aB:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if bI < 0 {
		goto a8
	}
	bJ = bI >> 5
a9:
	if 0 < bJ {
		goto l
	}
	t = ah
	goto d
a8:
	bJ = dH
	goto a9
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if bL < 0 {
		goto ba
	}
	bM = bL >> 5
bb:
	if bM <= s {
		t = ah
		goto d
	}
	goto l
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if aj < 0 {
		goto bc
	}
	ak = aj >> 5
bd:
	if base.B2i32(uint32(ak) <= uint32(s))|base.B2i32(s != ak-1) != 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj&2 != 0 {
		goto be
	}
	bK = dJ
bf:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+bK))))
	if dK != 39 {
		goto l
	}
	t = 0
	goto d
bc:
	ak = dI
	goto bd
be:
	bK = l1 + 178
	goto bf
ba:
	bM = dL
	goto bb
aE:
	bQ = K + 15
	bR = 0
	if base.B2i32(9 < uint32(bQ))|base.B2i32(int32(1)<<(uint(bQ)%32)&993 == bR) == bR {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	t = 1
	goto d
aF:
	bT = dQ
	goto aG
aI:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bW < 0 {
		goto bh
	}
	bX = bW >> 5
bi:
	if 0 < bX {
		goto m
	}
	v = al
	goto e
bh:
	bX = dR
	goto bi
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bZ < 0 {
		goto bj
	}
	b0 = bZ >> 5
bk:
	if b0 <= u {
		v = al
		goto e
	}
	goto m
aK:
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if an < 0 {
		goto bl
	}
	ao = an >> 5
bm:
	if base.B2i32(uint32(ao) <= uint32(u))|base.B2i32(u != ao-1) != 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an&2 != 0 {
		goto bn
	}
	bY = dT
bo:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+bY))))
	if dU != 39 {
		goto m
	}
	v = 0
	goto e
bl:
	ao = dS
	goto bm
bn:
	bY = l1 + 306
	goto bo
bj:
	b0 = dV
	goto bk
aL:
	b4 = N + 15
	b5 = 0
	if base.B2i32(9 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&993 == b5) == b5 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	v = 1
	goto e
}
func Fn9915(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aG, c, aH, B, o, P, aI, f, aJ, aK, Q, R, C, p, aL int32
	var aM, aN, aO, aP, n, aQ, S, aR, T, D, k, U, V, W, aS, aT int32
	var aU, aV, aW, X, Y, E, h, i, d, Z, aX, j, aY, F, aa, ab int32
	var ac, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, e, bb, G int32
	var bc, bd, ad, be, bf, bg, bh, ae, bi, bj, af, q, r, s, bk, ag int32
	var ah, ai, aj, t, u, v, bl, ak, w, bm, al, am, bn, an, ao, H int32
	var I, ap, x, bo, aq, J, ar, y, as, at, bp, bq, au, z, br, av int32
	var K, aw, A, ax, ay, bs, bt, az, g, L, bu, N, aA, bv, aB, bw int32
	var bx, by, bz, bA, aC, bB, aD, bC, aE, bD, l int32
	var bE, aF, bF, bG, bH, bI, bJ int64
	_ = bw
	O = 0
	aG = m.G0
	c = aG - 176
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O < aH {
		l = O
		goto a
	}
	B = c + 16
	o = 96
	base.MemoryFill(m, B, int32(0), o)
	P = 8436231
	aI = m.G0
	f = aI - 48
	m.G0 = f
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aJ {
	case 0:
		C = 8637602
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
a:
	m.G0 = c + 176
	m.StepsLeft = b
	return l
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = 0
	if base.B2i32(U <= V)&base.B2i32(U != -124) == V {
		goto s
	}
	if k <= 0 {
		goto i
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16+k))) = uint8(aS)
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aF == 32770348699510116 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+19))
	if base.B2i32(aT^1769234798|(aU^6649449) == 0)|base.B2i32(aF == 28538298379954534) != 0 {
		goto e
	}
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if bF^8028075806769115764|(bG^7102830) != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aV {
	case 0:
		E = 8637602
		goto f
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < aL {
		k = p
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aM != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	k = p
c:
	m.G0 = f + 48
	goto r
p:
	C = l0 + 19
	goto d
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if Q != 0 {
		goto w
	}
	R = 8637602
x:
	C = R
	goto d
w:
	R = Q
	goto x
v:
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25543348
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = P
	m.StepsLeft = b - 1
	aO = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aO
	bE = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bE
	m.StepsLeft = b - 1
	Fn8629(m, C, f+8, f+16, l1)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aP {
		k = p
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if aQ != 0 {
		D = 15
		goto k
	}
	if n < 0 {
		k = n
		goto c
	}
	if n < o {
		goto y
	}
	if n == o {
		goto z
	}
	T = 15
A:
	D = T
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	k = n
	goto c
y:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(S)
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR == -124 {
		D = S
		goto k
	}
	k = n
	goto c
z:
	T = -124
	goto A
j:
	m.StepsLeft = b - 1
	bD = Fn9916(m, c+16, l1)
	a = m.M
	b = m.StepsLeft
	l = bD
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 32770348699510116
	goto e
s:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	goto i
f:
	h = 0
	i = c + 112
	m.StepsLeft = b - 1
	d = Fn8848(m, h, h, E, h, i)
	a = m.M
	b = m.StepsLeft
	Z = 25891729
	aX = m.G0
	j = aX - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	if i == h {
		e = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < aY {
		e = h
		goto b
	}
	if d == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(F&-268435456 != 536870912)&base.B2i32(F&-536870912 != 1073741824) == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
	e = h
b:
	m.G0 = j + 16
	bb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bb != 7 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	ao = 0
E:
	H = ao
	I = 1
l:
	if e == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ap != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = 0
	if base.B2i32(J == ar)|base.B2i32(J == 25542640) == ar {
		goto H
	}
I:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = 0
	if base.B2i32(y == 25542640)|base.B2i32(y == as)|base.B2i32(y == e+20) == as {
		goto J
	}
K:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	bp = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(bp != 19700503) != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bq != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	if d == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 0 {
		goto L
	}
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = 0
	if base.B2i32(K == aw)|base.B2i32(K == 25542640) == aw {
		goto N
	}
O:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = 0
	if base.B2i32(A == 25542640)|base.B2i32(A == ax)|base.B2i32(A == d+20) == ax {
		goto P
	}
Q:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	bs = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(bs != 19700503) != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if bt != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
h:
	az = 0
	if H == az {
		l = az
		goto a
	}
	if I != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -128
	m.StepsLeft = b - 1
	g = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	l = 0
	goto a
t:
	E = l0 + 19
	goto f
u:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if X != 0 {
		goto S
	}
	Y = 8637602
T:
	E = Y
	goto f
S:
	Y = X
	goto T
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = h
	goto b
C:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = j + 8
	m.StepsLeft = b - 1
	ac = Fn8891(m, aa+20, F, j+4, ab)
	a = m.M
	b = m.StepsLeft
	if ac == -1 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	ba = Fn8846(m, aa, ac, a7, -1, a8, a9, 0, h, i)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	e = h
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if aZ == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn8856(m, d, ab, j+12, i)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < a1 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	a6 = Fn8846(m, a0, a2, a3, -1, a4, a5, 0, h, i)
	a = m.M
	b = m.StepsLeft
	e = a6
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	ao = G
	goto E
D:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = G
	m.StepsLeft = b - 1
	bc = Fn8849(m, e, c+16, c+12, i)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bd == 7 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 95 <= uint32(ad-1) {
		goto o
	}
	q = bc
	r = ad
V:
	if r&1 != 0 {
		goto W
	}
	ah = c + 16
	ai = q
X:
	aj = c + 16 + r
	if r != 1 {
		goto Y
	}
Z:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bn)
	an = 1
	H = an
	I = an
	goto l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+19))
	if be^1769234798|(bf^6649449) != 0 {
		goto aa
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 32770348699510116
ac:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ae
	m.StepsLeft = b - 1
	bi = Fn8849(m, e, c+16, c+12, c+112)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bj == 7 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 94 < uint32(af-1) {
		goto o
	}
	q = bi
	r = af
	goto V
ad:
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if base.B2i32(bI^8028075806769115764|(bJ^7102830) == 0) == 0 {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	goto ac
aa:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bH != 28538298379954534 {
		goto ad
	}
	goto ab
ae:
	H = 1
	I = 0
	goto l
W:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(s) <= 127 {
		goto af
	}
ag:
	ag = 0
ah:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	ah = c + 16 | 1
	ai = q + 2
	goto X
af:
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(bk)>>(uint(s)%32))&1 != 0 {
		ag = s
		goto ah
	}
	goto ag
Y:
	t = ah
	u = ai
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(v) <= 127 {
		goto aj
	}
ak:
	ak = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ak)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	if uint32(w) <= 127 {
		goto am
	}
an:
	al = 0
ao:
	am = t + 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(al)
	if aj-1 != am {
		t = t + 2
		u = u + 4
		goto ai
	}
	goto Z
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(bl)>>(uint(v)%32))&1 != 0 {
		ak = v
		goto al
	}
	goto ak
am:
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(bm)>>(uint(w)%32))&1 != 0 {
		al = w
		goto ao
	}
	goto an
F:
	x = ap
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bo - 1
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aq != 0 {
		x = aq
		goto ap
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	z = au
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = br - 1
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if av != 0 {
		z = av
		goto aq
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+72)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 10
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bu)
	N = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = 25891684
	aA = 25891700
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aA
	bv = 328
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 11
	aB = 4
	m.StepsLeft = b - 1
	bw = Fn8750(m, g+aB, c+112, L)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(g)+77)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(g)+73)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if bz&aB == L {
		l = g
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aC = bA - 4
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		l = g
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aE = bC - 4
	if aE == 25542640 {
		l = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	l = g
	goto a
}
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, h, bZ, c, e, f, aA, b0, k, b1, Y, aB, aC, aD, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, d, q, i, ce, E, cf int32
	var cg, z, ch, ci, cj, ck, cl, cm, cn, co, cp, l, cq, aE, F, cr int32
	var aF, Z, aG, G, aH, aI, cs, ct, aJ, H, cu, aK, aa, aL, I, aM int32
	var aN, cv, cw, aO, aP, cx, aQ, cy, aR, cz, aS, aT, aU, ab, cA, aV int32
	var n, aW, ac, cB, aX, J, K, cC, aY, L, cD, aZ, N, cE, a0, O int32
	var cF, a1, a2, a3, ad, cG, ae, a4, cH, cI, a5, cJ, cK, cL, a6, cM int32
	var a7, cN, af, ag, cO, ah, a8, cP, a9, cQ, ba, bb, ai, aj, ak, bc int32
	var bd, be, al, bf, am, bg, cR, cS, cT, bh, bi, cU, cV, cW, cX, cY int32
	var bj, cZ, c0, c1, c2, c3, bk, c4, bl, c5, bm, an, bn, P, ao, g int32
	var bo, r, c6, ap, c7, bp, Q, bq, c8, aq, c9, R, da, db, S, ar int32
	var br, T, as, t, dc, at, u, dd, bs, bt, bu, de, bv, bw, df, U int32
	var dg, v, bx, by, bz, dh, A, w, di, bA, bB, bC, B, dj, dk, V int32
	var bD, dl, dm, dn, bE, W, do, s, bF, dp, o, dq, dr, bG, au, bH int32
	var ds, av, aw, bI, C, bJ, bK, bL, x, ax, ay, bM, bN, bO, dt, du int32
	var j, dv, y, dw, dx, dy, X, dz, bP, p, dA, dB, bQ, dC, bR, dD int32
	var bS, dE, dF, bT, dG, bU, dH, bV, dI, dJ, bW, dK, bX, dL, bY, D int32
	var dM int64
	_, _, _, _, _, _, _ = cL, cT, cW, cY, c1, de, df
	az = l3
	h = 0
	bZ = m.G0
	c = bZ - 240
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = h
	e = c + 148
	m.StepsLeft = b - 1
	f = Fn8848(m, h, h, 8575778, 2, e)
	a = m.M
	b = m.StepsLeft
	aA = 8445920
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	if e == h {
		d = h
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < b1 {
		d = h
		goto b
	}
	if f == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(Y&-268435456 != 536870912)&base.B2i32(Y&-536870912 != 1073741824) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	d = h
b:
	m.G0 = k + 16
	m.StepsLeft = b - 1
	q = Fn10597(m, d, l1, e)
	a = m.M
	b = m.StepsLeft
	i = 0
	ce = m.G0
	E = ce - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	if e == i {
		l = i
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cf {
		l = i
		goto a
	}
	if d == 0 {
		goto B
	}
	if q < 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cg <= q {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(z) >> 28) {
	case 0, 6:
		goto C
	case 1, 7, 14:
		goto D
	case 2, 4, 5:
		goto E
	case 3:
		goto F
	case 8, 9:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	l = i
a:
	m.G0 = E + 16
	cq = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if d == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE != 0 {
		goto H
	}
I:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = 0
	if base.B2i32(Z == aG)|base.B2i32(Z == 25542640) == aG {
		goto J
	}
K:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = 0
	if base.B2i32(G == 25542640)|base.B2i32(G == aH)|base.B2i32(G == d+20) == aH {
		goto L
	}
M:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	cs = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(cs != 19700503) != 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if ct != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
i:
	if f == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aJ != 0 {
		goto N
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = 0
	if base.B2i32(aa == aL)|base.B2i32(aa == 25542640) == aL {
		goto P
	}
Q:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = 0
	if base.B2i32(I == 25542640)|base.B2i32(I == aM)|base.B2i32(I == f+20) == aM {
		goto R
	}
S:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aN
	cv = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(cv != 19700503) != 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if cw != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
j:
	aO = 0
	if cq <= aO {
		goto T
	}
	aP = aO
U:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aP
	cx = *(*int32)(unsafe.Add(a, _consts[67]))
	if cx == 0 {
		goto V
	}
W:
	aQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if aQ != 0 {
		goto X
	}
	aR = h
Y:
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = aR
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	aS = Fn8593(m, cz, c+212)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		D = aS
		goto e
	}
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(aT)
	aU = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aU
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aU
	m.StepsLeft = b - 1
	Fn10819(m, l1, c+84, 0)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if 32 <= uint32(ab) {
		goto Z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = c + 148
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, bh, l1, bi)
	a = m.M
	b = m.StepsLeft
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if 31 < uint32(cX) {
		goto c
	}
	m.StepsLeft = b - 1
	cY = Fn8750(m, bi, l1, 0)
	a = m.M
	b = m.StepsLeft
c:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c + 148
	P = l0 + 120
	ao = c + 224
	g = c + 20
	bo = 16
	r = c + bo
	c6 = m.G0
	ap = c6 - bo
	m.G0 = ap
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if an < c7 {
		goto k
	}
	if base.B2i32(ao == 0)&1|0 != 0 {
		goto l
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(P)+8)))
	Q = base.I32_extend16_s(bp)
	bq = bp & 17
	if bq != 0 {
		aq = 0
		goto q
	}
	if Q&2 != 0 {
		aq = l0 + 130
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	aq = c8
q:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q < 0 {
		goto aa
	}
	R = Q >> 5
ab:
	if R != 0 {
		goto ac
	}
ad:
	if bq != 0 {
		S = 0
		goto r
	}
	if Q&2 != 0 {
		S = l0 + 130
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)+20))
	S = db
r:
	if R < 2 {
		goto k
	}
	ar = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	T = ar + br
	as = int32(*(*uint16)(unsafe.Add(a, uint32(S+ar<<(uint(br)%32)))))
	if uint32(as) <= 255 {
		goto af
	}
	bv = S + T<<1
	bw = as - 256
	m.StepsLeft = b - 1
	df = Fn8749(m, g, bv, 0, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bv
	U = bw + T
s:
	if U < R {
		ar = U
		goto ae
	}
k:
	m.G0 = ap + 16
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < dg {
		p = an
		goto d
	}
	v = l0 + 192
	bx = 0
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if by&17 != 0 {
		s = bx
		goto f
	}
	bz = c + 26
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = base.I32_extend16_s(by)
	if A < 0 {
		goto ag
	}
	w = A >> 5
ah:
	di = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = A & 2
	if bA != 0 {
		goto ai
	}
	bB = di
aj:
	if w < bB {
		goto ak
	}
	if w == 2147483647 {
		s = bx
		goto f
	}
t:
	V = 0
	bD = 1
	m.StepsLeft = b - 1
	dl = Fn8754(m, g, w+bD, -1, bD, V, V)
	a = m.M
	b = m.StepsLeft
	if dl == V {
		s = V
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dn&2 != 0 {
		goto al
	}
	bE = dm
am:
	W = bE
u:
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(W+w<<1))) = uint16(do)
	s = W
f:
	bF = 0
	dp = m.G0
	o = dp - 32
	m.G0 = o
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF < dq {
		j = 25907668
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	bG = Fn8593(m, dr, s)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		j = bG
		goto g
	}
	au = bF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = au + 2
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(s+au))))
	if ds != 0 {
		au = bH
		goto an
	}
	av = (bH - 2) >> 1
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if av < 2000-bI {
		goto ao
	}
	if 2000 <= av {
		goto ap
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, 4008)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	bK = C
	bL = bJ
ar:
	x = bK + bL<<1 + 8
	ax = s
	ay = x
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bM)
	bN = 2
	if bM != 0 {
		ax = ax + bN
		ay = ay + bN
		goto as
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = av + dt + 1
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	m.StepsLeft = b - 1
	Fn8594(m, o+28, du, o+16, o+12, 3, r)
	a = m.M
	b = m.StepsLeft
	j = x
g:
	m.G0 = o + 32
	dv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < dv {
		p = j
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		p = j
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(dw)
	dM = *(*int64)(unsafe.Add(a, uint32(c)+212))
	*(*int64)(unsafe.Add(a, uint32(y))) = dM
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	m.StepsLeft = b - 1
	Fn8594(m, ao, dx, c+12, c+8, 3, r)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < dy {
		goto at
	}
	m.StepsLeft = b - 1
	X = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		p = j
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dz
	if az != 0 {
		goto au
	}
	bP = 4
av:
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	m.StepsLeft = b - 1
	Fn10688(m, l0+200, j, X, c+16)
	a = m.M
	b = m.StepsLeft
	p = j
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dA&4 == 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = dB - 4
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = dC - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = dD - 4
	if bS == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if dE&4 == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bT = dF - 4
	dG = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bV = dH - 4
	if bV == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if dI&4 == 0 {
		D = p
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bW = dJ - 4
	dK = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = dK - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		D = p
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bY = dL - 4
	if bY == 25542640 {
		D = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	D = p
e:
	m.G0 = c + 240
	m.StepsLeft = b
	return D
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = h
	goto b
A:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = k + 8
	m.StepsLeft = b - 1
	aD = Fn8891(m, aB+20, Y, k+4, aC)
	a = m.M
	b = m.StepsLeft
	if aD == -1 {
		goto aw
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	cd = Fn8846(m, aB, aD, ca, -1, cb, cc, 0, h, e)
	a = m.M
	b = m.StepsLeft
	d = cd
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	d = h
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if b2 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	b3 = Fn8856(m, f, aC, k+12, e)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < b4 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	b9 = Fn8846(m, b3, b5, b6, -1, b7, b8, 0, h, e)
	a = m.M
	b = m.StepsLeft
	d = b9
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	l = i
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	l = i
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	l = i
	goto a
F:
	m.StepsLeft = b - 1
	cp = Fn8843(m, d, z, q, i, e)
	a = m.M
	b = m.StepsLeft
	l = cp
	goto a
G:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cn = Fn8894(m, cm+20, z, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn8843(m, d, cn, q, i, e)
	a = m.M
	b = m.StepsLeft
	l = co
	goto a
E:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ck = Fn8892(m, cj+20, z, q, E+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn8843(m, d, ck, q, i, e)
	a = m.M
	b = m.StepsLeft
	l = cl
	goto a
C:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ci = Fn8876(m, ch+20, z, i)
	a = m.M
	b = m.StepsLeft
	l = ci
	goto a
H:
	F = aE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cr - 1
	aF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aF != 0 {
		F = aF
		goto ax
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	H = aJ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = cu - 1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aK != 0 {
		H = aK
		goto ay
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	aP = l
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	cy = Fn8593(m, aQ, l2)
	a = m.M
	b = m.StepsLeft
	aR = cy
	goto Y
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if c2&4 == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bk = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bm = c5 - 4
	if bm == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, bj, l1, c+148)
	a = m.M
	b = m.StepsLeft
	goto w
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aV = base.I32_extend16_s(ab)
	if aV < 0 {
		goto az
	}
	n = aV >> 5
aA:
	if 4 < n {
		goto aB
	}
	if 0 < n {
		goto aC
	}
aD:
	a3 = 0
	if a3 < n {
		goto aE
	}
	ad = a3
aF:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+(c+224)))) = uint8(cG)
	ae = ad
x:
	a4 = c + 224
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+a4))) = uint8(cH)
	cI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+32))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32, int32) int32)(m, a5, l2, a4, c+20)
	a = m.M
	b = m.StepsLeft
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if a6&1 != 0 {
		goto aG
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if a7&1 != 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = base.I32_extend16_s(a6)
	if af < 0 {
		goto aH
	}
	ag = af >> 5
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = base.I32_extend16_s(a7)
	if ah < 0 {
		goto aJ
	}
	a8 = ah >> 5
aK:
	if ag != a8 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af&2 != 0 {
		goto aL
	}
	a9 = cP
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ah&2 != 0 {
		goto aN
	}
	ba = cQ
aO:
	bb = ag << 1
	ai = 0
	if bb == ai {
		am = ai
		goto y
	}
	aj = a9
	ak = ba
	bc = bb
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd == be {
		goto aQ
	}
	am = bd - be
y:
	if am != 0 {
		goto h
	}
aR:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	cR = *(*int32)(unsafe.Add(a, uint32(bg)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, bg, c+224, c+148)
	a = m.M
	b = m.StepsLeft
	goto w
az:
	n = cA
	goto aA
aB:
	ae = n
	goto x
aC:
	aW = 1
	ac = n - aW
	cB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ab&2 != 0 {
		goto aS
	}
	aX = cB
aT:
	J = n>>31&n<<(uint(aW)%32) + aX
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if uint32(K) <= 127 {
		goto aU
	}
aV:
	aY = 0
aW:
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(aY)
	if ac == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if uint32(L) <= 127 {
		goto aX
	}
aY:
	aZ = 0
aZ:
	*(*uint8)(unsafe.Add(a, uint32(c)+225)) = uint8(aZ)
	if ac == 1 {
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if uint32(N) <= 127 {
		goto a0
	}
a1:
	a0 = 0
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+226)) = uint8(a0)
	if ac == 2 {
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if uint32(O) <= 127 {
		goto a3
	}
a4:
	a1 = 0
a5:
	*(*uint8)(unsafe.Add(a, uint32(c)+227)) = uint8(a1)
o:
	a2 = 4
	if n == a2 {
		ae = a2
		goto x
	}
	goto aD
aS:
	aX = c + 90
	goto aT
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(cC)>>(uint(K)%32))&1 != 0 {
		aY = K
		goto aW
	}
	goto aV
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(cD)>>(uint(L)%32))&1 != 0 {
		aZ = L
		goto aZ
	}
	goto aY
a0:
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(cE)>>(uint(N)%32))&1 != 0 {
		a0 = N
		goto a2
	}
	goto a1
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>3)&8188)+uint32(_consts[58])))
	if int32(uint32(cF)>>(uint(O)%32))&1 != 0 {
		a1 = O
		goto a5
	}
	goto a4
aE:
	ad = n
	goto aF
aG:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cM&1 != 0 {
		goto aR
	}
	goto h
aH:
	ag = cN
	goto aI
aJ:
	a8 = cO
	goto aK
aL:
	a9 = l1 + 6
	goto aM
aN:
	ba = c + 26
	goto aO
aQ:
	al = 1
	bf = bc - al
	if bf != 0 {
		aj = aj + al
		ak = ak + al
		bc = bf
		goto aP
	}
	am = ai
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto k
aa:
	R = c9
	goto ab
ac:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32(bn) < uint32(da) {
		goto l
	}
	goto ad
af:
	t = *(*int32)(unsafe.Add(a, uint32(ao+as<<2)))
	if base.B2i32(t == 0)|base.B2i32(t == g) != 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if at < 0 {
		goto a6
	}
	u = at >> 5
a7:
	if u == 0 {
		U = T
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if at&2 != 0 {
		goto a8
	}
	bs = dd
a9:
	bt = 0
	if bt < u {
		goto ba
	}
	bu = bt
bb:
	m.StepsLeft = b - 1
	de = Fn8749(m, g, bs, u>>31&u, bu)
	a = m.M
	b = m.StepsLeft
	U = T
	goto s
a6:
	u = dc
	goto a7
a8:
	bs = t + 6
	goto a9
ba:
	bu = u
	goto bb
ag:
	w = dh
	goto ah
ai:
	bB = 29
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bA != 0 {
		goto bc
	}
	B = bC
bd:
	if A&8 != 0 {
		goto be
	}
	if A&4 == 0 {
		W = B
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bC-4)))
	if dk != 1 {
		goto t
	}
	W = B
	goto u
bc:
	B = bz
	goto bd
be:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(B+w<<1))))
	if dj != 0 {
		goto t
	}
	s = B
	goto f
al:
	bE = bz
	goto am
ao:
	bK = aw
	bL = bI
	goto ar
ap:
	*(*int32)(unsafe.Add(a, uint32(r))) = 5
	j = 25907668
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 7
	j = 25907668
	goto g
at:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	p = j
	goto d
au:
	bP = 2
	goto av
}
