//go:build !arm64 && !amd64

package p94

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p93"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn577(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) {
	C := m.StepsLeft
	a := m.M
	var k, ao, ap, D, aq, Q, R, bA, ar, u, as, at, E, au, S, av int64
	var aw, ax, T, U, F, ay, V, W, az, bB, bC, n, aA, aB, aC, aD int64
	var v, aE, aF, aG, X, aH, G, Y, H, Z, aa, aI, I, bD, aJ, bE int64
	var w, ab, l, h, r, J, aK, ac, ad, aL, K, aM, ae, af, aN, bF int64
	var x, aO, aP, aQ, aR, y, aS, aT, aU, ag, aV, L, N, aW, ah, aX int64
	var o, aY, aZ, ai, aj, a0, a1, a2, a3, a4, z, a5, a6, a7, ak, a8 int64
	var O, a9, ba, al, am, bb, s, bG, P, bH, bc, t, p, bd, be, bf int64
	var bg, d, e, f, g int64
	var bI, b, A, B, bh, q, bi, bj, bk, i, bl, bm, bn, bo, bp, bq int32
	var br, c, bs, bt, bu, bv, bw, j, bx, by, an, bz int32
	k = 0
	bI = m.G0
	b = bI - 176
	m.G0 = b
	ao = -64
	A = base.I32_wrap_i64(base.I64_clz(l3) - ao)
	if l2 != k {
		goto i
	}
	ap = base.I64_clz(l1) - ao
j:
	B = base.I32_wrap_i64(ap)
	if uint32(B) < uint32(A) {
		goto k
	}
	bi = base.B2i32(uint64(l1) < uint64(l3))
	if bi&base.B2i32(l2 == 0) == 0 {
		goto l
	}
	d = l1
	e = l2
	f = k
	g = k
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 176
	m.StepsLeft = C
	return
l:
	d = l1 - l3
	e = l2 - base.I64_extend_i32_u(bi)
	f = 1
	g = k
	goto a
m:
	d = l1 - I
	e = l2 - w - base.I64_extend_i32_u(bn)
	f = n
	g = k
	goto a
n:
	l = l1
	h = l2
	bp = B
	r = k
	J = k
o:
	C--
	if C < 0 {
		C = base.StepsOut(m, C)
	}
	bq = b + 144
	br = 64
	c = br - bp
	if c&br == 0 {
		goto p
	}
	ac = int64(uint64(h) >> (uint(base.I64_extend_i32_u(c)) % 64))
	ad = 0
b:
	*(*int64)(unsafe.Add(a, uint32(bq))) = ac
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = ad
	aL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if uint32(c) < uint32(q) {
		goto q
	}
	bw = b + 128
	o = base.I64_div_u_s(aL, bA+1)
	aY = 0
	j = c - q
	if j&64 == 0 {
		goto r
	}
	ai = 0
	aj = o << (uint(base.I64_extend_i32_u(j)) % 64)
c:
	*(*int64)(unsafe.Add(a, uint32(bw))) = ai
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aj
	bx = b + 112
	a0 = 0
	a1 = 4294967295
	a2 = o & a1
	a3 = l3 & a1
	a4 = a2 * a3
	z = 32
	a5 = int64(uint64(o) >> (uint(z) % 64))
	a6 = a3 * a5
	a7 = int64(uint64(l3) >> (uint(z) % 64))
	ak = a6 + a2*a7
	a8 = a4 + ak<<(uint(z)%64)
	*(*int64)(unsafe.Add(a, uint32(bx))) = a8
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + (a5*a7 + (base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(a6)))<<(uint(z)%64) | int64(uint64(ak)>>(uint(z)%64)))) + (l3*a0 + a0*o)
	by = b + 96
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if j&64 == 0 {
		goto s
	}
	al = 0
	am = O << (uint(base.I64_extend_i32_u(j)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(by))) = al
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = am
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	s = bb + r
	bG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(bb))) + (bG + J)
	bH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	t = h - bH - base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(bc)))
	p = l - bc
	if t != 0 {
		goto t
	}
	bd = base.I64_clz(p) - -64
u:
	an = base.I32_wrap_i64(bd)
	if uint32(an) < uint32(A) {
		goto v
	}
	bz = base.B2i32(uint64(p) < uint64(l3))
	if bz&base.B2i32(t == 0) == 0 {
		goto w
	}
	d = p
	e = t
	f = s
	g = P
	goto a
x:
	bj = b + 48
	bk = 64
	i = bk - B
	if i&bk == 0 {
		goto y
	}
	T = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(i)) % 64))
	U = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bj))) = T
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = U
	bl = b + 32
	F = 0
	if i&64 == 0 {
		goto z
	}
	V = int64(uint64(F) >> (uint(base.I64_extend_i32_u(i)) % 64))
	W = 0
f:
	*(*int64)(unsafe.Add(a, uint32(bl))) = V
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = W
	az = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	n = base.I64_div_u_s(bB, bC)
	aA = 4294967295
	aB = n & aA
	aC = l3 & aA
	aD = aB * aC
	v = 32
	aE = int64(uint64(n) >> (uint(v) % 64))
	aF = aC * aE
	aG = int64(uint64(l3) >> (uint(v) % 64))
	X = aF + aB*aG
	aH = aD + X<<(uint(v)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aH) < uint64(aD))) + (aE*aG + (base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(aF)))<<(uint(v)%64) | int64(uint64(X)>>(uint(v)%64)))) + (l3*az + az*n)
	bm = b + 16
	G = 0
	Y = n & 4294967295 * G
	H = 32
	Z = G * int64(uint64(n)>>(uint(H)%64))
	aa = Z + Y
	aI = Y + aa<<(uint(H)%64)
	*(*int64)(unsafe.Add(a, uint32(bm))) = aI
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aI) < uint64(Y))) + (Z + (base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(Z)))<<(uint(H)%64) | int64(uint64(aa)>>(uint(H)%64)))) + (G + G*n)
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = aJ + bE
	if bD+base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(aJ))) == 0 {
		goto A
	}
B:
	ab = l1 + l3
	d = ab - I
	e = base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(l3))) + l2 - w - base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(I)))
	f = n - 1
	g = k
	goto a
C:
	u = 32
	as = int64(uint64(l1) >> (uint(u) % 64))
	at = 4294967295
	E = l3 & at
	au = base.I64_div_u_s(l2, E)
	S = base.I64_div_u_s(as|(l2-au*l3)<<(uint(u)%64), E)
	av = l1&at | (as-l3*S)<<(uint(u)%64)
	aw = base.I64_div_u_s(av, E)
	d = av - E*aw
	e = 0
	f = S<<(uint(u)%64) | aw
	g = int64(uint64(S)>>(uint(u)%64)) | au
	goto a
D:
	ar = base.I64_div_u_s(l1, l3)
	d = l1 - ar*l3
	e = 0
	f = ar
	g = k
	goto a
i:
	ap = base.I64_clz(l2)
	goto j
k:
	if 63 < uint32(B) {
		goto D
	}
	if 95 < uint32(A) {
		goto C
	}
	if uint32(A-B) < 32 {
		goto x
	}
	bh = b + 160
	D = 0
	q = 96 - A
	if q&64 == 0 {
		goto E
	}
	Q = int64(uint64(D) >> (uint(base.I64_extend_i32_u(q)) % 64))
	R = 0
g:
	*(*int64)(unsafe.Add(a, uint32(bh))) = Q
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = R
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+160)))
	goto n
E:
	if q == 0 {
		Q = l3
		R = D
		goto g
	}
	aq = base.I64_extend_i32_u(q)
	Q = D<<(uint(base.I64_extend_i32_u(0-q))%64) | int64(uint64(l3)>>(uint(aq)%64))
	R = int64(uint64(D) >> (uint(aq) % 64))
	goto g
y:
	if i == 0 {
		T = l1
		U = l2
		goto e
	}
	ax = base.I64_extend_i32_u(i)
	T = l2<<(uint(base.I64_extend_i32_u(0-i))%64) | int64(uint64(l1)>>(uint(ax)%64))
	U = int64(uint64(l2) >> (uint(ax) % 64))
	goto e
z:
	if i == 0 {
		V = l3
		W = F
		goto f
	}
	ay = base.I64_extend_i32_u(i)
	V = F<<(uint(base.I64_extend_i32_u(0-i))%64) | int64(uint64(l3)>>(uint(ay)%64))
	W = int64(uint64(F) >> (uint(ay) % 64))
	goto f
A:
	bn = base.B2i32(uint64(l1) < uint64(I))
	if l2 == w {
		goto F
	}
	bo = base.B2i32(uint64(l2) < uint64(w))
G:
	if bo == 0 {
		goto m
	}
	goto B
F:
	bo = bn
	goto G
w:
	bg = s + 1
	d = p - l3
	e = t - base.I64_extend_i32_u(bz)
	f = bg
	g = P + base.I64_extend_i32_u(base.B2i32(bg == 0))
	goto a
H:
	be = base.I64_div_u_s(p, l3)
	bf = be + s
	d = p - be*l3
	e = 0
	f = bf
	g = P + base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(s)))
	goto a
p:
	if c == 0 {
		ac = l
		ad = h
		goto b
	}
	aK = base.I64_extend_i32_u(c)
	ac = h<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(l)>>(uint(aK)%64))
	ad = int64(uint64(h) >> (uint(aK) % 64))
	goto b
q:
	bs = b + 80
	K = 0
	if c&64 == 0 {
		goto I
	}
	ae = int64(uint64(K) >> (uint(base.I64_extend_i32_u(c)) % 64))
	af = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bs))) = ae
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = af
	bt = b - -64
	aN = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	x = base.I64_div_u_s(aL, bF)
	aO = 4294967295
	aP = x & aO
	aQ = l3 & aO
	aR = aP * aQ
	y = 32
	aS = int64(uint64(x) >> (uint(y) % 64))
	aT = aQ * aS
	aU = int64(uint64(l3) >> (uint(y) % 64))
	ag = aT + aP*aU
	aV = aR + ag<<(uint(y)%64)
	*(*int64)(unsafe.Add(a, uint32(bt))) = aV
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aR))) + (aS*aU + (base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(aT)))<<(uint(y)%64) | int64(uint64(ag)>>(uint(y)%64)))) + (l3*aN + aN*x)
	L = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bu = base.B2i32(uint64(l) < uint64(L))
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if h == N {
		goto J
	}
	bv = base.B2i32(uint64(h) < uint64(N))
K:
	if bv == 0 {
		goto L
	}
	ah = l + l3
	aX = r + x - 1
	d = ah - L
	e = base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(l))) + h - N - base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(L)))
	f = aX
	g = J + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(r)))
	goto a
I:
	if c == 0 {
		ae = l3
		af = K
		goto h
	}
	aM = base.I64_extend_i32_u(c)
	ae = K<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(l3)>>(uint(aM)%64))
	af = int64(uint64(K) >> (uint(aM) % 64))
	goto h
J:
	bv = bu
	goto K
L:
	aW = r + x
	d = l - L
	e = h - N - base.I64_extend_i32_u(bu)
	f = aW
	g = J + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(r)))
	goto a
r:
	if j == 0 {
		ai = o
		aj = aY
		goto c
	}
	aZ = base.I64_extend_i32_u(j)
	ai = o << (uint(aZ) % 64)
	aj = aY<<(uint(aZ)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(0-j))%64))
	goto c
s:
	if j == 0 {
		al = O
		am = a9
		goto d
	}
	ba = base.I64_extend_i32_u(j)
	al = O << (uint(ba) % 64)
	am = a9<<(uint(ba)%64) | int64(uint64(O)>>(uint(base.I64_extend_i32_u(0-j))%64))
	goto d
t:
	bd = base.I64_clz(t)
	goto u
v:
	if 63 < uint32(an) {
		goto H
	}
	l = p
	h = t
	bp = an
	r = s
	J = P
	goto o
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, k, e, ag, ah, ai, l, aj, ak, f, al, n, o, p, q int32
	var am, an, g, ao, r, s, t, u, ap, aq, h, ar, v, w, x, i int32
	var as, y, z, A, B, at, au, c, av, C, D, E, aw, F, G, H int32
	var I, ax, ay, j, az, J, K, L, d, aA, N, O, P, aB, Q, R int32
	var S, T, aC, aD, b, aE, U, V, W, aF, X, Y, Z, aG, aa, ab int32
	var ac, ad, aH, aI int32
	if uint32(l1) <= 999999 {
		if uint32(l1) <= 9999 {
			if uint32(l1) <= 99 {
				if uint32(l1) <= 9 {
					ae = l1 | 48
					*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
					return l0 + 1
				}
				af = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[0]))))
				*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(af)
				return l0 + 2
			}
			k = l1 & 65535
			e = base.I32_div_u_s(k, int32(100))
			if uint32(l1) <= 999 {
				ag = e | 48
				*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
				ah = base.I32_rem_u_s(k, int32(100))
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[0]))))
				*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(ai)
				return l0 + 3
			}
			l = 1
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(l)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32((l1-e*100)&65535<<(uint(l)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ak)
			return l0 + 4
		}
		f = base.I32_div_u_s(l1, int32(10000))
		if uint32(l1) <= 99999 {
			al = f | 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
			n = base.I32_rem_u_s(l1, int32(10000))
			o = 100
			p = base.I32_div_u_s(n, o)
			q = 1
			am = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(q)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(am)
			an = int32(*(*uint16)(unsafe.Add(a, uint32((n-p*o)&65535<<(uint(q)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(an)
			return l0 + 5
		}
		g = 1
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
		r = l1 - f*10000
		s = 65535
		t = 100
		u = base.I32_div_u_s(r&s, t)
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ap)
		aq = int32(*(*uint16)(unsafe.Add(a, uint32((r-u*t)&s<<(uint(g)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
		return l0 + 6
	}
	if uint32(l1) <= 99999999 {
		h = base.I32_div_u_s(l1, int32(1000000))
		if uint32(l1) <= 9999999 {
			ar = h + 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
			v = base.I32_rem_u_s(l1, int32(1000000))
			w = 10000
			x = base.I32_div_u_s(v, w)
			i = 1
			as = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(i)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(as)
			y = v - x*w
			z = 65535
			A = 100
			B = base.I32_div_u_s(y&z, A)
			at = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(i)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(at)
			au = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(i)%32))+uint32(_consts[0]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(au)
			return l0 + 7
		}
		c = 1
		av = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(c)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(av)
		C = l1 - h*1000000
		D = 10000
		E = base.I32_div_u_s(C, D)
		aw = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(c)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aw)
		F = C - E*D
		G = 65535
		H = 100
		I = base.I32_div_u_s(F&G, H)
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(c)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
		ay = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<(uint(c)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ay)
		return l0 + 8
	}
	j = base.I32_div_u_s(l1, int32(100000000))
	if uint32(l1) <= 999999999 {
		az = j | 48
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
		J = base.I32_rem_u_s(l1, int32(100000000))
		K = 1000000
		L = base.I32_div_u_s(J, K)
		d = 1
		aA = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(d)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(aA)
		N = J - L*K
		O = 10000
		P = base.I32_div_u_s(N, O)
		aB = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(d)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(aB)
		Q = N - P*O
		R = 65535
		S = 100
		T = base.I32_div_u_s(Q&R, S)
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(d)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aC)
		aD = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(d)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(aD)
		return l0 + 9
	}
	b = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(b)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aE)
	U = l1 - j*100000000
	V = 1000000
	W = base.I32_div_u_s(U, V)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(b)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aF)
	X = U - W*V
	Y = 10000
	Z = base.I32_div_u_s(X, Y)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(b)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	aa = X - Z*Y
	ab = 65535
	ac = 100
	ad = base.I32_div_u_s(aa&ab, ac)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(b)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(b)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aI)
	return l0 + 10
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aF, B, C, D, j, E, Q, F, p, R, S, aG, T, G, U int32
	var V, W, X, Y, Z, aa, d, q, H, r, k, ab, aH, aI, aJ, aK int32
	var aL, ac, aM, I, ad, aN, aO, aP, aQ, aR, J, aS, ae, af, e, c int32
	var ag, ah, ai, aT, aU, aV, aW, aX, aj, aY, s, ak, aZ, a0, a1, a2 int32
	var a3, al, a4, am, a5, a6, a7, a8, a9, K, ba, bb, bc, an, ao, l int32
	var h, t, n, L, bd, be, ap, bf, aq, ar, bg, bh, bi, as, at, bj int32
	var au, av, bk, bl, aw, ax, f, g, u, ay, o, az, bm, bn, bo, bp int32
	var v, w, x, bq, br, aA, aB, bs, y, aC, z, A, N, O, bt, P int32
	var aD, bu, aE int32
	_ = bp
	i = 0
	aF = m.G0
	B = aF - 112
	m.G0 = B
	C = base.I32_div_s(l3-l2, int32(12))
	if 101 <= uint32(C) {
		goto g
	}
	j = B
	E = i
h:
	Q = base.B2i32(l2 == l3)
	if Q == 0 {
		goto i
	}
	Z = i
	aa = i
j:
	d = l1
	q = Z
	H = aa
	r = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		I = 1
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ab == aH {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aL
m:
	if ac != -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	I = 1
c:
	if d == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad == aN {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	J = aR
q:
	aS = base.B2i32(J == -1)
	if J == -1 {
		goto r
	}
	ae = d
s:
	af = aS
	e = ae
t:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto u
	}
	ag = 0
v:
	if ag == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am == a5 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	K = a9
y:
	if l6 == 0 {
		goto z
	}
	an = K
A:
	if l2 == l3 {
		z = q
		A = H
		goto a
	}
	ao = r + 1
	l = j
	h = l2
	t = q
	n = H
	L = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bd != 1 {
		f = t
		g = n
		u = L
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = h + 11
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bf < 0 {
		goto C
	}
	aq = h
D:
	ar = *(*int32)(unsafe.Add(a, uint32(aq+r<<2)))
	if l6 != 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l4, ar)
	a = m.M
	b = m.StepsLeft
	as = bi
F:
	if as == an {
		goto G
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bl)
	aw = n
	ax = L
H:
	f = t - 1
	g = aw
	u = ax
d:
	ay = h + 12
	if ay != l3 {
		l = l + 1
		h = ay
		t = f
		n = g
		L = u
		goto B
	}
	if u == 0 {
		z = f
		A = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if az == bm {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az + 4
J:
	if uint32(f+g) < 2 {
		z = f
		A = g
		goto a
	}
	v = l2
	w = j
	x = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bq != 2 {
		y = x
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(v+11))))
	if aA < 0 {
		goto L
	}
	aB = aA
M:
	if aB == ao {
		y = x
		goto e
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bs)
	y = x - 1
e:
	aC = v + 12
	if aC != l3 {
		v = aC
		w = w + 1
		x = y
		goto K
	}
	z = f
	A = y
a:
	d = e
	q = z
	H = A
	r = r + 1
	goto k
b:
	if Q == 0 {
		goto N
	}
	aD = l2
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bu | 4
	aE = aD
P:
	if E != 0 {
		goto Q
	}
R:
	m.G0 = B + 112
	m.StepsLeft = b
	return aE
S:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	D = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto S
	}
	j = D
	E = D
	goto h
i:
	F = j
	p = l2
	R = C
	S = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(p+11))))
	if T < 0 {
		goto U
	}
	G = T
V:
	if G != 0 {
		goto W
	}
	U = 2
X:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(U)
	V = base.B2i32(G == 0)
	W = S + V
	X = R - V
	Y = p + 12
	if Y != l3 {
		F = F + 1
		p = Y
		R = X
		S = W
		goto T
	}
	Z = X
	aa = W
	goto j
U:
	G = aG
	goto V
W:
	U = 1
	goto X
l:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	ac = aK
	goto m
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = base.B2i32(aM == 0)
	goto c
o:
	af = 1
	e = 0
	goto t
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	J = aQ
	goto q
r:
	ae = 0
	goto s
u:
	ag = base.B2i32(af != I)
	goto v
w:
	ah = 1
	if c == 0 {
		s = ah
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == aT {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aX
Z:
	if aj != -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	s = ah
f:
	if e == 0 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak == aZ {
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a3
ad:
	if s^base.B2i32(al == -1) != 0 {
		goto b
	}
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a4 | 2
	goto b
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aj = aW
	goto Z
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = base.B2i32(aY == 0)
	goto f
ab:
	if s != 0 {
		goto ae
	}
	goto b
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	al = a2
	goto ad
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	K = a8
	goto y
z:
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l4, K)
	a = m.M
	b = m.StepsLeft
	an = bc
	goto A
C:
	aq = be
	goto D
E:
	as = ar
	goto F
G:
	at = 1
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if au < 0 {
		goto af
	}
	av = au
ag:
	if av != ao {
		f = t
		g = n
		u = at
		goto d
	}
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bk)
	aw = n + 1
	ax = at
	goto H
af:
	av = bj
	goto ag
I:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	goto J
L:
	aB = br
	goto M
N:
	N = l2
	O = j
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bt == 2 {
		aE = N
		goto P
	}
	P = N + 12
	if P != l3 {
		N = P
		O = O + 1
		goto ah
	}
	aD = P
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, w, ai, aj, ak, x, al, y, d, z, am, an, ao, A, ap int32
	var B, h, aq, ar, as, C, D, at, au, av, E, F, aw, ax, ay, G int32
	var H, f, az, aA, aB, aC, aD, I, J, aE, aF, aG, aH, K, e, L int32
	var i, j, aI, aJ, N, O, P, aK, aL, aM, Q, k, r, g, R, S int32
	var T, s, aN, U, aO, V, aP, W, X, aQ, Y, Z, t, u, aR, aS int32
	var aT, aU, aa, l, ab, v, n, ac, o, p, aV, aW, ad, ae, af, aX int32
	var q, ag, aY, aZ int32
	_, _ = av, aN
	ah = m.G0
	c = ah - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	ai = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	if aj != -1 {
		goto f
	}
g:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	x = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32((al-y)>>2) <= uint32(x) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(y+x<<2)))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	am = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if an != -1 {
		goto h
	}
i:
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	A = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32((ap-B)>>2) <= uint32(A) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(B+A<<2)))
	if h == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, c+12, h)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if C < 0 {
		goto j
	}
	D = C
k:
	if D == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch F - 43 {
	case 0, 2:
		goto m
	default:
		f = l0
	}
n:
	if l2-f < 2 {
		e = f
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if az != 48 {
		e = f
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aA|32 != 120 {
		e = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, 48)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = I + J
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aD)
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = K + J
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aH)
	e = f + 2
b:
	if l2 == e {
		goto d
	}
	L = l2 - 1
	if uint32(L) <= uint32(e) {
		goto d
	}
	i = e
	j = L
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aI)
	N = 1
	O = i + N
	P = j - N
	if uint32(O) < uint32(P) {
		i = O
		j = P
		goto o
	}
d:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if uint32(e) < uint32(l2) {
		goto p
	}
q:
	v = l3 + (e - l0)
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	if v == n {
		q = n
		goto c
	}
	ac = n - 1
	if uint32(ac) <= uint32(v) {
		q = n
		goto c
	}
	o = ac
	p = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aV)
	ad = 1
	ae = p + ad
	af = o - ad
	if uint32(ae) < uint32(af) {
		o = af
		p = ae
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = aX
c:
	if l1 == l2 {
		goto s
	}
	ag = l3 + (l1 - l0)
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aY = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if aY < 0 {
		goto u
	}
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto g
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	D = as
	goto k
l:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+32))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	E = l3 + (l2 - l0)
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	q = E
	goto c
m:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, base.I32_extend8_s(F))
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = G + H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ay)
	f = l0 + H
	goto n
p:
	Q = 0
	k = Q
	r = e
	g = Q
	R = l2 - e
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = c + 12
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	aN = base.B2i32(s < 0)
	if s < 0 {
		goto x
	}
	U = T
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U+g))))
	if aO == 0 {
		t = k
		u = g
		goto e
	}
	if s < 0 {
		goto z
	}
	V = T
A:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(V+g))))
	if k != aP {
		t = k
		u = g
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = W + 1
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aM)
	X = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if Y < X {
		goto B
	}
	Z = Y
C:
	t = X
	u = g + base.B2i32(uint32(g) < uint32(Z-1))
e:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l5)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = aa + l
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aU)
	ab = R - l
	if ab != 0 {
		k = t + l
		r = r + l
		g = u
		R = ab
		goto w
	}
	goto q
x:
	U = S
	goto y
z:
	V = S
	goto A
B:
	Z = aQ
	goto C
s:
	ag = q
	goto t
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a2, c, q, a3, r, a4, s, ak, t, a5, B, al, C, am, D, an int32
	var ao, ap, E, u, aq, ar, as, F, at, a6, a7, G, a8, i, a9, ba int32
	var H, au, bb, bc, I, J, bd, be, av, bf, bg, aw, bh, d, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, v, ax, br, ay, bs, bt, bu, K, bv int32
	var j, bw, bx, L, az, by, bz, N, O, bA, bB, aA, bC, bD, aB, bE int32
	var e, bF, bG, bH, bI, bJ, bK, bL, bM, aC, P, bN, aD, w, aE, Q int32
	var bO, n, aF, aG, aH, R, bP, bQ, S, bR, aI, aJ, bS, bT, T, bU int32
	var k, bV, bW, U, aK, bX, bY, V, W, bZ, b0, aL, b1, b2, aM, b3 int32
	var f, b4, b5, b6, b7, b8, b9, ca, aN, cb, x, aO, cc, aP, cd, ce int32
	var cf, X, cg, l, ch, ci, Y, aQ, cj, ck, Z, aa, cl, cm, aR, cn int32
	var co, aS, cp, g, cq, cr, cs, ct, cu, cv, cw, aT, ab, cx, aU, y int32
	var aV, ac, cy, o, aW, aX, aY, ad, cz, cA, ae, cB, af, cC, p, z int32
	var h, aZ, cD, a0, a1, cE, A, ag, ah, ai, aj, cF, cG, cH, cI int32
	_, _, _, _, _, _, _, _, _ = bc, bs, bz, bR, bY, cd, ck, cB, cF
	a2 = m.G0
	c = a2 - 192
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+184)) = 37
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if q&2048 != 0 {
		goto m
	}
	r = c + 184 | 1
n:
	if q&1024 != 0 {
		goto o
	}
	s = r
p:
	ak = 260
	t = q & ak
	if t != ak {
		goto q
	}
	B = s
r:
	al = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	if al != 0 {
		goto s
	}
	E = B
t:
	u = q & 16384
	if t != 256 {
		goto u
	}
	if u != 0 {
		goto v
	}
	ar = 101
w:
	F = ar
h:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = c + 144
	at = 0
	a6 = base.AtomicLoad32_8u(m, int32(25946740), at)
	if a6&1 != 0 {
		goto a
	}
	a7 = 25946740
	G = 0
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	a9 = base.AtomicLoad32_8u(m, a7, G)
	if a9 == G {
		goto x
	}
	av = G
y:
	m.G0 = i + 32
	if av == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = bf
	bg = 25946740
	aw = 0
	bh = m.G0
	d = bh - 48
	m.G0 = d
	bi = 1
	base.AtomicStore32_8(m, bg, aw, bi)
	m.StepsLeft = a - 1
	bj = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bj == aw {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = a
	return cI
m:
	a3 = 43
	*(*uint8)(unsafe.Add(b, uint32(c)+185)) = uint8(a3)
	r = c + 184 | 2
	goto n
o:
	a4 = 35
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(a4)
	s = r + 1
	goto p
q:
	a5 = 10798
	*(*uint16)(unsafe.Add(b, uint32(s))) = uint16(a5)
	B = s + 2
	goto r
s:
	C = B
	am = al
	D = 8637603
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(am)
	an = 1
	ao = C + an
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ap != 0 {
		C = ao
		am = ap
		D = D + an
		goto B
	}
	E = ao
	goto t
i:
	m.StepsLeft = a - 1
	Fn624(m, 8518526, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+140))
	aZ = h + p
	cD = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a0 = cD&176 - 16
	if a0 != 0 {
		goto C
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch a1 - 43 {
	case 0, 2:
		goto D
	default:
	}
	if base.B2i32(a1 != 48)|base.B2i32(p < 2) != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if cE|32 != 120 {
		goto c
	}
	A = h + 2
d:
	if c+144 == h {
		goto E
	}
	m.StepsLeft = a - 1
	ag = Fn1061(m, p<<1)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto i
	}
	ah = ag
	ai = ag
F:
	aj = c + 68
	m.StepsLeft = a - 1
	cF = Fn805(m, aj, l2+28)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn743(m, h, A, aZ, ai, c+76, c+72, aj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn806(m, aj)
	b = m.M
	a = m.StepsLeft
	cG = *(*int32)(unsafe.Add(b, uint32(c)+76))
	cH = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	cI = Fn734(m, l1, ai, cG, cH, l2, l3)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto G
	}
H:
	if z != 0 {
		goto I
	}
J:
	m.G0 = c + 192
	goto A
j:
	if af == -1 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(b, uint32(c)+140))
	p = af
	z = cC
	goto b
K:
	if u != 0 {
		goto L
	}
	aI = 97
M:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(aI)
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = c + 144
	aJ = 0
	bS = base.AtomicLoad32_8u(m, int32(25946740), aJ)
	if bS&1 != 0 {
		goto e
	}
	bT = 25946740
	T = 0
	bU = m.G0
	k = bU - 32
	m.G0 = k
	bV = base.AtomicLoad32_8u(m, bT, T)
	if bV == T {
		goto N
	}
	aL = T
O:
	m.G0 = k + 32
	if aL == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	b1 = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = b1
	b2 = 25946740
	aM = 0
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	b4 = 1
	base.AtomicStore32_8(m, b2, aM, b4)
	m.StepsLeft = a - 1
	b5 = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b5 == aM {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, f+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if t == 260 {
		goto K
	}
	if u != 0 {
		goto R
	}
	as = 103
S:
	F = as
	goto h
u:
	if t != 4 {
		goto Q
	}
	if u != 0 {
		goto T
	}
	aq = 102
U:
	F = aq
	goto h
T:
	aq = 70
	goto U
v:
	ar = 69
	goto w
R:
	as = 71
	goto S
a:
	bo = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = bo
	*(*float64)(unsafe.Add(b, uint32(c)+56)) = l4
	bp = *(*int32)(unsafe.Add(b, _consts[6]))
	bq = m.G0
	v = bq - 16
	m.G0 = v
	*(*int32)(unsafe.Add(b, uint32(v)+12)) = c + 48
	m.StepsLeft = a - 1
	ax = Fn953(m, bp)
	b = m.M
	a = m.StepsLeft
	br = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	ay = Fn996(m, c+144, 30, c+184, br)
	b = m.M
	a = m.StepsLeft
	if ax != 0 {
		goto V
	}
W:
	m.G0 = v + 16
	if ay <= 29 {
		p = ay
		z = at
		goto b
	}
	bt = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if bt&1 != 0 {
		goto f
	}
	bu = 25946740
	K = 0
	bv = m.G0
	j = bv - 32
	m.G0 = j
	bw = base.AtomicLoad32_8u(m, bu, K)
	if bw == K {
		goto X
	}
	aA = K
Y:
	m.G0 = j + 32
	if aA == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	bC = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = bC
	bD = 25946740
	aB = 0
	bE = m.G0
	e = bE - 48
	m.G0 = e
	bF = 1
	base.AtomicStore32_8(m, bD, aB, bF)
	m.StepsLeft = a - 1
	bG = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bG == aB {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, e+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(b, uint32(i))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, i)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, i+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = a - 1
	ba = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if ba != 0 {
		goto ab
	}
	H = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if H&2 != 0 {
		goto ac
	}
	J = H
ad:
	if J != 1 {
		goto ae
	}
af:
	m.StepsLeft = a - 1
	be = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if be != 0 {
		goto aa
	}
	av = base.B2i32(J != 1)
	goto y
ac:
	au = H
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = au | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bb)
	m.StepsLeft = a - 1
	bc = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if I&2 != 0 {
		au = I
		goto ag
	}
	J = I
	goto ad
ae:
	bd = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bd)
	goto af
ah:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	bl = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bl)
	m.StepsLeft = a - 1
	bm = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	if bk&4 != 0 {
		goto aj
	}
ak:
	m.G0 = d + 48
	goto a
aj:
	m.StepsLeft = a - 1
	bn = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	goto ak
V:
	m.StepsLeft = a - 1
	bs = Fn953(m, ax)
	b = m.M
	a = m.StepsLeft
	goto W
f:
	bL = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = bL
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = l4
	bM = *(*int32)(unsafe.Add(b, _consts[6]))
	aC = c + 184
	P = 0
	bN = m.G0
	aD = 16
	w = bN - aD
	m.G0 = w
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = c + 32
	m.StepsLeft = a - 1
	aE = Fn953(m, bM)
	b = m.M
	a = m.StepsLeft
	Q = *(*int32)(unsafe.Add(b, uint32(w)+12))
	bO = m.G0
	n = bO - aD
	m.G0 = n
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = Q
	aF = -1
	m.StepsLeft = a - 1
	aG = Fn996(m, P, P, aC, Q)
	b = m.M
	a = m.StepsLeft
	if aG < P {
		S = aF
		goto k
	}
	aH = aG + 1
	m.StepsLeft = a - 1
	R = Fn1061(m, aH)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c+140))) = R
	if R == 0 {
		S = aF
		goto k
	}
	bP = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	bQ = Fn996(m, R, aH, aC, bP)
	b = m.M
	a = m.StepsLeft
	S = bQ
k:
	m.G0 = n + 16
	if aE != 0 {
		goto al
	}
am:
	m.G0 = w + 16
	af = S
	goto j
an:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, j)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, j+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = a - 1
	bx = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bx != 0 {
		goto ao
	}
	L = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if L&2 != 0 {
		goto ap
	}
	O = L
aq:
	if O != 1 {
		goto ar
	}
as:
	m.StepsLeft = a - 1
	bB = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bB != 0 {
		goto an
	}
	aA = base.B2i32(O != 1)
	goto Y
ap:
	az = L
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = az | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(by)
	m.StepsLeft = a - 1
	bz = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if N&2 != 0 {
		az = N
		goto at
	}
	O = N
	goto aq
ar:
	bA = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bA)
	goto as
au:
	*(*int32)(unsafe.Add(b, uint32(e))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, e)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, e+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bH = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	bI = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bI)
	m.StepsLeft = a - 1
	bJ = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bJ != 0 {
		goto av
	}
	if bH&4 != 0 {
		goto aw
	}
ax:
	m.G0 = e + 48
	goto f
aw:
	m.StepsLeft = a - 1
	bK = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if bK != 0 {
		goto au
	}
	goto ax
al:
	m.StepsLeft = a - 1
	bR = Fn953(m, aE)
	b = m.M
	a = m.StepsLeft
	goto am
L:
	aI = 65
	goto M
e:
	*(*float64)(unsafe.Add(b, uint32(c)+16)) = l4
	ca = *(*int32)(unsafe.Add(b, _consts[6]))
	aN = 16
	cb = m.G0
	x = cb - aN
	m.G0 = x
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = c + aN
	m.StepsLeft = a - 1
	aO = Fn953(m, ca)
	b = m.M
	a = m.StepsLeft
	cc = *(*int32)(unsafe.Add(b, uint32(x)+12))
	m.StepsLeft = a - 1
	aP = Fn996(m, c+144, 30, c+184, cc)
	b = m.M
	a = m.StepsLeft
	if aO != 0 {
		goto ay
	}
az:
	m.G0 = x + 16
	if aP <= 29 {
		p = aP
		z = aJ
		goto b
	}
	ce = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ce&1 != 0 {
		goto g
	}
	cf = 25946740
	X = 0
	cg = m.G0
	l = cg - 32
	m.G0 = l
	ch = base.AtomicLoad32_8u(m, cf, X)
	if ch == X {
		goto aA
	}
	aR = X
aB:
	m.G0 = l + 32
	if aR == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	cn = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = cn
	co = 25946740
	aS = 0
	cp = m.G0
	g = cp - 48
	m.G0 = g
	cq = 1
	base.AtomicStore32_8(m, co, aS, cq)
	m.StepsLeft = a - 1
	cr = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cr == aS {
		goto aC
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, g+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(b, uint32(k))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, k)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, k+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = a - 1
	bW = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bW != 0 {
		goto aE
	}
	U = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if U&2 != 0 {
		goto aF
	}
	W = U
aG:
	if W != 1 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	b0 = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b0 != 0 {
		goto aD
	}
	aL = base.B2i32(W != 1)
	goto O
aF:
	aK = U
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = aK | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bX)
	m.StepsLeft = a - 1
	bY = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if V&2 != 0 {
		aK = V
		goto aJ
	}
	W = V
	goto aG
aH:
	bZ = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bZ)
	goto aI
aK:
	*(*int32)(unsafe.Add(b, uint32(f))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, f)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, f+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	b7 = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(b7)
	m.StepsLeft = a - 1
	b8 = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b8 != 0 {
		goto aL
	}
	if b6&4 != 0 {
		goto aM
	}
aN:
	m.G0 = f + 48
	goto e
aM:
	m.StepsLeft = a - 1
	b9 = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		goto aK
	}
	goto aN
ay:
	m.StepsLeft = a - 1
	cd = Fn953(m, aO)
	b = m.M
	a = m.StepsLeft
	goto az
g:
	*(*float64)(unsafe.Add(b, uint32(c))) = l4
	cw = *(*int32)(unsafe.Add(b, _consts[6]))
	aT = c + 184
	ab = 0
	cx = m.G0
	aU = 16
	y = cx - aU
	m.G0 = y
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = c
	m.StepsLeft = a - 1
	aV = Fn953(m, cw)
	b = m.M
	a = m.StepsLeft
	ac = *(*int32)(unsafe.Add(b, uint32(y)+12))
	cy = m.G0
	o = cy - aU
	m.G0 = o
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = ac
	aW = -1
	m.StepsLeft = a - 1
	aX = Fn996(m, ab, ab, aT, ac)
	b = m.M
	a = m.StepsLeft
	if aX < ab {
		ae = aW
		goto l
	}
	aY = aX + 1
	m.StepsLeft = a - 1
	ad = Fn1061(m, aY)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c+140))) = ad
	if ad == 0 {
		ae = aW
		goto l
	}
	cz = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	cA = Fn996(m, ad, aY, aT, cz)
	b = m.M
	a = m.StepsLeft
	ae = cA
l:
	m.G0 = o + 16
	if aV != 0 {
		goto aO
	}
aP:
	m.G0 = y + 16
	af = ae
	goto j
aQ:
	*(*int32)(unsafe.Add(b, uint32(l))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, l)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, l+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = a - 1
	ci = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if ci != 0 {
		goto aR
	}
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if Y&2 != 0 {
		goto aS
	}
	aa = Y
aT:
	if aa != 1 {
		goto aU
	}
aV:
	m.StepsLeft = a - 1
	cm = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cm != 0 {
		goto aQ
	}
	aR = base.B2i32(aa != 1)
	goto aB
aS:
	aQ = Y
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = aQ | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(cj)
	m.StepsLeft = a - 1
	ck = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if Z&2 != 0 {
		aQ = Z
		goto aW
	}
	aa = Z
	goto aT
aU:
	cl = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(cl)
	goto aV
aX:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, g)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, g+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cs = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	ct = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(ct)
	m.StepsLeft = a - 1
	cu = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cu != 0 {
		goto aY
	}
	if cs&4 != 0 {
		goto aZ
	}
a0:
	m.G0 = g + 48
	goto g
aZ:
	m.StepsLeft = a - 1
	cv = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if cv != 0 {
		goto aX
	}
	goto a0
aO:
	m.StepsLeft = a - 1
	cB = Fn953(m, aV)
	b = m.M
	a = m.StepsLeft
	goto aP
c:
	A = h
	goto d
C:
	if a0 != 16 {
		goto c
	}
	A = aZ
	goto d
D:
	A = h + 1
	goto d
E:
	ah = 0
	ai = c + 80
	goto F
G:
	m.StepsLeft = a - 1
	Fn1062(m, ah)
	b = m.M
	a = m.StepsLeft
	goto H
I:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto J
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, w, af, ag, ah, x, ai, y, d, z, aj, ak, al, A, am int32
	var B, h, an, ao, ap, C, D, aq, ar, as, E, at, au, av, F, f int32
	var aw, ax, ay, az, aA, G, H, aB, aC, aD, aE, I, e, J, i, j int32
	var aF, aG, K, L, N, aH, aI, aJ, aK, O, k, o, g, P, Q, R int32
	var p, aL, S, aM, T, aN, U, V, aO, W, X, q, r, aP, aQ, aR int32
	var aS, s, t, Y, u, v, Z, l, n, aT, aU, aa, ab, ac, aV, ad int32
	var aW, aX int32
	_, _ = as, aL
	ae = m.G0
	c = ae - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	af = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[8]))))
	if ag != -1 {
		goto f
	}
g:
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	x = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32((ai-y)>>2) <= uint32(x) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(y+x<<2)))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	aj = 25946992
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if ak != -1 {
		goto h
	}
i:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	A = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32((am-B)>>2) <= uint32(A) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(B+A<<2)))
	if h == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, c+12, h)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if C < 0 {
		goto j
	}
	D = C
k:
	if D == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch E - 43 {
	case 0, 2:
		goto m
	default:
		f = l0
	}
n:
	if l2-f < 2 {
		e = f
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aw != 48 {
		e = f
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ax|32 != 120 {
		e = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, 48)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	H = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = G + H
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	*(*int32)(unsafe.Add(a, uint32(l5))) = I + H
	e = f + 2
b:
	if l2 == e {
		goto d
	}
	J = l2 - 1
	if uint32(J) <= uint32(e) {
		goto d
	}
	i = e
	j = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aF)
	K = 1
	L = i + K
	N = j - K
	if uint32(L) < uint32(N) {
		i = L
		j = N
		goto o
	}
d:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if uint32(l2) <= uint32(e) {
		goto p
	}
	O = 0
	k = O
	o = e
	g = O
	P = l2 - e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = c + 12
	p = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	aL = base.B2i32(p < 0)
	if p < 0 {
		goto r
	}
	S = R
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S+g))))
	if aM == 0 {
		q = k
		r = g
		goto e
	}
	if p < 0 {
		goto t
	}
	T = R
u:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(T+g))))
	if k != aN {
		q = k
		r = g
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l5))) = U + 4
	V = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if W < V {
		goto v
	}
	X = W
w:
	q = V
	r = g + base.B2i32(uint32(g) < uint32(X-1))
e:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	*(*int32)(unsafe.Add(a, uint32(l5))) = s + 4
	t = 1
	Y = P - t
	if Y != 0 {
		k = q + t
		o = o + t
		g = r
		P = Y
		goto q
	}
	u = s + 4
x:
	v = l3 + (e-l0)<<2
	if u == v {
		goto c
	}
	Z = u - 4
	if uint32(Z) <= uint32(v) {
		goto c
	}
	l = Z
	n = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	aa = 4
	ab = n + aa
	ac = l - aa
	if uint32(ab) < uint32(ac) {
		l = ac
		n = ab
		goto y
	}
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l1 == l2 {
		goto z
	}
	ad = l3 + (l1-l0)<<2
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	aW = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if aW < 0 {
		goto B
	}
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto g
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946992, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	D = ap
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + (l2-l0)<<2
	goto c
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+44))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, base.I32_extend8_s(E))
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	*(*int32)(unsafe.Add(a, uint32(l5))) = F + 4
	f = l0 + 1
	goto n
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	u = aK
	goto x
r:
	S = Q
	goto s
t:
	T = Q
	goto u
v:
	X = aO
	goto w
z:
	ad = aV
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a2, c, q, a3, r, a4, s, ak, t, a5, B, al, C, am, D, an int32
	var ao, ap, E, u, aq, ar, as, F, at, a6, a7, G, a8, i, a9, ba int32
	var H, au, bb, bc, I, J, bd, be, av, bf, bg, aw, bh, d, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, v, ax, br, ay, bs, bt, bu, K, bv int32
	var j, bw, bx, L, az, by, bz, N, O, bA, bB, aA, bC, bD, aB, bE int32
	var e, bF, bG, bH, bI, bJ, bK, bL, bM, aC, P, bN, aD, w, aE, Q int32
	var bO, n, aF, aG, aH, R, bP, bQ, S, bR, aI, aJ, bS, bT, T, bU int32
	var k, bV, bW, U, aK, bX, bY, V, W, bZ, b0, aL, b1, b2, aM, b3 int32
	var f, b4, b5, b6, b7, b8, b9, ca, aN, cb, x, aO, cc, aP, cd, ce int32
	var cf, X, cg, l, ch, ci, Y, aQ, cj, ck, Z, aa, cl, cm, aR, cn int32
	var co, aS, cp, g, cq, cr, cs, ct, cu, cv, cw, aT, ab, cx, aU, y int32
	var aV, ac, cy, o, aW, aX, aY, ad, cz, cA, ae, cB, af, cC, p, z int32
	var h, aZ, cD, a0, a1, cE, A, ag, ah, ai, aj, cF, cG, cH, cI int32
	_, _, _, _, _, _, _, _, _ = bc, bs, bz, bR, bY, cd, ck, cB, cF
	a2 = m.G0
	c = a2 - 368
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+360)) = 37
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if q&2048 != 0 {
		goto m
	}
	r = c + 360 | 1
n:
	if q&1024 != 0 {
		goto o
	}
	s = r
p:
	ak = 260
	t = q & ak
	if t != ak {
		goto q
	}
	B = s
r:
	al = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	if al != 0 {
		goto s
	}
	E = B
t:
	u = q & 16384
	if t != 256 {
		goto u
	}
	if u != 0 {
		goto v
	}
	ar = 101
w:
	F = ar
h:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	*(*int32)(unsafe.Add(b, uint32(c)+316)) = c + 320
	at = 0
	a6 = base.AtomicLoad32_8u(m, int32(25946740), at)
	if a6&1 != 0 {
		goto a
	}
	a7 = 25946740
	G = 0
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	a9 = base.AtomicLoad32_8u(m, a7, G)
	if a9 == G {
		goto x
	}
	av = G
y:
	m.G0 = i + 32
	if av == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = bf
	bg = 25946740
	aw = 0
	bh = m.G0
	d = bh - 48
	m.G0 = d
	bi = 1
	base.AtomicStore32_8(m, bg, aw, bi)
	m.StepsLeft = a - 1
	bj = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bj == aw {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = a
	return cI
m:
	a3 = 43
	*(*uint8)(unsafe.Add(b, uint32(c)+361)) = uint8(a3)
	r = c + 360 | 2
	goto n
o:
	a4 = 35
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(a4)
	s = r + 1
	goto p
q:
	a5 = 10798
	*(*uint16)(unsafe.Add(b, uint32(s))) = uint16(a5)
	B = s + 2
	goto r
s:
	C = B
	am = al
	D = 8637603
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(am)
	an = 1
	ao = C + an
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ap != 0 {
		C = ao
		am = ap
		D = D + an
		goto B
	}
	E = ao
	goto t
i:
	m.StepsLeft = a - 1
	Fn624(m, 8518526, 0)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+316))
	aZ = h + p
	cD = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a0 = cD&176 - 16
	if a0 != 0 {
		goto C
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch a1 - 43 {
	case 0, 2:
		goto D
	default:
	}
	if base.B2i32(a1 != 48)|base.B2i32(p < 2) != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if cE|32 != 120 {
		goto c
	}
	A = h + 2
d:
	if c+320 == h {
		goto E
	}
	m.StepsLeft = a - 1
	ag = Fn1061(m, p<<3)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto i
	}
	ah = ag
	ai = ag
F:
	aj = c + 68
	m.StepsLeft = a - 1
	cF = Fn805(m, aj, l2+28)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn755(m, h, A, aZ, ai, c+76, c+72, aj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn806(m, aj)
	b = m.M
	a = m.StepsLeft
	cG = *(*int32)(unsafe.Add(b, uint32(c)+76))
	cH = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	cI = Fn749(m, l1, ai, cG, cH, l2, l3)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto G
	}
H:
	if z != 0 {
		goto I
	}
J:
	m.G0 = c + 368
	goto A
j:
	if af == -1 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(b, uint32(c)+316))
	p = af
	z = cC
	goto b
K:
	if u != 0 {
		goto L
	}
	aI = 97
M:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(aI)
	*(*int32)(unsafe.Add(b, uint32(c)+316)) = c + 320
	aJ = 0
	bS = base.AtomicLoad32_8u(m, int32(25946740), aJ)
	if bS&1 != 0 {
		goto e
	}
	bT = 25946740
	T = 0
	bU = m.G0
	k = bU - 32
	m.G0 = k
	bV = base.AtomicLoad32_8u(m, bT, T)
	if bV == T {
		goto N
	}
	aL = T
O:
	m.G0 = k + 32
	if aL == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	b1 = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = b1
	b2 = 25946740
	aM = 0
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	b4 = 1
	base.AtomicStore32_8(m, b2, aM, b4)
	m.StepsLeft = a - 1
	b5 = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b5 == aM {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, f+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if t == 260 {
		goto K
	}
	if u != 0 {
		goto R
	}
	as = 103
S:
	F = as
	goto h
u:
	if t != 4 {
		goto Q
	}
	if u != 0 {
		goto T
	}
	aq = 102
U:
	F = aq
	goto h
T:
	aq = 70
	goto U
v:
	ar = 69
	goto w
R:
	as = 71
	goto S
a:
	bo = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = bo
	*(*float64)(unsafe.Add(b, uint32(c)+56)) = l4
	bp = *(*int32)(unsafe.Add(b, _consts[6]))
	bq = m.G0
	v = bq - 16
	m.G0 = v
	*(*int32)(unsafe.Add(b, uint32(v)+12)) = c + 48
	m.StepsLeft = a - 1
	ax = Fn953(m, bp)
	b = m.M
	a = m.StepsLeft
	br = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	ay = Fn996(m, c+320, 30, c+360, br)
	b = m.M
	a = m.StepsLeft
	if ax != 0 {
		goto V
	}
W:
	m.G0 = v + 16
	if ay <= 29 {
		p = ay
		z = at
		goto b
	}
	bt = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if bt&1 != 0 {
		goto f
	}
	bu = 25946740
	K = 0
	bv = m.G0
	j = bv - 32
	m.G0 = j
	bw = base.AtomicLoad32_8u(m, bu, K)
	if bw == K {
		goto X
	}
	aA = K
Y:
	m.G0 = j + 32
	if aA == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	bC = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = bC
	bD = 25946740
	aB = 0
	bE = m.G0
	e = bE - 48
	m.G0 = e
	bF = 1
	base.AtomicStore32_8(m, bD, aB, bF)
	m.StepsLeft = a - 1
	bG = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bG == aB {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, e+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(b, uint32(i))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, i)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, i+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = a - 1
	ba = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if ba != 0 {
		goto ab
	}
	H = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if H&2 != 0 {
		goto ac
	}
	J = H
ad:
	if J != 1 {
		goto ae
	}
af:
	m.StepsLeft = a - 1
	be = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if be != 0 {
		goto aa
	}
	av = base.B2i32(J != 1)
	goto y
ac:
	au = H
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = au | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bb)
	m.StepsLeft = a - 1
	bc = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if I&2 != 0 {
		au = I
		goto ag
	}
	J = I
	goto ad
ae:
	bd = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bd)
	goto af
ah:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	bl = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bl)
	m.StepsLeft = a - 1
	bm = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	if bk&4 != 0 {
		goto aj
	}
ak:
	m.G0 = d + 48
	goto a
aj:
	m.StepsLeft = a - 1
	bn = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	goto ak
V:
	m.StepsLeft = a - 1
	bs = Fn953(m, ax)
	b = m.M
	a = m.StepsLeft
	goto W
f:
	bL = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = bL
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = l4
	bM = *(*int32)(unsafe.Add(b, _consts[6]))
	aC = c + 360
	P = 0
	bN = m.G0
	aD = 16
	w = bN - aD
	m.G0 = w
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = c + 32
	m.StepsLeft = a - 1
	aE = Fn953(m, bM)
	b = m.M
	a = m.StepsLeft
	Q = *(*int32)(unsafe.Add(b, uint32(w)+12))
	bO = m.G0
	n = bO - aD
	m.G0 = n
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = Q
	aF = -1
	m.StepsLeft = a - 1
	aG = Fn996(m, P, P, aC, Q)
	b = m.M
	a = m.StepsLeft
	if aG < P {
		S = aF
		goto k
	}
	aH = aG + 1
	m.StepsLeft = a - 1
	R = Fn1061(m, aH)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c+316))) = R
	if R == 0 {
		S = aF
		goto k
	}
	bP = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	bQ = Fn996(m, R, aH, aC, bP)
	b = m.M
	a = m.StepsLeft
	S = bQ
k:
	m.G0 = n + 16
	if aE != 0 {
		goto al
	}
am:
	m.G0 = w + 16
	af = S
	goto j
an:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, j)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, j+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = a - 1
	bx = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bx != 0 {
		goto ao
	}
	L = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if L&2 != 0 {
		goto ap
	}
	O = L
aq:
	if O != 1 {
		goto ar
	}
as:
	m.StepsLeft = a - 1
	bB = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bB != 0 {
		goto an
	}
	aA = base.B2i32(O != 1)
	goto Y
ap:
	az = L
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = az | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(by)
	m.StepsLeft = a - 1
	bz = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if N&2 != 0 {
		az = N
		goto at
	}
	O = N
	goto aq
ar:
	bA = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bA)
	goto as
au:
	*(*int32)(unsafe.Add(b, uint32(e))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, e)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, e+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bH = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	bI = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bI)
	m.StepsLeft = a - 1
	bJ = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bJ != 0 {
		goto av
	}
	if bH&4 != 0 {
		goto aw
	}
ax:
	m.G0 = e + 48
	goto f
aw:
	m.StepsLeft = a - 1
	bK = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if bK != 0 {
		goto au
	}
	goto ax
al:
	m.StepsLeft = a - 1
	bR = Fn953(m, aE)
	b = m.M
	a = m.StepsLeft
	goto am
L:
	aI = 65
	goto M
e:
	*(*float64)(unsafe.Add(b, uint32(c)+16)) = l4
	ca = *(*int32)(unsafe.Add(b, _consts[6]))
	aN = 16
	cb = m.G0
	x = cb - aN
	m.G0 = x
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = c + aN
	m.StepsLeft = a - 1
	aO = Fn953(m, ca)
	b = m.M
	a = m.StepsLeft
	cc = *(*int32)(unsafe.Add(b, uint32(x)+12))
	m.StepsLeft = a - 1
	aP = Fn996(m, c+320, 30, c+360, cc)
	b = m.M
	a = m.StepsLeft
	if aO != 0 {
		goto ay
	}
az:
	m.G0 = x + 16
	if aP <= 29 {
		p = aP
		z = aJ
		goto b
	}
	ce = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ce&1 != 0 {
		goto g
	}
	cf = 25946740
	X = 0
	cg = m.G0
	l = cg - 32
	m.G0 = l
	ch = base.AtomicLoad32_8u(m, cf, X)
	if ch == X {
		goto aA
	}
	aR = X
aB:
	m.G0 = l + 32
	if aR == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	cn = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[6])) = cn
	co = 25946740
	aS = 0
	cp = m.G0
	g = cp - 48
	m.G0 = g
	cq = 1
	base.AtomicStore32_8(m, co, aS, cq)
	m.StepsLeft = a - 1
	cr = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cr == aS {
		goto aC
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, g+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(b, uint32(k))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, k)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, k+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = a - 1
	bW = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if bW != 0 {
		goto aE
	}
	U = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if U&2 != 0 {
		goto aF
	}
	W = U
aG:
	if W != 1 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	b0 = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b0 != 0 {
		goto aD
	}
	aL = base.B2i32(W != 1)
	goto O
aF:
	aK = U
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = aK | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bX)
	m.StepsLeft = a - 1
	bY = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if V&2 != 0 {
		aK = V
		goto aJ
	}
	W = V
	goto aG
aH:
	bZ = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(bZ)
	goto aI
aK:
	*(*int32)(unsafe.Add(b, uint32(f))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, f)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, f+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	b7 = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(b7)
	m.StepsLeft = a - 1
	b8 = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if b8 != 0 {
		goto aL
	}
	if b6&4 != 0 {
		goto aM
	}
aN:
	m.G0 = f + 48
	goto e
aM:
	m.StepsLeft = a - 1
	b9 = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		goto aK
	}
	goto aN
ay:
	m.StepsLeft = a - 1
	cd = Fn953(m, aO)
	b = m.M
	a = m.StepsLeft
	goto az
g:
	*(*float64)(unsafe.Add(b, uint32(c))) = l4
	cw = *(*int32)(unsafe.Add(b, _consts[6]))
	aT = c + 360
	ab = 0
	cx = m.G0
	aU = 16
	y = cx - aU
	m.G0 = y
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = c
	m.StepsLeft = a - 1
	aV = Fn953(m, cw)
	b = m.M
	a = m.StepsLeft
	ac = *(*int32)(unsafe.Add(b, uint32(y)+12))
	cy = m.G0
	o = cy - aU
	m.G0 = o
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = ac
	aW = -1
	m.StepsLeft = a - 1
	aX = Fn996(m, ab, ab, aT, ac)
	b = m.M
	a = m.StepsLeft
	if aX < ab {
		ae = aW
		goto l
	}
	aY = aX + 1
	m.StepsLeft = a - 1
	ad = Fn1061(m, aY)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c+316))) = ad
	if ad == 0 {
		ae = aW
		goto l
	}
	cz = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	cA = Fn996(m, ad, aY, aT, cz)
	b = m.M
	a = m.StepsLeft
	ae = cA
l:
	m.G0 = o + 16
	if aV != 0 {
		goto aO
	}
aP:
	m.G0 = y + 16
	af = ae
	goto j
aQ:
	*(*int32)(unsafe.Add(b, uint32(l))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, l)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, l+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = a - 1
	ci = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if ci != 0 {
		goto aR
	}
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if Y&2 != 0 {
		goto aS
	}
	aa = Y
aT:
	if aa != 1 {
		goto aU
	}
aV:
	m.StepsLeft = a - 1
	cm = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cm != 0 {
		goto aQ
	}
	aR = base.B2i32(aa != 1)
	goto aB
aS:
	aQ = Y
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = aQ | 4
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(cj)
	m.StepsLeft = a - 1
	ck = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if Z&2 != 0 {
		aQ = Z
		goto aW
	}
	aa = Z
	goto aT
aU:
	cl = 2
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(cl)
	goto aV
aX:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, g)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, g+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cs = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	ct = 1
	*(*uint8)(unsafe.Add(b, _consts[7])) = uint8(ct)
	m.StepsLeft = a - 1
	cu = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if cu != 0 {
		goto aY
	}
	if cs&4 != 0 {
		goto aZ
	}
a0:
	m.G0 = g + 48
	goto g
aZ:
	m.StepsLeft = a - 1
	cv = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if cv != 0 {
		goto aX
	}
	goto a0
aO:
	m.StepsLeft = a - 1
	cB = Fn953(m, aV)
	b = m.M
	a = m.StepsLeft
	goto aP
c:
	A = h
	goto d
C:
	if a0 != 16 {
		goto c
	}
	A = aZ
	goto d
D:
	A = h + 1
	goto d
E:
	ah = 0
	ai = c + 80
	goto F
G:
	m.StepsLeft = a - 1
	Fn1062(m, ah)
	b = m.M
	a = m.StepsLeft
	goto H
I:
	m.StepsLeft = a - 1
	Fn1062(m, z)
	b = m.M
	a = m.StepsLeft
	goto J
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, n, J, aH, aI, aJ, d, K, o, L, N, p, q, r, e, O int32
	var s, t, aK, aL, P, Q, u, R, S, v, w, x, f, T, y, z int32
	var aM, aN, aO, U, V, c, g, A, aP, B, W, X, aQ, aR, Y, Z int32
	var aa, aS, aT, aU, aV, aW, aX, ab, aY, ac, aZ, h, i, ad, ae, af int32
	var ag, a0, ah, a1, a2, a3, C, ai, aj, ak, a4, a5, al, am, an, a6 int32
	var a7, D, E, ao, a8, j, a9, F, ap, aq, ba, bb, ar, as, at, bc int32
	var bd, au, k, be, bf, G, av, aw, bg, bh, ax, ay, az, bi, bj, aA int32
	var l, bk, bl, bm, H, aB, aC, bn, bo, aD, aE, aF, bp, bq, aG int32
	I = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == I {
		goto i
	}
	if l0 == n {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(o == 0)|base.B2i32(o != L) != 0 {
		s = o
		t = L
		goto e
	}
	N = 1
	p = d + N
	q = K + N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if e == 0 {
		s = e
		t = r
		goto e
	}
	O = 1
	if e == r {
		p = p + O
		q = q + O
		goto j
	}
	s = e
	t = r
e:
	if s-t != 0 {
		goto k
	}
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aL != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = C >> 8
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&1 != 0 {
		goto l
	}
	al = ai
m:
	am = 2
	if C&am != 0 {
		goto n
	}
	an = am
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32))(m, ak, l1, al+l2, an, l4)
	a = m.M
	b = m.StepsLeft
	if uint32(aj) < 2 {
		goto a
	}
	D = l0 + aj<<3 + 16
	E = l0 + 24
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao&2 == 0 {
		goto p
	}
q:
	j = E
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if a9 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ap = F >> 8
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if F&1 != 0 {
		goto s
	}
	ar = ap
t:
	as = 2
	if F&as != 0 {
		goto u
	}
	at = as
v:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32))(m, aq, l1, ar+l2, at, l4)
	a = m.M
	b = m.StepsLeft
	au = j + 8
	if uint32(au) < uint32(D) {
		j = au
		goto r
	}
	goto a
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM != l2 {
		goto w
	}
x:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	m.StepsLeft = b
	return
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(u == 0)|base.B2i32(u != R) != 0 {
		y = u
		z = R
		goto g
	}
	S = 1
	v = d + S
	w = Q + S
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if f == 0 {
		y = f
		z = x
		goto g
	}
	T = 1
	if f == x {
		v = v + T
		w = w + T
		goto y
	}
	y = f
	z = x
g:
	if y-z != 0 {
		goto f
	}
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if J == aH {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if J == aJ {
		goto c
	}
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aO == 4 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U == 0 {
		goto A
	}
	V = l0 + 16
	c = 0
	g = V
	A = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(aP)
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	W = B >> 8
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&1 != 0 {
		goto C
	}
	Y = W
D:
	Z = 2
	if B&Z != 0 {
		goto E
	}
	aa = Z
F:
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, X, l1, l2, Y+l2, aa, l4)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if aU == 0 {
		goto G
	}
	ae = c
	af = A
H:
	if af != 0 {
		goto I
	}
	ag = 4
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ag
	if ae == 0 {
		goto b
	}
	goto a
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != aN {
		goto z
	}
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = a0 + ah
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a1 != ah {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if a2 != 2 {
		goto a
	}
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(a3)
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 3
	if c != 0 {
		goto a
	}
	goto b
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+W)))
	Y = aR
	goto D
E:
	aa = 1
	goto F
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aV != 1 {
		h = c
		i = A
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if aW == 1 {
		goto L
	}
	ac = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ&ac == 0 {
		goto K
	}
	h = c
	i = ac
h:
	ad = g + 8
	if uint32(ad) < uint32(V+U<<3) {
		c = h
		g = ad
		A = i
		goto B
	}
	ae = h
	af = i
	goto H
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aX != 1 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 3
	m.StepsLeft = b
	return
M:
	ab = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aY&2 != 0 {
		h = ab
		i = ab
		goto h
	}
	goto N
I:
	ag = 3
	goto J
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+ai)))
	al = a5
	goto m
n:
	an = l3
	goto o
O:
	if ao&1 == 0 {
		goto P
	}
	l = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bl == 1 {
		goto R
	}
S:
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = H >> 8
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if H&1 != 0 {
		goto T
	}
	aD = aB
U:
	aE = 2
	if H&aE != 0 {
		goto V
	}
	aF = aE
W:
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32, int32, int32, int32, int32))(m, aC, l1, aD+l2, aF, l4)
	a = m.M
	b = m.StepsLeft
	aG = l + 8
	if uint32(aG) < uint32(D) {
		l = aG
		goto Q
	}
	goto a
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a8 != 1 {
		goto O
	}
	goto q
s:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+ap)))
	ar = bb
	goto t
u:
	at = l3
	goto v
P:
	k = E
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bf == 1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+4)))
	av = G >> 8
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if G&1 != 0 {
		goto Y
	}
	ax = av
Z:
	ay = 2
	if G&ay != 0 {
		goto aa
	}
	az = ay
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32, int32, int32))(m, aw, l1, ax+l2, az, l4)
	a = m.M
	b = m.StepsLeft
	aA = k + 8
	if uint32(aA) < uint32(D) {
		k = aA
		goto X
	}
	goto a
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+av)))
	ax = bh
	goto Z
aa:
	az = l3
	goto ab
R:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bm == 1 {
		goto a
	}
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aB)))
	aD = bo
	goto U
V:
	aF = l3
	goto W
}
func Fn917(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	m.StepsLeft = a - 1
	Fn924(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	b = m.M
	a = m.StepsLeft
	c = d & 65535
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	e = m.G1
	*(*int32)(unsafe.Add(b, uint32(e+40))) = c
	m.StepsLeft = a
	return -1
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, q, r, ai, aj, K, e, i, L, N, s, t, ak, u, O int32
	var v, P, Q, R, al, j, am, k, an, ao, ap, aq, w, ar, as, f int32
	var d, x, h, y, S, T, U, z, A, at, V, B, C, W, X, Y int32
	var D, au, av, Z, aw, l, ax, n, ay, az, aA, aB, E, aC, aD, F int32
	var aa, G, H, aE, aF, ab, o, I, J, ac, ad, c int32
	var ae, af, ag, ah int64
	if l3 == 1 {
		goto k
	}
	f = 2
	d = l2 + l3
	if uint32(d) < uint32(l3) {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(y) < uint32(d) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(d) <= uint32(D) {
		goto e
	}
	if uint32(D) < uint32(l2) {
		goto m
	}
	Z = x
n:
	o = d
	I = Z + D<<3
f:
	J = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = -506806140927
	ac = J + 8
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac != ad+o<<3 {
		J = ac
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad-12))) = o
e:
	c = 1
a:
	m.StepsLeft = b
	return c
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = aa - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(F) <= uint32(H) {
		goto e
	}
	if uint32(H) < uint32(l2) {
		goto r
	}
	ab = aa
s:
	o = F
	I = ab + H<<3
	goto f
t:
	F = l2 + 1
	goto g
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = p - 16
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(l2) < uint32(q) {
		goto u
	}
	e = 2
	i = l2 + 1
	if i == 0 {
		c = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&4 != 0 {
		c = e
		goto a
	}
	if uint32(i) < 1001 {
		goto h
	}
	if 268435453 < uint32(i) {
		c = e
		goto a
	}
	s = int32(uint32(i)>>3) - 1
	if uint32(q) < uint32(s) {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak&128 != 0 {
		goto v
	}
	if uint32(s) <= uint32(t) {
		goto b
	}
	c = e
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(l2) < uint32(r) {
		c = 1
		goto a
	}
	if uint32(r) < uint32(l2) {
		goto w
	}
	K = p
x:
	o = l2 + 1
	I = K + r<<3
	goto f
w:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai | 128
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = aj
	goto x
b:
	m.StepsLeft = b - 1
	as = Fn6989(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto t
	}
	m.StepsLeft = b
	return 0
h:
	if q|base.B2i32(N&16384 == 0) != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	j = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(j)+72))
	k = *(*int32)(unsafe.Add(a, uint32(am+56)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an != l0 {
		goto y
	}
	w = j + 1140
i:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ar != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	if t == 0 {
		c = e
		goto a
	}
	u = p
	O = t
	v = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(u)))
	af = ae & -4294967296
	if base.B2i32(base.I32_wrap_i64(ae) != 1)&base.B2i32(af == -506806140928) != 0 {
		goto q
	}
	if af != -506806140928 {
		goto A
	}
	Q = v
B:
	R = O - 1
	if R != 0 {
		u = u + 8
		O = R
		v = Q
		goto z
	}
	c = e
	goto a
A:
	P = v - 1
	if P == 0 {
		goto h
	}
	Q = P
	goto B
C:
	w = j + 1148
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if ao != 0 {
		goto D
	}
E:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if l0 != aq {
		goto b
	}
	w = j + 1156
	goto i
D:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if l0 == ap {
		goto C
	}
	goto E
c:
	if y|base.B2i32(T&16384 == 0) != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	l = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+72))
	n = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ay != l0 {
		goto F
	}
	E = l + 1140
j:
	aC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aC != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	aD = Fn6989(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		F = d
		goto g
	}
	m.StepsLeft = b
	return 0
G:
	if uint32(A) < uint32(z) {
		c = f
		goto a
	}
	goto c
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T&4 != 0 {
		c = f
		goto a
	}
	if uint32(d) < 1001 {
		goto c
	}
	if 268435453 < uint32(d) {
		c = f
		goto a
	}
	U = int32(uint32(d) >> 3)
	if uint32(U) <= uint32(l3) {
		goto c
	}
	z = U - l3
	if uint32(y) < uint32(z) {
		c = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if at&128 == 0 {
		goto G
	}
	if A == 0 {
		c = f
		goto a
	}
	V = A
	B = x
	C = z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int64)(unsafe.Add(a, uint32(B)))
	ah = ag & -4294967296
	if base.B2i32(base.I32_wrap_i64(ag) != 1)&base.B2i32(ah == -506806140928) != 0 {
		goto p
	}
	if ah != -506806140928 {
		goto I
	}
	X = C
J:
	Y = V - 1
	if Y != 0 {
		V = Y
		B = B + 8
		C = X
		goto H
	}
	c = f
	goto a
I:
	W = C - 1
	if W == 0 {
		goto c
	}
	X = W
	goto J
m:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au | 128
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = av
	goto n
K:
	E = l + 1148
	goto j
F:
	az = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if az != 0 {
		goto L
	}
M:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if l0 != aB {
		goto d
	}
	E = l + 1156
	goto j
L:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if l0 == aA {
		goto K
	}
	goto M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE | 128
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = aF
	goto s
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, d, Q, aH, v, R, aI, aJ, S, aK, aL, aM, aN, T, U, aO int32
	var w, x, aP, b, aQ, aR, i, aS, aT, aU, aV, aW, aX, V, aY, aZ int32
	var a0, a1, W, X, Y, a2, Z, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	var bb, bc, k, bd, be, bf, bg, bh, l, bi, bj, aa, ab, bk, n, ac int32
	var ad, bl, z, ae, bm, f, o, bn, af, A, r, ag, bo, ah, bp, B int32
	var bq, p, ai, aj, C, ak, br, bs, al, bt, bu, bv, bw, h, bx, am int32
	var D, an, by, ao, bz, ap, E, aq, bA, bB, ar, as, bC, s, F, at int32
	var bD, G, bE, e, H, bF, bG, I, bH, bI, au, bJ, bK, av, aw, bL int32
	var bM, t, bN, u, bO, bP, bQ, bR, J, bS, bT, K, bU, bV, L, ax int32
	var bW, g, bX, ay, az, q, bY, N, j, O, bZ, b0, aA, aB, b1, b2 int32
	var b3, b4, b5, b6, P, b7, b8, aC, aD, aE int32
	var aF int64
	aG = m.G0
	d = aG - 32
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	v = *(*int32)(unsafe.Add(a, uint32(aH+56)))
	R = *(*int32)(unsafe.Add(a, uint32(v)+872))
	if R != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if aJ != 0 {
		goto q
	}
	S = Q + 72
	m.StepsLeft = c - 1
	aK = Fn6632(m, l0, S, 4, 1)
	a = m.M
	c = m.StepsLeft
	if aK == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+56)))
	T = aN
s:
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO
	w = 0
	if U == w {
		l = w
		goto d
	}
	x = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	m.StepsLeft = c - 1
	i = Fn5881(m, l0, 25358736, aQ, aR, x, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if i == x {
		k = x
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&15 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	V = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + V
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 & 15
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	W = 0
	X = b + 32
	Y = 20
	m.StepsLeft = c - 1
	a2 = Fn5466(m, l0, X, b+Y, b+V, Y, b+16)
	a = m.M
	c = m.StepsLeft
	if a2 != 0 {
		goto u
	}
	y = W
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if y == 0 {
		k = W
		goto e
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = bc
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	m.G0 = b + 48
	if k == 0 {
		l = w
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+56)))
	*(*int32)(unsafe.Add(a, uint32(bh)+872)) = k
	l = k
d:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	aa = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	if l != 0 {
		goto g
	}
	aC = 0
	aD = ab
	aE = aa
w:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	m.G0 = d + 32
	m.StepsLeft = c
	return aC
x:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 == 0 {
		n = 17
		goto h
	}
	if 14 < uint32(l1) {
		n = 5
		goto h
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[13]))))
	n = bk
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	ac = n & 255
	if l2 != 0 {
		z = 1
		goto i
	}
	ad = 0
	if l3 == ad {
		z = ad
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = bl & 1
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1311)))
	if uint32(z) < uint32(bm) {
		goto y
	}
	m.StepsLeft = c - 1
	bE = Fn3396(m, l0, ac)
	a = m.M
	c = m.StepsLeft
	e = bE
f:
	H = 0
	if e == H {
		K = H
		goto j
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bF))
	I = n & 255
	if base.B2i32(28 <= uint32(I))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(I)%32))&1 == bG) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l1
	bH = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bH
	if l1 < 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+796))
	if bJ != 0 {
		goto B
	}
C:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(bK-8)))
	if uint32(av) < uint32(l1) {
		goto D
	}
E:
	K = e
j:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+796))
	if bV != 0 {
		goto F
	}
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = K
	aD = b8
	aE = b7
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 20
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	goto g
q:
	T = v
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	l = 0
	goto d
t:
	k = i
	goto e
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	a7 = Fn5880(m, l0, a3, int32(uint32(a4)>>6)&31, X, a5, a6, 0)
	a = m.M
	c = m.StepsLeft
	y = a7
	goto v
y:
	if l3 != 0 {
		goto G
	}
	f = ae + 1400
H:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	A = af + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[14]))))
	ag = A + r
	if uint32(ag) <= uint32(bn) {
		goto I
	}
	B = 0
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	ai = Fn3680(m, p)
	a = m.M
	c = m.StepsLeft
	if ai == 99 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, bu+832, ai)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bv))))
	if bw != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	D = am + 8
	an = D + r
	if uint32(an) <= uint32(bx) {
		goto K
	}
	m.StepsLeft = c - 1
	bz = Fn3680(m, h)
	a = m.M
	c = m.StepsLeft
	if bz != 99 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ap + 8
	aq = r + E
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bA) < uint32(aq) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = B | f
	bB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = bB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	if ar != 200 {
		s = E
		goto b
	}
	as = E
L:
	F = h
	at = as
M:
	bD = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = f
	G = at
l:
	e = G
	goto f
G:
	f = l3
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	if ah != 200 {
		e = A
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = f
	e = A
	goto f
b:
	G = s
	goto l
J:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	C = aj + 8
	ak = C + r
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(br) < uint32(ak) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	*(*int32)(unsafe.Add(a, uint32(aj))) = B | f
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = bs + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
	if al != 200 {
		s = C
		goto b
	}
	F = p
	at = C
	goto M
N:
	G = 0
	goto l
a:
	m.StepsLeft = c - 1
	bC = Fn3396(m, l0, n&255)
	a = m.M
	c = m.StepsLeft
	s = bC
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	*(*int32)(unsafe.Add(a, uint32(am))) = B | f
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = by + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	if ao == 200 {
		as = D
		goto L
	}
	s = D
	goto b
z:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn6676(m, bI+24248, l0)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(au)+248)) = e
	goto C
D:
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+9)))
	if bL&64 == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	u = *(*int32)(unsafe.Add(a, uint32(bN+56)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bO != e {
		goto O
	}
	J = t + 1140
m:
	bS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bS != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn6407(m, l0, e)
	a = m.M
	c = m.StepsLeft
c:
	m.StepsLeft = c - 1
	bT = Fn6989(m, e, l0, l1)
	a = m.M
	c = m.StepsLeft
	if bT == 0 {
		K = H
		goto j
	}
	goto E
P:
	J = t + 1148
	goto m
O:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if bP != 0 {
		goto Q
	}
R:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if e != bR {
		goto c
	}
	J = t + 1156
	goto m
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if e == bQ {
		goto P
	}
	goto R
F:
	L = d + 20
	ax = 0
	bW = m.G0
	g = bW - 16
	m.G0 = g
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+248))
	*(*int32)(unsafe.Add(a, uint32(ay)+248)) = ax
	if az == ax {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+1100))
	if 1 < bY {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = N + 1
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+84))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if bZ != 0 {
		P = N
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if b0 == 4 {
		P = N
		goto o
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(aA)
	aB = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + aB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, b2, j, g+aB)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+160))
	P = b6 - aA
o:
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = P
n:
	m.G0 = g + 16
	goto k
	goto k
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, d, Q, aI, v, R, aJ, aK, S, aL, aM, aN, aO, T, U, aP int32
	var w, x, aQ, b, aR, aS, i, aT, aU, aV, aW, aX, aY, V, aZ, a0 int32
	var a1, a2, W, X, Y, a3, Z, a4, a5, a6, a7, a8, y, a9, ba, bb int32
	var bc, bd, k, be, bf, bg, bh, bi, l, bj, bk, aa, ab, bl, n, ac int32
	var bm, ad, ae, bn, f, o, bo, af, z, r, ag, bp, ah, bq, A, br int32
	var p, ai, aj, B, ak, bs, bt, al, bu, bv, bw, bx, h, by, am, C int32
	var an, bz, ao, bA, ap, D, aq, bB, bC, ar, as, bD, s, E, at, bE int32
	var F, bF, e, G, bG, bH, H, bI, bJ, au, bK, av, I, bL, aw, ax int32
	var bM, bN, t, bO, u, bP, bQ, bR, bS, J, bT, bU, K, bV, bW, L int32
	var ay, bX, g, bY, az, aA, q, bZ, N, j, O, b0, b1, aB, aC, b2 int32
	var b3, b4, b5, b6, b7, P, b8, b9, aD, aE, aF int32
	var aG int64
	aH = m.G0
	d = aH - 32
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	v = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	R = *(*int32)(unsafe.Add(a, uint32(v)+872))
	if R != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if aK != 0 {
		goto p
	}
	S = Q + 72
	m.StepsLeft = c - 1
	aL = Fn6632(m, l0, S, 4, 1)
	a = m.M
	c = m.StepsLeft
	if aL == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	T = aO
r:
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	w = 0
	if U == w {
		l = w
		goto d
	}
	x = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(d+28)))
	m.StepsLeft = c - 1
	i = Fn5881(m, l0, 25358736, aR, aS, x, 512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if i == x {
		k = x
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aU&15 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	V = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + V
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 & 15
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	W = 0
	X = b + 32
	Y = 20
	m.StepsLeft = c - 1
	a3 = Fn5466(m, l0, X, b+Y, b+V, Y, b+16)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto t
	}
	y = W
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if y == 0 {
		k = W
		goto e
	}
	m.StepsLeft = c - 1
	Fn5903(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = bd
e:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	m.G0 = b + 48
	if k == 0 {
		l = w
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+56)))
	*(*int32)(unsafe.Add(a, uint32(bi)+872)) = k
	l = k
d:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	aa = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	if l != 0 {
		goto g
	}
	aD = 0
	aE = ab
	aF = aa
v:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	m.G0 = d + 32
	m.StepsLeft = c
	return aD
w:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 == 0 {
		n = 17
		goto h
	}
	if 14 < uint32(l1) {
		n = 5
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[13]))))
	n = bl
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	ac = n & 255
	if l2 != 0 {
		goto x
	}
	ad = 0
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1311)))
	if uint32(ad) < uint32(bn) {
		goto z
	}
	m.StepsLeft = c - 1
	bF = Fn3396(m, l0, ac)
	a = m.M
	c = m.StepsLeft
	e = bF
f:
	G = 0
	if e == G {
		K = G
		goto i
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bG))
	H = n & 255
	if base.B2i32(28 <= uint32(H))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(H)%32))&1 == bH) != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l1
	bI = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bI
	if l1 < 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(au)+796))
	if bK != 0 {
		goto C
	}
D:
	av = 65533
	if uint32(av) <= uint32(l1) {
		goto E
	}
	I = l1
F:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(bL-8)))
	if uint32(aw) < uint32(I) {
		goto G
	}
H:
	K = e
i:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+796))
	if bW != 0 {
		goto I
	}
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = K
	aE = b9
	aF = b8
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	goto g
p:
	T = v
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM
	l = 0
	goto d
s:
	k = i
	goto e
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	a8 = Fn5880(m, l0, a4, int32(uint32(a5)>>6)&31, X, a6, a7, 0)
	a = m.M
	c = m.StepsLeft
	y = a8
	goto u
x:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = bm & 1
	goto y
z:
	if l2 != 0 {
		goto J
	}
	f = ae + 1400
K:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	z = af + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[14]))))
	ag = z + r
	if uint32(ag) <= uint32(bo) {
		goto L
	}
	A = 0
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	ai = Fn3680(m, p)
	a = m.M
	c = m.StepsLeft
	if ai == 99 {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, bv+832, ai)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[17]))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(br+bw))))
	if bx != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	C = am + 8
	an = C + r
	if uint32(an) <= uint32(by) {
		goto N
	}
	m.StepsLeft = c - 1
	bA = Fn3680(m, h)
	a = m.M
	c = m.StepsLeft
	if bA != 99 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ap + 8
	aq = r + D
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bB) < uint32(aq) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = A | f
	bC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = bC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	if ar != 200 {
		s = D
		goto b
	}
	as = D
O:
	E = h
	at = as
P:
	bE = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = f
	F = at
k:
	e = F
	goto f
J:
	f = l2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = bp + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	if ah != 200 {
		e = z
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = f
	e = z
	goto f
b:
	F = s
	goto k
M:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	B = aj + 8
	ak = B + r
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(bs) < uint32(ak) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	*(*int32)(unsafe.Add(a, uint32(aj))) = A | f
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = bt + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
	if al != 200 {
		s = B
		goto b
	}
	E = p
	at = B
	goto P
Q:
	F = 0
	goto k
a:
	m.StepsLeft = c - 1
	bD = Fn3396(m, l0, n&255)
	a = m.M
	c = m.StepsLeft
	s = bD
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	*(*int32)(unsafe.Add(a, uint32(am))) = A | f
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	if ao == 200 {
		as = C
		goto O
	}
	s = C
	goto b
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn6676(m, bJ+24248, l0)
	a = m.M
	c = m.StepsLeft
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(au)+248)) = e
	goto D
E:
	I = av
	goto F
G:
	if aw != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+9)))
	if bM&64 == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	t = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+72))
	u = *(*int32)(unsafe.Add(a, uint32(bO+56)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bP != e {
		goto R
	}
	J = t + 1140
l:
	bT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bT != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn6407(m, l0, e)
	a = m.M
	c = m.StepsLeft
c:
	m.StepsLeft = c - 1
	bU = Fn6989(m, e, l0, I)
	a = m.M
	c = m.StepsLeft
	if bU == 0 {
		K = G
		goto i
	}
	goto H
S:
	J = t + 1148
	goto l
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if bQ != 0 {
		goto T
	}
U:
	bS = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if e != bS {
		goto c
	}
	J = t + 1156
	goto l
T:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if e == bR {
		goto S
	}
	goto U
I:
	L = d + 20
	ay = 0
	bX = m.G0
	g = bX - 16
	m.G0 = g
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+248))
	*(*int32)(unsafe.Add(a, uint32(az)+248)) = ay
	if aA == ay {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+1100))
	if 1 < bZ {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = N + 1
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+84))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if b0 != 0 {
		P = N
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if b1 == 4 {
		P = N
		goto n
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(aB)
	aC = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + aC
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, b3, j, g+aC)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+160))
	P = b7 - aB
n:
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = P
m:
	m.G0 = g + 16
	goto j
	goto j
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, r, au, av, aw, ax, J, t, u, v, K, ay, az, aA, w, x int32
	var L, n, y, aB, z, aC, N, aD, O, A, B, aE, aF, aG, aH, aI int32
	var C, aJ, aK, aL, aM, P, f, c, Q, j, aN, aO, R, aP, aQ, aR int32
	var aS, e, S, s, aT, aU, T, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var o, U, V, W, D, a4, X, a5, p, Y, a6, a7, Z, a8, a9, aa int32
	var ba, ab, k int32
	var g, E, q, ac, bb, F, ad, d, l, G, H, I, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap int64
	var bc, h, aq, i, ar, as float64
	at = m.G0
	r = at - 16
	m.G0 = r
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 25358440 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if u != 0 {
		goto k
	}
	v = 8637704
l:
	g = *(*int64)(unsafe.Add(a, uint32(v)))
	if g&-2147483648 == -541165879296 {
		goto m
	}
	E = g & -4294967296
	if E == -523986010112 {
		w = t
		x = u
		q = 0
		goto f
	}
	if E == -541165879296 {
		i = base.F64_convert_i32_s(base.I32_wrap_i64(g))
		goto d
	}
	if uint64(g) < 18446743528248705024 {
		goto n
	}
	if E != -489626271744 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))))
	if K&2048 == 0 {
		goto h
	}
	i = base.F64_convert_i32_u(int32(uint32(K) >> 16))
d:
	if base.F64_lt(i, float64(0))|base.F64_ge(i, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	k = 0
c:
	m.G0 = r + 16
	m.StepsLeft = b
	return k
j:
	J = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, J, 1)
	a = m.M
	b = m.StepsLeft
	k = J
	goto c
f:
	if uint32(x) <= 1 {
		goto q
	}
	L = w + 8
r:
	m.StepsLeft = b - 1
	n = Fn5385(m, l0, L)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if y != 0 {
		goto t
	}
	d = 0
u:
	N = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aD) < 3 {
		f = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(O)+16))
	G = l & -4294967296
	if G != -541165879296 {
		goto v
	}
	f = base.B2i32(base.I32_wrap_i64(l) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Q != 0 {
		p = Q
		goto e
	}
	j = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN-16))))
	if aO&8 != 0 {
		e = j
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ae&-4294967296 == -515396075520 {
		e = j
		goto a
	}
	R = base.I32_wrap_i64(ae)
	if R == 0 {
		e = j
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(R+40)))
	if base.B2i32(af&8 == 0) == 0 {
		goto w
	}
	if af&16 == 0 {
		e = j
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aP != 0 {
		e = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aQ != 0 {
		e = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aR != 0 {
		e = 1
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	e = base.B2i32(aS != 0)
a:
	S = e
x:
	if S != 0 {
		goto y
	}
	s = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT-16))))
	if aU&8 == s {
		p = s
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 25489056 {
		p = s
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aY == 0 {
		p = s
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto z
	}
	U = 25494368
	if uint32(o) < uint32(U) {
		goto A
	}
	V = U
B:
	if uint32(o) < 25494080 {
		goto C
	}
	W = V
D:
	D = base.I32_div_s(o-W, int32(24))
	if base.B2i32(14 < uint32(D))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(D)%32))&1 == 0) != 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[18])))
	X = a4
F:
	a5 = base.I32_div_u_s(a0-a1, X)
	p = a5
e:
	ag = q + 8
	if base.B2i32(uint64(q) <= uint64(ag))&base.B2i32(uint64(ag) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+40)))
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	if f != 0 {
		goto H
	}
	ao = d<<(uint(ah)%64) | d&ai<<(uint(aj)%64) | (d&ak<<(uint(al)%64) | d&am<<(uint(an)%64)) | (int64(uint64(d)>>(uint(an)%64))&am | int64(uint64(d)>>(uint(al)%64))&ak | (int64(uint64(d)>>(uint(aj)%64))&ai | int64(uint64(d)>>(uint(ah)%64))))
I:
	*(*int64)(unsafe.Add(a, uint32(a7+base.I32_wrap_i64(q)))) = ao
	k = 1
	goto c
k:
	v = t
	goto l
m:
	w = t
	x = u
	q = g & 2147483647
	goto f
o:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = az
	x = aA
	q = base.I64_trunc_sat_f64_u(i)
	goto f
n:
	h = base.F64_reinterpret_i64(g)
J:
	if base.F64_eq(h, float64(0)) != 0 {
		i = float64(0)
		goto d
	}
	if base.F64_eq(h, h) != 0 {
		goto K
	}
	aq = float64(0)
L:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		i = aq
		goto d
	}
	i = base.F64_add(base.F64_trunc(h), float64(0))
	goto d
h:
	m.StepsLeft = b - 1
	ay = Fn1672(m, l0, v, r+8)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto p
	}
	bc = *(*float64)(unsafe.Add(a, uint32(r)+8))
	h = bc
	goto J
K:
	aq = h
	goto L
q:
	L = 8637704
	goto r
s:
	k = 0
	goto c
t:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(y) < 3 {
		goto M
	}
	z = aB
N:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	if y != 1 {
		goto O
	}
	F = ac
P:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC&8 != 0 {
		goto Q
	}
	ad = F
R:
	d = ad
	goto u
M:
	z = n + 8
	goto N
O:
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(z)+4)))
	F = bb<<32 | ac
	goto P
Q:
	ad = 0 - F
	goto R
S:
	if l&-17179869184 == -532575944704 {
		f = N
		goto b
	}
	if uint64(l) <= 18446743528248705023 {
		goto T
	}
	if G == -485331304448 {
		f = 1
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(O+16)))
	I = H & -4294967296
	if I != -493921239040 {
		goto U
	}
V:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))+4))
	P = base.B2i32(aM != 0)
W:
	f = P
	goto b
v:
	if G != -515396075520 {
		goto S
	}
	f = base.B2i32(base.I32_wrap_i64(l) != 0)
	goto b
T:
	ar = base.F64_reinterpret_i64(l)
	as = float64(0)
	f = base.F64_gt(ar, as) | base.F64_lt(ar, as)
	goto b
X:
	A = base.I32_wrap_i64(H)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if aE&48 != 0 {
		C = B
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 25437567 {
		C = B
		goto i
	}
	m.StepsLeft = b - 1
	aH = Fn5119(m, A)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	C = aI
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	P = base.B2i32(aL&64 == 0)
	goto W
U:
	if I == -489626271744 {
		goto V
	}
	if I == -498216206336 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-16))))
	if a9&8 != 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if ap&-4294967296 == -515396075520 {
		goto g
	}
	aa = base.I32_wrap_i64(ap)
	if aa == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aa+40))))
	if ba&8 != 0 {
		ab = 602
		goto Y
	}
g:
	ab = 605
Y:
	m.StepsLeft = b - 1
	Fn1069(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto c
w:
	S = 1
	goto x
E:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
z:
	X = 1
	goto F
A:
	V = 25494080
	goto B
C:
	W = 25493792
	goto D
G:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, Y, 1)
	a = m.M
	b = m.StepsLeft
	k = Y
	goto c
H:
	ao = d
	goto I
}
func Fn1721(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, N, O, P, Q, R, S, T, U, n, u, x, v, y, V int32
	var W, X, z, A, B, f, o, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, C, e, ak, p, w, q, al, h, i, am, r, j, D int32
	var s, E, an, ao, ap, aq, ar, as, t, k, at, F, G, l, au, av int32
	var aw, ax, ay, az, aA, aB, aC, H, I, J, g, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, K, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX int32
	var aY, L, aZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, U, X, aa, ad, ag, aj, ap, as, aw, az, aC, aF, aI, aL, aO
	_, _, _ = aR, aU, aX
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8455873
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aY
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if O == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if L == aZ {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, 8429638)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8429458)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = n & 3
	if x != 0 {
		goto e
	}
	B = u
f:
	if uint32((n-1)&1073741823) < 3 {
		goto c
	}
	f = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 8537757
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, o)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+12, o)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+24, o)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+36, o)
	a = m.M
	b = m.StepsLeft
	C = f + 48
	if C != u+n*12 {
		f = C
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e != 0 {
		goto h
	}
	p = 0
i:
	w = e + p<<2
	q = w + p<<3
	if e == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(al) {
		r = e
		j = w
		goto a
	}
	h = p<<2 + e + 8
	i = e + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(h) {
		r = i
		j = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(am) < 2 {
		h = h + 8
		i = i + 4
		goto k
	}
	r = i
	j = h
a:
	if j != q {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if F != 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if I != 0 {
		goto p
	}
d:
	m.StepsLeft = b - 1
	Fn1700(m, l0+104, l1)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+152, 8395598)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+156, 8446001)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+160, 8409901)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	v = u
	y = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l1, v, 8537757)
	a = m.M
	b = m.StepsLeft
	z = v + 12
	A = y - 1
	if A != 0 {
		v = z
		y = A
		goto q
	}
	B = z
	goto f
h:
	p = int32(1) << (uint(32-ak) % 32)
	goto i
j:
	r = 0
	j = w
	goto a
l:
	D = r
	s = j
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l1, s+E, 8501133)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l1, s, 8397233)
	a = m.M
	b = m.StepsLeft
	t = D + E
	k = s + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(k) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(at) < 2 {
		t = t + 4
		k = k + 8
		goto s
	}
t:
	if k != q {
		D = t
		s = k
		goto r
	}
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, l1, l, 8537729)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l1, l+4, 8538898)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l1, l+8, 8538947)
	a = m.M
	b = m.StepsLeft
	H = l + 24
	if H != G+F*24 {
		l = H
		goto u
	}
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l1, g, 8538819)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+4, 8537701)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+8, 8538873)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+12, 8538923)
	a = m.M
	b = m.StepsLeft
	K = g + 28
	if K != J+I*28 {
		g = K
		goto v
	}
	goto d
	goto d
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, f, d, w, b, z, A, h, r, B, C, D, E, F, G, H int32
	var e, i, I, J, j, k, K, l, s, V, W, n, L, o, p, N int32
	var q, t, X, Y, O, u, P, x, Z, aa, ab, Q, R, S, T, y int32
	var v, U int32
	if uint32(l3) <= uint32(l2) {
		v = l2
		goto f
	}
	g = l2
	f = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint16)(unsafe.Add(c, uint32(l1+g<<1))))
	if d&64512 != 55296 {
		goto b
	}
	w = g + 1
	if uint32(l3) <= uint32(w) {
		goto b
	}
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l1+w<<1))))
	if b&64512 != 56320 {
		goto b
	}
	z = l0 + f<<1
	*(*uint16)(unsafe.Add(c, uint32(z))) = uint16(d)
	A = b + 40
	h = base.B2i32(d != 55297)
	if h|base.B2i32(56359 < uint32(b)) == 0 {
		e = A
		goto a
	}
	if h|base.B2i32(35 < uint32((b+9040)&65535)) == 0 {
		e = A
		goto a
	}
	r = b + 39
	if h|base.B2i32(10 < uint32((b+8848)&65535)) == 0 {
		e = r
		goto a
	}
	if h|base.B2i32(14 < uint32((b+8836)&65535)) == 0 {
		e = r
		goto a
	}
	if h|base.B2i32(6 < uint32((b+8820)&65535)) == 0 {
		e = r
		goto a
	}
	if h|base.B2i32(b&57342 != 56724) == 0 {
		e = r
		goto a
	}
	B = base.B2i32(d != 55299)
	if B|base.B2i32(50 < uint32((b+9088)&65535)) == 0 {
		e = b | 64
		goto a
	}
	C = b + 32
	if B|base.B2i32(21 < uint32((b+8880)&65535)) == 0 {
		e = C
		goto a
	}
	D = b & 57312
	if base.B2i32(d != 55302)|base.B2i32(D != 56480) == 0 {
		e = C
		goto a
	}
	E = base.B2i32(d != 55323)
	if E|base.B2i32(D != 56896) == 0 {
		e = b | 32
		goto a
	}
	if E|base.B2i32(24 < uint32((b+8544)&65535)) == 0 {
		e = b + 27
		goto a
	}
	F = 34
	if uint32((b+8960)&65535) < uint32(F) {
		goto h
	}
	G = b
i:
	if d == 55354 {
		goto j
	}
	H = b
k:
	e = H
a:
	*(*uint16)(unsafe.Add(c, uint32(z+2))) = uint16(e)
	S = w
	T = f + 2
l:
	y = S + 1
	if uint32(y) < uint32(l3) {
		g = y
		f = T
		goto g
	}
	v = y
f:
	if uint32(v) < uint32(l3) {
		goto m
	}
	U = l3
n:
	m.StepsLeft = a
	return U
b:
	if d != 304 {
		goto o
	}
	if l3 == l4 {
		v = g
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(l0+f<<1))) = 50790505
	R = f + 2
p:
	S = g
	T = R
	goto l
h:
	G = b + F
	goto i
j:
	H = G
	goto k
o:
	if d == 931 {
		goto q
	}
	if uint32(d) <= 127 {
		goto r
	}
	x = 6
	Z = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(d)>>(uint(x)%32)))+uint32(_consts[19]))))
	aa = int32(*(*uint8)(unsafe.Add(c, uint32(d&63|Z<<(uint(x)%32))+uint32(_consts[20]))))
	ab = int32(*(*uint16)(unsafe.Add(c, uint32(aa*x)+uint32(_consts[21]))))
	Q = ab + d
s:
	*(*uint16)(unsafe.Add(c, uint32(l0+f<<1))) = uint16(Q)
t:
	R = f + 1
	goto p
q:
	i = g
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 963
	if i == 0 {
		u = I
		goto c
	}
	J = 1
	j = i - J
	k = int32(*(*uint16)(unsafe.Add(c, uint32(l1+j<<(uint(J)%32)))))
	if j == 0 {
		l = k
		s = j
		goto d
	}
	if k&64512 != 56320 {
		l = k
		s = j
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(c, uint32(l1-4+i<<1))))
	if K&64512 != 55296 {
		l = k
		s = j
		goto d
	}
	l = k + K<<10 - 56613888
	s = i - 2
d:
	m.StepsLeft = a - 1
	V = Fn8805(m, 25838744, l, 50)
	c = m.M
	a = m.StepsLeft
	if V != 0 {
		i = s
		goto u
	}
	m.StepsLeft = a - 1
	W = Fn8805(m, 25838732, l, 49)
	c = m.M
	a = m.StepsLeft
	if W == 0 {
		u = I
		goto c
	}
	n = g + 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) <= uint32(n) {
		goto w
	}
	L = 1
	o = int32(*(*uint16)(unsafe.Add(c, uint32(l1+n<<(uint(L)%32)))))
	p = n + L
	if uint32(l3) <= uint32(p) {
		goto x
	}
	if o&64512 != 55296 {
		q = o
		t = p
		goto e
	}
	N = int32(*(*uint16)(unsafe.Add(c, uint32(l1+p<<1))))
	if N&64512 != 56320 {
		q = o
		t = p
		goto e
	}
	q = o<<10 + N - 56613888
	t = n + 2
e:
	m.StepsLeft = a - 1
	X = Fn8805(m, 25838744, q, 50)
	c = m.M
	a = m.StepsLeft
	if X != 0 {
		n = t
		goto v
	}
	m.StepsLeft = a - 1
	Y = Fn8805(m, 25838732, q, 49)
	c = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto y
	}
	O = 962
z:
	u = O
c:
	*(*uint16)(unsafe.Add(c, uint32(l0+f<<1))) = uint16(u)
	goto t
w:
	u = 962
	goto c
x:
	q = o
	t = p
	goto e
y:
	O = 963
	goto z
r:
	if uint32((d-65)&65535) < 26 {
		goto A
	}
	P = d
B:
	Q = P
	goto s
A:
	P = d | 32
	goto B
m:
	U = v
	goto n
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, f, av, aw, ax, S, ay, az, aA, n, aB, aC, aD, aE, aF int32
	var v, aG, aH, aI, aJ, aK, aL, T, o, E, aM, aN, F, aO, G, aP int32
	var U, aQ, aR, aS, aT, aU, H, V, W, aV, aW, aX, aY, aZ, w, x int32
	var a0, g, a1, a2, y, p, a3, a4, I, a5, a6, X, a7, Y, z, J int32
	var a8, a9, Z, ba, bb, bc, aa, ab, bd, be, d, bf, bg, bh, bi, bj int32
	var bk, bl, bm, ac, bn, ad, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, e, l, ae, bA, A, af, B, ag, K, ah, ai, bB, aj, ak int32
	var bC, q, r, bD, al, am, bE, C, i, an, bF, bG, L, bH, N, bI int32
	var bJ, ao, s, bK, bL, O, bM, bN, bO int32
	var D, P, ap, bP, bQ, aq, Q, bR, h, j, ar, t, as int64
	var bS, k, at, u, R float64
	_, _, _ = az, aC, bM
	au = m.G0
	c = au - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	if f != 0 {
		goto n
	}
o:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = D & -4294967296
	if P != -498216206336 {
		goto p
	}
	v = base.I32_wrap_i64(D)
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 25380952 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	T = aL | 4
	o = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aM&16 == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aN&8 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if G == 0 {
		H = F
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if aP == 0 {
		H = F
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if U == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	aS = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, aR, T, o)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	H = aU
g:
	V = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if V != 0 {
		o = V
		goto q
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[15])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	w = c + 24
	x = 0
	a0 = m.G0
	g = a0 - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(x)
	m.StepsLeft = b - 1
	a1 = Fn6859(m, l0, v, aZ, g+12, g)
	a = m.M
	b = m.StepsLeft
	if a1 == x {
		z = x
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a2 == 0 {
		goto s
	}
	ap = *(*int64)(unsafe.Add(a, uint32(g)))
	y = base.I32_wrap_i64(ap)
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(ap)>>32))&255 - 3 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if y&24 != 0 {
		z = x
		goto f
	}
	I = int32(uint32(y) >> 8)
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	X = int32(uint32(a6)>>6) & 31
	if uint32(I) < uint32(X) {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = a7 + (I-X)<<3
w:
	bQ = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(w))) = bQ
h:
	z = 1
f:
	m.G0 = g + 16
	if z == 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aq&-4294967296 != -498216206336 {
		goto a
	}
	J = base.I32_wrap_i64(aq)
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if base.B2i32(Z != 25515568)&base.B2i32(Z != 25515592) != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if ba&96 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J+24)))
	if bb != 1021 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v+16)))
	l = bc
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	ae = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ae
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ae
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	A = 0
	if l == A {
		s = A
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if l1 != 0 {
		goto x
	}
	B = 8637704
y:
	ar = *(*int64)(unsafe.Add(a, uint32(B)))
	if ar&-4294967296 == -541165879296 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	K = c + 40
	t = *(*int64)(unsafe.Add(a, uint32(B)))
	as = t & -4294967296
	if as == -541165879296 {
		goto A
	}
	if uint64(t) < 18446743528248705024 {
		goto B
	}
	if as != -489626271744 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))))
	if ah&2048 == 0 {
		goto j
	}
	u = base.F64_convert_i32_u(int32(uint32(ah) >> 16))
e:
	*(*float64)(unsafe.Add(a, uint32(K))) = u
	aj = 1
C:
	if aj == 0 {
		s = A
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+40))
	ak = 0
	if base.B2i32(base.F64_ge(R, float64(0)) == ak)|base.B2i32(base.F64_lt(R, base.F64_convert_i32_u(af)) == ak) != 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = base.I32_trunc_sat_f64_u(R)
	r = bC
D:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bD&16 != 0 {
		C = q
		i = r
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(q) < uint32(am) {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = q - am
	i = bE
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if an&16 == 0 {
		goto F
	}
	L = an
G:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if L&64 != 0 {
		goto H
	}
	N = bH
I:
	if L&1024 == 0 {
		goto J
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N+C))))
	ao = bJ
K:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ao)&65535 | -541165879296
L:
	s = 1
d:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if O != 0 {
		goto M
	}
N:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
n:
	av = 8506935
	aw = 8430754
	ax = c + 36
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ay) <= uint32(S) {
		goto O
	}
P:
	az = 4
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	n = aA + S*40
	aB = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(av))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+4)), uint32(aw))
	aC = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(ax))
	aD = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+32)), uint32(aD))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+24)), uint32(aB))
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aF = aE + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(aF))
	goto o
O:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
a:
	be = m.G0
	d = be - 16
	m.G0 = d
	Q = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if Q&-4294967296 == -498216206336 {
		goto Q
	}
	h = Q
R:
	j = h & -4294967296
	if j != -541165879296 {
		goto S
	}
	m.StepsLeft = b - 1
	bj = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	e = bj
b:
	m.G0 = d + 16
	l = e
	goto i
T:
	if D&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8430754
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if P == -532575944704 {
		goto U
	}
	aa = 8529440
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	ab = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ab
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	s = 0
	goto d
p:
	if P != -489626271744 {
		goto T
	}
	l = base.I32_wrap_i64(D)
	goto i
W:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	m.StepsLeft = b - 1
	aV = Fn6859(m, l0, o, T, c+40, c+24)
	a = m.M
	b = m.StepsLeft
	if aV == W {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aW != 0 {
		goto a
	}
	goto r
c:
	goto W
s:
	*(*int64)(unsafe.Add(a, uint32(w))) = -523986010112
	goto h
u:
	m.StepsLeft = b - 1
	a4 = Fn6155(m, p, y, w)
	a = m.M
	b = m.StepsLeft
	z = a4
	goto f
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bP = *(*int64)(unsafe.Add(a, uint32(a3+y<<3)))
	*(*int64)(unsafe.Add(a, uint32(w))) = bP
	goto h
v:
	Y = p + I<<3 + 16
	goto w
U:
	aa = 8480040
	goto V
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+1300))
	e = bz
	goto b
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	e = 0
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bf
	m.StepsLeft = b - 1
	bg = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto Y
	}
	bR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	h = bR
	goto R
Z:
	if uint64(h) <= 18446743528248705023 {
		goto aa
	}
	if j <= -493921239041 {
		goto ab
	}
	if j != -493921239040 {
		goto ac
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bo
	m.StepsLeft = b - 1
	bp = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	e = bp
	goto b
S:
	if j != -489626271744 {
		goto Z
	}
	e = base.I32_wrap_i64(h)
	goto b
aa:
	m.StepsLeft = b - 1
	bk = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	e = bk
	goto b
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[15])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+2112))
	e = bu
	goto b
ab:
	if j == -532575944704 {
		goto X
	}
	if j != -515396075520 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	if base.I32_wrap_i64(h) != 0 {
		goto ad
	}
	ac = 544
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ac)))
	e = bn
	goto b
ad:
	ac = 1876
	goto ae
ac:
	if j != -485331304448 {
		goto m
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ad)
	a = m.M
	b = m.StepsLeft
	e = ad
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto L
x:
	B = l2 + 16
	goto y
z:
	ag = base.I32_wrap_i64(ar)
	if uint32(ag) < uint32(af) {
		q = ag
		r = l
		goto D
	}
	goto k
A:
	u = base.F64_convert_i32_s(base.I32_wrap_i64(t))
	goto e
B:
	k = base.F64_reinterpret_i64(t)
af:
	if base.F64_eq(k, float64(0)) != 0 {
		u = float64(0)
		goto e
	}
	if base.F64_eq(k, k) != 0 {
		goto ag
	}
	at = float64(0)
ah:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		u = at
		goto e
	}
	u = base.F64_add(base.F64_trunc(k), float64(0))
	goto e
j:
	ai = 0
	m.StepsLeft = b - 1
	bB = Fn1672(m, l0, B, K)
	a = m.M
	b = m.StepsLeft
	if bB == ai {
		aj = ai
		goto C
	}
	bS = *(*float64)(unsafe.Add(a, uint32(K)))
	k = bS
	goto af
ag:
	at = k
	goto ah
E:
	C = q
	i = al
	goto l
F:
	m.StepsLeft = b - 1
	bF = Fn5955(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		s = A
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	L = bG
	goto G
H:
	N = i + 8
	goto I
J:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(N+C<<1))))
	ao = bI
	goto K
M:
	bM = 8
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	bO = bN - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+8)), uint32(bO))
	goto N
}
func Fn2624(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, N, au, av, h, O, f, aw, p, q, P, Q, ax, i, j int32
	var ay, r, s, az, aA, aB, R, aC, aD, k, S, g, aE, t, u, T int32
	var U, aF, l, n, aG, v, w, aH, aI, aJ, V, W, aK, X, Y, aL int32
	var Z, aa, aM, ab, aN, ac, J, ad, ae, aO, aP, aQ, af, K, ag, aR int32
	var d, ah, aS, aT, aU, aV, aW, x, y, aX, aY, z, aZ, a0, a1, a2 int32
	var a3, a4, A, a5, a6, a7, a8, a9, B, C, ba, bb, ai, aj, bc, ak int32
	var al, bd, am, be, L, an, ao, ap, e, aq, bf, bg, bh, bi, bj, D int32
	var E, bk, bl, F, bm, bn, bo, bp, bq, br, G, bs, bt, bu, bv, bw int32
	var H, I, bx, by, o int32
	var ar, as int64
	at = m.G0
	c = at - 48
	m.G0 = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+5)))
	if av&16 == 0 {
		goto r
	}
	if N != 0 {
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
k:
	o = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj&1 == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am != be {
		L = 0
		an = am
		goto n
	}
	o = 0
	goto a
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+392)))
	if S != 0 {
		goto w
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	V = k + 8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + aJ<<4
x:
	W = base.B2i32(S == 0)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(aK)
	if aD != 0 {
		ai = W
		goto m
	}
	X = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X & 1
	if Y == 0 {
		goto z
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa == aM {
		o = Z
		goto a
	}
	ac = aa
	J = Z
A:
	if J != 0 {
		goto B
	}
	ad = ac
C:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+12)))
	if 19 < uint32(ae) {
		goto l
	}
	if int32(1)<<(uint(ae)%32)&1029104 != 0 {
		goto o
	}
	if Y != 0 {
		goto D
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = 0
	K = aQ
E:
	if K != 0 {
		goto F
	}
	ag = af
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+13)))
	if aR == 0 {
		goto o
	}
	goto k
r:
	if N != 0 {
		goto v
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if O != 0 {
		goto H
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	R = h + 8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + aB<<4
I:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(aC)
	ai = base.B2i32(O == 0)
	goto m
H:
	f = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if f != 0 {
		goto J
	}
	p = 0
K:
	q = f + p<<2
	P = q + p<<4
	Q = 0
	if f == Q {
		r = Q
		s = q
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(ax) {
		goto L
	}
	i = p<<2 + f + 16
	j = f + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(i) {
		r = j
		s = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ay) < 2 {
		i = i + 16
		j = j + 4
		goto M
	}
	r = j
	s = i
e:
	*(*int64)(unsafe.Add(a, uint32(c)+25)) = 0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+33)) = 0
	goto I
J:
	p = int32(1) << (uint(32-aw) % 32)
	goto K
L:
	r = f
	s = q
	goto e
w:
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g != 0 {
		goto N
	}
	t = 0
O:
	u = g + t<<2
	T = u + t<<4
	U = 0
	if g == U {
		v = U
		w = u
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(aF) {
		goto P
	}
	l = t<<2 + g + 16
	n = g + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(l) {
		v = n
		w = l
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aG) < 2 {
		l = l + 16
		n = n + 4
		goto Q
	}
	v = n
	w = l
f:
	*(*int64)(unsafe.Add(a, uint32(c)+25)) = 0
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+33)) = 0
	goto x
N:
	t = int32(1) << (uint(32-aE) % 32)
	goto O
P:
	v = g
	w = u
	goto f
R:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab != aN {
		ac = 0
		J = ab
		goto A
	}
	o = 0
	goto a
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aL != 0 {
		goto R
	}
	goto b
B:
	ad = J
	goto C
o:
	d = c + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if ah == 1 {
		goto S
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = aU + 16
	y = aV + 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if uint32(aW) <= uint32(x) {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aX) < 2 {
		x = x + 16
		y = y + 4
		goto T
	}
p:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if aY != 0 {
		goto c
	}
	z = ah
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z&1 != 0 {
		goto U
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a1 == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 == a3 {
		goto c
	}
V:
	m.StepsLeft = b - 1
	a4 = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if A == 1 {
		goto W
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a6 == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = a7 + 16
	C = a8 + 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if uint32(a9) <= uint32(B) {
		z = A
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ba) <= 1 {
		B = B + 16
		C = C + 4
		goto X
	}
	z = A
	goto h
D:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = aO
	K = 0
	goto E
F:
	ag = K
	goto G
Y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	X = bb
	goto y
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aS + 16
	goto p
c:
	goto Y
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aZ != a0 {
		goto V
	}
	goto c
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5 + 16
	z = A
	goto h
n:
	if L != 0 {
		goto Z
	}
	ao = an
aa:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	if 19 < uint32(ap) {
		goto l
	}
	if int32(1)<<(uint(ap)%32)&1029104 == 0 {
		goto k
	}
	e = c + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aq == 1 {
		goto ab
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bg == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = bh + 16
	E = bi + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if uint32(bj) <= uint32(D) {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bk) < 2 {
		D = D + 16
		E = E + 4
		goto ac
	}
q:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	if bl != 0 {
		goto d
	}
	F = aq
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F&1 != 0 {
		goto ad
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bo == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp == bq {
		goto d
	}
ae:
	m.StepsLeft = b - 1
	br = Fn2621(m, e)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if G == 1 {
		goto af
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bt == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = bu + 16
	I = bv + 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if uint32(bw) <= uint32(H) {
		F = G
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bx) <= 1 {
		H = H + 16
		I = I + 4
		goto ag
	}
	F = G
	goto j
u:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bc == 0 {
		goto b
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al == bd {
		o = ak
		goto a
	}
	L = al
	an = ak
	goto n
Z:
	ao = L
	goto aa
ah:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	aj = by
	goto t
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bf + 16
	goto q
d:
	goto ah
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bm != bn {
		goto ae
	}
	goto d
af:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bs + 16
	F = G
	goto j
}
func Fn2785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, u, v, w, h, i, ac, ad, j, o, x, y, ae, af, ag int32
	var p, ah, e, z, A, ai, B, C, aj, D, E, F, f, k, q, ak int32
	var al, am, G, an, ao, l, ap, aq, H, r, I, J, ar, K, L, N int32
	var as, O, at, au, P, av, g, s, aw, Q, R, ax, S, T, ay, az int32
	var U, aA, aB, V, W, aC, aD, X, aE, aF, Y, aG, Z, aH, aI, aJ int32
	var aK, aL, aM, aa, aN, aO, d, aP, aQ, aR, n, aS, t int32
	ab = m.G0
	c = ab - 32
	m.G0 = c
	u = l0 + 624
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = v << 5
	h = u + w
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((i-17)&255) <= 1 {
		goto f
	}
	B = 255
	C = (i&B - 25) & B
	if uint32(C) <= 81 {
		goto g
	}
	D = 0
h:
	E = i
	F = w
	f = D
i:
	k = 0
	q = l0 + 628
	ak = *(*int32)(unsafe.Add(a, uint32(F+q)))
	m.StepsLeft = b - 1
	al = Fn2679(m, l0, f, ak, l1, E&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(al == k)|base.B2i32(f == k) != 0 {
		t = k
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if G != 0 {
		goto j
	}
k:
	r = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto l
	}
	L = c + 12
	N = 0
	m.StepsLeft = b - 1
	as = Fn3341(m, r, L, N)
	a = m.M
	b = m.StepsLeft
	if as == N {
		goto d
	}
	O = L
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if at == 5 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = au + P
	av = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (av - P) & 3
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 16
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Q = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if Q != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ay = Fn3341(m, r, c+31, 1)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		d = g
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	U = az
o:
	if U&255 == 29 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aM + aa
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aN - aa) & 3
	m.StepsLeft = b - 1
	aO = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = aO
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	t = base.B2i32(d != 0)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return t
q:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 215, 0)
	a = m.M
	b = m.StepsLeft
	t = k
	goto c
r:
	aR = m.G0
	n = aR - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.StepsLeft = b - 1
	aS = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aS
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j&-268435456 == 268435456 {
		goto s
	}
	p = j & -268238848
	if p != 537001984 {
		goto t
	}
	e = 2
b:
	if e != ad-ac {
		goto u
	}
	z = i
v:
	A = v << 5
	ai = *(*int32)(unsafe.Add(a, uint32(u+A)+16))
	E = z
	F = A
	f = ai
	goto i
s:
	o = j & 268435455
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+276))
	if uint32(y) <= uint32(o) {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)+272))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e = ag
	goto b
w:
	e = 3
	goto b
t:
	if p == 536936448 {
		e = 1
		goto b
	}
	if p != 536870912 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j&65535*12)+uint32(_consts[23])))
	e = ah
	goto b
u:
	z = 126
	goto v
g:
	aj = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[24])))
	D = aj
	goto h
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int32)(unsafe.Add(a, uint32(q+an<<5)))
	l = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ap == 0 {
		goto y
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != 0 {
		l = H
		goto x
	}
	goto k
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aq == f {
		goto q
	}
	goto z
l:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (ar + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	O = l0 + K<<5 + 624
	goto m
n:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q - R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = (ax + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(T)
	U = T
	goto o
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aA != 0 {
		goto A
	}
	W = 0
	m.StepsLeft = b - 1
	aC = Fn3341(m, r, c+30, W)
	a = m.M
	b = m.StepsLeft
	if aC == W {
		d = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aD + X
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aE - X) & 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	Y = aF
B:
	if Y&255 == 101 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if aH&1 == 0 {
		goto D
	}
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 240, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aB+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(V)
	Y = V
	goto B
C:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 239, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aK = *(*int32)(unsafe.Add(a, uint32(q+aJ<<5)))
	m.StepsLeft = b - 1
	aL = Fn2789(m, l0, aK, l1, 0)
	a = m.M
	b = m.StepsLeft
	d = aL
	goto a
D:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if aI&64 == 0 {
		goto E
	}
	goto e
	goto e
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, h, ak, al, am, n, an, ao, ap, aq, c, x, o, J, ar, g int32
	var p, y, K, as, L, at, au, N, av, aw, ax, ay, az, O, aA, aB int32
	var aC, P, aD, aE, aF, Q, z, aG, aH, q, R, aI, aJ, S, aK, e int32
	var A, T, aL, U, V, j, B, k, W, aM, aN, C, r, D, aO, aP int32
	var aQ, aR, aS, E, aT, aU, X, s, Y, Z, aV, aa, ab, ac, t, F int32
	var G, ad, ae, d, aW, aX, H, aY, I, aZ, a0, a1, a2, a3, i, a4 int32
	var a5, a6, a7, a8, af, l, f, ag, a9, ba, bb, ah, bc, bd, ai, aj int32
	var be, u, bf, bg, v, bh, bi, bj, bk int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = w + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(w) < uint32(ak) {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj)+73)) = uint8(bk)
	m.StepsLeft = b
	return 0
j:
	bg = m.G0
	v = bg - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = m.G0
	u = be - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+w<<2)))
	n = am & 268435455
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(an) <= uint32(n) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(ao) <= uint32(n) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	c = Fn2632(m, l0, l1, ap+n*20, aq+n*36)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if uint32(J) <= uint32(x) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+64))
	g = ar + x*20
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto m
	}
n:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if aw != 0 {
		goto o
	}
p:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if O&2 != 0 {
		goto q
	}
	P = O
r:
	aD = P | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if aE&7 == 3 {
		goto s
	}
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&4096 != 0 {
		goto u
	}
	S = R
v:
	if S&2048 != 0 {
		goto w
	}
x:
	e = l0 + 948
	A = *(*int32)(unsafe.Add(a, uint32(e)+104))
	T = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+96))
	V = T + (aL-U)<<1
	if uint32(V) <= uint32(A) {
		goto y
	}
	j = l0 + 952
	B = e - 948
	k = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(W) <= uint32(k) {
		goto A
	}
	C = k + 2
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = C
	r = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(r) <= 127 {
		goto B
	}
	if r&64512 != 55296 {
		goto C
	}
	if uint32(W) <= uint32(C) {
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aS&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = k + 4
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if uint32(E) < uint32(V) {
		k = E
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+96))
	X = E
	s = B
	Y = aT
	Z = aU
D:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+752))
	aa = s + aV<<5
	ab = 1
	ac = int32(uint32(X-Y)>>(uint(ab)%32)) + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+628)) = ac
	*(*int32)(unsafe.Add(a, uint32(aa)+632)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = 0
	t = ab
c:
	if base.B2i32(l2 == 0)|base.B2i32(t == 0) != 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad != 0 {
		f = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = ae + 560
	aW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if H == 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	af = *(*int32)(unsafe.Add(a, uint32(a8+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = H - 1
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 0
	l = af
e:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = l
	if l != 0 {
		f = l
		goto d
	}
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
m:
	if p&-268435456 == 268435456 {
		goto G
	}
	N = p
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	goto n
G:
	y = p & 268435455
	K = *(*int32)(unsafe.Add(a, uint32(o)+276))
	if uint32(K) <= uint32(y) {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+272))
	L = *(*int32)(unsafe.Add(a, uint32(as+y<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = at | 6
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = au
	goto H
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ax | 1610612736
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(g)+18)))
	az = ay | 8
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(az)
	goto p
q:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+18)))
	aB = aA | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	P = aC
	goto r
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aF + 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aG != 14 {
		Q = z + 4
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	goto t
u:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aI | 4096
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = aJ
	goto v
w:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aK | 2048
	goto x
y:
	X = A
	s = e - 948
	Y = T
	Z = U
	goto D
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+764)))
	aN = aM | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+764)) = uint8(aN)
	goto a
B:
	switch r - 10 {
	case 0:
	default:
		goto a
	case 3:
		goto J
	}
K:
	m.StepsLeft = b - 1
	aQ = Fn11134(m, j, 952)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto a
	}
	t = 0
	goto c
J:
	D = *(*int32)(unsafe.Add(a, uint32(j)+100))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if uint32(aO) <= uint32(D) {
		goto f
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aP != 10 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = D + 2
f:
	goto K
C:
	if r&65534 != 8232 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn11134(m, j, 952)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto a
	}
	t = 0
	goto c
E:
	aj = t
L:
	m.StepsLeft = b
	return aj
d:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ag == a9 {
		goto M
	}
	ah = ag
N:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bc+ah<<2))) = c
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bd + ai
	aj = ai
	goto L
F:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aZ) < uint32(I) {
		goto O
	}
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(a1) < uint32(I) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	i = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(i))) = i + 12
		a4 = *(*int32)(unsafe.Add(a, uint32(d)))
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(a4+a5<<2))) = i
		a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6 + 1
		l = i
		goto e
	}
g:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+73)) = uint8(a7)
	l = 0
	goto e
O:
	m.StepsLeft = b - 1
	a0 = Fn2953(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto g
	}
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	a3 = Fn2953(m, ae+700, I-a2)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto g
	}
	goto R
M:
	m.StepsLeft = b - 1
	ba = Fn11123(m, f, 1, 32)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = bb
	goto N
}
func Fn2911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, u, v, w, h, i, ac, ad, j, o, x, y, ae, af, ag int32
	var p, ah, e, z, A, ai, B, C, aj, D, E, F, f, k, q, ak int32
	var al, am, G, an, ao, l, ap, aq, H, r, I, J, ar, K, L, N int32
	var as, O, at, au, P, av, g, s, aw, Q, R, ax, S, T, ay, az int32
	var U, aA, aB, V, W, aC, aD, X, aE, aF, Y, aG, Z, aH, aI, aJ int32
	var aK, aL, aM, aa, aN, aO, d, aP, aQ, aR, n, aS, t int32
	ab = m.G0
	c = ab - 32
	m.G0 = c
	u = l0 + 624
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = v << 5
	h = u + w
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((i-17)&255) <= 1 {
		goto f
	}
	B = 255
	C = (i&B - 25) & B
	if uint32(C) <= 81 {
		goto g
	}
	D = 0
h:
	E = i
	F = w
	f = D
i:
	k = 0
	q = l0 + 628
	ak = *(*int32)(unsafe.Add(a, uint32(F+q)))
	m.StepsLeft = b - 1
	al = Fn2679(m, l0, f, ak, l1, E&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(al == k)|base.B2i32(f == k) != 0 {
		t = k
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if G != 0 {
		goto j
	}
k:
	r = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto l
	}
	L = c + 12
	N = 0
	m.StepsLeft = b - 1
	as = Fn3359(m, r, L, N)
	a = m.M
	b = m.StepsLeft
	if as == N {
		goto d
	}
	O = L
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if at == 5 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = au + P
	av = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (av - P) & 3
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 16
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Q = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if Q != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ay = Fn3359(m, r, c+31, 1)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		d = g
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	U = az
o:
	if U&255 == 29 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aM + aa
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aN - aa) & 3
	m.StepsLeft = b - 1
	aO = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = aO
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	t = base.B2i32(d != 0)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return t
q:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 215, 0)
	a = m.M
	b = m.StepsLeft
	t = k
	goto c
r:
	aR = m.G0
	n = aR - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	m.StepsLeft = b - 1
	aS = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aS
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j&-268435456 == 268435456 {
		goto s
	}
	p = j & -268238848
	if p != 537001984 {
		goto t
	}
	e = 2
b:
	if e != ad-ac {
		goto u
	}
	z = i
v:
	A = v << 5
	ai = *(*int32)(unsafe.Add(a, uint32(u+A)+16))
	E = z
	F = A
	f = ai
	goto i
s:
	o = j & 268435455
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+276))
	if uint32(y) <= uint32(o) {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)+272))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e = ag
	goto b
w:
	e = 3
	goto b
t:
	if p == 536936448 {
		e = 1
		goto b
	}
	if p != 536870912 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j&65535*12)+uint32(_consts[23])))
	e = ah
	goto b
u:
	z = 126
	goto v
g:
	aj = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[24])))
	D = aj
	goto h
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int32)(unsafe.Add(a, uint32(q+an<<5)))
	l = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ap == 0 {
		goto y
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != 0 {
		l = H
		goto x
	}
	goto k
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aq == f {
		goto q
	}
	goto z
l:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (ar + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	O = l0 + K<<5 + 624
	goto m
n:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q - R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = (ax + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(T)
	U = T
	goto o
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aA != 0 {
		goto A
	}
	W = 0
	m.StepsLeft = b - 1
	aC = Fn3359(m, r, c+30, W)
	a = m.M
	b = m.StepsLeft
	if aC == W {
		d = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aD + X
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aE - X) & 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	Y = aF
B:
	if Y&255 == 101 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if aH&1 == 0 {
		goto D
	}
e:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 240, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aB+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(V)
	Y = V
	goto B
C:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 239, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = g
	goto a
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aK = *(*int32)(unsafe.Add(a, uint32(q+aJ<<5)))
	m.StepsLeft = b - 1
	aL = Fn2915(m, l0, aK, l1, 0)
	a = m.M
	b = m.StepsLeft
	d = aL
	goto a
D:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if aI&64 == 0 {
		goto E
	}
	goto e
	goto e
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, d, o, F, Z, aa, ab, ac, aU, G, ad, b, aV, aW, H, h int32
	var ae, g, aX, p, q, af, ag, aY, i, j, aZ, r, s, a0, a1, ah int32
	var a2, t, a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, bd, v, w int32
	var be, bf, bg, k, bh, ai, aj, ak, bi, l, bj, I, J, x, bk, bl int32
	var y, K, L, N, bm, bn, O, bo, n, P, al, Q, am, R, an, S int32
	var ao, T, bp, ap, aq, ar, as, at, au, e, f, bq, av, br, aw, bs int32
	var ax, bt, ay, bu, az, bv, aA, bw, aB, bx, aC, aD, aE, aF, by, aG int32
	var aH, aI, bz, aJ, U, aK, aL, bA, V, W, X, Y, aM, bB, bC, bD int32
	var aN, bE, aO, bF, aP, aQ, bG, bH, bI, bJ, bK, z, A, bL, bM, B int32
	var bN, bO, bP, bQ, bR, bS, C, bT, bU, bV, bW, bX, D, E, bY, aR int32
	var aS int64
	aT = m.G0
	d = aT - 80
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 25769803776
	aa = d + 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac&256 == 0 {
		goto p
	}
q:
	G = int32(uint32(ac&4096) >> 12)
r:
	ad = F + 8
	b = d + 4
	aV = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if l2 != aV {
		goto s
	}
	H = 1
t:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if ae != 0 {
		goto u
	}
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(a1)
	ah = h + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah + a2<<4
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(H)
	if H != 0 {
		goto a
	}
	t = base.B2i32(ae == 0)
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t&1 != 0 {
		goto w
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 == a7 {
		goto a
	}
y:
	m.StepsLeft = c - 1
	a8 = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if a8 != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if u == 1 {
		goto z
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ba == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = bb + 16
	w = bc + 4
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if uint32(bd) <= uint32(v) {
		t = u
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(be) <= 1 {
		v = v + 16
		w = w + 4
		goto B
	}
	t = u
	goto c
p:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if aU&64 == 0 {
		G = 1
		goto r
	}
	goto q
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	H = base.B2i32(o+60 == l2) & base.B2i32(aW != 0)
	goto t
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bf == 0 {
		goto C
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != bj {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if I != 0 {
		goto F
	}
	aE = 0
G:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aF)
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(aF)
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aa != aR {
		goto H
	}
I:
	m.G0 = d + 80
	m.StepsLeft = c
	return
u:
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if g != 0 {
		goto J
	}
	p = 0
K:
	q = g + p<<2
	af = q + p<<4
	ag = 0
	if g == ag {
		r = ag
		s = q
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(aY) {
		goto L
	}
	i = p<<2 + g + 16
	j = g + 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(af) <= uint32(i) {
		r = j
		s = i
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aZ) < 2 {
		i = i + 16
		j = j + 4
		goto M
	}
	r = j
	s = i
d:
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = 0
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = 0
	goto v
J:
	p = int32(1) << (uint(32-aX) % 32)
	goto K
L:
	r = g
	s = q
	goto d
a:
	goto i
A:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto N
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a3 != a4 {
		goto y
	}
	goto a
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 16
	t = u
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
e:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aM == bB {
		goto P
	}
	aN = aM
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if Y != 0 {
		goto R
	}
	aO = 0
S:
	*(*int32)(unsafe.Add(a, uint32(bE+aN<<2))) = X | aO
	bF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bF + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aQ == aP {
		goto T
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = bI + 16
	A = bJ + 4
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if uint32(bK) <= uint32(z) {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bL) < 2 {
		z = z + 16
		A = A + 4
		goto U
	}
k:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bM != 0 {
		goto b
	}
	B = aQ
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B&1 != 0 {
		goto V
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bP == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ == bR {
		goto b
	}
W:
	m.StepsLeft = c - 1
	bS = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if bS != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if C == 1 {
		goto X
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bU == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = bV + 16
	E = bW + 4
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if uint32(bX) <= uint32(D) {
		B = C
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bY) <= 1 {
		D = D + 16
		E = E + 4
		goto Y
	}
	B = C
	goto g
h:
	X = V | 1073741824
	Y = W
	goto e
l:
	if U != 0 {
		goto Z
	}
	aL = aK
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	V = bA
	W = base.B2i32(aJ&255 == 10)
	goto h
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if G != 0 {
		goto ab
	}
	aH = base.B2i32(aG&255 == 10)
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	if bz != 0 {
		V = aI
		W = aH
		goto h
	}
	X = aI
	Y = aH
	goto e
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bg == 0 {
		goto ac
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == bh {
		goto E
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if G != 0 {
		goto ad
	}
	aj = base.B2i32(ai&255 == 10)
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	if bi != 1 {
		X = ak
		Y = aj
		goto e
	}
	V = ak
	W = aj
	goto h
ac:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aJ = ai
	U = k
	aK = 0
	goto l
F:
	J = I << 2
	x = J + 8
	bk = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if uint32(bk) < uint32(x) {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if y == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(y)+4))
	L = (0-K)&7 + K
	N = L + x
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bm) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	if L != 0 {
		n = L
		goto n
	}
m:
	m.StepsLeft = c - 1
	bn = Fn2611(m, ad, x)
	a = m.M
	c = m.StepsLeft
	O = bn
af:
	if O != 0 {
		n = O
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(bo)
	goto j
n:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	P = n + 8
	if J != 0 {
		goto ag
	}
ah:
	al = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if al == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	am = al << 2
	R = am - 4
	an = 28
	if R&an == an {
		goto ai
	}
	S = Q
	ao = 0 - (int32(uint32(R)>>2)+1)&7
	T = P
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	ap = 4
	aq = T + ap
	ar = S + ap
	as = ao + 1
	if as != 0 {
		S = ar
		ao = as
		T = aq
		goto aj
	}
	at = ar
	au = aq
ak:
	if uint32(R) < 28 {
		goto o
	}
	e = at
	f = au
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	av = 4
	br = *(*int32)(unsafe.Add(a, uint32(e+av)))
	*(*int32)(unsafe.Add(a, uint32(f+av))) = br
	aw = 8
	bs = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	*(*int32)(unsafe.Add(a, uint32(f+aw))) = bs
	ax = 12
	bt = *(*int32)(unsafe.Add(a, uint32(e+ax)))
	*(*int32)(unsafe.Add(a, uint32(f+ax))) = bt
	ay = 16
	bu = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	*(*int32)(unsafe.Add(a, uint32(f+ay))) = bu
	az = 20
	bv = *(*int32)(unsafe.Add(a, uint32(e+az)))
	*(*int32)(unsafe.Add(a, uint32(f+az))) = bv
	aA = 24
	bw = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(f+aA))) = bw
	aB = 28
	bx = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	*(*int32)(unsafe.Add(a, uint32(f+aB))) = bx
	aC = 32
	aD = e + aC
	if aD != Q+am {
		e = aD
		f = f + aC
		goto al
	}
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	aE = n
	goto G
ae:
	m.StepsLeft = c - 1
	bl = Fn2612(m, ad, x)
	a = m.M
	c = m.StepsLeft
	O = bl
	goto af
ag:
	base.MemoryFill(m, P, int32(0), J)
	goto ah
ai:
	at = Q
	au = P
	goto ak
ab:
	aJ = aG
	U = 0
	aK = l
	goto l
Z:
	aL = U
	goto aa
P:
	m.StepsLeft = c - 1
	bC = Fn2730(m, d+40, 1)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aN = bD
	goto Q
R:
	aO = -2147483648
	goto S
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + 16
	goto k
b:
	goto i
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bN != bO {
		goto W
	}
	goto b
X:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + 16
	B = C
	goto g
H:
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
	goto I
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, z, aC, R, A, S, aD, T, h, U, aE, aF, d, e, aG int32
	var c, aH, aI, aJ, aK, aL, V, aM, aN, aO, aP, W, aQ, k, aR, aS int32
	var g, B, X, aT, aU, aV, aW, aX, Y, aY, aZ, a0, C, a1, a2, Z int32
	var a3, a4, a5, a6, aa, ab, a7, ac, a8, a9, ba, bb, ad, bc, bd, be int32
	var bf, bg, bh, f, bi, ae, l, bj, bk, bl, bm, bn, n, bo, af, ag int32
	var D, ah, bp, o, E, ai, F, bq, br, bs, aj, bt, bu, bv, G, bw int32
	var p, q, ak, bx, by, bz, al, bA, bB, am, bC, bD, an, bE, ao, H int32
	var ap, bF, bG, bH, aq, bI, bJ, bK, I, bL, bM, r, s, ar, bN, bO int32
	var bP, bQ, bR, as, J, bS, bT, bU, at, bV, K, t, bW, bX, L, bY int32
	var i, N, au, bZ, b0, b1, av, b2, b3, aw, b4, ax, O, ay, b5, az int32
	var b6, b7, u, b8, b9, v, ca, cb, w, cc, P, aA, cd, aB, ce, cf int32
	var j, cg, x, ch, ci, cj int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if uint32(y) < uint32(Q) {
		goto n
	}
	b7 = m.G0
	u = b7 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	m.StepsLeft = b - 1
	b8 = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = b8
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
d:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+74)) = uint8(cj)
	goto b
o:
	cg = m.G0
	x = cg - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	m.StepsLeft = b - 1
	ch = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ch
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return j
e:
	j = 1
	goto c
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if uint32(aA) <= uint32(P) {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	aB = cd + P<<4
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ce - cf
	goto e
p:
	cb = m.G0
	w = cb - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	m.StepsLeft = b - 1
	cc = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cc
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b9 = m.G0
	v = b9 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	m.StepsLeft = b - 1
	ca = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ca
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	R = *(*int32)(unsafe.Add(a, uint32(aC+y<<2)))
	if -1879048192 <= R {
		goto r
	}
	T = z + 396
s:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 16 < uint32(h) {
		goto k
	}
	U = int32(1) << (uint(h) % 32)
	if U&412 == 0 {
		goto t
	}
	if l2 != 0 {
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if aE == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if aF == 0 {
		goto f
	}
	d = l0 + 32
	e = 0
	aG = m.G0
	c = aG - 48
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+420))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aK = Fn3369(m, aJ, c+8)
	a = m.M
	b = m.StepsLeft
	if aK == e {
		n = e
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aM&-3 != 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	W = int32(uint32(aP^-1)>>6) & 1
v:
	m.StepsLeft = b - 1
	aQ = Fn3006(m, aL, W, 1)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		n = e
		goto g
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR
	m.StepsLeft = b - 1
	aS = Fn3129(m, c+8, k)
	a = m.M
	b = m.StepsLeft
	if aS == k {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = B + 1
	if X < 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if B == aV {
		goto x
	}
	Y = X
y:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = 3
	*(*uint8)(unsafe.Add(a, uint32(aY+B))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	C = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = C
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(a1) < uint32(C) {
		goto z
	}
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a3&-3 != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6&64 != 0 {
		goto C
	}
	aa = 4
D:
	ab = aa
E:
	m.StepsLeft = b - 1
	a7 = Fn3006(m, a2, ab, 1)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		f = e
		goto a
	}
	ac = c + 8
	m.StepsLeft = b - 1
	a8 = Fn3130(m, ac)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		f = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ba = Fn2960(m, a9, 2)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		f = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 0
	m.StepsLeft = b - 1
	bc = Fn2960(m, bb, ad)
	a = m.M
	b = m.StepsLeft
	if bc == ad {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	bd = Fn3128(m, ac)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	be = Fn3380(m, d, aI)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn3376(m, d)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		f = e
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bh = Fn3370(m, bg)
	a = m.M
	b = m.StepsLeft
	f = bh
a:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bi == 0 {
		n = f
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ae != 0 {
		goto F
	}
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	n = f
g:
	m.G0 = c + 48
	if n != 0 {
		goto f
	}
	goto b
l:
	ax = 1
	if 9 < uint32(h) {
		j = ax
		goto c
	}
	if int32(1)<<(uint(h)%32)&924 != 0 {
		goto j
	}
	if h != 1 {
		j = ax
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if uint32(ay) <= uint32(O) {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	az = b5 + O<<4
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = b6 ^ -1
	goto e
k:
	if l2 != 0 {
		goto e
	}
	goto l
r:
	A = R & 268435455
	S = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if uint32(S) <= uint32(A) {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+152))
	T = aD + A*20 + 16
	goto s
H:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	au = N + 1
	if au < 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if N == bZ {
		goto I
	}
	av = au
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b3 = 217
	*(*uint8)(unsafe.Add(a, uint32(b2+N))) = uint8(b3)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(b4) < uint32(aw) {
		goto K
	}
L:
	if l2 != 0 {
		goto e
	}
	goto j
t:
	if h == 9 {
		goto H
	}
	if U&98304 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607835
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ag = 0
	if base.B2i32(af&4 == ag)|base.B2i32(af&49152 == ag) != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah != 0 {
		goto M
	}
	o = 0
N:
	if D == o {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = E + 1
	if ai < 0 {
		goto d
	}
	F = l1 + 12
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E == bq {
		goto O
	}
	aj = ai
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = 177
	*(*uint8)(unsafe.Add(a, uint32(bt+E))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	G = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = G
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(bw) < uint32(G) {
		goto Q
	}
R:
	if uint32(o) < uint32(D) {
		goto S
	}
T:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = H + 1
	if ap < 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H == bF {
		goto U
	}
	aq = ap
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = 226
	*(*uint8)(unsafe.Add(a, uint32(bI+H))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	I = bK - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = I
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(I) <= uint32(bL) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = I
h:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	r = bM ^ 211
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = s + 1
	if ar < 0 {
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == bP {
		goto X
	}
	as = ar
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = as
	J = r << 3
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[25]))))
	if bS&1 != 0 {
		goto Z
	}
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bU+s))) = uint8(r)
	at = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[26]))))
	if 0 <= at {
		t = at
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(bV+s)+1)))
	if 3 <= uint32(r-131) {
		goto ab
	}
	t = K + 3
i:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[27]))))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	L = bW + (bX - t)
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = L
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(bY) < uint32(L) {
		goto ac
	}
ad:
	i = 1
m:
	if l2 != 0 {
		j = i
		goto c
	}
	if i != 0 {
		goto l
	}
	j = i
	goto c
u:
	W = 0
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+74)) = uint8(aU)
	f = e
	goto a
x:
	m.StepsLeft = b - 1
	aW = Fn2959(m, g+12, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		f = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = aX + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = C
	goto A
B:
	ab = 3
	goto E
C:
	aa = 3
	goto D
F:
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+140))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(bj+bk<<2))) = ae
	bl = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = bl + 1
	goto G
M:
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	o = bp
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn11124(m, F, 1, 128)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = bs + 1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = G
	goto R
S:
	p = o
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = q + 4
	if ak < 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(bx-q) <= 3 {
		goto af
	}
	al = ak
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = al
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = 178
	*(*uint8)(unsafe.Add(a, uint32(bA+q))) = uint8(bB)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(bC) < uint32(am) {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = bD + q
	*(*uint16)(unsafe.Add(a, uint32(an)+1)) = uint16(p)
	bE = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(an+3))) = uint8(bE)
	ao = p + 1
	if D != ao {
		p = ao
		goto ae
	}
	goto T
af:
	m.StepsLeft = b - 1
	by = Fn11124(m, F, 4, 128)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = bz + 4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = am
	goto ai
U:
	m.StepsLeft = b - 1
	bG = Fn11124(m, F, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = bH + 1
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+74)) = uint8(bO)
	i = 0
	goto m
X:
	m.StepsLeft = b - 1
	bQ = Fn2959(m, l1+12, 1)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		bR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		as = bR + 1
		goto Y
	}
	i = 0
	goto m
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = bT + 1
	goto aa
ab:
	if r == 227 {
		t = K
		goto i
	}
	t = K + 2
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = L
	goto ad
I:
	m.StepsLeft = b - 1
	b0 = Fn11124(m, l1+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = b1 + 1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = aw
	goto L
}
func Fn3396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, d, h, j, A, an, ao, B, ap, aq, C, D, u, c, e int32
	var v, ar, k, as, E, at, F, au, G, av, H, l, aw, I, w, J int32
	var x, K, y, L, ax, N, O, P, Q, f, ay, g, az, aA, aB, aC int32
	var aD, aE, aF, R, aG, aH, S, aI, n, aJ, aK, aL, o, aM, T, aN int32
	var i, p, U, aO, aP, V, aQ, aR, W, X, aS, aT, aU, z, aV, q int32
	var aW, Y, aX, aY, r, aZ int32
	var a0, Z, aa, ab, a1, a2, ac, a3, a4, ad, ae, s, af, ag, ah, t int64
	var ai, aj, ak, a5, a6, a7 int64
	_, _, _, _ = aw, aG, aJ, aK
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if al&2 != 0 {
		goto d
	}
e:
	if uint32(l1) < 45 {
		goto f
	}
	aY = m.G0
	r = aY - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	m.StepsLeft = b - 1
	aZ = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aZ
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3487(m, am+832)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = *(*int32)(unsafe.Add(a, uint32(d+l1<<2)+392))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(j) < uint32(A) {
		goto g
	}
	if j == 0 {
		goto h
	}
	B = h + A
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aq)
i:
	C = h + j
	if C != 0 {
		Y = C
		goto a
	}
h:
	m.StepsLeft = b - 1
	D = Fn3394(m, d+208, l1, 1)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		Y = D
		goto a
	}
	u = m.G0
	c = u + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if base.B2i32(a0 == 0) == 0 {
		goto j
	}
k:
	F = e + 832
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(au)+68))
	av = *(*int32)(unsafe.Add(a, uint32(G)+112))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+3668)) = uint8(H)
	l = *(*int32)(unsafe.Add(a, uint32(G)+112))
	aw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+944))
	if I == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+940))
	J = I << 2
	x = J - 4
	K = 28
	if x&K != K {
		goto l
	}
	Q = w
m:
	if uint32(x) < 28 {
		goto b
	}
	f = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+2316)) = uint8(g)
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+2316)) = uint8(g)
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2316)) = uint8(g)
	aB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+2316)) = uint8(g)
	aC = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(aC)+2316)) = uint8(g)
	aD = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2316)) = uint8(g)
	aE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(aE)+2316)) = uint8(g)
	aF = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(aF)+2316)) = uint8(g)
	R = f + 32
	if R != w+J {
		f = R
		goto n
	}
b:
	aG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(int32(1))))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4092))
	if aH == 0 {
		goto o
	}
p:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 9223372036854775807
	n = u + -48
	m.StepsLeft = b - 1
	Fn3488(m, F, 1, n, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn3481(m, e+5376)
	a = m.M
	b = m.StepsLeft
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	aK = Fn3480(m, e+5696, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G0
	o = aL - 16
	m.G0 = o
	aM = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	T = Fn918(m, aM, 1, o+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	ai = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aj = 1000000000
	ak = base.I64_div_u_s(ai, aj)
	*(*int64)(unsafe.Add(a, uint32(n))) = ak
	a5 = ai - ak*aj
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(a5)
r:
	m.G0 = o + 16
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = a6 + a7*1000000000
s:
	if uint32(l1) < 45 {
		goto t
	}
	aV = m.G0
	q = aV - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+1736))
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = aX + 1
	m.StepsLeft = b
	return Y
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[28]))))
	ao = j + an
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ao)
	goto i
u:
	m.StepsLeft = b
	return z
j:
	v = u + -48
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	E = Fn918(m, as, 1, k+8)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aa = 1000000000
	ab = base.I64_div_u_s(Z, aa)
	*(*int64)(unsafe.Add(a, uint32(v))) = ab
	a1 = Z - ab*aa
	*(*uint32)(unsafe.Add(a, uint32(v)+8)) = uint32(a1)
w:
	m.G0 = k + 16
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+3624))
	ac = 9223372036854775807
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ad = a3 + a4*1000000000
	ae = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	s = ad - ae
	if uint64(ac) <= uint64(s) {
		goto x
	}
	af = s
y:
	if 0 < s {
		goto z
	}
	ag = s
A:
	if uint64(ae) < uint64(ad) {
		goto B
	}
	ah = ag
C:
	if ah <= a2 {
		goto s
	}
	goto k
v:
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at+40))) = E
	goto w
x:
	af = ac
	goto y
z:
	ag = int64(-9223372036854775807 - 1)
	goto A
B:
	ah = af
	goto C
l:
	y = w
	L = 0 - (int32(uint32(x)>>2)+1)&7
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+2316)) = uint8(N)
	O = y + 4
	P = L + N
	if P != 0 {
		y = O
		L = P
		goto D
	}
	Q = O
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(e)+4076)) = 4294967297
	goto p
q:
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(aN+40))) = T
	goto r
t:
	i = *(*int32)(unsafe.Add(a, uint32(d+l1<<2)+392))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if uint32(p) < uint32(U) {
		goto E
	}
	if p == 0 {
		goto F
	}
	V = i + U
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aR)
G:
	W = i + p
	if W != 0 {
		goto H
	}
F:
	m.StepsLeft = b - 1
	X = Fn3394(m, d+208, l1, 1)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+1736))
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = aS + 1
	z = X
c:
	m.G0 = c - -64
	goto u
I:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	m.StepsLeft = b - 1
	Fn6684(m, aU)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto c
H:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+1736))
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = aT + 1
	z = W
	goto c
E:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[28]))))
	aP = p + aO
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aP)
	goto G
}
func Fn3541(m *base.Module, l0 int32, l1 int32) {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, bz, I, J, K, L, bA, bB, N, O, P, bC, Q, bD, bE int32
	var l, R, S, T, U, bF, bG, V, W, X, bH, Y, bI, bJ, Z, aa int32
	var bK, n, bL, ab, ac, ad, ae, bM, bN, af, ag, ah, bO, ai, bP, d int32
	var bQ, bR, f, aj, bS, g, bT, bU, ak, bV, bW, al, am, bX, bY, bZ int32
	var w, b0, an, ao, ap, b1, b2, aq, ar, b3, b4, b5, b6, x, h, as int32
	var b7, b8, at, au, av, aw, b9, ca, ax, ay, az, cb, aA, cc, cd, y int32
	var aB, ce, cf, aC, cg, aD, ch, aE, z, i, aF, ci, cj, aG, aH, aI int32
	var aJ, ck, cl, aK, aL, aM, cm, aN, cn, co, A, aO, cp, cq, aP, cr int32
	var aQ, cs, B, o, aR, ct, cu, aS, aT, aU, aV, cv, cw, aW, aX, aY int32
	var cx, aZ, cy, cz, C, a0, cA, cB, a1, cC, a2, cD, a3, a4, cE, a5 int32
	var p, j, D, cF, E, s, t, a6, cG, a7, a8, cH, cI, a9, ba, q int32
	var bb, bc, cJ, bd, be, cK, cL, bf, F, bg, G, u, bh, cM, bi, bj int32
	var cN, cO, H, bk, bl, r, bm, bn, cP, bo, bp, cQ, cR, bq, k, cS int32
	var br, bs, bt, bu, cT, cU, bv, bw, bx, cV, by, cW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bD, bG, bI, bN, bP, bY, bZ, b2, b4, ca, cc, cl, cn, cw, cy
	_, _, _, _, _, _ = cI, cL, cO, cR, cU, cW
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
	I = int32(uint32(e) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = e&-1048576 | 64
	L = K + int32(uint32(e)>>6)&16380 - 256
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if J&bA != 0 {
		goto b
	}
	if bz == 2 {
		goto p
	}
	N = 1
	O = I&131071 + N
	P = K + int32(uint32(O)>>3)&32764 - 256
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	Q = N << (uint(O) % 32)
	if bC&Q != 0 {
		goto b
	}
	bD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(Q)))
q:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	R = int32(uint32(l) >> 3)
	S = int32(1) << (uint(R) % 32)
	T = l&-1048576 | 64
	U = T + int32(uint32(l)>>6)&16380 - 256
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if S&bF != 0 {
		goto j
	}
	if bE == 2 {
		goto r
	}
	V = 1
	W = R&131071 + V
	X = T + int32(uint32(W)>>3)&32764 - 256
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	Y = V << (uint(W) % 32)
	if bH&Y != 0 {
		goto j
	}
	bI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(Y)))
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if Z != 0 {
		goto t
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aa) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, aa)
	a = m.M
	b = m.StepsLeft
j:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bK&16 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if n == 0 {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ab = int32(uint32(n) >> 3)
	ac = int32(1) << (uint(ab) % 32)
	ad = n&-1048576 | 64
	ae = ad + int32(uint32(n)>>6)&16380 - 256
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if ac&bM != 0 {
		goto b
	}
	if bL == 2 {
		goto v
	}
	af = 1
	ag = ab&131071 + af
	ah = ad + int32(uint32(ag)>>3)&32764 - 256
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	ai = af << (uint(ag) % 32)
	if bO&ai != 0 {
		goto b
	}
	bP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(ai)))
w:
	m.StepsLeft = b - 1
	Fn3549(m, l0, n)
	a = m.M
	b = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto x
	}
y:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch b6 {
	case 0:
		goto z
	case 1, 16:
		a3 = 8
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
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	br = int32(uint32(k) >> 3)
	bs = int32(1) << (uint(br) % 32)
	bt = k&-1048576 | 64
	bu = bt + int32(uint32(k)>>6)&16380 - 256
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)))))
	if bs&cT != 0 {
		goto k
	}
	if cS == 2 {
		goto F
	}
	bv = 1
	bw = br&131071 + bv
	bx = bt + int32(uint32(bw)>>3)&32764 - 256
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	by = bv << (uint(bw) % 32)
	if cV&by != 0 {
		goto k
	}
	cW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bx))), base.Ui32(by)))
	c = k
	goto l
G:
	m.StepsLeft = b
	return
p:
	bB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(J)))
	goto q
r:
	bG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(S)))
	goto s
t:
	m.StepsLeft = b - 1
	Fn3538(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	bN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(ac)))
	goto w
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	bR = m.G0
	f = bR - 16
	m.G0 = f
	if d&1048575 == 0 {
		goto H
	}
	w = d & -1048576
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w|int32(uint32(d)>>17)&4)+192))))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+152))))
	if int32(uint32(b0)>>(uint(int32(uint32(d)>>14))%32))&1 != 0 {
		goto I
	}
	if an != 0 {
		goto c
	}
	aq = int32(1) << (uint(int32(uint32(d)>>12)) % 32)
	ar = w + int32(uint32(d)>>15)&28
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+20))))
	if aq&b3 != 0 {
		goto c
	}
	b4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ar+20))), base.Ui32(aq)))
c:
	m.G0 = f + 16
	goto y
J:
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5+40))) = ak
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aj)
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+996)+8))
	m.StepsLeft = b - 1
	g = Fn3405(m, bS+6328, d, f+8)
	a = m.M
	b = m.StepsLeft
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if bT != 0 {
		goto K
	}
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if bV != 0 {
		goto c
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g&-1048576)+152))))
	if bW != 0 {
		goto n
	}
	al = int32(1) << (uint(int32(uint32(g)>>4)) % 32)
	am = g&-16384 | int32(uint32(g)>>7)&124
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if al&bX != 0 {
		goto n
	}
	bY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(am))), base.Ui32(al)))
n:
	bZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto c
K:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ak = Fn1046(m, bU)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto J
	}
	goto L
I:
	if an != 0 {
		goto c
	}
	ao = int32(1) << (uint(int32(uint32(d)>>4)) % 32)
	ap = d&-16384 | int32(uint32(d)>>7)&124
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if ao&b1 != 0 {
		goto c
	}
	b2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ap))), base.Ui32(ao)))
	goto c
o:
	if F == 0 {
		goto f
	}
	G = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bg+G<<2)))
	bh = u & -1048576
	cM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cM != 0 {
		goto d
	}
	bi = int32(1) << (uint(int32(uint32(u)>>3)) % 32)
	bj = bh + int32(uint32(u)>>6)&16380 - 192
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if bi&cN != 0 {
		goto d
	}
	cO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bj))), base.Ui32(bi)))
	H = u & -4
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if bk&16 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, H)
	a = m.M
	b = m.StepsLeft
d:
	bq = G + 1
	if bq != F {
		G = bq
		goto M
	}
	goto f
e:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cF != 0 {
		F = D
		bg = j
		goto o
	}
	if D == 0 {
		goto f
	}
	E = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+E<<2)))
	t = s & -4
	if t == 0 {
		goto a
	}
	a6 = s & -1048576
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cG != 0 {
		goto a
	}
	a7 = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	a8 = a6 + int32(uint32(s)>>6)&16380 - 192
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	if a7&cH != 0 {
		goto a
	}
	cI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a8))), base.Ui32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a9&16 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, t)
	a = m.M
	b = m.StepsLeft
a:
	bf = E + 1
	if bf != D {
		E = bf
		goto O
	}
	goto f
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	p = a5
	j = a5 + 16
	goto e
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = cE
	bg = a3 + a4
	goto o
B:
	a3 = 16
	goto m
E:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aR = o & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ct != 0 {
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aS = int32(uint32(o) >> 3)
	aT = int32(1) << (uint(aS) % 32)
	aU = aR - -64
	aV = aU + int32(uint32(o)>>6)&16380 - 256
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if aT&cv != 0 {
		goto g
	}
	if cu == 2 {
		goto Q
	}
	aW = 1
	aX = aS&131071 + aW
	aY = aU + int32(uint32(aX)>>3)&32764 - 256
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	aZ = aW << (uint(aX) % 32)
	if cx&aZ != 0 {
		goto g
	}
	cy = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aY))), base.Ui32(aZ)))
R:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cz) < uint32(C+1) {
		goto S
	}
	a1 = C
T:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(cC+a1<<2))) = o | a2
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cD + a2
U:
	p = B
	j = B + 24
	goto e
D:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if i != 0 {
		goto V
	}
W:
	p = z
	j = z + 32
	goto e
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aE
	j = aE + 8
	goto e
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if h != 0 {
		goto X
	}
Y:
	p = x
	j = x + 24
	goto e
X:
	as = h & -1048576
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if b7 != 0 {
		goto h
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	at = int32(uint32(h) >> 3)
	au = int32(1) << (uint(at) % 32)
	av = as - -64
	aw = av + int32(uint32(h)>>6)&16380 - 256
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if au&b9 != 0 {
		goto h
	}
	if b8 == 2 {
		goto Z
	}
	ax = 1
	ay = at&131071 + ax
	az = av + int32(uint32(ay)>>3)&32764 - 256
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	aA = ax << (uint(ay) % 32)
	if cb&aA != 0 {
		goto h
	}
	cc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(aA)))
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cd) < uint32(y+1) {
		goto ab
	}
	aC = y
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(cg+aC<<2))) = h | aD
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ch + aD
ad:
	goto Y
h:
	goto ad
Z:
	ca = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aw))), base.Ui32(au)))
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn3529(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto h
ab:
	aB = 0
	m.StepsLeft = b - 1
	ce = Fn3528(m, l0+36, int32(1)<<(uint(aB-base.I32_clz(y))%32))
	a = m.M
	b = m.StepsLeft
	if ce == aB {
		goto ae
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aC = cf
	goto ac
V:
	aF = i & -1048576
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ci != 0 {
		goto i
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aG = int32(uint32(i) >> 3)
	aH = int32(1) << (uint(aG) % 32)
	aI = aF - -64
	aJ = aI + int32(uint32(i)>>6)&16380 - 256
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	if aH&ck != 0 {
		goto i
	}
	if cj == 2 {
		goto af
	}
	aK = 1
	aL = aG&131071 + aK
	aM = aI + int32(uint32(aL)>>3)&32764 - 256
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	aN = aK << (uint(aL) % 32)
	if cm&aN != 0 {
		goto i
	}
	cn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(aN)))
ag:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(co) < uint32(A+1) {
		goto ah
	}
	aP = A
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(cr+aP<<2))) = i | aQ
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cs + aQ
aj:
	goto W
i:
	goto aj
af:
	cl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aJ))), base.Ui32(aH)))
	goto ag
ak:
	m.StepsLeft = b - 1
	Fn3529(m, l0, i)
	a = m.M
	b = m.StepsLeft
	goto i
ah:
	aO = 0
	m.StepsLeft = b - 1
	cp = Fn3528(m, l0+36, int32(1)<<(uint(aO-base.I32_clz(A))%32))
	a = m.M
	b = m.StepsLeft
	if cp == aO {
		goto ak
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = cq
	goto ai
g:
	goto U
Q:
	cw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aV))), base.Ui32(aT)))
	goto R
al:
	m.StepsLeft = b - 1
	Fn3529(m, l0, o)
	a = m.M
	b = m.StepsLeft
	goto g
S:
	a0 = 0
	m.StepsLeft = b - 1
	cA = Fn3528(m, l0+36, int32(1)<<(uint(a0-base.I32_clz(C))%32))
	a = m.M
	b = m.StepsLeft
	if cA == a0 {
		goto al
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a1 = cB
	goto T
P:
	if a9&32 == 0 {
		goto a
	}
	ba = t
am:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if bb&16 == 0 {
		goto a
	}
	bc = q & -1048576
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cJ != 0 {
		goto a
	}
	bd = int32(1) << (uint(int32(uint32(q)>>3)) % 32)
	be = bc + int32(uint32(q)>>6)&16380 - 192
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if bd&cK != 0 {
		goto a
	}
	cL = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(be))), base.Ui32(bd)))
	if bb&32 != 0 {
		ba = q
		goto am
	}
	goto a
N:
	if bk&32 == 0 {
		goto d
	}
	bl = H
an:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if bm&16 == 0 {
		goto d
	}
	bn = r & -1048576
	cP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cP != 0 {
		goto d
	}
	bo = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	bp = bn + int32(uint32(r)>>6)&16380 - 192
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	if bo&cQ != 0 {
		goto d
	}
	cR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bp))), base.Ui32(bo)))
	if bm&32 != 0 {
		bl = r
		goto an
	}
	goto d
k:
	goto G
F:
	cU = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bu))), base.Ui32(bs)))
	c = k
	goto l
}
func Fn3675(m *base.Module, l0 int32, l1 int32) {
	var g uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, v, a3, c, e, w, i, ah, a4, ai, aj, j, a5, ak, al, am int32
	var an, x, y, z, A, B, a6, C, k, a7, D, E, a8, ao, F, ap int32
	var a9, ba, bb, bc, aq, bd, h, be, bf, bg, bh, ar, bi, bj, as, d int32
	var at, l, G, bk, H, n, au, bl, av, aw, o, bm, ax, ay, az, aA int32
	var I, J, K, aB, L, bn, N, p, bo, O, P, bp, aC, aD, bq, br int32
	var aE, Q, bs, f, R, q, aF, bt, aG, aH, r, bu, aI, aJ, aK, aL int32
	var S, T, U, V, W, bv, X, s, bw, Y, Z, bx, aM, aa, aN, by int32
	var bz, bA, bB, aO, bC, aP, aQ, bD, bE, bF, aR, aS, aT, bG, aU, bH int32
	var bI, aV, bJ, bK, aW, bL, bM, bN, bO, ab, bP, bQ, aX, bR, aY, bS int32
	var aZ, bT, bU, a0, bV, bW, a1, bX, bY, bZ, b0, ac, b1, b2, a2, b3 int32
	var ad, t, u, ae, af int64
	_, _, _, _, _, _, _ = a7, bo, bw, bP, bR, b1, b3
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ag == 0 {
		goto n
	}
	v = ag
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = *(*int32)(unsafe.Add(a, uint32(a3+v<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = i & 128
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = i & 15
	if ai == w {
		y = w
		z = w
		goto a
	}
	aj = m.G1
	j = aj + 52
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a5 != ak&1073741823 {
		D = 63
		goto b
	}
	if i&3 != 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al - 1
	E = 0
p:
	if E != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a8 != 0 {
		goto r
	}
s:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	bg = 65281
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf
	base.MemoryFill(m, c - -64, h, int32(16192))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 252
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bh == 1 {
		goto t
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = u
	ae = -1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 1152921504606846975
	as = 252
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 252
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	at = Fn1044(m, d+4472)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1953789045
	*(*int64)(unsafe.Add(a, uint32(c))) = -8391460049216894069
	G = *(*int32)(unsafe.Add(a, uint32(l)+2936))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if G != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l)+2936)) = c
	bk = *(*int32)(unsafe.Add(a, uint32(l)+2940))
	*(*int32)(unsafe.Add(a, uint32(l)+2940)) = bk + 1
	H = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	au = n & 128
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	av = n & 15
	if av == H {
		J = H
		K = H
		goto c
	}
	aw = m.G1
	o = aw + 52
	bm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if bm != ax&1073741823 {
		O = 63
		goto d
	}
	if n&3 != 1 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if ay == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = ay - 1
	P = 0
y:
	if P != 0 {
		aT = P
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = Fn1044(m, bp)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aD != 0 {
		v = aD
		goto o
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aE != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
j:
	aZ = 8530256
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+40)))
	m.StepsLeft = b - 1
	a0 = Fn927(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, _consts[44]))
	if bV < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bW = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a1 = bW
D:
	bX = *(*int32)(unsafe.Add(a, _consts[45]))
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bZ == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	b0 = Fn1018(m, aZ)
	a = m.M
	b = m.StepsLeft
	ac = 25925896
	m.StepsLeft = b - 1
	b1 = Fn985(m, aZ, b0, 1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ac)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	b2 = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = 25925896
	m.StepsLeft = b - 1
	b3 = Fn985(m, a0, b2, 1, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bY
	*(*int32)(unsafe.Add(a, _consts[45])) = bX
	if base.B2i32(a1 == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(bS+40))) = aY
	goto j
l:
	aU = 8530192
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH+40)))
	m.StepsLeft = b - 1
	aV = Fn927(m, bI)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if bJ < 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aW = bK
I:
	bL = *(*int32)(unsafe.Add(a, _consts[45]))
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bN == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bO = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	bP = Fn985(m, aU, bO, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ab)
	a = m.M
	b = m.StepsLeft
J:
	m.StepsLeft = b - 1
	bQ = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = 25925896
	m.StepsLeft = b - 1
	bR = Fn985(m, aV, bQ, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bM
	*(*int32)(unsafe.Add(a, _consts[45])) = bL
	if base.B2i32(aW == 0) == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG+40))) = aT
	goto l
z:
	aY = aC
	goto k
v:
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br+40))) = at
	goto j
M:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(bq+40))) = E
	goto l
b:
	E = D
	goto p
a:
	A = e + 4
O:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(B), base.Ui32(y)))
	if B != a6 {
		goto O
	}
	C = 0
	if base.B2i32(ai == C)|base.B2i32(ah == C) == C {
		goto P
	}
Q:
	k = 0
	if base.B2i32(a4 == k)&base.B2i32(k <= B) != 0 {
		D = k
		goto b
	}
	a7 = base.AtomicNotify(m, A, int32(0), int32(1))
	D = k
	goto b
g:
	if ah != 0 {
		goto R
	}
S:
	am = ak << 1 & (i << 29) >> 31 & 2147483647
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	if x == aj+124 {
		y = am
		z = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x-4))) = an
	y = am
	z = j
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = e + 16
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = 0
	goto Q
r:
	ao = 0
	F = ao
	ap = ao
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+F)))
	bb = *(*int32)(unsafe.Add(a, _consts[49]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+324))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, ba)
	a = m.M
	b = m.StepsLeft
	aq = ap + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) < uint32(bd) {
		F = F + 4
		ap = aq
		goto T
	}
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	bi = base.I32_rem_u_s(c+16384, ar)
	if bi != 0 {
		goto N
	}
	bj = base.I32_rem_u_s(int32(1032192), ar)
	if bj != 0 {
		goto M
	}
	ad = -1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = 1152921504606846975
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = t
	as = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = c
	goto x
d:
	P = O
	goto y
c:
	aB = d + 4476
U:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	bn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aB))), base.Ui32(L), base.Ui32(J)))
	if L != bn {
		goto U
	}
	N = 0
	if base.B2i32(av == N)|base.B2i32(au == N) == N {
		goto V
	}
W:
	p = 0
	if base.B2i32(bl == p)&base.B2i32(p <= L) != 0 {
		O = p
		goto d
	}
	bo = base.AtomicNotify(m, aB, int32(0), int32(1))
	O = p
	goto d
h:
	if au != 0 {
		goto X
	}
Y:
	az = ax << 1 & (n << 29) >> 31 & 2147483647
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	if I == aw+124 {
		J = az
		K = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = aA
	J = az
	K = o
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = d + 4488
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto W
Z:
	aY = aR
	goto k
aa:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = aE
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	af = *(*int64)(unsafe.Add(a, uint32(bs+Q<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Q - 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = q & 128
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = q & 15
	if aG == R {
		T = R
		U = R
		goto e
	}
	aH = m.G1
	r = aH + 52
	bu = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bu != aI&1073741823 {
		Y = 63
		goto f
	}
	if q&3 != 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aJ == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aJ - 1
	Z = 0
ae:
	if Z != 0 {
		aT = Z
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	if 4294967296 <= uint64(af) {
		goto ah
	}
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aR = Fn1044(m, bF)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aS != 0 {
		Q = aS
		goto ad
	}
	goto B
f:
	Z = Y
	goto ae
e:
	V = f + 4
aj:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	bv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(W), base.Ui32(T)))
	if W != bv {
		goto aj
	}
	X = 0
	if base.B2i32(aG == X)|base.B2i32(aF == X) == X {
		goto ak
	}
al:
	s = 0
	if base.B2i32(bt == s)&base.B2i32(s <= W) != 0 {
		Y = s
		goto f
	}
	bw = base.AtomicNotify(m, V, int32(0), int32(1))
	Y = s
	goto f
m:
	if aF != 0 {
		goto am
	}
an:
	aK = aI << 1 & (q << 29) >> 31 & 2147483647
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	if S == aH+124 {
		T = aK
		U = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S-4))) = aL
	T = aK
	U = r
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = f + 16
	goto an
ak:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
	goto al
af:
	aM = 0
	aa = aM
	aN = aM
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+aa)))
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+324))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, bz)
	a = m.M
	b = m.StepsLeft
	aO = aN + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aO) < uint32(bC) {
		aa = aa + 4
		aN = aO
		goto ao
	}
	goto ag
ah:
	aP = base.I32_wrap_i64(af)
	if aP == 0 {
		goto ac
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	bD = base.I32_rem_u_s(aP, aQ)
	if bD != 0 {
		goto ab
	}
	bE = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(af)>>32)), aQ)
	if bE != 0 {
		goto aa
	}
	goto ai
H:
	aW = 0
	goto I
K:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto L
C:
	a1 = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn3759(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, aA, aB, aC, y, f, W, X, o, Y, aD, p, j, aE int32
	var Z, aF, q, aG, aa, ab, z, aH, A, aI, aJ, ac, aK, aL, aM, aN int32
	var B, aO, aP, ad, ae, d, aQ, aR, aS, C, af, ag, aT, aU, aV, D int32
	var E, ah, r, ai, aW, s, F, aX, aj, aY, aZ, G, ak, al, am, H int32
	var a0, a1, e, I, an, ao, t, ap, a2, u, J, a3, aq, a4, a5, a6 int32
	var K, ar, a7, L, a8, a9, ba, bb, bc, k, bd, N, as, be, v, bf int32
	var O, bg, bh, P, bi, bj, bk, l, w, Q, bl, at, au, av, g, aw int32
	var ax, bm, bn, bo, bp, bq, br, bs, ay, bt, R, az, bu, n, S, bv int32
	var bw, T, bx, x, by, U, bz, V, bA, bB int32
	_, _, _, _, _ = aK, bc, bh, bj, bB
	h = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(h)
	aA = 259
	*(*uint16)(unsafe.Add(a, uint32(c)+61)) = uint16(aA)
	aB = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25400140
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if y == h {
		goto f
	}
	f = y
	W = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	o = *(*int32)(unsafe.Add(a, uint32(f)+1752))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+1756))
	if Y != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = o
	ab = aD
	z = W
p:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	A = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if A != 0 {
		goto q
	}
r:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	aK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aL != 0 {
		goto s
	}
t:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bb)+3188)), base.Ui32(int32(1))))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if k == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+1756))
	if bd != 0 {
		P = k
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if N == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)+196))
	be = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if as != be {
		goto b
	}
	v = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+1756))
	if bf != 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if O == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+196))
	if bg == as {
		v = O
		goto u
	}
b:
	bh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
a:
	bB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	m.G0 = c - -64
	m.StepsLeft = b
	return
o:
	p = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if aE != 0 {
		goto x
	}
	q = p + 4
	if base.B2i32(uint32(o) <= uint32(q))&base.B2i32(uint32(q) < uint32(o+Y<<2)) != 0 {
		p = q
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+60))
	aa = q
	ab = j
	z = aG
	goto p
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	goto f
q:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+196))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	if aI == aJ {
		f = A
		W = z
		goto n
	}
	goto r
g:
	bi = *(*int32)(unsafe.Add(a, uint32(P)+1752))
	bj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	bk = m.G1
	l = P
	w = bi
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bk+160)))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 4
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+96))
	av = at + 92
	if au != av {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bl
	R = w + 4
	az = *(*int32)(unsafe.Add(a, uint32(l)+1752))
	if uint32(az) <= uint32(R) {
		goto A
	}
B:
	n = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if n == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+196))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+196))
	if S != bv {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+1756))
	if bw != 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if T == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)+196))
	if bx != S {
		goto a
	}
	x = T
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)+1756))
	if by != 0 {
		V = x
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if U == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)+196))
	if bz == S {
		x = U
		goto D
	}
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aM = m.G1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aN == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(aM+160)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 4
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)))
	ae = i + -28
	m.StepsLeft = b - 1
	Fn5653(m, ad+664, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5654(m, ad+744, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aO
	d = i + -60
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aQ != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto t
c:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ba != 0 {
		goto F
	}
	goto H
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aR == 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aS + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	if uint32(ag) <= uint32(C) {
		goto J
	}
K:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aV + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(E)+1752))
	if uint32(D) < uint32(ah) {
		goto k
	}
	r = D
	ai = ah
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)+1756))
	if uint32(ai+aW<<2) <= uint32(r) {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	F = *(*int32)(unsafe.Add(a, uint32(s)+60))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	aj = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(aj) <= uint32(F) {
		goto M
	}
N:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aZ)
	G = r + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(E)+1752))
	if uint32(ak) <= uint32(G) {
		r = G
		ai = ak
		goto L
	}
k:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(am)+192))
	if H == al {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+196))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+196))
	if a0 != a1 {
		goto j
	}
	e = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	I = *(*int32)(unsafe.Add(a, uint32(e)+1752))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(e)+1752))
	if uint32(I) < uint32(ao) {
		goto d
	}
	t = I
	ap = ao
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+1756))
	if uint32(ap+a2<<2) <= uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)+60))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if uint32(J) < uint32(aq) {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if uint32(aq+a4<<2) <= uint32(J) {
		goto l
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a5)
	goto c
e:
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(af)+64))
	if uint32(C) < uint32(ag+aT<<2) {
		goto e
	}
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if uint32(F) < uint32(aj+aY<<2) {
		goto e
	}
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
d:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a7)
	L = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if L != 0 {
		goto R
	}
S:
	goto Q
l:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a6)
	K = t + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ar = *(*int32)(unsafe.Add(a, uint32(e)+1752))
	if uint32(ar) <= uint32(K) {
		t = K
		ap = ar
		goto P
	}
	goto d
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+196))
	if a8 == a9 {
		e = L
		goto O
	}
	goto S
v:
	P = v
	goto g
y:
	g = au
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bm)
	if ax == 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, i+-28, i+-60, 8538110)
	a = m.M
	b = m.StepsLeft
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(br)
	if bq != 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bt
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
m:
	if aw != av {
		g = aw
		goto T
	}
	goto z
U:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bn)
	goto m
A:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+1756))
	if uint32(R) < uint32(az+bu<<2) {
		w = R
		goto h
	}
	goto B
i:
	bA = *(*int32)(unsafe.Add(a, uint32(V)+1752))
	l = V
	w = bA
	goto h
C:
	V = n
	goto i
}
func Fn3879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, X, Y, Z, aa, v, f, w, ab, x, y, i, j, ac int32
	var z, aH, A, c, aI, ad, aJ, aK, B, C, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, k, D, aT, aU, ae, l, E, n, d, g, aV, F, aW, af int32
	var G, aX, ag, ah, aY, H, ai, aZ, aj, a0, ak, I, al, am, an, ao int32
	var J, ap, aq, a1, K, L, ar, o, as, N, a2, O, P, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, p, Q, bb, q, R, at, r, e, h, bc, S int32
	var bd, au, T, be, av, aw, bf, U, ax, bg, ay, bh, az, aA, aB, aC int32
	var V, aD, aE, aF, aG, W int32
	s = 1
	if l1 != s {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 20 {
		L = s
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto r
	}
	if 53687091 < uint32(f) {
		goto a
	}
	w = 1
	ab = f * 40
	x = f
	y = v
	i = f<<(uint(w)%32) | base.B2i32(19 < uint32(w<<(uint(0-base.I32_clz(ab-w))%32)-ab))
h:
	j = i * 20
	m.StepsLeft = b - 1
	ac = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		ae = x
		l = y
		E = ac
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&1 != 0 {
		goto s
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(aH)
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return W
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	W = 1
	goto b
g:
	ar = 20
	o = L * ar
	m.StepsLeft = b - 1
	as = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto t
	}
	q = ar
	R = as
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == 0 {
		goto k
	}
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = r + R
	h = q + r
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	S = 4
	bd = *(*int32)(unsafe.Add(a, uint32(h+S)))
	*(*int32)(unsafe.Add(a, uint32(e+S))) = bd
	au = 12
	T = h + au
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(e+au))) = be
	av = 16
	aw = h + av
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(e+av))) = bf
	U = h + 8
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if ax == S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ax
	az = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = az
	*(*int32)(unsafe.Add(a, uint32(U))) = 4
	*(*int32)(unsafe.Add(a, uint32(T))) = az
l:
	aA = r + 20
	if uint32(q+aA) < uint32(q+at*20) {
		r = aA
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aB == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = aC
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if aD != 4 {
		goto y
	}
z:
	aE = V + 20
	if uint32(aE) < uint32(aC+aB*20) {
		V = aE
		goto x
	}
k:
	aF = R
	aG = L
	goto j
i:
	if ae == 0 {
		K = l
		goto m
	}
	n = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = n + E
	g = l + n
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	F = 4
	aW = *(*int32)(unsafe.Add(a, uint32(g+F)))
	*(*int32)(unsafe.Add(a, uint32(d+F))) = aW
	af = 12
	G = g + af
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d+af))) = aX
	ag = 16
	ah = g + ag
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d+ag))) = aY
	H = g + 8
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if ai == F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ai
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ak
	*(*int32)(unsafe.Add(a, uint32(H))) = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 20
	an = I + al*am
	ao = n + am
	if uint32(l+ao) < uint32(an) {
		n = ao
		goto A
	}
	if al == 0 {
		goto C
	}
	J = I
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if ap != 4 {
		goto E
	}
F:
	aq = J + 20
	if uint32(aq) < uint32(an) {
		J = aq
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = a1
m:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	aF = E
	aG = i
	goto j
s:
	B = 0
	C = z & -2
	aL = *(*int32)(unsafe.Add(a, uint32(C)+112))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+968))
	if aP != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aL+832)
	a = m.M
	b = m.StepsLeft
	switch B {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A&1 != 0 {
		goto J
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+74)) = uint8(aK)
	m.StepsLeft = b
	return 0
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = l1 + t
	if base.B2i32(uint32(u) < uint32(t))|base.B2i32(53687091 < uint32(u)) != 0 {
		goto a
	}
	X = (0 - base.I32_clz(u*20-1)) & 31
	if uint32(X) <= 4 {
		goto a
	}
	Y = 20
	Z = base.I32_div_u_s(int32(1)<<(uint(X)%32), Y)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa != Y {
		x = t
		y = aa
		i = Z
		goto h
	}
	L = Z
	goto g
r:
	x = 0
	y = v
	i = s
	goto h
J:
	c = A & -2
	if c != 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return 0
K:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aI + ad
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aJ - ad
	goto L
M:
	if D == 0 {
		W = B
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = aT
	l = aU
	E = D
	goto i
o:
	goto M
c:
	D = 0
	goto o
d:
	if k != 0 {
		D = k
		goto o
	}
	if C == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, C)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	m.StepsLeft = b - 1
	aS = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto d
I:
	m.StepsLeft = b - 1
	aR = Fn1064(m, B, j)
	a = m.M
	b = m.StepsLeft
	k = aR
	goto d
H:
	m.StepsLeft = b - 1
	aQ = Fn1063(m, j, 1)
	a = m.M
	b = m.StepsLeft
	k = aQ
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = aZ << 2
	if aj == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, int32(4), a0, aj)
	goto n
C:
	K = I
	goto m
E:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto F
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N&1 == 0 {
		goto N
	}
	O = 0
	P = N & -2
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+112))
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+172)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+968))
	if a7 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, a3+832)
	a = m.M
	b = m.StepsLeft
	switch O {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(a2)
	m.StepsLeft = b
	return 0
R:
	if Q == 0 {
		W = O
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = bb
	R = Q
	goto u
p:
	goto R
e:
	Q = 0
	goto p
f:
	if p != 0 {
		Q = p
		goto p
	}
	if P == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, P)
	a = m.M
	b = m.StepsLeft
	goto e
O:
	m.StepsLeft = b - 1
	ba = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	p = ba
	goto f
Q:
	m.StepsLeft = b - 1
	a9 = Fn1064(m, O, o)
	a = m.M
	b = m.StepsLeft
	p = a9
	goto f
P:
	m.StepsLeft = b - 1
	a8 = Fn1063(m, o, 1)
	a = m.M
	b = m.StepsLeft
	p = a8
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 4
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = bg << 2
	if ay == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	base.MemoryCopy(m, int32(4), bh, ay)
	goto l
y:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, s, aU, aV, t, E, F, G, aW, aX, H, d, u, aY, aZ, v int32
	var I, J, K, a0, a1, L, N, O, an, ao, ap, aq, r, w, a2, a3 int32
	var x, P, Q, R, a4, a5, S, T, ar, as, a6, at, a7, au, U, a8 int32
	var a9, y, ba, bb, z, V, W, X, bc, bd, Y, c, be, av, bf, bg int32
	var bh, A, bi, bj, B, Z, aa, ab, bk, bl, ac, e, aw, ax, f, ay int32
	var az, h, aA, aB, aC, ad, C, o, bm, bn, aD, bo, aE, bp, bq, aF int32
	var br, bs, aG, g, aH, aI, i, aJ, aK, aL, ae, D, p, bt, bu, aM int32
	var bv, aN, bw, bx, aO, by, bz, af, ag, bA, ah, aP, bB, aQ, bC, aR int32
	var bD, aS, bE, bF, bG, bH, ai, bI, j, aj, bJ, bK, k, ak, bL, bM int32
	var l, al, bN, bO, n, am, bP int32
	var aT int64
	_, _ = bD, bF
	q = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(aU) <= 11 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = (0-E)&7 + E
	G = F + 12
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(aW) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	if F != 0 {
		d = F
		goto u
	}
d:
	m.StepsLeft = b - 1
	aX = Fn2611(m, s, 12)
	a = m.M
	b = m.StepsLeft
	H = aX
v:
	if H == 0 {
		goto w
	}
	d = H
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(aY) <= 11 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+4))
	J = (0-I)&7 + I
	K = J + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(a0) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	if J != 0 {
		N = J
		goto y
	}
e:
	m.StepsLeft = b - 1
	a1 = Fn2611(m, u, 12)
	a = m.M
	b = m.StepsLeft
	L = a1
z:
	if L == 0 {
		goto A
	}
	N = L
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O < an {
		goto B
	}
	ap = 1
	aq = an<<(uint(ap)%32) | ap
	aT = base.I64_extend_i32_u(aq) * 12
	if base.I32_wrap_i64(int64(uint64(aT)>>32)) != 0 {
		goto f
	}
	r = base.I32_wrap_i64(aT)
	if r < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(a2) < uint32(r) {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = (0-P)&7 + P
	R = Q + r
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(a4) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	if Q != 0 {
		T = Q
		goto D
	}
g:
	m.StepsLeft = b - 1
	a5 = Fn2611(m, w, r)
	a = m.M
	b = m.StepsLeft
	S = a5
E:
	if S == 0 {
		goto F
	}
	T = S
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar <= 0 {
		goto h
	}
	as = ar * 12
	if as == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, T, a6, as)
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	au = a7 + at*12
	*(*int32)(unsafe.Add(a, uint32(au))) = -1
	U = au
G:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(ba) <= 51 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = (0-V)&7 + V
	X = W + 52
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bc) < uint32(X))|base.B2i32(uint32(X) < uint32(V)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	if W != 0 {
		c = W
		goto I
	}
i:
	m.StepsLeft = b - 1
	bd = Fn2611(m, y, 52)
	a = m.M
	b = m.StepsLeft
	Y = bd
J:
	if Y == 0 {
		goto K
	}
	c = Y
I:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407456
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bf != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	bg = Fn4023(m, c, l1)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(bi) <= 43 {
		goto L
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 44
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(bk) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	if aa != 0 {
		e = aa
		goto M
	}
k:
	m.StepsLeft = b - 1
	bl = Fn2611(m, A, 44)
	a = m.M
	b = m.StepsLeft
	ac = bl
N:
	if ac == 0 {
		goto O
	}
	e = ac
M:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407368
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if ax == aw {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ay == 0 {
		goto P
	}
	h = ay
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(e) < uint32(aA) {
		goto Q
	}
	if uint32(e) <= uint32(aA) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC != 0 {
		h = aC
		goto l
	}
	ad = h
	C = h + 4
n:
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bO = m.G0
	n = bO - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8402548
	am = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	bP = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, bP, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = am
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bM = m.G0
	l = bM - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8402548
	al = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	bN = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, bN, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = al
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bK = m.G0
	k = bK - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8398187
	ak = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, ak, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, bL, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bI = m.G0
	j = bI - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8402548
	aj = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, aj, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	bJ = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, bJ, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = aj
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	aV = Fn2612(m, s, 12)
	a = m.M
	b = m.StepsLeft
	H = aV
	goto v
x:
	m.StepsLeft = b - 1
	aZ = Fn2612(m, u, 12)
	a = m.M
	b = m.StepsLeft
	L = aZ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + 1
	ao = N + O*12
	*(*int32)(unsafe.Add(a, uint32(ao))) = -1
	U = ao
	goto G
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	a3 = Fn2612(m, w, r)
	a = m.M
	b = m.StepsLeft
	S = a3
	goto E
H:
	m.StepsLeft = b - 1
	bb = Fn2612(m, y, 52)
	a = m.M
	b = m.StepsLeft
	Y = bb
	goto J
b:
	m.StepsLeft = b
	return ai
o:
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	aP = 0
	bB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aP < bC {
		goto S
	}
p:
	m.StepsLeft = b - 1
	bF = Fn3887(m, aQ, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	m.StepsLeft = b - 1
	Fn4070(m, bH, af)
	a = m.M
	b = m.StepsLeft
	ai = af
	goto b
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if aG == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	if g == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH == 0 {
		goto T
	}
	i = aH
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(c) < uint32(aJ) {
		goto U
	}
	if uint32(c) <= uint32(aJ) {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aL != 0 {
		i = aL
		goto q
	}
	ae = i
	D = i + 4
s:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	bj = Fn2612(m, A, 44)
	a = m.M
	b = m.StepsLeft
	ac = bj
	goto N
a:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bs == 0 {
		ai = e
		goto b
	}
	af = e
	ag = l1 + 1076
	goto o
m:
	goto a
P:
	az = f + 4
	ad = az
	C = az
	goto n
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != 0 {
		h = aB
		goto l
	}
	ad = h
	C = h
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if aD != 0 {
		goto W
	}
	aE = o
X:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bp, aE)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bq + aF
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br + aF
	goto m
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = bo
	goto X
c:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bz != 1 {
		ai = c
		goto b
	}
	af = c
	ag = l1 + 1076
	goto o
r:
	goto c
T:
	aI = g + 4
	ae = aI
	D = aI
	goto s
U:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK != 0 {
		i = aK
		goto q
	}
	ae = i
	D = i
	goto s
V:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if aM != 0 {
		goto Y
	}
	aN = p
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bw, aN)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx + aO
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = by + aO
	goto r
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = bv
	goto Z
S:
	aR = aP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bD = Fn3887(m, aQ, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	aS = aR + 1
	bE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aS < bE {
		aR = aS
		goto aa
	}
	goto p
	goto p
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, av, aw, v, ax, ay, w, G, H, I, az, J, p, q, r int32
	var aA, K, s, L, t, aB, aC, g, N, O, aD, aE, x, P, aF, y int32
	var Q, z, R, A, S, T, U, V, aG, l, aH, B, n, aI, C, W int32
	var X, aJ, Y, Z, aK, aL, aM, f, aa, aN, h, aO, aP, aQ, aR, j int32
	var ab, ac, ad, ae, af, ag, u, ah, D, ai, aj, ak, E, i, al, am int64
	var o, F, an, ao, ap, aS int64
	var d, aq, e, ar, as, at, k float64
	_ = aE
	au = m.G0
	c = au - 32
	m.G0 = c
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(ab) < 18446743536838639616 {
		goto b
	}
	ac = ab & -4294967296
	if ac == -493921239040 {
		goto b
	}
	if ac == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	aw = Fn1672(m, l0, l1, c+16)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto f
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ae = base.I64_reinterpret_f64(d)
	af = ae & 9223372036854775807
	ag = 9218868437227405312
	v = 0
	if base.B2i32(ae == int64(-9223372036854775807-1))|base.B2i32(af == ag)|base.B2i32(uint64(ag) < uint64(af))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == v)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == v)|base.F64_ne(d, base.F64_trunc(d))) == v {
		goto j
	}
	if base.F64_ne(d, d) != 0 {
		goto k
	}
	aq = d
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = aq
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(u) < 18446743536838639616 {
		i = u
		goto d
	}
	ah = u & -4294967296
	if ah == -493921239040 {
		i = u
		goto d
	}
	if ah == -498216206336 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ay = Fn1672(m, l0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto f
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ai = base.I64_reinterpret_f64(e)
	aj = ai & 9223372036854775807
	ak = 9218868437227405312
	w = 0
	if base.B2i32(ai == int64(-9223372036854775807-1))|base.B2i32(aj == ak)|base.B2i32(uint64(ak) < uint64(aj))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == w)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == w)|base.F64_ne(e, base.F64_trunc(e))) == w {
		goto o
	}
	if base.F64_ne(e, e) != 0 {
		goto p
	}
	ar = e
q:
	E = base.I64_reinterpret_f64(ar)
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
	i = E
d:
	al = -4294967296
	am = i & al
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	if o&al != -493921239040 {
		goto s
	}
	if am == -493921239040 {
		goto t
	}
u:
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 693, H, 1)
	a = m.M
	b = m.StepsLeft
	j = H
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
f:
	j = 0
	goto a
h:
	m.StepsLeft = b - 1
	av = Fn6869(m, l0, 4, l1)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto v
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(ad) < 18446743536838639616)|base.B2i32(ad&-4294967296 == -493921239040) != 0 {
		goto b
	}
	goto i
v:
	j = 0
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto b
k:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	goto l
m:
	m.StepsLeft = b - 1
	ax = Fn6869(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto w
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(D) < 18446743536838639616)|base.B2i32(D&-4294967296 == -493921239040) != 0 {
		i = D
		goto d
	}
	goto n
w:
	j = 0
	goto a
o:
	E = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto r
p:
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	goto q
t:
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(o)
	I = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	p = c + 24
	q = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	K = 8
	s = aA & K
	L = 3
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if int32(uint32(s)>>(uint(L)%32)) != int32(uint32(aB&K)>>(uint(L)%32)) {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if g != N {
		goto y
	}
	O = g<<2 - 4
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		goto z
	}
	x = aD
A:
	if x != 0 {
		goto B
	}
	P = 4
C:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(g) < 3 {
		goto D
	}
	y = aF
E:
	if y != 0 {
		goto F
	}
	Q = 4
G:
	z = O + P
	R = g + 1
	A = Q + O
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R - 1
	if S == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = 4
	if T == U {
		z = z - V
		R = S
		A = A - V
		goto H
	}
	if uint32(T) < uint32(U) {
		goto g
	}
J:
	m.StepsLeft = b - 1
	aG = Fn5356(m, l0, q, p, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	h = aG
c:
	if h != 0 {
		goto K
	}
L:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	j = base.B2i32(h != 0)
	goto a
s:
	if am == -493921239040 {
		goto u
	}
	if uint64(o) < 18446743528248705024 {
		goto M
	}
	as = base.F64_convert_i32_s(base.I32_wrap_i64(o))
N:
	if uint64(i) < 18446743528248705024 {
		goto O
	}
	at = base.F64_convert_i32_s(base.I32_wrap_i64(i))
P:
	k = base.F64_sub(as, at)
	F = base.I64_reinterpret_f64(k)
	an = F & 9223372036854775807
	ao = 9218868437227405312
	G = 0
	if base.B2i32(F == int64(-9223372036854775807-1))|base.B2i32(an == ao)|base.B2i32(uint64(ao) < uint64(an))|base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == G)|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == G)|base.F64_ne(k, base.F64_trunc(k))) != 0 {
		goto Q
	}
	ap = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(k)) | -541165879296
R:
	*(*int64)(unsafe.Add(a, uint32(l3))) = ap
	j = 1
	goto a
M:
	as = base.F64_reinterpret_i64(o)
	goto N
O:
	at = base.F64_reinterpret_i64(i)
	goto P
Q:
	ap = F
	goto R
x:
	m.StepsLeft = b - 1
	aC = Fn5354(m, l0, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	h = aC
	goto c
g:
	m.StepsLeft = b - 1
	aN = Fn5356(m, l0, p, q, base.B2i32(s != 0))
	a = m.M
	b = m.StepsLeft
	h = aN
	goto c
I:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if aH != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aM = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = aM
e:
	if f == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aa))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	h = f
	goto c
y:
	if g-N < 0 {
		goto J
	}
	goto g
z:
	x = r + 8
	goto A
B:
	P = x
	goto C
D:
	y = t + 8
	goto E
F:
	Q = y
	goto G
S:
	B = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	W = C + 24
	if !(uint32(W) <= uint32(aI)) {
		m.StepsLeft = b - 1
		aL = Fn3395(m, l0, 1, 42, 16, B)
		a = m.M
		b = m.StepsLeft
		f = aL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = B | X
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	Y = aJ + X
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = Y
	Z = C + 8
	if Y != 200 {
		f = Z
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = B
	f = Z
	goto e
T:
	h = 0
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(h) | -493921239040
	goto L
}
func Fn5194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, b, Q, R, k, S, T, l, r, s, t, U, u, n, V, W int32
	var X, Y, g int32
	var v, w, x, y, z, A, j, B, o, C, D, E, p, f, F, G int64
	var i, q, H, I, J, Z int64
	var d, K, e, L, N, O, h float64
	P = m.G0
	b = P - 32
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(v) < 18446743536838639616 {
		goto b
	}
	w = v & -4294967296
	if w == -493921239040 {
		goto b
	}
	if w == -498216206336 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	R = Fn1672(m, l0, l1, b+16)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+16))
	y = base.I64_reinterpret_f64(d)
	z = y & 9223372036854775807
	A = 9218868437227405312
	k = 0
	if base.B2i32(y == int64(-9223372036854775807-1))|base.B2i32(z == A)|base.B2i32(uint64(A) < uint64(z))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == k)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == k)|base.F64_ne(d, base.F64_trunc(d))) == k {
		goto g
	}
	if base.F64_ne(d, d) != 0 {
		goto h
	}
	K = d
i:
	*(*float64)(unsafe.Add(a, uint32(l1))) = K
b:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(j) < 18446743536838639616 {
		f = j
		goto c
	}
	B = j & -4294967296
	if B == -493921239040 {
		f = j
		goto c
	}
	if B == -498216206336 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	T = Fn1672(m, l0, l2, b+16)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	C = base.I64_reinterpret_f64(e)
	D = C & 9223372036854775807
	E = 9218868437227405312
	l = 0
	if base.B2i32(C == int64(-9223372036854775807-1))|base.B2i32(D == E)|base.B2i32(uint64(E) < uint64(D))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == l)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == l)|base.F64_ne(e, base.F64_trunc(e))) == l {
		goto l
	}
	if base.F64_ne(e, e) != 0 {
		goto m
	}
	L = e
n:
	p = base.I64_reinterpret_f64(L)
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	f = p
c:
	F = -4294967296
	G = f & F
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i&F != -493921239040 {
		goto p
	}
	if G == -493921239040 {
		goto q
	}
r:
	s = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, s, 1)
	a = m.M
	c = m.StepsLeft
	g = s
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
d:
	g = 0
	goto a
e:
	m.StepsLeft = c - 1
	Q = Fn6869(m, l0, 4, l1)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto s
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(x) < 18446743536838639616)|base.B2i32(x&-4294967296 == -493921239040) != 0 {
		goto b
	}
	goto f
s:
	g = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto b
h:
	K = math.Float64frombits(uint64(0x7ff8000000000000))
	goto i
j:
	m.StepsLeft = c - 1
	S = Fn6869(m, l0, 4, l2)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		goto t
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(o) < 18446743536838639616)|base.B2i32(o&-4294967296 == -493921239040) != 0 {
		f = o
		goto c
	}
	goto k
t:
	g = 0
	goto a
l:
	p = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto o
m:
	L = math.Float64frombits(uint64(0x7ff8000000000000))
	goto n
q:
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(i)
	t = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	n = Fn5370(m, l0, b+24, b+12)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	g = base.B2i32(n != 0)
	goto a
p:
	if G == -493921239040 {
		goto r
	}
	if uint64(i) < 18446743528248705024 {
		goto w
	}
	N = base.F64_convert_i32_s(base.I32_wrap_i64(i))
x:
	if uint64(f) < 18446743528248705024 {
		goto y
	}
	O = base.F64_convert_i32_s(base.I32_wrap_i64(f))
z:
	h = base.F64_mul(N, O)
	q = base.I64_reinterpret_f64(h)
	H = q & 9223372036854775807
	I = 9218868437227405312
	r = 0
	if base.B2i32(q == int64(-9223372036854775807-1))|base.B2i32(H == I)|base.B2i32(uint64(I) < uint64(H))|base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == r)|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == r)|base.F64_ne(h, base.F64_trunc(h))) != 0 {
		goto A
	}
	J = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
B:
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	g = 1
	goto a
w:
	N = base.F64_reinterpret_i64(i)
	goto x
y:
	O = base.F64_reinterpret_i64(f)
	goto z
A:
	J = q
	goto B
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(n) | -493921239040
	goto v
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ce, g, w, cf, cg, ch, ad, aX, x, ci, cj, ck, J, cl, cm, K int32
	var cn, co, aY, cp, cq, cr, n, j, cs, aZ, ae, ct, cu, a0, cv, a1 int32
	var af, a2, cw, a3, a4, a5, cx, cy, a6, a7, ag, ah, cz, cA, cB, y int32
	var a8, a9, f, ba, cC, cD, cE, cF, cG, cH, cI, bb, z, cJ, cK, cL int32
	var ai, bc, bd, be, h, L, bf, bg, bh, cM, cN, cO, cP, cQ, cR, A int32
	var bi, bj, bk, aj, bl, bm, bn, i, N, bo, bp, bq, cS, cT, cU, cV int32
	var cW, cX, B, br, bs, bt, o, C, bu, d, bv, p, bw, cY, cZ, bx int32
	var ak, al, am, by, c0, c1, c2, c3, c4, an, c5, c6, bz, c7, bA, ao int32
	var bB, c8, ap, b, c9, O, da, db, q, aq, dc, dd, de, df, bC, dg int32
	var dh, bD, P, di, dj, dk, dl, dm, bE, dn, bF, D, Q, do, ar, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, E, dy, r, F, R, dz, as, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, at, dK, G, dL, dM, bG, S int32
	var dN, bH, s, bI, dO, dP, dQ, bJ, dR, bK, dS, T, H, e, k, t int32
	var bL, au, dT, av, bM, I, bN, U, aw, V, ax, ay, bO, bP, dU, bQ int32
	var bR, bS, bT, az, bU, aA, aB, bV, bW, bX, aC, bY, aD, aE, W, X int32
	var Y, aF, bZ, b0, b1, dV, b2, aG, b3, b4, b5, aH, aI, aJ, aK, aL int32
	var Z, aa, b6, b7, b8, aM, aN, aO, aP, aQ, ab, ac, b9, ca, cb, aR int32
	var aS, aT, aU, dW, dX int32
	var aV, cc, l, cd, dY, u, v, aW, dZ int64
	ce = m.G0
	g = ce - 80
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = l0
	w = l0 & -4
	switch l0 & 3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+24))
	n = cq
	j = cr
h:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if cs&96 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+32)))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if ae == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(cv) <= uint32(a0) {
		goto k
	}
	a1 = ae + 8
	if a1 != 0 {
		goto y
	}
	af = 4
z:
	if af != 0 {
		goto A
	}
	a2 = 4
B:
	cw = *(*int32)(unsafe.Add(a, uint32(a0<<2+a2)))
	a3 = cw & -8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if int32(1)<<(uint(a4)%32)&12800 != 0 {
		goto C
	}
	a5 = 0
D:
	if a5 == 0 {
		goto E
	}
F:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+40))
	a6 = 201326592
	if cy&a6 != a6 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+76)))
	ag = a7 & -4
	switch a7 & 3 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 25511584 {
		o = aj
		goto e
	}
	i = bn
	N = aj
	bo = bl
	bp = bm
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 0
	if base.B2i32(base.B2i32(i == 25511560)|base.B2i32(i == 25511672)|(base.B2i32(i == 25511648)|base.B2i32(i == 25511608))|(base.B2i32(i == 25511536)|base.B2i32(i == 25511512)|base.B2i32(i == 25511488)) == bq)&base.B2i32(i != 25511464) == bq {
		goto J
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if cT&48 != 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cU != 25500332 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N+24)))
	B = cV
m:
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 25511584 {
		i = bt
		N = B
		bo = br
		bp = bs
		goto I
	}
	o = B
e:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(o) | -498216206336
	C = 2
	bu = g + 16
	aV = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = aV
	if uint64(aV) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aV)&-1048576)))
	if d == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bv != l1 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(C) < uint32(p) {
		goto K
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bx = cZ + p
	if uint32(bx) < uint32(C) {
		goto i
	}
	ak = 3
	al = bx
L:
	if uint32(C) < uint32(p) {
		goto M
	}
	am = p
N:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = am
	if uint32(ak) < uint32(al) {
		goto O
	}
	by = ak
P:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = by - am
Q:
	an = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if an == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(c7) <= uint32(bz) {
		goto n
	}
	bA = an + 8
	if bA != 0 {
		goto R
	}
	ao = 4
S:
	if ao != 0 {
		goto T
	}
	bB = 4
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(bz<<2+bB)))
	ap = c8 & -8
	m.StepsLeft = c - 1
	b = Fn5667(m, bu, ap)
	a = m.M
	c = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if c9 == 0 {
		goto V
	}
W:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(de) <= uint32(dd) {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bC == dg {
		goto d
	}
	dh = m.G1
	bD = l2 + 16
	P = bC
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+P<<2))))
	if dj&1 != 0 {
		goto aa
	}
ab:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if S&7 == 0 {
		goto ac
	}
	bH = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(S&1 == bH)|base.B2i32(uint32(bI) <= uint32(s)) == bH {
		goto ad
	}
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ+s<<2)))
	if bJ&1 != 0 {
		goto af
	}
	bK = 0
	if base.B2i32(S&2 == bK)|(base.B2i32(S&8 == bK)|base.B2i32(uint32(bJ) < 4))&base.B2i32(uint32(s) < uint32(bI)) != 0 {
		T = s
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS + 1
	T = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if H&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H&7 == 0 {
		goto ag
	}
	bM = H & 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H&2 == 0 {
		goto ah
	}
	bY = H & 8
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bM != 0 {
		goto ai
	}
	if bY != 0 {
		goto aj
	}
	aP = e
	aQ = t + e<<2
	ab = aD
	ac = I
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 3 < uint32(b9) {
		goto a
	}
	if b9&1 != 0 {
		goto al
	}
	if uint32(aP) < uint32(U) {
		aR = ab
		aS = ac
		goto o
	}
	cb = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	aR = cb
	aS = ac
o:
	aT = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	if aT != k {
		aP = aT
		aQ = aQ + 4
		ab = aR
		ac = aS
		goto ak
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dW) <= uint32(aU) {
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aU != dX {
		P = aU
		goto Z
	}
d:
	m.G0 = g + 80
	m.StepsLeft = c
	return
x:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+60))
	aX = ad & 3
	if 2 <= uint32(aX) {
		goto am
	}
	J = ad & -4
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if cl&1 != 0 {
		goto an
	}
	K = J
ao:
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if cn&1 != 0 {
		goto ap
	}
	aY = K
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	n = J
	j = cp
	goto h
w:
	cf = *(*int32)(unsafe.Add(a, uint32(w)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(cf-16)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	n = cg
	j = ch
	goto h
ar:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if aX == 3 {
		goto ar
	}
	x = ad & -4
	ci = 0
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if cj&1 != ci {
		ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
		n = x
		j = ck & -8
		goto h
	}
	n = x
	j = x
	goto h
an:
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	K = cm & -8
	goto ao
ap:
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	aY = co & -8
	goto aq
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	af = a1
	goto z
A:
	a2 = af
	goto B
C:
	a5 = base.B2i32(uint32(a4) <= 13)
	goto D
E:
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cx == 0 {
		goto d
	}
	goto F
H:
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == 25511584 {
		o = ai
		goto e
	}
	h = be
	L = ai
	bf = bc
	bg = bd
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 0
	if base.B2i32(base.B2i32(h == 25511560)|base.B2i32(h == 25511672)|(base.B2i32(h == 25511648)|base.B2i32(h == 25511608))|(base.B2i32(h == 25511536)|base.B2i32(h == 25511512)|base.B2i32(h == 25511488)) == bh)&base.B2i32(h != 25511464) == bh {
		goto at
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if cN&48 != 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cO != 25500332 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(L+24)))
	A = cP
q:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 25511584 {
		h = bk
		L = A
		bf = bi
		bg = bj
		goto as
	}
	o = A
	goto e
G:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB == 25511584 {
		o = ah
		goto e
	}
	y = ah
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = 0
	if base.B2i32(base.B2i32(f == 25511560)|base.B2i32(f == 25511672)|(base.B2i32(f == 25511648)|base.B2i32(f == 25511608))|(base.B2i32(f == 25511536)|base.B2i32(f == 25511512)|(base.B2i32(f == 25511488)|base.B2i32(f == 25511584))) == ba)&base.B2i32(f != 25511464) == ba {
		goto av
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if cD&48 != 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cE != 25500332 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y+24)))
	z = cF
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL != 25511584 {
		y = z
		goto au
	}
	o = z
	goto e
av:
	cC = *(*int32)(unsafe.Add(a, uint32(y+16)))
	z = cC
	goto s
r:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if cG&2 != 0 {
		goto aw
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	bb = cI
ax:
	z = bb
	goto s
aw:
	bb = 0
	goto ax
at:
	cM = *(*int32)(unsafe.Add(a, uint32(L+16)))
	A = cM
	goto q
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	A = cR
	goto q
J:
	cS = *(*int32)(unsafe.Add(a, uint32(N+16)))
	B = cS
	goto m
l:
	cW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	B = cX
	goto m
ay:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto Q
i:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if c0 != 1 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if c1 != 0 {
		goto b
	}
	if bv != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l1
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(c3) < uint32(c4) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
K:
	bw = 3
	if uint32(bw) < uint32(p) {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ak = bw
	al = cY + p
	goto L
M:
	am = C
	goto N
O:
	by = al
	goto P
az:
	m.StepsLeft = c - 1
	c2 = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if c2 == 0 {
		goto ay
	}
	goto aA
n:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ao = bA
	goto S
T:
	bB = ao
	goto U
V:
	O = *(*int32)(unsafe.Add(a, uint32(ap)))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(O)+12)))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(O)+14)))
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 24
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934592
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aq)
	dc = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	m.StepsLeft = c - 1
	Fn2594(m, b)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	df = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = df
	goto Y
aa:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(P) < uint32(dl) {
		goto aB
	}
	cc = base.I64_extend_i32_u(dk+14) | -506806140928
aC:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if dm&7 != 0 {
		goto aD
	}
	l = -506806140915
aE:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	bE = P & 65535
	dn = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if dn != 0 {
		goto aF
	}
	E = bD + bE<<3
	dy = m.G0
	r = dy - 16
	m.G0 = r
	v = *(*int64)(unsafe.Add(a, uint32(E)))
	if uint64(v) < 18446743571198377984 {
		goto f
	}
	F = base.I32_wrap_i64(v)
	R = F & -1048576
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if dz != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(R)+32))
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if dA == 0 {
		goto f
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(dB)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto f
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if dC == 1 {
		goto aG
	}
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI<<2)+uint32(_consts[55])))
	m.StepsLeft = c - 1
	Fn3508(m, dH, F, dJ)
	a = m.M
	c = m.StepsLeft
f:
	aW = *(*int64)(unsafe.Add(a, uint32(g+8)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aW
	if uint64(aW) < 18446743571198377984 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aW)&-1048576)))
	if at == 0 {
		goto t
	}
	if 18446743571198377984 <= uint64(v) {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	m.StepsLeft = c - 1
	Fn1422(m, at, at, r+8, 19)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = r + 16
aK:
	bG = l1 + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = dZ&4294967279 | -541165879280
	goto ab
aB:
	cc = -506806140915
	goto aC
aD:
	l = cc
	goto aE
aF:
	bF = bD + bE<<3
	cd = *(*int64)(unsafe.Add(a, uint32(bF)))
	if uint64(cd) < 18446743571198377984 {
		u = l
		goto g
	}
	D = base.I32_wrap_i64(cd)
	Q = D & -1048576
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if do != 0 {
		u = l
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if dp == 0 {
		u = l
		goto g
	}
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(dq)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		u = l
		goto g
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if dr == 1 {
		goto aL
	}
aM:
	dv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[55])))
	m.StepsLeft = c - 1
	Fn3508(m, dv, D, dx)
	a = m.M
	c = m.StepsLeft
	dY = *(*int64)(unsafe.Add(a, uint32(g)+8))
	u = dY
g:
	*(*int64)(unsafe.Add(a, uint32(bF))) = u
	goto aK
aL:
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+68))
	du = *(*int32)(unsafe.Add(a, uint32(dh+172)))
	if dt != du {
		u = l
		goto g
	}
	goto aM
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+68))
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF+172)))
	if dE != dG {
		goto f
	}
	goto aH
t:
	if uint64(v) < 18446743571198377984 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if dL != 1 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if E == dM {
		goto aN
	}
	m.StepsLeft = c - 1
	Fn1413(m, G, r+12)
	a = m.M
	c = m.StepsLeft
	goto c
aI:
	dK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if dK != 0 {
		goto c
	}
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 0
	goto c
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = dN
	goto j
ad:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	dP = dO + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(dP)
	goto ae
af:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dR + 1
	T = s
	goto j
ag:
	bL = e
	au = t + e<<2
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 3 < uint32(dT) {
		goto a
	}
	av = bL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	if av != k {
		bL = av
		au = au + 4
		goto aO
	}
	goto a
ah:
	if bM != 0 {
		goto aP
	}
	bU = e
	aA = t + e<<2
	aB = I
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 3 < uint32(bV) {
		goto a
	}
	if bV&1 != 0 {
		goto aR
	}
	bX = aB
aS:
	aC = bU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	if aC != k {
		bU = aC
		aA = aA + 4
		aB = bX
		goto aQ
	}
	goto a
aP:
	aw = e
	V = t + e<<2
	ax = I
	ay = bN
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 3 < uint32(bO) {
		goto a
	}
	if uint32(aw) < uint32(U) {
		goto aU
	}
	bQ = ay
	bR = bO
aV:
	if bR&1 != 0 {
		goto aW
	}
	bT = ax
aX:
	az = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if az != k {
		aw = az
		V = V + 4
		ax = bT
		ay = bQ
		goto aT
	}
	goto a
aU:
	bP = ay + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(bP)
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	bQ = bP
	bR = dU
	goto aV
aW:
	bS = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = bS
	goto aX
aR:
	bW = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = bW
	goto aS
ai:
	aE = e
	W = t + e<<2
	X = aD
	Y = I
	aF = bN
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 3 < uint32(bZ) {
		goto a
	}
	b0 = base.B2i32(uint32(U) <= uint32(aE))
	if b0 == 0 {
		goto aZ
	}
	b2 = aF
	aG = bZ
a0:
	if aG&1 != 0 {
		goto a1
	}
	b4 = 0
	if base.B2i32(b0 == b4)&(base.B2i32(bY == b4)|base.B2i32(uint32(aG) < 4)) != 0 {
		aH = X
		aI = Y
		goto u
	}
	b5 = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5
	aH = b5
	aI = Y
u:
	aJ = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	if aJ != k {
		aE = aJ
		W = W + 4
		X = aH
		Y = aI
		aF = b2
		goto aY
	}
	goto a
aZ:
	b1 = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(b1)
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	b2 = b1
	aG = dV
	goto a0
a1:
	b3 = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	aH = X
	aI = b3
	goto u
aj:
	aK = e
	aL = t + e<<2
	Z = aD
	aa = I
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 3 < uint32(b6) {
		goto a
	}
	if b6&1 != 0 {
		goto a3
	}
	if uint32(aK) < uint32(U) {
		aM = Z
		aN = aa
		goto v
	}
	b8 = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	aM = b8
	aN = aa
v:
	aO = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	if aO != k {
		aK = aO
		aL = aL + 4
		Z = aM
		aa = aN
		goto a2
	}
	goto a
a3:
	b7 = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	aM = Z
	aN = b7
	goto v
al:
	ca = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	aR = ab
	aS = ca
	goto o
}
func Fn5281(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, dx, c, dy, dz, j, dA, dB, n, f, al, dC, g, dD, dE, a9 int32
	var ba, bb, K, L, bc, bd, be, bf, bg, am, N, O, bh, an, bi, dF int32
	var dG, bj, dH, v, bk, bl, bm, bn, bo, bp, ao, bq, ap, br, bs, P int32
	var bt, aq, bu, ar, as, bv, dI, dJ, dK, w, bw, bx, at, by, au, bz int32
	var q, r, dL, bA, t, dM, av, bB, dN, aw, bC, dO, dP, d, x, bD int32
	var bE, dQ, dR, dS, bF, dT, dU, dV, dW, bG, ax, dX, y, bH, bI, Q int32
	var bJ, R, ay, bK, bL, az, dY, bM, bN, bO, bP, S, aA, aB, dZ, bQ int32
	var bR, bS, bT, z, aC, bU, bV, bW, T, U, bX, bY, bZ, b0, b1, aD int32
	var V, W, b2, h, b3, A, b4, b5, d0, d1, d2, b6, d3, d4, d5, d6 int32
	var b7, aE, d7, B, b8, b9, X, ca, Y, aF, cb, cc, aG, d8, cd, ce int32
	var cf, cg, Z, aH, aI, d9, ch, ci, cj, ck, C, aJ, ea, cl, eb, D int32
	var cm, cn, co, cp, cq, cr, aK, cs, aL, ct, cu, aa, cv, aM, cw, aN int32
	var i, cx, E, cy, cz, ec, ed, ee, cA, ef, eg, eh, ei, cB, aO, ej int32
	var F, cC, cD, ab, cE, ac, aP, cF, cG, aQ, ek, cH, cI, cJ, cK, ad int32
	var aR, aS, el, cL, cM, cN, cO, G, aT, em, en, H, cP, cQ, aU, cR int32
	var aV, cS, k, l, s, cT, aW, eo, aX, cU, ep, eq, er, es, cV, aY int32
	var et, eu, ev, ew, cW, cX, ex, ey, ae, ez, af, cY, ag, cZ, c0, ah int32
	var I, c1, J, ai, eA, aZ, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var e, c2, u, c3, eL, eM, c4, a0, a1, a2, c5, eN, eO, eP, eQ, eR int32
	var c6, aj, a3, eS, eT, c7, c8, c9, eU, da, eV, db, dc, dd, eW, eX int32
	var o, a4, eY, eZ, p, a5, e0 int32
	var e1, de, e2, e3, df, dg, dh, e4, e5, e6, a6, di, dj, e7, dk, e8 int64
	var dl, dm, e9, dn, fa, fb, do, dp, dq, dr, fc, ds, fd, fe, ff, a7 int64
	var fg, dt, du, dv, dw, a8, fh, fi int64
	_, _, _ = er, ev, ez
	ak = 0
	dx = m.G0
	c = dx - 32
	m.G0 = c
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+968))
	if uint32(dz) < 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596707
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eZ = m.G0
	p = eZ - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8524949
	a5 = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, a5, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	e0 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, e0, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eX = m.G0
	o = eX - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8524949
	a4 = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, a4, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	eY = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, eY, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = a4
	base.Wasm_trap_unreachable()
	for {
	}
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	n = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	f = n + 104
	al = 0
	dC = m.G0
	g = dC - 16
	m.G0 = g
	dD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dD == al {
		t = al
		goto i
	}
	if j != 0 {
		goto E
	}
	K = -2
F:
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	de = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bc = base.I32_wrap_i64(de) & 255
	bd = 32 - bc
	be = int32(1) << (uint(bd) % 32)
	if L != 0 {
		goto G
	}
	bf = 0
H:
	bg = 2
	am = int32(uint32(K) >> (uint(bc) % 32))
	N = L + bf<<(uint(bg)%32) + am*28
	O = L + am<<(uint(bg)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if bh == 0 {
		q = N
		r = O
		goto b
	}
	if K == bh&-2 {
		goto I
	}
	v = L
	bk = bd
	bl = be
	dg = de
J:
	if v != 0 {
		goto K
	}
	bm = 0
L:
	bn = 2
	bo = -1
	bp = int32(int64(bo<<(uint(bk)%32)) ^ int64(bo))
	ao = bp & (am + 1)
	bq = v + bm<<(uint(bn)%32) + ao*28
	ap = v + ao<<(uint(bn)%32)
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if br == 0 {
		q = bq
		r = ap
		goto b
	}
	bs = v
	P = bq
	bt = ao
	aq = 2
	bu = br
	ar = ap
	dh = dg
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == bu&-2 {
		goto N
	}
	w = bs
	a6 = dh
O:
	if w != 0 {
		goto P
	}
	bw = 0
Q:
	bx = 2
	at = (bt + aq) & bp
	by = w + bw<<(uint(bx)%32) + at*28
	au = w + at<<(uint(bx)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	if bz != 0 {
		bs = w
		P = by
		bt = at
		aq = aq + 1
		bu = bz
		ar = au
		dh = a6
		goto M
	}
	q = by
	r = au
b:
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1 < uint32(dL) {
		goto R
	}
	bA = 0
S:
	t = bA
i:
	m.G0 = g + 16
	if t != 0 {
		goto T
	}
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = af + 16
	du = *(*int64)(unsafe.Add(a, uint32(af+32)))
	if du&-4294967296 != -498216206336 {
		aj = af
		a3 = cY
		goto j
	}
	ag = base.I32_wrap_i64(du)
	if ag == 0 {
		aj = af
		a3 = cY
		goto j
	}
	cZ = 32
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(ag+cZ))) = dv
	c0 = 24
	*(*int64)(unsafe.Add(a, uint32(ag+c0))) = dv
	*(*int64)(unsafe.Add(a, uint32(ag+40))) = -523986010112
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -532575944704
	I = 2
	c1 = ah + cZ
	dw = *(*int64)(unsafe.Add(a, uint32(c1)))
	if uint64(dw) < 18446743571198377984 {
		goto d
	}
	J = base.I32_wrap_i64(dw)
	ai = J & -1048576
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eA != 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if eB == 0 {
		goto d
	}
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(eC)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if eD == 1 {
		goto V
	}
W:
	eI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ<<2)+uint32(_consts[55])))
	m.StepsLeft = b - 1
	Fn3508(m, eI, J, eK)
	a = m.M
	b = m.StepsLeft
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(c+c0)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = a8
	if uint64(a8) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a8)&-1048576)))
	if e == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if c2 != ah {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(I) < uint32(u) {
		goto X
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)+196))
	c4 = eM + u
	if uint32(c4) < uint32(I) {
		goto h
	}
	a0 = 3
	a1 = c4
Y:
	if uint32(I) < uint32(u) {
		goto Z
	}
	a2 = u
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a2
	if uint32(a0) < uint32(a1) {
		goto ab
	}
	c5 = a0
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = c5 - a2
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = c6
	a3 = c6 + 16
j:
	eS = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	if eS != 0 {
		goto ae
	}
	da = a3
af:
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = 40
	dc = eV + db
	fi = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = fi&4294967287 | -541165879288
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dd+db))))
	if eW&16 != 0 {
		goto ag
	}
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	dE = Fn1424(m, j, g+8)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		t = al
		goto i
	}
	a9 = -2
	e1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ba = base.I32_wrap_i64(e1) * -1640531527
	if uint32(ba) <= 1 {
		goto ak
	}
	bb = ba & a9
al:
	K = bb
	goto F
ak:
	bb = a9
	goto al
G:
	bf = be
	goto H
I:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an == j {
		q = N
		r = O
		goto b
	}
	bi = 0
	if base.B2i32(j == bi)|base.B2i32(an == bi) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dF = Fn1424(m, an, g)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto k
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dG = Fn1423(m, j, g+8)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto aj
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if e2 == e3 {
		q = N
		r = O
		goto b
	}
k:
	df = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bj = 32 - base.I32_wrap_i64(df)&255
	dH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = dH
	bk = bj
	bl = int32(1) << (uint(bj) % 32)
	dg = df
	goto J
K:
	bm = bl
	goto L
N:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if as == j {
		q = P
		r = ar
		goto b
	}
	bv = 0
	if base.B2i32(j == bv)|base.B2i32(as == bv) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	dI = Fn1424(m, as, g)
	a = m.M
	b = m.StepsLeft
	if dI == 0 {
		goto l
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dJ = Fn1423(m, j, g+8)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto ai
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if e4 == e5 {
		q = P
		r = ar
		goto b
	}
l:
	e6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = dK
	a6 = e6
	goto O
P:
	bw = int32(1) << (uint(32-base.I32_wrap_i64(a6)&255) % 32)
	goto Q
R:
	bA = q + 4
	goto S
T:
	dM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dM != 0 {
		goto am
	}
an:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+124))
	if dP == 0 {
		goto ao
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto ap
	}
	T = -2
aq:
	U = *(*int32)(unsafe.Add(a, uint32(n)+120))
	dl = *(*int64)(unsafe.Add(a, uint32(n)+112))
	bX = base.I32_wrap_i64(dl) & 255
	bY = 32 - bX
	bZ = int32(1) << (uint(bY) % 32)
	if U != 0 {
		goto ar
	}
	b0 = 0
as:
	b1 = 2
	aD = int32(uint32(T) >> (uint(bX) % 32))
	V = U + b0<<(uint(b1)%32) + aD*28
	W = U + aD<<(uint(b1)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b2 == 0 {
		k = V
		l = W
		goto a
	}
	if T == b2&-2 {
		goto at
	}
	D = U
	cm = bY
	cn = bZ
	dp = dl
au:
	if D != 0 {
		goto av
	}
	co = 0
aw:
	cp = 2
	cq = -1
	cr = int32(int64(cq<<(uint(cm)%32)) ^ int64(cq))
	aK = cr & (aD + 1)
	cs = D + co<<(uint(cp)%32) + aK*28
	aL = D + aK<<(uint(cp)%32)
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ct == 0 {
		k = cs
		l = aL
		goto a
	}
	cu = D
	aa = cs
	cv = aK
	aM = 2
	cw = ct
	aN = aL
	dq = dp
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == cw&-2 {
		goto ay
	}
	H = cu
	a7 = dq
az:
	if H != 0 {
		goto aA
	}
	cP = 0
aB:
	cQ = 2
	aU = (cv + aM) & cr
	cR = H + cP<<(uint(cQ)%32) + aU*28
	aV = H + aU<<(uint(cQ)%32)
	cS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cS != 0 {
		cu = H
		aa = cR
		cv = aU
		aM = aM + 1
		cw = cS
		aN = aV
		dq = a7
		goto ax
	}
	k = cR
	l = aV
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	fg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fg
	dt = *(*int64)(unsafe.Add(a, uint32(c+8)))
	s = base.I32_wrap_i64(dt)
	cT = s + 20
	aW = base.I32_wrap_i64(int64(uint64(dt) >> 32))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eo&1 != 0 {
		goto aC
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = cV
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(cT == aY)|base.B2i32(aY == cV) != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ev = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(et)+48)), base.Ui32(eu<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
m:
	ew = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cW = 1
	cX = ew - cW
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cX
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ey != 0 {
		goto aD
	}
	ae = 0
aE:
	if base.B2i32(uint32(ae) < 5)|base.B2i32(uint32(int32(uint32(ae)>>2)) < uint32(cX)) == 0 {
		goto aF
	}
aG:
	goto U
am:
	av = 0
	bB = ak
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(dN+av)))
	di = 0
	*(*int64)(unsafe.Add(a, uint32(aw+32))) = di
	*(*int64)(unsafe.Add(a, uint32(aw+24))) = di
	*(*int64)(unsafe.Add(a, uint32(aw+40))) = -523986010112
	bC = bB + 1
	dO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bC) < uint32(dO) {
		av = av + 4
		bB = bC
		goto aH
	}
	goto an
ao:
	k = 0
	l = ak
	goto a
ap:
	x = 0
	bD = d & -1048576
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == x {
		goto aI
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bF = dS & 3
aJ:
	if bF != 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+4)))
	if dU&16 == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(dV-8)))
	if 1 < uint64(dj) {
		dk = dj
		goto o
	}
	aC = 0
p:
	if aC == 0 {
		goto aK
	}
	bU = -2
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bV = base.I32_wrap_i64(e8) * -1640531527
	if uint32(bV) <= 1 {
		goto aL
	}
	bW = bV & bU
aM:
	T = bW
	goto aq
e:
	aC = z
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = dk
	z = 1
	goto e
n:
	if bE != 0 {
		goto aN
	}
	bG = bD + 32
aO:
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+1724))
	if dX == 0 {
		goto aP
	}
	y = *(*int32)(unsafe.Add(a, uint32(ax)+1720))
	bH = -2
	bI = d * -480352335
	if uint32(bI) <= 1 {
		goto aQ
	}
	Q = bI & bH
aR:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1712)))
	R = int32(uint32(Q) >> (uint(bJ) % 32))
	ay = *(*int32)(unsafe.Add(a, uint32(y+R<<2)))
	if ay == 0 {
		z = x
		goto e
	}
	bK = 32 - bJ
	if y != 0 {
		goto aS
	}
	bL = 0
aT:
	az = y + bL<<2
	if Q == ay&-2 {
		goto aU
	}
aV:
	bM = -1
	bN = int32(int64(bM<<(uint(bK)%32)) ^ int64(bM))
	bO = bN & (R + 1)
	bP = *(*int32)(unsafe.Add(a, uint32(y+bO<<2)))
	if bP == 0 {
		z = x
		goto e
	}
	S = bO
	aA = bP
	aB = 2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aA&-2 {
		goto aX
	}
aY:
	bQ = (S + aB) & bN
	bR = *(*int32)(unsafe.Add(a, uint32(y+bQ<<2)))
	if bR != 0 {
		S = bQ
		aA = bR
		aB = aB + 1
		goto aW
	}
	z = x
	goto e
aI:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[56])))
	bF = dR
	goto aJ
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bG = dW & -4
	goto aO
aP:
	aC = 0
	goto p
aQ:
	Q = bH
	goto aR
aS:
	bL = int32(1) << (uint(bK) % 32)
	goto aT
q:
	if uint32(bT) < 2 {
		z = x
		goto e
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(az+bS<<4)+8))
	dk = e7
	goto o
aU:
	dY = *(*int32)(unsafe.Add(a, uint32(az+R<<4)))
	if dY == d {
		bS = R
		bT = ay
		goto q
	}
	goto aV
aX:
	dZ = *(*int32)(unsafe.Add(a, uint32(az+S<<4)))
	if dZ == d {
		bS = S
		bT = aA
		goto q
	}
	goto aY
aK:
	k = 0
	l = ak
	goto a
aL:
	bW = bU
	goto aM
ar:
	b0 = bZ
	goto as
at:
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	if h == d {
		k = V
		l = W
		goto a
	}
	b3 = 0
	if base.B2i32(d == b3)|base.B2i32(h == b3) != 0 {
		goto r
	}
	A = 0
	b4 = h & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == A {
		goto aZ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	b6 = d2 & 3
a0:
	if b6 != 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+4)))
	if d4&16 == 0 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(d5-8)))
	if 1 < uint64(dm) {
		dn = dm
		goto t
	}
	aJ = 0
u:
	if aJ == 0 {
		goto r
	}
	fa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ea = Fn1423(m, d, c+24)
	a = m.M
	b = m.StepsLeft
	if ea == 0 {
		goto D
	}
	fb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if fa == fb {
		k = V
		l = W
		goto a
	}
r:
	do = *(*int64)(unsafe.Add(a, uint32(n)+112))
	cl = 32 - base.I32_wrap_i64(do)&255
	eb = *(*int32)(unsafe.Add(a, uint32(n)+120))
	D = eb
	cm = cl
	cn = int32(1) << (uint(cl) % 32)
	dp = do
	goto au
f:
	aJ = C
	goto u
t:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = dn
	C = 1
	goto f
s:
	if b5 != 0 {
		goto a1
	}
	b7 = b4 + 32
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(b7)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)+1724))
	if d7 == 0 {
		goto a3
	}
	B = *(*int32)(unsafe.Add(a, uint32(aE)+1720))
	b8 = -2
	b9 = h * -480352335
	if uint32(b9) <= 1 {
		goto a4
	}
	X = b9 & b8
a5:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1712)))
	Y = int32(uint32(X) >> (uint(ca) % 32))
	aF = *(*int32)(unsafe.Add(a, uint32(B+Y<<2)))
	if aF == 0 {
		C = A
		goto f
	}
	cb = 32 - ca
	if B != 0 {
		goto a6
	}
	cc = 0
a7:
	aG = B + cc<<2
	if X == aF&-2 {
		goto a8
	}
a9:
	cd = -1
	ce = int32(int64(cd<<(uint(cb)%32)) ^ int64(cd))
	cf = ce & (Y + 1)
	cg = *(*int32)(unsafe.Add(a, uint32(B+cf<<2)))
	if cg == 0 {
		C = A
		goto f
	}
	Z = cf
	aH = cg
	aI = 2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aH&-2 {
		goto bb
	}
bc:
	ch = (Z + aI) & ce
	ci = *(*int32)(unsafe.Add(a, uint32(B+ch<<2)))
	if ci != 0 {
		Z = ch
		aH = ci
		aI = aI + 1
		goto ba
	}
	C = A
	goto f
aZ:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0<<2)+uint32(_consts[56])))
	b6 = d1
	goto a0
a1:
	d6 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	b7 = d6 & -4
	goto a2
a3:
	aJ = 0
	goto u
a4:
	X = b8
	goto a5
a6:
	cc = int32(1) << (uint(cb) % 32)
	goto a7
v:
	if uint32(ck) < 2 {
		C = A
		goto f
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(aG+cj<<4)+8))
	dn = e9
	goto t
a8:
	d8 = *(*int32)(unsafe.Add(a, uint32(aG+Y<<4)))
	if d8 == h {
		cj = Y
		ck = aF
		goto v
	}
	goto a9
bb:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG+Z<<4)))
	if d9 == h {
		cj = Z
		ck = aH
		goto v
	}
	goto bc
av:
	co = cn
	goto aw
ay:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == d {
		k = aa
		l = aN
		goto a
	}
	cx = 0
	if base.B2i32(d == cx)|base.B2i32(i == cx) != 0 {
		goto w
	}
	E = 0
	cy = i & -1048576
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == E {
		goto bd
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i-8)))
	cA = ee & 3
be:
	if cA != 0 {
		goto x
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+4)))
	if eg&16 == 0 {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(eh-8)))
	if 1 < uint64(dr) {
		ds = dr
		goto y
	}
	aT = 0
z:
	if aT == 0 {
		goto w
	}
	fd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	em = Fn1423(m, d, c+24)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto C
	}
	fe = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if fd == fe {
		k = aa
		l = aN
		goto a
	}
w:
	ff = *(*int64)(unsafe.Add(a, uint32(n)+112))
	en = *(*int32)(unsafe.Add(a, uint32(n)+120))
	H = en
	a7 = ff
	goto az
g:
	aT = G
	goto z
y:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ds
	G = 1
	goto g
x:
	if cz != 0 {
		goto bf
	}
	cB = cy + 32
bg:
	aO = *(*int32)(unsafe.Add(a, uint32(cB)))
	ej = *(*int32)(unsafe.Add(a, uint32(aO)+1724))
	if ej == 0 {
		goto bh
	}
	F = *(*int32)(unsafe.Add(a, uint32(aO)+1720))
	cC = -2
	cD = i * -480352335
	if uint32(cD) <= 1 {
		goto bi
	}
	ab = cD & cC
bj:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1712)))
	ac = int32(uint32(ab) >> (uint(cE) % 32))
	aP = *(*int32)(unsafe.Add(a, uint32(F+ac<<2)))
	if aP == 0 {
		G = E
		goto g
	}
	cF = 32 - cE
	if F != 0 {
		goto bk
	}
	cG = 0
bl:
	aQ = F + cG<<2
	if ab == aP&-2 {
		goto bm
	}
bn:
	cH = -1
	cI = int32(int64(cH<<(uint(cF)%32)) ^ int64(cH))
	cJ = cI & (ac + 1)
	cK = *(*int32)(unsafe.Add(a, uint32(F+cJ<<2)))
	if cK == 0 {
		G = E
		goto g
	}
	ad = cJ
	aR = cK
	aS = 2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aR&-2 {
		goto bp
	}
bq:
	cL = (ad + aS) & cI
	cM = *(*int32)(unsafe.Add(a, uint32(F+cL<<2)))
	if cM != 0 {
		ad = cL
		aR = cM
		aS = aS + 1
		goto bo
	}
	G = E
	goto g
bd:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec<<2)+uint32(_consts[56])))
	cA = ed
	goto be
bf:
	ei = *(*int32)(unsafe.Add(a, uint32(i-8)))
	cB = ei & -4
	goto bg
bh:
	aT = 0
	goto z
bi:
	ab = cC
	goto bj
bk:
	cG = int32(1) << (uint(cF) % 32)
	goto bl
A:
	if uint32(cO) < 2 {
		G = E
		goto g
	}
	fc = *(*int64)(unsafe.Add(a, uint32(aQ+cN<<4)+8))
	ds = fc
	goto y
bm:
	ek = *(*int32)(unsafe.Add(a, uint32(aQ+ac<<4)))
	if ek == i {
		cN = ac
		cO = aP
		goto A
	}
	goto bn
bp:
	el = *(*int32)(unsafe.Add(a, uint32(aQ+ad<<4)))
	if el == i {
		cN = ad
		cO = aR
		goto A
	}
	goto bq
aA:
	cP = int32(1) << (uint(32-base.I32_wrap_i64(a7)&255) % 32)
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = 0
	if base.B2i32(cT == aX)|base.B2i32(aX == cU) == cU {
		goto br
	}
bs:
	es = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = es + 1
	goto m
br:
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	er = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ep)+48)), base.Ui32(eq<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto bs
aD:
	ae = cW << (uint(32-ex) % 32)
	goto aE
aF:
	m.StepsLeft = b - 1
	ez = Fn5309(m, f, int32(uint32(ae)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto aG
V:
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+68))
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG+172)))
	if eF != eH {
		goto d
	}
	goto W
bt:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ad
h:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if eN != 1 {
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if eO != 0 {
		goto c
	}
	if c2 != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = ah
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(eQ) < uint32(eR) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
X:
	c3 = 3
	if uint32(c3) < uint32(u) {
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a0 = c3
	a1 = eL + u
	goto Y
Z:
	a2 = I
	goto aa
ab:
	c5 = a1
	goto ac
bu:
	m.StepsLeft = b - 1
	eP = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto bt
	}
	goto bv
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5301(m, aj, eT+840)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = 16
	*(*int64)(unsafe.Add(a, uint32(c7+c8))) = 0
	c9 = c7 + 40
	fh = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(c9))) = fh&4294967288 | -541165879294
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = eU + c8
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(dd+48))) = 0
	goto ah
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, ay, bQ, D, az, bR, R, i, bS, aA, bT, bU, aB, bV, bW, aC int64
	var aD, S, aE, bX, bY, aF, aG int64
	var T, U, r, s, bZ, j, E, t, F, V, b0, aH, aI, aJ, u, b1 int32
	var W, v, b2, X, aK, aL, b3, aM, aN, b4, b5, b6, g, aO, b7, aP int32
	var w, aQ, Y, G, aR, b8, Z, aS, b9, aa, aT, k, ca, cb, cc, ab int32
	var aU, x, cd, aV, aW, ce, y, cf, ac, z, cg, ad, aX, aY, ch, aZ int32
	var a0, ci, cj, ck, c, a1, cl, a2, H, n, cm, a3, a4, cn, a5, a6 int32
	var co, a7, a8, a9, ae, ba, e, af, cp, cq, bb, cr, cs, bc, ct, cu int32
	var bd, be, I, cv, bf, bg, cw, A, cx, ag, B, cy, ah, bh, bi, cz int32
	var bj, bk, cA, cB, cC, d, bl, cD, bm, J, o, cE, bn, bo, cF, bp int32
	var bq, cG, br, bs, bt, ai, bu, h, aj, l, bv, ak, f, al, cH, am int32
	var p, cI, an, C, bw, cJ, ao, ap, K, L, N, bx, aq, ar, as, by int32
	var at, O, bz, bA, bB, bC, bD, au, av, bE, bF, P, Q, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aw, cK, bP, cL, q int32
	_ = bZ
	ax = 0
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bZ = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto o
	}
	j = U
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E == 0 {
		q = j
		goto a
	}
	if uint32(r) < uint32(s) {
		goto q
	}
	t = l1
r:
	if uint32(r) < uint32(s) {
		goto s
	}
	F = T
t:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if V == 0 {
		goto u
	}
	if uint32(E) <= 2 {
		goto v
	}
	be = 0
	I = E + 1
	if 32769 <= uint32(I) {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1313)))
	if uint32(be) < uint32(cx) {
		goto x
	}
	m.StepsLeft = b - 1
	cC = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = cC
c:
	if d != 0 {
		goto y
	}
z:
	bu = 0
A:
	h = bu
d:
	if h == 0 {
		q = be
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if uint32(r) < uint32(s) {
		goto B
	}
	bv = l2
C:
	ak = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if uint32(f) <= uint32(l) {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8618838
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return q
o:
	j = T
	goto p
q:
	t = l2
	goto r
s:
	F = U
	goto t
u:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l3 == int32(uint32(b0&8)>>3) {
		q = j
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == aH {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aP = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, aJ, int32(uint32(b7&8)>>3), aP)
	a = m.M
	b = m.StepsLeft
	if w == aP {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aQ == G {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if k == 0 {
		q = aH
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = ca ^ 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(cb))
	m.StepsLeft = b
	return k
F:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1313)))
	if b1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	b6 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	g = b6
e:
	if g == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aO))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO
	k = g
	goto b
I:
	W = u + 1424
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = X + 24
	if !(uint32(aK) <= uint32(b2)) {
		m.StepsLeft = b - 1
		b5 = Fn3395(m, l0, 1, 42, 16, W)
		a = m.M
		b = m.StepsLeft
		g = b5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aL
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+1440))
	aM = b3 + aL
	*(*int32)(unsafe.Add(a, uint32(u)+1440)) = aM
	aN = X + 8
	if aM != 200 {
		g = aN
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+156))
	*(*int32)(unsafe.Add(a, uint32(u)+1432)) = b4
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = W
	g = aN
	goto e
J:
	k = 0
	goto b
G:
	k = 0
	goto b
H:
	if G == 0 {
		goto j
	}
	aR = G << 2
	if aR == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) < 3 {
		goto K
	}
	Z = b8
L:
	if Z != 0 {
		goto M
	}
	aS = 4
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(G) < 3 {
		goto O
	}
	aa = b9
P:
	if aa != 0 {
		goto Q
	}
	aT = 4
R:
	base.MemoryCopy(m, aS, aT, aR)
j:
	k = w
	goto b
K:
	Z = w + 8
	goto L
M:
	aS = Z
	goto N
O:
	aa = Y + 8
	goto P
Q:
	aT = aa
	goto R
v:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	if E != 1 {
		goto S
	}
	D = ay
T:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(V) < 3 {
		goto U
	}
	ab = cc
V:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	if V != 1 {
		goto W
	}
	R = az
X:
	i = D + R
	if 4294967295 < uint64(i) {
		goto Y
	}
	aU = 1
Z:
	if uint64(i) < uint64(R) {
		goto aa
	}
	x = aU
ab:
	if 32769 <= uint32(x) {
		goto ac
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1313)))
	if 0 < uint32(cf) {
		goto ad
	}
	m.StepsLeft = b - 1
	ck = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = ck
f:
	if c != 0 {
		goto ae
	}
af:
	ba = 0
ag:
	e = ba
g:
	if e == 0 {
		q = 0
		goto a
	}
	af = e + 8
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cq) < 3 {
		goto ah
	}
	bb = cp
ai:
	*(*uint32)(unsafe.Add(a, uint32(bb))) = uint32(i)
	if base.B2i32(uint64(i) < 4294967296)&base.B2i32(uint64(D) <= uint64(i)) == 0 {
		goto aj
	}
ak:
	if uint64(D) <= uint64(i) {
		goto al
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cu) < 3 {
		goto am
	}
	bd = ct
an:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 1
	m.StepsLeft = b
	return e
S:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	D = bQ<<32 | ay
	goto T
U:
	ab = F + 8
	goto V
W:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(ab)+4)))
	R = bR<<32 | az
	goto X
Y:
	aU = 2
	goto Z
aa:
	x = 3
	goto ab
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cd + aV
	aW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aW)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ce - aV
	e = aW
	goto g
ad:
	ac = y + 1424
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = ad + 24
	if !(uint32(aX) <= uint32(cg)) {
		m.StepsLeft = b - 1
		cj = Fn3395(m, l0, 1, 42, 16, ac)
		a = m.M
		b = m.StepsLeft
		c = cj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aY
	ch = *(*int32)(unsafe.Add(a, uint32(y)+1440))
	aZ = ch + aY
	*(*int32)(unsafe.Add(a, uint32(y)+1440)) = aZ
	a0 = ad + 8
	if aZ != 200 {
		c = a0
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1432)) = ci
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = ac
	c = a0
	goto f
ae:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l3 != 0 {
		goto ao
	}
	a1 = 0
ap:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(a1))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	if uint32(x) < 3 {
		ba = c
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	H = (x<<2 + 7) & 524280
	if base.B2i32(a2 == 0)|base.B2i32(1024 < uint32(H)) != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = a3 + H
	if uint32(cm) < uint32(a4) {
		goto aq
	}
	a7 = a3
	a8 = a4
ar:
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	e = c
	goto g
ao:
	a1 = 8
	goto ap
h:
	m.StepsLeft = b - 1
	a9 = Fn3406(m, cl+996, H, base.B2i32(a2 != 0))
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ae))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	goto af
aq:
	m.StepsLeft = b - 1
	cn = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cn != 99 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = a5 + H
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(co) < uint32(a6) {
		goto h
	}
	a7 = a5
	a8 = a6
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	e = c
	goto g
ah:
	bb = af
	goto ai
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cs) < 3 {
		goto at
	}
	bc = cr
au:
	bS = int64(uint64(i) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(bc)+4)) = uint32(bS)
	goto ak
at:
	bc = af
	goto au
al:
	m.StepsLeft = b
	return e
am:
	bd = af
	goto an
w:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cv + bf
	bg = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bg)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cw - bf
	h = bg
	goto d
x:
	ag = A + 1424
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = ah + 24
	if !(uint32(bh) <= uint32(cy)) {
		m.StepsLeft = b - 1
		cB = Fn3395(m, l0, 1, 42, 16, ag)
		a = m.M
		b = m.StepsLeft
		d = cB
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | bi
	cz = *(*int32)(unsafe.Add(a, uint32(A)+1440))
	bj = cz + bi
	*(*int32)(unsafe.Add(a, uint32(A)+1440)) = bj
	bk = ah + 8
	if bj != 200 {
		d = bk
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1432)) = cA
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = ag
	d = bk
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l3 != 0 {
		goto av
	}
	bl = 0
aw:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bl))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	if uint32(I) < 3 {
		bu = d
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bm = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	J = (I<<2 + 7) & 524280
	if base.B2i32(bm == 0)|base.B2i32(1024 < uint32(J)) != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = bn + J
	if uint32(cE) < uint32(bo) {
		goto ax
	}
	br = bn
	bs = bo
ay:
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br
	h = d
	goto d
av:
	bl = 8
	goto aw
i:
	m.StepsLeft = b - 1
	bt = Fn3406(m, cD+996, J, base.B2i32(bm != 0))
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	goto z
ax:
	m.StepsLeft = b - 1
	cF = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if cF != 99 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = bp + J
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(cG) < uint32(bq) {
		goto i
	}
	br = bp
	bs = bq
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	h = d
	goto d
k:
	if uint32(l) <= uint32(f) {
		aw = O
		goto l
	}
	bz = 1
	bA = f + bz
	if (l-f)&bz != 0 {
		goto aA
	}
	au = O
	av = f
aB:
	if bA == l {
		aw = au
		goto l
	}
	bE = av << 2
	bF = au
	P = bE + p
	Q = C + bE
	bG = l - av
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	bI = bF + bH
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	bJ = 4
	bK = *(*int32)(unsafe.Add(a, uint32(Q+bJ)))
	bL = bK + base.B2i32(uint32(bI) < uint32(bH))
	*(*int32)(unsafe.Add(a, uint32(P+bJ))) = bL
	bM = base.B2i32(uint32(bL) < uint32(bK))
	bN = 8
	bO = bG - 2
	if bO != 0 {
		bF = bM
		P = P + bN
		Q = Q + bN
		bG = bO
		goto aC
	}
	aw = bM
l:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	bP = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if uint32(al) <= uint32(bP) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p+bP<<2))) = aw
	m.StepsLeft = b - 1
	cL = Fn5355(m, l0, h)
	a = m.M
	b = m.StepsLeft
	q = cL
	goto a
m:
	O = base.I32_wrap_i64(aG)
	goto k
n:
	at = by << 2
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(at+ap))))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(at+C))))
	aF = bX + (aE + bY)
	*(*uint32)(unsafe.Add(a, uint32(p+at))) = uint32(aF)
	aG = int64(uint64(aF) >> 32)
	goto m
aD:
	if f&1 == 0 {
		aG = S
		goto m
	}
	by = as
	aE = S
	goto n
aE:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bv = l1
	goto C
D:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(al) < uint32(l) {
		goto aE
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(al) < 3 {
		goto aF
	}
	am = cH
aG:
	if am != 0 {
		goto aH
	}
	p = 4
aI:
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(l) < 3 {
		goto aJ
	}
	an = cI
aK:
	if an != 0 {
		goto aL
	}
	C = 4
aM:
	bw = 0
	if f == bw {
		O = bw
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(f) < 3 {
		goto aN
	}
	ao = cJ
aO:
	if ao != 0 {
		goto aP
	}
	ap = 4
aQ:
	if f == 1 {
		goto aR
	}
	K = C
	L = ap
	N = p
	bx = 0
	aA = ax
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	aB = bT + (aA + bU)
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(aB)
	aq = 4
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(L+aq))))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(K+aq))))
	aC = 32
	aD = bV + (bW + int64(uint64(aB)>>(uint(aC)%64)))
	*(*uint32)(unsafe.Add(a, uint32(N+aq))) = uint32(aD)
	S = int64(uint64(aD) >> (uint(aC) % 64))
	ar = 8
	as = bx + 2
	if f&-2 != as {
		K = K + ar
		L = L + ar
		N = N + ar
		bx = as
		aA = S
		goto aS
	}
	goto aD
aF:
	am = h + 8
	goto aG
aH:
	p = am
	goto aI
aJ:
	an = aj + 8
	goto aK
aL:
	C = an
	goto aM
aN:
	ao = ak + 8
	goto aO
aP:
	ap = ao
	goto aQ
aR:
	by = 0
	aE = ax
	goto n
aA:
	bB = f << 2
	bC = *(*int32)(unsafe.Add(a, uint32(bB+C)))
	bD = O + bC
	*(*int32)(unsafe.Add(a, uint32(p+bB))) = bD
	au = base.B2i32(uint32(bD) < uint32(bC))
	av = bA
	goto aB
}
func Fn5402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aO, L, aP, N, o, i, h, p, O, c, j, P, Q, d, e int32
	var R, f, q, S, T, U, V, W, X, Y, Z, r, s, aa, ab, ac int32
	var k, ad, t, ae, af, ag, u, ah, v, ai, w, aj, ak, al, x, am int32
	var an, ao, y, ap, z, A, aq, aQ, ar, as, at, au, av, aR, aw, ax int32
	var l, ay, az, aA, n, B, aB, C, D, aC, aD, E, aE, aF, aG, F int32
	var aH, G, H, I, aS, aI, aJ, J, aT, aK, aL, aU, aV, aW int32
	var aM, aN, g, aX int64
	K = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	N = base.I32_wrap_i64(aM) & 255
	o = 32 - N
	i = int32(1) << (uint(o) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto c
	}
	p = K
d:
	if uint32(int32(uint32(p*3)>>2)) <= uint32(L+aP) {
		goto e
	}
	aw = o
	ax = N
	l = h
	ay = i
f:
	az = -2
	aA = aO * -480352335
	if uint32(aA) <= 1 {
		goto g
	}
	n = aA & az
h:
	B = int32(uint32(n) >> (uint(ax) % 32))
	aB = 2
	C = l + B<<(uint(aB)%32)
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(D) < uint32(aB) {
		goto i
	}
	aD = -1
	E = 1
	aE = B
	aF = C
	aG = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG | F
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = (E + aE) & int32(int64(aD<<(uint(aw)%32))^int64(aD))
	H = aH + G<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(F) < uint32(I) {
		E = E + F
		aE = G
		aF = H
		aG = I
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aI = H
	aJ = I
	J = aH + int32(1)<<(uint(32-aS)%32)<<2 + G<<3
k:
	if aJ == 1 {
		goto l
	}
	aL = n
m:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aL
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + 1
a:
	m.StepsLeft = b
	return
c:
	p = i
	goto d
e:
	O = 2
	if uint32(L) < uint32(int32(uint32(p)>>(uint(O)%32))) {
		goto n
	}
	c = i
o:
	if 1073741824 < uint32(c) {
		goto a
	}
	aN = base.I64_extend_i32_u(c) * 12
	if base.I32_wrap_i64(int64(uint64(aN)>>32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, base.I32_wrap_i64(aN))
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	P = c & 7
	Q = j + c<<2
	if uint32(c) < 8 {
		goto p
	}
	d = Q
	e = j
	R = c & 2147483640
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
	q = 8
	*(*int64)(unsafe.Add(a, uint32(d+q))) = g
	*(*int32)(unsafe.Add(a, uint32(e+q))) = f
	S = 16
	*(*int64)(unsafe.Add(a, uint32(d+S))) = g
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	T = 24
	*(*int64)(unsafe.Add(a, uint32(d+T))) = g
	*(*int32)(unsafe.Add(a, uint32(e+S))) = f
	U = 32
	*(*int64)(unsafe.Add(a, uint32(d+U))) = g
	*(*int32)(unsafe.Add(a, uint32(e+20))) = f
	*(*int64)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(e+T))) = f
	*(*int64)(unsafe.Add(a, uint32(d+48))) = g
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f
	*(*int64)(unsafe.Add(a, uint32(d+56))) = g
	V = e + U
	W = d - -64
	X = R - q
	if X != 0 {
		d = W
		e = V
		R = X
		goto q
	}
	if P == 0 {
		goto b
	}
	Y = W
	Z = V
r:
	r = Y
	s = Z
	aa = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	ab = aa - 1
	if ab != 0 {
		r = r + 8
		s = s + 4
		aa = ab
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(c) < 2 {
		goto t
	}
	ac = base.I32_clz(c - 1)
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(ac) | aM&-256 + 256
	if h != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	av = 32 - au
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = av
	ax = au
	l = aR
	ay = int32(1) << (uint(av) % 32)
	goto f
n:
	c = O << (uint(o) % 32)
	goto o
p:
	Y = Q
	Z = j
	goto r
t:
	ac = 32
	goto u
v:
	k = h
	ad = K
	t = h + i<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(ae) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	at = ad + 1
	if i != at {
		k = k + 4
		ad = at
		t = t + 8
		goto x
	}
	goto w
y:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = 32 - af
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = ae & -2
	v = int32(uint32(ah) >> (uint(af) % 32))
	ai = 2
	w = u + v<<(uint(ai)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aj) < uint32(ai) {
		goto A
	}
	al = -1
	x = 1
	am = w
	an = v
	ao = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = ao | y
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = (x + an) & int32(int64(al<<(uint(ag)%32))^int64(al))
	A = ap + z<<2
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(y) < uint32(aq) {
		x = x + y
		am = A
		an = z
		ao = aq
		goto B
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ar = A
	as = ap + int32(1)<<(uint(32-aQ)%32)<<2 + z<<3
C:
	*(*int32)(unsafe.Add(a, uint32(ar))) = ah
	aX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(as))) = aX
	goto z
A:
	if u != 0 {
		goto D
	}
	ak = 0
E:
	ar = w
	as = u + ak<<2 + v<<3
	goto C
D:
	ak = int32(1) << (uint(ag) % 32)
	goto E
g:
	n = az
	goto h
i:
	if l != 0 {
		goto F
	}
	aC = 0
G:
	aI = C
	aJ = D
	J = l + aC<<2 + B<<3
	goto k
F:
	aC = ay
	goto G
l:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aT - aK
	aL = n | aK
	goto m
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aC, c, aD, C, r, aE, Y, D, l, s, t, n, Z, aa, o int32
	var aF, ab, E, f, d, ac, aG, u, ad, F, ae, af, G, ag, ah, H int32
	var i, I, aH, aI, J, v, ai, aJ, w, aj, x, ak, y, K, al, aK int32
	var aL, L, aM, aN, am, an, N, ao, O, P, ap, aq, aO, ar, aP, as int32
	var Q, R, at, aQ, S, au, T, aR, z, p, aS, U, av, aw, aT, aU int32
	var aV, ax, ay, aW, V, aX, aY, W, aZ, a0, az, A int32
	var j, k, a1, a2, a3, e, g int64
	var aA, q, aB, h float32
	var a4, a5, X, a6 float64
	B = 0
	aC = m.G0
	c = aC - 128
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	r = *(*int32)(unsafe.Add(a, uint32(C-12)))
	if r == B {
		o = B
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(aE+40)))
	D = C
	l = Y
	s = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int64)(unsafe.Add(a, uint32(D)))
	k = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto o
	}
	if k == -541165879296 {
		goto p
	}
	if 18446743528248705023 < uint64(j) {
		t = l
		goto e
	}
	n = l
	q = base.F32_demote_f64(base.F64_reinterpret_i64(j))
b:
	*(*float32)(unsafe.Add(a, uint32(n))) = q
	Z = 1
	aa = s + Z
	if r != aa {
		D = D + 8
		l = l + 4
		s = aa
		goto n
	}
	A = Z
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return A
d:
	if o == r {
		A = 1
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	ab = 56
	E = c + ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	f = r - o
	if 9 <= uint32(f) {
		goto q
	}
	am = E
	an = 0
r:
	N = 3
	ao = C + o<<(uint(N)%32)
	O = an<<(uint(N)%32) + am
	P = ao
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(O))) = a3
	ap = 8
	aq = P + ap
	if uint32(aq) < uint32(ao+f<<(uint(N)%32)) {
		O = O + ap
		P = aq
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = aO + f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	if ar == 0 {
		goto t
	}
	as = 0
	Q = as
	R = o << 2
	at = as
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = *(*int64)(unsafe.Add(a, uint32(aQ+Q)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	g = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto v
	}
	if g == -541165879296 {
		h = base.F32_convert_i32_s(base.I32_wrap_i64(e))
		goto a
	}
	if uint64(e) <= 18446743528248705023 {
		h = base.F32_demote_f64(base.F64_reinterpret_i64(e))
		goto a
	}
	if g == -532575944704 {
		h = float32(0)
		goto a
	}
	if g != -515396075520 {
		goto f
	}
w:
	if base.I32_wrap_i64(e) != 0 {
		goto x
	}
	aB = float32(0)
y:
	h = aB
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+40)))
	*(*float32)(unsafe.Add(a, uint32(aV+R))) = h
	ax = 1
	ay = at + ax
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ay) < uint32(aW) {
		Q = Q + 8
		R = R + 4
		at = ay
		goto u
	}
	V = ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	W = V
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az == E {
		A = W
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	A = W
	goto c
e:
	if k == -532575944704 {
		n = t
		q = float32(0)
		goto b
	}
	if base.I32_wrap_i64(j) != 0 {
		goto A
	}
	aA = float32(0)
B:
	if k == -515396075520 {
		n = t
		q = aA
		goto b
	}
	n = t
	q = math.Float32frombits(uint32(0x7fc00000))
	goto b
o:
	if base.B2i32(base.B2i32(k == -532575944704)|base.B2i32(k == -515396075520) == 0)&base.B2i32(k != -523986010112) != 0 {
		o = s
		goto d
	}
	t = Y + s<<2
	goto e
p:
	n = l
	q = base.F32_convert_i32_s(base.I32_wrap_i64(j))
	goto b
A:
	aA = float32(1)
	goto B
q:
	d = c + 32
	ac = c + 56
	if f == 1 {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 1
	if f == ad {
		goto E
	}
	G = f + u
	if base.B2i32(uint32(G) < uint32(f))|base.B2i32(134217727 < uint32(G)) != 0 {
		H = 0
		goto h
	}
	ag = 1
	ah = 3
	H = int32(uint32(ag<<(uint(0-base.I32_clz(G<<(uint(ah)%32)-ag))%32)) >> (uint(ah) % 32))
h:
	i = H
i:
	if i == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != ac {
		goto G
	}
	J = i
H:
	m.StepsLeft = b - 1
	v = Fn163(m, d, J)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto I
	}
J:
	L = base.B2i32(v != 0)
j:
	if L == 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	am = aM
	an = aN
	goto r
G:
	m.StepsLeft = b - 1
	x = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto L
	}
M:
	L = base.B2i32(x != 0)
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == ac {
		J = 16
		goto H
	}
	goto D
E:
	if u == 0 {
		H = ad
		goto h
	}
	if 134217727 < uint32(u) {
		i = 0
		goto i
	}
	F = 1
	ae = u << (uint(F) % 32)
	af = ae << 3
	i = base.B2i32(7 < uint32(F<<(uint(0-base.I32_clz(af-F))%32)-af)) | ae
	goto i
F:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&1 != 0 {
		goto N
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(aH)
O:
	L = 0
	goto j
N:
	m.StepsLeft = b - 1
	Fn6732(m, I&-2)
	a = m.M
	b = m.StepsLeft
	goto O
I:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = w + ai
	if !(uint32(aj) < uint32(ai+aJ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
		goto J
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(w+v))) = a1
	w = w + 8
	goto P
L:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	K = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = y + ak
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(al) < uint32(K+aK<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
		goto M
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(y+x))) = a2
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = y + 8
	K = aL
	goto Q
K:
	W = 0
	goto z
t:
	V = 1
	goto g
R:
	V = 0
	goto g
k:
	goto R
l:
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+120))
	h = base.F32_demote_f64(a6)
	goto a
S:
	m.StepsLeft = b - 1
	aT = Fn1672(m, l0, c+8, c+120)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto k
	}
	goto l
f:
	h = math.Float32frombits(uint32(0x7fc00000))
	goto a
v:
	if g == -532575944704 {
		h = float32(0)
		goto a
	}
	if g == -523986010112 {
		goto f
	}
	if g == -515396075520 {
		goto w
	}
	if g != -489626271744 {
		goto S
	}
	S = base.I32_wrap_i64(e)
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au&16 == 0 {
		goto T
	}
	z = S
	p = au
U:
	if p&2048 != 0 {
		X = base.F64_convert_i32_u(int32(uint32(p) >> 16))
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if p&64 != 0 {
		goto V
	}
	U = aS
W:
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if p&1024 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	a5 = Fn1803(m, U, av)
	a = m.M
	b = m.StepsLeft
	X = a5
m:
	*(*float64)(unsafe.Add(a, uint32(c+120))) = X
	aw = 1
Y:
	if aw != 0 {
		goto l
	}
	goto k
T:
	m.StepsLeft = b - 1
	T = Fn5955(m, S, l0)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(T)))
		z = T
		p = aR
		goto U
	}
	aw = 0
	goto Y
V:
	U = z + 8
	goto W
X:
	m.StepsLeft = b - 1
	a4 = Fn1801(m, U, av)
	a = m.M
	b = m.StepsLeft
	X = a4
	goto m
x:
	aB = float32(1)
	goto y
}
func Fn5917(m *base.Module, l0 int32, l1 int32) int32 {
	var k uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, d, aK, u, aL, X, aM, aN, v, Y, aO, aP, w, Z, e, aQ int32
	var aa, c, ab, aR, aS, ac, ad, aT, f, ae, x, aU, af, aV, aW, aX int32
	var aY, aZ, y, n, ag, a0, ah, ai, o, a1, aj, ak, al, am, z, A int32
	var B, C, D, a2, E, p, a3, F, G, H, q, an, a4, ao, ap, r int32
	var a5, aq, ar, as, at, I, J, K, L, N, a6, O, s, a7, P, Q int32
	var au, a8, a9, R, t, ba, bb, av, bc, aw, ax, bd, be, ay, bf, bg int32
	var az, bh, bi, bj, bk, S, bl, bm, aA, bn, bo, aB, g, bp, bq, aC int32
	var br, bs, aD, bt, bu, aE, bv, bw, bx, by, T, bz, bA, aF, bB int32
	var h, U, V, bC, l, bD, aG, W, aH int64
	var bE, i, aI, j float64
	_, _, _, _, _, _, _, _, _ = aW, aX, aY, a3, a7, bl, bn, bz, bB
	aJ = m.G0
	d = aJ - 32
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aN != 0 {
		goto m
	}
	v = 8637704
n:
	h = *(*int64)(unsafe.Add(a, uint32(v)))
	if h&-2147483648 == -541165879296 {
		goto o
	}
	U = h & -4294967296
	if U == -523986010112 {
		goto p
	}
	if U == -541165879296 {
		j = base.F64_convert_i32_s(base.I32_wrap_i64(h))
		goto b
	}
	if uint64(h) < 18446743528248705024 {
		goto q
	}
	if U != -489626271744 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h))))
	if Y&2048 == 0 {
		goto g
	}
	j = base.F64_convert_i32_u(int32(uint32(Y) >> 16))
b:
	if base.F64_lt(j, float64(0))|base.F64_ge(j, float64(9.007199254740992e+15)) == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	g = 0
a:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = d + 32
	m.StepsLeft = b
	return g
h:
	aC = 8530192
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br+40)))
	m.StepsLeft = b - 1
	aD = Fn927(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	if bt < 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bu = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aE = bu
u:
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	bw = *(*int32)(unsafe.Add(a, _consts[46]))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bx == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	by = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	bz = Fn985(m, aC, by, 1, T)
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
v:
	m.StepsLeft = b - 1
	bA = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	aF = 25925896
	m.StepsLeft = b - 1
	bB = Fn985(m, aD, bA, 1, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bw
	*(*int32)(unsafe.Add(a, _consts[45])) = bv
	if base.B2i32(aE == 0) == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aB = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 632, aB, 1)
	a = m.M
	b = m.StepsLeft
	g = aB
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8621523
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo+40))) = Q
	goto h
B:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607159
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bc = m.G1
	aw = 40
	*(*int32)(unsafe.Add(a, uint32(bc+aw))) = ab
	ax = 8530256
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd+aw)))
	m.StepsLeft = b - 1
	ay = Fn927(m, be)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, _consts[44]))
	if bf < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bg = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	az = bg
G:
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	bi = *(*int32)(unsafe.Add(a, _consts[46]))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bj == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bk = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	S = 25925896
	m.StepsLeft = b - 1
	bl = Fn985(m, ax, bk, 1, S)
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
H:
	m.StepsLeft = b - 1
	bm = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	aA = 25925896
	m.StepsLeft = b - 1
	bn = Fn985(m, ay, bm, 1, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bi
	*(*int32)(unsafe.Add(a, _consts[45])) = bh
	if base.B2i32(az == 0) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
K:
	av = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 625, av, 1)
	a = m.M
	b = m.StepsLeft
	g = av
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aQ == 1 {
		goto L
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a9 != 1 {
		goto z
	}
	R = base.I32_wrap_i64(l)
M:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	if R != t {
		goto N
	}
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bb-16))) = -523986010112
	g = 1
	goto a
j:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(w+24))))
	if uint64(bC) < uint64(V) {
		goto K
	}
	l = V
	Z = w + 16
	goto i
m:
	v = aM
	goto n
o:
	w = u
	V = h & 2147483647
	goto j
p:
	l = 0
	Z = u + 16
	goto i
r:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = aP
	V = base.I64_trunc_sat_f64_u(j)
	goto j
q:
	i = base.F64_reinterpret_i64(h)
P:
	if base.F64_eq(i, float64(0)) != 0 {
		j = float64(0)
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		goto Q
	}
	aI = float64(0)
R:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		j = aI
		goto b
	}
	j = base.F64_add(base.F64_trunc(i), float64(0))
	goto b
g:
	m.StepsLeft = b - 1
	aO = Fn1672(m, l0, v, d+24)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto s
	}
	bE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	i = bE
	goto P
Q:
	aI = i
	goto R
L:
	if base.B2i32(l&65535 == 0) == 0 {
		goto S
	}
	c = e + 24
	m.StepsLeft = b - 1
	ab = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	bD = base.AtomicLoad64_32u(m, aS, int32(8))
	if uint64(bD) <= uint64(l) {
		goto T
	}
	H = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	an = q & 128
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = q & 15
	if ao == H {
		J = H
		K = H
		goto c
	}
	ap = m.G1
	r = ap + 52
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 != aq&1073741823 {
		P = 63
		goto d
	}
	if q&3 != 1 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ar == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar - 1
	Q = 0
U:
	if Q != 0 {
		goto A
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 427, au, 1)
	a = m.M
	b = m.StepsLeft
	g = au
	goto a
S:
	aa = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 426, aa, 1)
	a = m.M
	b = m.StepsLeft
	g = aa
	goto a
V:
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a8+40))) = G
	goto h
T:
	ac = base.I32_wrap_i64(l)
	ad = -1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+52))
	x = ae & 255
	if ac&int32(int64(ad<<(uint(x)%32))^int64(ad)) != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if aU != ae {
		goto C
	}
	aG = *(*int64)(unsafe.Add(a, uint32(f)+56))
	W = base.I64_extend_i32_u(int32(uint32(ac) >> (uint(x) % 32)))
	if uint64(W) <= uint64(aG) {
		goto W
	}
X:
	y = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = n & 128
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = n & 15
	if ah == y {
		A = y
		B = y
		goto e
	}
	ai = m.G1
	o = ai + 52
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 != aj&1073741823 {
		F = 63
		goto f
	}
	if n&3 != 1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ak == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak - 1
	G = 0
Y:
	if G != 0 {
		goto V
	}
	g = base.B2i32(uint64(W) <= uint64(aG))
	goto a
W:
	aH = W * base.I64_extend_i32_u(int32(1)<<(uint(x)%32))
	if base.I32_wrap_i64(int64(uint64(aH)>>32)) != 0 {
		goto B
	}
	af = base.I32_wrap_i64(aH)
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	if af != aV {
		goto Z
	}
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aZ-16))) = -523986010112
	goto X
Z:
	aW = 8
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(af))
	goto aa
f:
	G = F
	goto Y
e:
	C = e + 28
ab:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(A)))
	if D != a2 {
		goto ab
	}
	E = 0
	if base.B2i32(ah == E)|base.B2i32(ag == E) == E {
		goto ac
	}
ad:
	p = 0
	if base.B2i32(a0 == p)&base.B2i32(p <= D) != 0 {
		F = p
		goto f
	}
	a3 = base.AtomicNotify(m, C, int32(0), int32(1))
	F = p
	goto f
l:
	if ag != 0 {
		goto ae
	}
af:
	al = aj << 1 & (n << 29) >> 31 & 2147483647
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	if z == ai+124 {
		A = al
		B = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = am
	A = al
	B = o
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = e + 40
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto ad
d:
	Q = P
	goto U
c:
	L = e + 28
ag:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	a6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(N), base.Ui32(J)))
	if N != a6 {
		goto ag
	}
	O = 0
	if base.B2i32(ao == O)|base.B2i32(an == O) == O {
		goto ah
	}
ai:
	s = 0
	if base.B2i32(a4 == s)&base.B2i32(s <= N) != 0 {
		P = s
		goto d
	}
	a7 = base.AtomicNotify(m, L, int32(0), int32(1))
	P = s
	goto d
k:
	if an != 0 {
		goto aj
	}
ak:
	as = aq << 1 & (q << 29) >> 31 & 2147483647
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	if I == ap+124 {
		J = as
		K = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = at
	J = as
	K = r
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = e + 40
	goto ak
ah:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto ai
N:
	if uint32(R) < uint32(t) {
		goto y
	}
	ba = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e)+8)), base.Ui32(t), base.Ui32(R)))
	if ba != t {
		goto M
	}
	goto O
F:
	az = 0
	goto G
I:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto J
t:
	aE = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn6380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, k, c, aQ, d, aR, Q, i, aS, aT, R, aU, aV, aW, aX, f int32
	var S, aY, aZ, T, a0, a1, a2, U, a3, a4, a5, a6, a7, a8, l, V int32
	var W, X, z, a9, Y, ba, A, Z, bb, aa, bc, ab, bd, be, ac, bf int32
	var ad, g, e, bg, ae, h, bh, af, ag, bi, bj, bk, B, j, bl, ah int32
	var ai, bm, aj, ak, bn, al, am, an, ao, C, bo, ap, n, aq, bp, ar int32
	var s, t, bq, br, bs, D, as, bt, bu, at, E, F, bv, bw, u, G int32
	var bx, by, au, v, H, I, w, av, x, o, aw, ax, ay, az, aA, aB int32
	var J, K, aC, bz, bA, bB, aD, bC, y, L, aE, N, aF, bD, aG, aH int32
	var bE, aI, aJ, O, aK, bF, p, bG, bH, bI, bJ, bK, P, aL, bL, bM int32
	var aM, q, bN, bO int32
	var aN, aO, aP, bP, bQ, bR, bS, bT, bU, bV, bW int64
	_, _ = bu, bM
	r = 0
	k = m.G0
	c = k + -64
	m.G0 = c
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aQ-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	Q = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Q == r {
		goto o
	}
	A = Q
p:
	Z = A << 1
	if uint32(Z) < 1073741823 {
		g = A
		e = Z
		goto d
	}
	if l0 != 0 {
		goto q
	}
r:
	q = 0
b:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	m.G0 = c - -64
	m.StepsLeft = b
	return q
d:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + -32
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	h = k + -60
	if uint32(e) < 25 {
		E = 1
		goto h
	}
	if 1073741823 <= uint32(e) {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1308)))
	if bk != 1 {
		goto c
	}
	B = (e + 7) & 2147483640
	if 1024 < uint32(B) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = ah + B
	if uint32(bl) < uint32(ai) {
		goto t
	}
	al = ah
	am = ai
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	s = al
	t = 1
e:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	switch bq - 2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = e
	E = 1
h:
	F = E
j:
	if F == 0 {
		p = ae
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bw != 0 {
		goto x
	}
	u = h
y:
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx-16))))
	if by&8 != 0 {
		goto z
	}
	if g == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G+40)))
	y = u
	L = bC
	aE = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 159 < uint32(N) {
		goto B
	}
	aF = 0
C:
	bD = aF + int32(uint32(N)>>4) + 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bD)
	aG = N & 15
	if 9 < uint32(aG) {
		goto D
	}
	aH = 0
E:
	bE = aH + aG + 48
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(bE)
	aI = 1
	aJ = aE - aI
	if aJ != 0 {
		y = y + 2
		L = L + aI
		aE = aJ
		goto A
	}
f:
	O = 0
	m.StepsLeft = b - 1
	aK = Fn5990(m, k+-60, l0, e, O)
	a = m.M
	b = m.StepsLeft
	if aK == O {
		p = O
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bF-16))) = base.I64_extend_i32_u(aK) | -489626271744
	p = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25380888
	bG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	switch bI - 2 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		q = p
		goto b
	}
l:
	g = 0
	e = r
	goto d
H:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd-16))))
	if be&8 != 0 {
		goto g
	}
	aP = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	if aP&-4294967296 == -515396075520 {
		goto g
	}
	ac = base.I32_wrap_i64(aP)
	if ac == 0 {
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ac+40))))
	if bf&8 != 0 {
		ad = 602
		goto I
	}
g:
	ad = 605
I:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ad, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto b
o:
	i = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS-16))))
	if aT&8 != 0 {
		f = i
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aN&-4294967296 == -515396075520 {
		f = i
		goto a
	}
	R = base.I32_wrap_i64(aN)
	if R == 0 {
		f = i
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(R+40)))
	if base.B2i32(aO&8 == 0) == 0 {
		goto J
	}
	if aO&16 == 0 {
		f = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aU != 0 {
		f = i
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if aV != 0 {
		f = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if aW != 0 {
		f = 1
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	f = base.B2i32(aX != 0)
a:
	S = f
K:
	if S != 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 25489056 {
		goto l
	}
	U = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if a3 == U {
		g = U
		e = r
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	a6 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto L
	}
	V = 25494368
	if uint32(l) < uint32(V) {
		goto M
	}
	W = V
N:
	if uint32(l) < 25494080 {
		goto O
	}
	X = W
P:
	z = base.I32_div_s(l-X, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[18])))
	Y = a9
R:
	ba = base.I32_div_u_s(a5-a6, Y)
	A = ba
	goto p
J:
	S = 1
	goto K
Q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Y = 1
	goto R
M:
	W = 25494080
	goto N
O:
	X = 25493792
	goto P
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bb + aa
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bc - aa
	goto r
s:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bh + af
	ag = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ag)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bi - af
	F = ag
	goto j
c:
	if uint32(e) <= 513 {
		goto S
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, e+9)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	aq = 1
	bp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(aq))
	ar = n + 8
	*(*uint8)(unsafe.Add(a, uint32(ar+e))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e + aq
	s = ar
	t = 3
	goto e
t:
	m.StepsLeft = b - 1
	bm = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if bm != 99 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = aj + B
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(bn) < uint32(ak) {
		goto c
	}
	al = aj
	am = ak
	goto u
S:
	an = 2
	m.StepsLeft = b - 1
	ao = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		s = ao
		t = an
		goto e
	}
	C = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	ap = Fn5610(m, bo, C, e, C, l0)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		s = ap
		t = an
		goto e
	}
	E = C
	goto h
T:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto j
m:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto i
w:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+40))
	D = bs - 8
	as = 1
	bt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(as)))
	if bt != as {
		goto i
	}
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	at = D
	goto m
v:
	br = *(*int32)(unsafe.Add(a, uint32(h)+40))
	at = br
	goto m
x:
	u = bv
	goto y
z:
	au = *(*int32)(unsafe.Add(a, uint32(G+40)))
	v = g & -4
	if v != 0 {
		goto U
	}
	aB = u
V:
	if v == g {
		goto f
	}
	J = aB
	K = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K+au))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aC&15)+uint32(_consts[57]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>4))+uint32(_consts[57]))))
	bB = bz<<8 | bA
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(bB)
	aD = K + 1
	if uint32(aD) < uint32(g) {
		J = J + 2
		K = aD
		goto W
	}
	goto f
U:
	H = u
	I = r
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = au + I
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = 15
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(av&x)+uint32(_consts[57]))))
	o = 4
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(o)%32)))+uint32(_consts[57]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(o)%32)))+uint32(_consts[57]))))
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(aw&x)+uint32(_consts[57]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(o)%32)))+uint32(_consts[57]))))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(ax&x)+uint32(_consts[57]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(o)%32)))+uint32(_consts[57]))))
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(ay&x)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(H))) = bP<<8 | bQ | bR<<16 | bS<<24 | bT<<32 | bU<<40 | bV<<48 | bW<<56
	az = H + 8
	aA = I + o
	if uint32(aA) < uint32(v) {
		H = az
		I = aA
		goto X
	}
	aB = az
	goto V
B:
	aF = 39
	goto C
D:
	aH = 39
	goto E
n:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	q = p
	goto b
G:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = bK - 8
	aL = 1
	bL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(aL)))
	if bL != aL {
		q = p
		goto b
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	aM = P
	goto n
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = bJ
	goto n
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var p, l, n, L, N, O, g, h, aF, aG, P, aH, aI, Q, aJ, aK int32
	var aL, aM, y, z, A, B, R, aN, aO, S, T, q, i, r, e, s int32
	var aP, f, c, U, d, V, W, o, X, Y, Z, t, aa, aQ, aR, aS int32
	var ab, ac, C, ad, ae, D, af, ag, ah, E, F, aT, ai, aj, ak, al int32
	var G, am, an, ao, ap, aU, j, aq, ar, aV, u, aW, aX, H, as, at int32
	var aY, au, av, aw, v, w, k, ax, aZ, I, J, x, K, ay, az, aA int32
	var aB, aC, aD, aE int32
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == p {
		goto f
	}
	if l == n {
		goto b
	}
	q = l - n
	i = 0
	r = p
	e = p
	s = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aP + i
	c = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= c {
		goto h
	}
	U = 255
	if uint32((base.I32_clz((c^-1)&U)-29)&U) <= 252 {
		goto a
	}
	d = base.I32_clz(c<<24 ^ -1)
	V = i + d
	if uint32(q) < uint32(V) {
		goto i
	}
	Y = -32
	Z = f + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(c == Y)&base.B2i32(t&Y != -96)|base.B2i32(c == -19)&base.B2i32(-97 < t)|(base.B2i32(c == -16)&base.B2i32(t < -112)|base.B2i32(c == -12)&base.B2i32(-113 < t)) != 0 {
		goto a
	}
	aa = c & 255
	if uint32(c) <= 4294967231 {
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if -64 <= aQ {
		goto a
	}
	if d == 2 {
		goto c
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < aR {
		goto a
	}
	if d == 3 {
		goto c
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -65 < aS {
		goto a
	}
	if d == 1 {
		I = aa
		J = r
		x = e
		K = s
		goto d
	}
c:
	ab = -1
	ac = int32(int64(ab<<(uint(7-d)%32))^int64(ab)) & aa
	C = d - 1
	ad = C & 3
	if ad != 0 {
		goto j
	}
	al = f
	G = ac
	am = C
	an = r
	ao = s
k:
	ap = 2
	aU = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ap)%32))+uint32(_consts[58])))
	if 3 <= uint32(d-ap) {
		goto l
	}
	v = G
	w = an
	k = ao
m:
	if base.B2i32(w&67108832 == 864)|base.B2i32(uint32(v) < uint32(aU)) != 0 {
		goto e
	}
	if uint32(k) < 65536 {
		I = v
		J = w
		x = e
		K = k
		goto d
	}
	if 1114111 < uint32(k) {
		goto e
	}
	ax = 1
	aZ = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l1+e<<(uint(ax)%32)))) = uint16(aZ)
	I = v&1023 | -9216
	J = w
	x = e + ax
	K = k
d:
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(l1+x<<(uint(ay)%32)))) = uint16(I)
	az = V - ay
	aA = J
	aB = x
	aC = K
n:
	aD = 1
	aE = az + aD
	if uint32(aE) < uint32(q) {
		i = aE
		r = aA
		e = aB + aD
		s = aC
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l == n {
		goto b
	}
	L = l - n
	N = L & 3
	O = 0
	if uint32(n-l) <= 4294967292 {
		goto q
	}
	z = O
r:
	A = z
	B = l1 + z<<1
	R = N
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+A))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aO)
	S = 1
	T = R - S
	if T != 0 {
		A = A + S
		B = B + 2
		R = T
		goto s
	}
	goto b
q:
	g = O
	h = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aG)
	P = 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+P))) = uint16(aI)
	Q = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+g+P))))
	*(*uint16)(unsafe.Add(a, uint32(h+Q))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+6))) = uint16(aM)
	y = g + Q
	if L&-4 != y {
		g = y
		h = h + 8
		goto t
	}
	if N == 0 {
		goto b
	}
	z = y
	goto r
h:
	*(*uint16)(unsafe.Add(a, uint32(l1+e<<1))) = uint16(c)
	az = i
	aA = r
	aB = e
	aC = s
	goto n
i:
	if uint32(q) < uint32(i+2) {
		goto p
	}
	W = -32
	o = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	X = -112
	if base.B2i32(c == W)&base.B2i32(o&W != -96)|base.B2i32(c == -19)&base.B2i32(-97 < o)|(base.B2i32(c == -16)&base.B2i32(o < X)|base.B2i32(c == -12)&base.B2i32(X <= o))|(base.B2i32(d == 3)|base.B2i32(-64 <= o)) != 0 {
		goto a
	}
	if uint32(q) < uint32(i+3) {
		goto o
	}
	goto a
j:
	ae = f
	D = ac
	af = C
	ag = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = D << 6
	E = 1
	F = ae + E
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = ah | aT&63
	aj = af - E
	ak = ag - E
	if ak != 0 {
		ae = F
		D = ai
		af = aj
		ag = ak
		goto u
	}
	al = F
	G = ai
	am = aj
	an = D
	ao = ah
	goto k
l:
	j = al + 4
	aq = G
	ar = am
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	u = 63
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j-3))))
	H = 6
	as = aV&u | (aW&u|(aq<<12|aX&u<<(uint(H)%32)))<<(uint(H)%32)
	at = as << (uint(H) % 32)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	au = at | aY&u
	av = 4
	aw = ar - av
	if aw != 0 {
		j = j + av
		aq = au
		ar = aw
		goto v
	}
	v = au
	w = as
	k = at
	goto m
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, H, b, f, d, I, h, i, j, J, K, L, N, k, l, n int32
	var o, O, p, P, Q, R, q, S, T, U, r, e, s, t, V, W int32
	var X, Y, Z, aa, ab, ac, ad, u, ae, af, ag, ah, ai, aj, ak, v int32
	var w, al, am, an, ao, ap, aq, ar, as, at, x, au, av, y, aw, ax int32
	var ay, az, z, A, B, C, aA, aB int32
	var D, E, F, G, aC int64
	_, _ = Z, ap
	g = 0
	H = m.G0
	b = H - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	f = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = -506806140923
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(base.B2i32(D == E))
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = b + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	i = b + 56
	if D != E {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+l1<<3)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	m.StepsLeft = c - 1
	K = Fn6852(m, l0, b+96, 18, i)
	a = m.M
	c = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	k = 0
	if K == k {
		C = k
		goto b
	}
a:
	m.StepsLeft = c - 1
	l = Fn6531(m, l0, b+60, 2, 6, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if l != 0 {
		goto c
	}
	z = n
	A = g
	B = d
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	C = A
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	m.G0 = b + 128
	m.StepsLeft = c
	return C
c:
	if l1 != 0 {
		goto e
	}
	o = 8637704
f:
	F = *(*int64)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+496))
	q = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	U = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	r = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	e = b + 44
	s = b + 8
	t = b + 72
	m.StepsLeft = c - 1
	V = Fn7000(m, l0, e, s, b+104, t)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if V != 0 {
		goto g
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	y = 0
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = ay
	A = y
	B = az
	goto d
e:
	o = f
	goto f
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if uint32(l1) <= 1 {
		goto k
	}
	u = l2 + 24
l:
	G = *(*int64)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+1752))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	ak = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	v = b + 80
	w = b + 84
	m.StepsLeft = c - 1
	al = Fn7000(m, l0, e, v, b+104, w)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if al != 0 {
		goto m
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	x = 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	y = x
	goto i
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn1070(m, t, l0, e, s)
	a = m.M
	c = m.StepsLeft
	goto h
k:
	u = 8637704
	goto l
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aC | -498216206336
	x = 1
	goto o
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	ap = Fn1070(m, w, l0, e, v)
	a = m.M
	c = m.StepsLeft
	goto n
}
func Fn6605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, P, Q, R, d, t, S, T, U, j, V, W, u, aR, X int32
	var Y, Z, v, w, x, aa, ab, aS, y, i, z, ac, k, ad, ae, A int32
	var aT, aU, af, l, n, ag, aV, B, aW, aX, ah, ai, aj, ak, al, o int32
	var am, an, ao, C, ap, aq, ar, D, as, E, F, at, aY, au, aZ, a0 int32
	var av, aw, a1, a2, G, ax, ay, az, a3, aA, aB, aC, aD, aE, p, aF int32
	var aG, aH, H, aI, aJ, aK, I, aL, J, K, aM, a4, aN, e, f, g int32
	var L, a5, aO, a6, h int32
	var aP, a7, a8, a9, N, O, ba, bb, q, r, bc, s int64
	_ = a5
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	P = -2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Q * -480352335
	if uint32(R) <= 1 {
		goto h
	}
	d = R & P
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto j
	}
	if d != 0 {
		goto d
	}
	h = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
h:
	d = P
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto k
	}
l:
	aO = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6 + aO
	h = aO
	goto b
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	G = 32 - a2
	if uint32(aw+a1) < uint32(int32(uint32(int32(3)<<(uint(G)%32))>>2)) {
		e = n
		f = l
		g = d
		goto a
	}
	ax = 2
	ay = int32(1) << (uint(G) % 32)
	if uint32(aw) < uint32(int32(uint32(ay)>>(uint(ax)%32))) {
		goto o
	}
	az = ay
p:
	m.StepsLeft = b - 1
	a3 = Fn6606(m, l0, az)
	a = m.M
	b = m.StepsLeft
	if a3 == 2 {
		h = B
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = 32 - aA
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = int32(uint32(d) >> (uint(aA) % 32))
	aE = 2
	p = aC + aD<<(uint(aE)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aF) < uint32(aE) {
		goto q
	}
	aH = -1
	H = 1
	aI = aD
	aJ = p
	aK = aF
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK | I
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = (H + aI) & int32(int64(aH<<(uint(aB)%32))^int64(aH))
	K = aL + J<<2
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(I) < uint32(aM) {
		H = H + I
		aI = J
		aJ = K
		aK = aM
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aN = 2
	e = aL + int32(1)<<(uint(32-a4)%32)<<(uint(aN)%32) + J<<(uint(aN)%32)
	f = K
	g = d
	goto a
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	aX = Fn6606(m, l0, int32(1)<<(uint(32-aW)%32))
	a = m.M
	b = m.StepsLeft
	if aX == 2 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ai = 32 - ah
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = int32(uint32(d) >> (uint(ah) % 32))
	al = 2
	o = aj + ak<<(uint(al)%32)
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(am) < uint32(al) {
		goto t
	}
	ao = -1
	C = 1
	ap = ak
	aq = o
	ar = am
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar | D
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = (C + ap) & int32(int64(ao<<(uint(ai)%32))^int64(ao))
	F = as + E<<2
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(D) < uint32(at) {
		C = C + D
		ap = E
		aq = F
		ar = at
		goto u
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	au = 2
	e = as + int32(1)<<(uint(32-aY)%32)<<(uint(au)%32) + E<<(uint(au)%32)
	f = F
	g = d
	goto a
c:
	l = base.I32_wrap_i64(int64(uint64(s) >> 32))
	n = base.I32_wrap_i64(s)
	if n != 0 {
		goto v
	}
w:
	B = 0
	if d == B {
		h = B
		goto b
	}
	if n != 0 {
		goto m
	}
	goto d
j:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = base.I32_wrap_i64(aP) & 255
	T = int32(uint32(d) >> (uint(S) % 32))
	U = 2
	j = t + T<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	V = 32 - S
	W = j + int32(1)<<(uint(V)%32)<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto x
	}
	if u&-2 != d {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if aR != Q {
		goto e
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	s = a8
	goto c
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	s = a7
	goto c
e:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	Y = -1
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = j
	v = u
	w = 1
	x = t
	aa = T
	ab = X
	N = aP
	O = a9
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		y = c
		i = x
		q = N
		r = O
		z = 1
		goto f
	}
	if v == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = v | 1
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = c + 8
	i = aS
	q = bb
	r = O
	z = 0
f:
	ac = (w + aa) & int32(int64(Y<<(uint(V)%32))^int64(Y))
	k = i + ac<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if i != 0 {
		goto A
	}
	ad = 0
B:
	ae = k + ad<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != 0 {
		goto C
	}
	af = y
D:
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	bc = *(*int64)(unsafe.Add(a, uint32(af)))
	s = bc
	goto c
z:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = c
	i = x
	q = N
	r = ba
	z = 1
	goto f
A:
	ad = int32(1) << (uint(32-base.I32_wrap_i64(q)&255) % 32)
	goto B
g:
	Z = k
	v = A
	w = w + 1
	x = i
	aa = ac
	ab = z
	N = q
	O = r
	goto y
C:
	if A&-2 != d {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aT != aU {
		goto g
	}
	af = c + 8
	goto D
v:
	ag = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ag) < uint32(aV) {
		h = ag
		goto b
	}
	goto w
s:
	h = 0
	goto b
t:
	if aj != 0 {
		goto E
	}
	an = 0
F:
	e = o + an<<2
	f = o
	g = d
	goto a
E:
	an = int32(1) << (uint(ai) % 32)
	goto F
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 - av
	e = n
	f = l
	g = d | av
	goto a
o:
	az = ax << (uint(G) % 32)
	goto p
q:
	if aC != 0 {
		goto G
	}
	aG = 0
H:
	e = p + aG<<2
	f = p
	g = d
	goto a
G:
	aG = int32(1) << (uint(aB) % 32)
	goto H
k:
	a5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(int32(1))))
	goto l
}
func Fn6613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, d, f, w, aE, x, Q, y, aF, aG, aH, z, aI, aJ, r, aK int32
	var aL, R, aM, aN, j, A, aO, aP, S, aQ, T, B, U, aR, aS, aT int32
	var C, V, D, aU, aV, aW, E, aX, aY, s, aZ, a0, W, a1, a2, k int32
	var F, a3, a4, X, a5, Y, G, Z, a6, a7, t, a8, a9, l, ba, bb int32
	var bc, H, bd, be, I, bf, bg, aa, bh, ab, bi, bj, bk, ac, J, K int32
	var bl, bm, bn, n, ad, ae, e, af, bo, bp, bq, br, bs, bt, bu, ag int32
	var o, bv, bw, bx, L, ah, ai, aj, g, u, ak, al, am, by, bz, bA int32
	var bB, bC, bD, p, an, ao, ap, N, aq, ar, as, h, v, at, au, av int32
	var bE, bF, bG, bH, bI, bJ, q, aw, ax, ay, i, bK, bL, bM, O, bN int32
	var bO, P, bP, bQ, az, bR, aA, c int32
	var bS, aB, aC int64
	aD = m.G0
	d = aD - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	f = l1 & -4
	w = l1 & 3
	switch w - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = aE
c:
	A = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if A == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aQ) <= uint32(S) {
		goto f
	}
	T = A + 8
	if T != 0 {
		goto r
	}
	B = 4
s:
	if B != 0 {
		goto t
	}
	U = 4
u:
	aR = *(*int32)(unsafe.Add(a, uint32(S<<2+U)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR&-8)+4)))
	if aS == 14 {
		goto v
	}
	switch w {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bk == 1 {
		goto e
	}
	c = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	J = ac & -4
	switch ac & 3 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(J)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 25511584 {
		i = N
		goto b
	}
	h = as
	v = N
	at = aq
	au = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	if base.B2i32(base.B2i32(h == 25511560)|base.B2i32(h == 25511672)|(base.B2i32(h == 25511648)|base.B2i32(h == 25511608))|(base.B2i32(h == 25511536)|base.B2i32(h == 25511512)|base.B2i32(h == 25511488)) == av)&base.B2i32(h != 25511464) == av {
		goto B
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bF&48 != 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bG != 25500332 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+24)))
	q = bH
i:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 25511584 {
		h = ay
		v = q
		at = aw
		au = ax
		goto A
	}
	i = q
b:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[15])))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+412))
	m.StepsLeft = b - 1
	Fn6985(m, d+8, i, l0, bM)
	a = m.M
	b = m.StepsLeft
	O = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bN == O {
		c = O
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = int32(uint32(bO) >> 8)
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	az = int32(uint32(bQ)>>6) & 31
	if uint32(P) < uint32(az) {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = bR + (P-az)<<3
D:
	aC = *(*int64)(unsafe.Add(a, uint32(aA)))
	if aC&-4294967296 != -498216206336 {
		c = O
		goto a
	}
	c = base.I32_wrap_i64(aC)
	goto a
p:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = aN
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(f)+60))
	Q = x & 3
	if 2 <= uint32(Q) {
		goto E
	}
	z = x & -4
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if aI&1 != 0 {
		goto F
	}
	r = z
G:
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if aK&1 != 0 {
		goto H
	}
	R = r
I:
	aM = *(*int32)(unsafe.Add(a, uint32(R+32)))
	j = aM
	goto c
J:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if Q == 3 {
		goto J
	}
	y = x & -4
	aF = 0
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if aG&1 == aF {
		j = y
		goto c
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	j = aH & -8
	goto c
F:
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	r = aJ & -8
	goto G
H:
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	R = aL & -8
	goto I
r:
	B = T
	goto s
t:
	U = B
	goto u
v:
	switch w {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	k = a2
d:
	F = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(a5) <= uint32(X) {
		goto g
	}
	Y = F + 8
	if Y != 0 {
		goto M
	}
	G = 4
N:
	if G != 0 {
		goto O
	}
	Z = 4
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(X<<2+Z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6&-8)))
	t = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(t+60))))
	if bS<<32 != -523986010112 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t+48)))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if 3 <= a9 {
		goto j
	}
	c = 0
	goto a
L:
	C = *(*int32)(unsafe.Add(a, uint32(f)+60))
	V = C & 3
	if 2 <= uint32(V) {
		goto Q
	}
	E = C & -4
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if aX&1 != 0 {
		goto R
	}
	s = E
S:
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if aZ&1 != 0 {
		goto T
	}
	W = s
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(W+32)))
	k = a1
	goto d
K:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = aT
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if V == 3 {
		goto V
	}
	D = C & -4
	aU = 0
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if aV&1 == aU {
		k = D
		goto d
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	k = aW & -8
	goto d
R:
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	s = aY & -8
	goto S
T:
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	W = a0 & -8
	goto U
j:
	l = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if l == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+412))
	m.StepsLeft = b - 1
	Fn6986(m, d+8, l, bc)
	a = m.M
	b = m.StepsLeft
	H = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bd == H {
		c = H
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(uint32(be) >> 8)
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aa = int32(uint32(bg)>>6) & 31
	if uint32(I) < uint32(aa) {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = bh + (I-aa)<<3
Y:
	aB = *(*int64)(unsafe.Add(a, uint32(ab)))
	if aB&-4294967296 != -498216206336 {
		c = H
		goto a
	}
	c = base.I32_wrap_i64(aB)
	goto a
M:
	G = Y
	goto N
O:
	Z = G
	goto P
W:
	c = 0
	goto a
X:
	ab = l + I<<3 + 16
	goto Y
x:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if bj&4 != 0 {
		goto e
	}
	c = 0
	goto a
w:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bi&4 != 0 {
		goto e
	}
	c = 0
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 25511584 {
		i = L
		goto b
	}
	g = aj
	u = L
	ak = ah
	al = ai
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 0
	if base.B2i32(base.B2i32(g == 25511560)|base.B2i32(g == 25511672)|(base.B2i32(g == 25511648)|base.B2i32(g == 25511608))|(base.B2i32(g == 25511536)|base.B2i32(g == 25511512)|base.B2i32(g == 25511488)) == am)&base.B2i32(g != 25511464) == am {
		goto aa
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if bz&48 != 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bA != 25500332 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u+24)))
	p = bB
l:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 25511584 {
		g = ap
		u = p
		ak = an
		al = ao
		goto Z
	}
	i = p
	goto b
y:
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 25511584 {
		i = K
		goto b
	}
	n = K
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 0
	if base.B2i32(base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584))) == af)&base.B2i32(e != 25511464) == af {
		goto ac
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bp&48 != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bq != 25500332 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+24)))
	o = br
n:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != 25511584 {
		n = o
		goto ab
	}
	i = o
	goto b
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(n+16)))
	o = bo
	goto n
m:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bs&2 != 0 {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	ag = bu
ae:
	o = ag
	goto n
ad:
	ag = 0
	goto ae
aa:
	by = *(*int32)(unsafe.Add(a, uint32(u+16)))
	p = by
	goto l
k:
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	p = bD
	goto l
B:
	bE = *(*int32)(unsafe.Add(a, uint32(v+16)))
	q = bE
	goto i
h:
	bI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	q = bJ
	goto i
C:
	aA = i + P<<3 + 16
	goto D
}
func Fn6906(m *base.Module, l0 int32, l1 int32) {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ba, c, d, f, ac, u, ad, ae, v, w, af, ag, bb, x, ah int32
	var y, k, ai, bc, aj, ak, l, bd, al, am, an, ao, z, A, B, C int32
	var D, be, E, n, bf, F, G, i, ap, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, g, aq, ar, H, bs, bt, as, bu, bv, bw, I int32
	var bx, e, by, J, bz, bA, at, bB, bC, au, bD, av, bE, o, bF, bG int32
	var bH, bI, aw, ax, bJ, bK, K, bL, bM, L, ay, az, bN, bO, bP, aA int32
	var aB, bQ, aC, p, N, aD, O, bR, aE, bS, aF, bT, bU, aG, bV, bW int32
	var bX, aH, aI, P, aJ, h, bY, j, bZ, aK, b0, aL, aM, aN, aO, b1 int32
	var aP, b2, b3, b4, aQ, b5, b6, aR, b7, b8, b9, aS, ca, Q, q, aT int32
	var cb, aU, aV, r, cc, aW, aX, aY, aZ, R, S, T, U, V, cd, W int32
	var s, ce, X, Y, cf, cg, ch, ci, a0, cj, ck, a1, cl, cm, a2, cn int32
	var co, cp, cq, Z, cr, cs, a3, ct, a4, cu, cv, a5, cw, cx, a6, cy int32
	var cz, cA, cB, aa, cC, cD, a7, cE int32
	var a8, a9 int64
	_, _, _, _, _, _, _, _, _, _, _ = bf, bX, b3, b5, b8, ca, ce, cr, ct, cC, cE
	ab = 0
	ba = m.G0
	c = ba - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = d + 20
	m.StepsLeft = b - 1
	ac = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if ac == ab {
		goto n
	}
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(cf+40))) = ac
o:
	a0 = 8530256
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj+40)))
	m.StepsLeft = b - 1
	a1 = Fn927(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[44]))
	if cl < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cm = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a2 = cm
q:
	cn = *(*int32)(unsafe.Add(a, _consts[45]))
	co = *(*int32)(unsafe.Add(a, _consts[46]))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cp == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	cq = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	Z = 25925896
	m.StepsLeft = b - 1
	cr = Fn985(m, a0, cq, 1, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Z)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	cs = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	ct = Fn985(m, a1, cs, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = co
	*(*int32)(unsafe.Add(a, _consts[45])) = cn
	if base.B2i32(a2 == 0) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 8530192
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu+40)))
	m.StepsLeft = b - 1
	a5 = Fn927(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, _consts[44]))
	if cw < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a6 = cx
v:
	cy = *(*int32)(unsafe.Add(a, _consts[45]))
	cz = *(*int32)(unsafe.Add(a, _consts[46]))
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if cA == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cB = Fn1018(m, a4)
	a = m.M
	b = m.StepsLeft
	aa = 25925896
	m.StepsLeft = b - 1
	cC = Fn985(m, a4, cB, 1, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aa)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	cD = Fn1018(m, a5)
	a = m.M
	b = m.StepsLeft
	a7 = 25925896
	m.StepsLeft = b - 1
	cE = Fn985(m, a5, cD, 1, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cz
	*(*int32)(unsafe.Add(a, _consts[45])) = cy
	if base.B2i32(a6 == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci+40))) = Y
	goto j
A:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = aJ
	goto o
B:
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(cg+40))) = G
	goto j
n:
	u = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 4 <= uint32(ad) {
		goto C
	}
	ag = u
D:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bb + x
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(x)
	ah = x
E:
	y = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = k & 128
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = k & 15
	if aj == y {
		A = y
		B = y
		goto c
	}
	ak = m.G1
	l = ak + 52
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bd != al&1073741823 {
		F = 63
		goto d
	}
	if k&3 != 1 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am - 1
	G = 0
F:
	if G != 0 {
		goto B
	}
	i = d + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch ap {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	switch ad - 4 {
	case 0, 1, 2, 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		v = ab
		w = u
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ag = 1
	goto D
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(v)
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	ah = af
	goto E
T:
	ae = 1
	v = ae
	w = ae
	goto e
S:
	v = 1
	w = u
	goto e
d:
	G = F
	goto F
c:
	C = d + 24
U:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	be = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(A)))
	if D != be {
		goto U
	}
	E = 0
	if base.B2i32(aj == E)|base.B2i32(ai == E) == E {
		goto V
	}
W:
	n = 0
	if base.B2i32(bc == n)&base.B2i32(n <= D) != 0 {
		F = n
		goto d
	}
	bf = base.AtomicNotify(m, C, int32(0), int32(1))
	F = n
	goto d
k:
	if ai != 0 {
		goto X
	}
Y:
	an = al << 1 & (k << 29) >> 31 & 2147483647
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ao))) = z
	if z == ak+124 {
		A = an
		B = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = ao
	A = an
	B = l
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 36
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto W
a:
	aq = base.B2i32(5000 < uint32(g))
	ar = int32(uint32(g) >> (uint(aq) % 32))
	m.StepsLeft = b - 1
	H = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if H == 0 {
		goto f
	}
	switch ap {
	case 0:
		goto Z
	case 1:
		goto l
	default:
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch bs - 2 {
	case 0, 2, 3, 4, 5, 6, 7, 8:
		goto aa
	case 1:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = int32(uint32(br) >> 1)
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8602982
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8603034
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bp
	goto a
L:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	g = int32(uint32(bo) >> 1)
	goto a
K:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bm
	goto a
J:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	g = bl
	goto a
I:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bj
	goto a
H:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	g = bi
	goto a
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bg
	goto a
f:
	P = 0
	if base.B2i32(d == P)|base.B2i32(ah == P) == P {
		goto ac
	}
ad:
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = base.B2i32(g != -1)
	if g != -1 {
		goto ae
	}
af:
	aw = base.B2i32(g != -1)
ag:
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ar - ax
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ax + H
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	if bK == 1 {
		goto b
	}
	K = aq
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bL = Fn6455(m, l1)
	a = m.M
	b = m.StepsLeft
	switch bL - 1 {
	case 0:
		goto ai
	case 1:
		az = K
		goto aj
	case 2:
		goto b
	default:
	}
	if K == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	L = Fn1064(m, bM, g)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g - ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L + ay
	az = 0
aj:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)))))
	if bO != 1 {
		K = az
		goto ah
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	if aH == aI {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto f
Z:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	goto l
aa:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8586339
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8609842
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
	if bv == 1 {
		goto am
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = I
	*(*uint8)(unsafe.Add(a, uint32(l1)+68)) = uint8(I)
	m.StepsLeft = b - 1
	bx = Fn10848(m, l1)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto al
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	by = *(*int32)(unsafe.Add(a, uint32(e)+44))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = by << (uint(J) % 32)
	bz = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+76))
	at = 2
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+bA<<(uint(J)%32)-at))) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	au = bC<<(uint(J)%32) - at
	if au != 0 {
		goto an
	}
ao:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = av
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = a8
	a9 = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = a9
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = av
	bE = *(*int32)(unsafe.Add(a, uint32(e)+132))
	o = bE * 12
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[61]))))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bF
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[62]))))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[64]))))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bI
	goto af
am:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+70)) = uint8(bw)
	aw = bu
	goto ag
an:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, bD, int32(0), au)
	goto ao
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aC = (aA-aB)&3 + aB + bQ<<2
	m.StepsLeft = b - 1
	p = Fn1064(m, bP, aC)
	a = m.M
	b = m.StepsLeft
	if p == aA {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aD = p + N
	O = (0 - N) & 3
	if O != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aE = bR << 2
	if aE != 0 {
		goto ar
	}
as:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+68)) = uint8(aF)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT)))))
	if bU == aF {
		goto b
	}
	aG = 4
	m.StepsLeft = b - 1
	Fn5930(m, c, c+aG, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bV = Fn5928(m, l0+aG)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	bX = Fn5928(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	base.MemoryFill(m, aD, int32(0), O)
	goto aq
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	base.MemoryCopy(m, aD+O, bS, aE)
	goto as
ac:
	m.StepsLeft = b - 1
	aJ = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto A
	}
	h = d + 44
	bY = m.G0
	j = bY - 16
	m.G0 = j
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b0 == 0 {
		goto g
	}
	aL = d + 48
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aN = aM + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if 4 <= uint32(aO) {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b1
	aP = j + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6900(m, aN, aP, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn5928(m, aP)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = 1
	if uint32(b4-aQ) <= uint32(aQ) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
g:
	m.G0 = j + 16
	Q = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = q & 128
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = q & 15
	if aU == Q {
		S = Q
		T = Q
		goto h
	}
	aV = m.G1
	r = aV + 52
	cc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cc != aW&1073741823 {
		X = 63
		goto i
	}
	if q&3 != 1 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aX == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aX - 1
	Y = 0
aw:
	if Y != 0 {
		goto z
	}
	goto ad
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b6
	aR = j + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6901(m, aN, aR, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn5928(m, aR)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = 1
	if uint32(b9-aS) <= uint32(aS) {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto g
at:
	switch aO - 4 {
	case 0, 1, 2, 3, 5:
		goto ax
	case 4:
		goto aA
	case 6:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	b5 = Fn5928(m, aL)
	a = m.M
	b = m.StepsLeft
	goto av
ay:
	m.StepsLeft = b - 1
	ca = Fn5928(m, aL)
	a = m.M
	b = m.StepsLeft
	goto az
i:
	Y = X
	goto aw
h:
	U = d + 24
aC:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	cd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(V), base.Ui32(S)))
	if V != cd {
		goto aC
	}
	W = 0
	if base.B2i32(aU == W)|base.B2i32(aT == W) == W {
		goto aD
	}
aE:
	s = 0
	if base.B2i32(cb == s)&base.B2i32(s <= V) != 0 {
		X = s
		goto i
	}
	ce = base.AtomicNotify(m, U, int32(0), int32(1))
	X = s
	goto i
m:
	if aT != 0 {
		goto aF
	}
aG:
	aY = aW << 1 & (q << 29) >> 31 & 2147483647
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = R
	if R == aV+124 {
		S = aY
		T = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R-4))) = aZ
	S = aY
	T = r
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = d + 36
	goto aG
aD:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = 0
	goto aE
p:
	a2 = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	a6 = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, d, bp, bq, aj, br, bs, bt, F, ak, al, x, y, z, e, am int32
	var bu, bv, bw, G, bx, an, ao, ap, by, H, bz, aq, bA, bB, ar, bC int32
	var I, as, bD, at, bE, J, bF, bG, K, bH, au, av, bI, bJ, aw, bK int32
	var L, ax, bL, bM, bN, i, N, bO, bP, bQ, ay, bR, az, bS, bT, O int32
	var bU, f, aA, bV, A, bW, j, P, aB, aC, bX, g, aD, p, q, aE int32
	var aF, aG, bY, bZ, aH, Q, b0, b1, b2, aI, aJ, aK, aL, b3, aM, b4 int32
	var b5, b6, B, b7, b8, b9, aN, aO, R, ca, aP, cb, aQ, S, cc, cd int32
	var ce, cf, cg, ch, ci, C, T, t, aR, aS, cj, k, ck, cl, cm, cn int32
	var aT, aU, co, aV, aW, U, l, cp, cq, V, cr, cs, ct, aX, aY, cu int32
	var W, cv, cw, cx, aZ, D, cy, a0, X, a1, Y, a2, Z, a3, cz, a4 int32
	var a5, a6, a7, h, cA, r, cB, cC, cD, cE, cF, cG, cH, a8, cI, cJ int32
	var cK, cL, cM, aa, cN, cO, u, c, a9, v, cP, cQ, ba, ab, bb, ac int32
	var bc, bd, cR, cS, cT, cU, cV, cW, be, cX, cY, n, bf, cZ, c0, c1 int32
	var c2, c3, ad, bg, c4, c5, c6, ae, c7, c8, c9, E, da, db, dc, s int32
	var af, dd, de, df, dg, bh, dh, di, bi, bj, ag, dj, o, dk, dl, bk int32
	var ah, bl, dm int32
	var w, bm, dn, do, bn, ai int64
	_, _, _, _, _, _, _, _, _ = ck, cl, cm, cy, cI, cN, cY, c7, dl
	bo = m.G0
	d = bo - 32
	m.G0 = d
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+968))
	if bq&-2 != 2 {
		goto u
	}
v:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(bM+60))))
	if dn<<32 != -523986010112 {
		goto w
	}
	O = 0
	bU = m.G0
	f = bU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	aA = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	bV = 25377408
	A = f + 4
	bW = m.G0
	j = bW - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aB == aA {
		goto x
	}
	g = aB
y:
	switch g {
	case 0, 9, 10, 11:
		goto z
	case 1:
		goto A
	case 2, 3, 4:
		p = 0
		q = g
		goto b
	case 5, 6, 7:
		goto B
	default:
	case 13, 14, 15:
		goto C
	case 17, 18, 19:
		goto D
	case 21, 22, 23:
		goto E
	case 25, 26, 27:
		aD = g
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	dj = m.G0
	o = dj - 32
	m.G0 = o
	dk = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[69])), base.Ui32(ag), base.Ui32(int32(1))))
	if dk == ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	if F == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ak == 0 {
		bj = 0
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if F != al {
		bj = al
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	x = d + 20
	y = 1
	z = m.G0
	e = z + -64
	m.G0 = e
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = int64(uint64(w+498216206336) >> 32)
	if 3 < uint64(bm) {
		goto a
	}
	switch base.I32_wrap_i64(bm) - 1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	am = base.I32_wrap_i64(w)
	if am == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	if G == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	if an != 0 {
		goto J
	}
	ap = 0
K:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = b - 1
	by = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto v
M:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = L
	m.StepsLeft = b - 1
	bL = Fn10873(m, 8532962, z+-16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bL
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8617676
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e - -64
	goto L
G:
	au = base.I32_wrap_i64(w)
	av = au & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	if bI == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(au-8)))
	aw = bJ & -4
P:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	L = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if L == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != L {
		goto M
	}
	goto a
I:
	at = base.I32_wrap_i64(w)
	bE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bE != -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(at&-1048576)+32))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bF == 1 {
		goto N
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if base.B2i32(K == 0)|base.B2i32(K == J) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	m.StepsLeft = b - 1
	bH = Fn10873(m, 8532962, z+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
H:
	H = base.I32_wrap_i64(w)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bz&8 != 0 {
		goto a
	}
	aq = H & -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bA == 0 {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H-8)))
	ar = bB & -4
R:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if I == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	m.StepsLeft = b - 1
	bD = Fn10873(m, 8532962, z+-48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bD
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if G == ao {
		goto a
	}
	ap = ao
	goto K
Q:
	ar = aq + 32
	goto R
O:
	aw = av + 32
	goto P
m:
	m.G0 = d + 32
	m.StepsLeft = b
	return bi
w:
	bN = m.G0
	i = bN - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bO
	do = int64(*(*uint32)(unsafe.Add(a, uint32(N+60))))
	if do<<32 == -523986010112 {
		goto S
	}
	ay = 1
T:
	if ay == 0 {
		goto U
	}
	az = 1
V:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	m.G0 = i + 16
	bi = az
	goto m
S:
	bP = *(*int32)(unsafe.Add(a, uint32(N+48)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	ay = base.B2i32(1 < uint32(bQ))
	goto T
U:
	m.StepsLeft = b - 1
	bR = Fn6957(m, l0, i+12)
	a = m.M
	b = m.StepsLeft
	az = bR
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = de
	if E == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	df = Fn6950(m, l0, d+28, l1, 1)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		bh = 1
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(dg+32))) = -541165879296
Z:
	bh = 0
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	di = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	bi = bh
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ca
	if R == 0 {
		E = O
		goto e
	}
	m.StepsLeft = b - 1
	aP = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		t = aP
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = 0
	S = 32
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc+172)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+968))
	if cf != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cb+832)
	a = m.M
	b = m.StepsLeft
	switch aQ {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	if aF == aE {
		Q = aE
		goto o
	}
	aG = 0
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if bY == aG {
		Q = aG
		goto o
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if bZ&128 != 0 {
		goto ae
	}
	aH = 1
af:
	Q = aH
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, _consts[68]))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	aI = Fn5881(m, l0, bV, b0, b1, p, b2)
	a = m.M
	b = m.StepsLeft
	aJ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aK
	if aI != 0 {
		goto ag
	}
	aN = aK
	aO = aJ
	R = O
ah:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	m.G0 = j + 16
	goto aa
B:
	p = 2
	q = g
	goto b
j:
	p = 16
	q = aD
	goto b
x:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if 16 < uint32(aC) {
		aD = 25
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[70]))))
	g = bX
	goto y
E:
	p = 12
	q = g
	goto b
D:
	p = 8
	q = g
	goto b
A:
	p = 7
	q = g
	goto b
C:
	p = 6
	q = g
	goto b
z:
	p = 4
	q = g
	goto b
ae:
	aH = 2
	goto af
ag:
	aL = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b3 != 0 {
		B = aL
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	if aM == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if b4 == 0 {
		goto p
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if b5&16 == 0 {
		B = aL
		goto g
	}
p:
	if P == 0 {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	B = b6 & 1
g:
	m.StepsLeft = b - 1
	b7 = Fn1633(m, l0, (q+Q)&255, B, j+12, P)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = b9
	aO = b8
	R = b7
	goto ah
ai:
	B = 0
	goto g
aj:
	dc = m.G0
	s = dc - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8579281
	af = s + 32
	m.StepsLeft = b - 1
	Fn3720(m, af, 8452071, s+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	dd = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn973(m, dd, 8631474, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = af
	base.Wasm_trap_unreachable()
	for {
	}
e:
	da = *(*int32)(unsafe.Add(a, uint32(f)+20))
	db = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	m.G0 = f + 32
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 27
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = aR & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cj != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	ck = 48
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(int32(32))))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(cn) < uint32(aT) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)+968))
	if co != 0 {
		goto c
	}
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aW == -1 {
		goto ak
	}
	U = aW
al:
	if uint32(aV) < uint32(U) {
		goto c
	}
	l = aU + 832
	cp = 5
	cq = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cq+172)))
	cr = *(*int32)(unsafe.Add(a, uint32(V)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+968))
	if cs != 0 {
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(aX)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(aV) | base.I64_extend_i32_u(U)<<32
	if ct == aY {
		goto am
	}
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(cK)
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if cL != 99 {
		goto c
	}
an:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(cp))
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	cN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aa)+1260)), base.Ui32(int32(2))))
	cO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+1276)), uint32(cO))
	m.StepsLeft = b - 1
	Fn7353(m, aa)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = base.I64_extend_i32_u(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bn = -541165879295
	*(*int64)(unsafe.Add(a, uint32(u+40))) = bn
	*(*int64)(unsafe.Add(a, uint32(u+32))) = bn
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(u+48))) = ai
	if uint64(ai) < 18446743571198377984 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)&-1048576)))
	if c == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if a9 != u {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 5 <= uint32(v) {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ba = cQ + v
	if uint32(ba) < 4 {
		goto h
	}
	ab = ba
ap:
	bb = 4
	if uint32(bb) <= uint32(v) {
		goto aq
	}
	ac = v
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ac
	bc = 5
	if uint32(ab) <= uint32(bc) {
		goto as
	}
	bd = ab
at:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bd - ac
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	E = c9
	goto e
au:
	if T != 0 {
		t = T
		goto n
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	E = 0
	goto e
q:
	goto au
f:
	T = 0
	goto q
i:
	if C != 0 {
		T = C
		goto q
	}
	if l0 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
ab:
	m.StepsLeft = b - 1
	ci = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	C = ci
	goto i
ad:
	m.StepsLeft = b - 1
	ch = Fn1064(m, aQ, S)
	a = m.M
	b = m.StepsLeft
	C = ch
	goto i
ac:
	m.StepsLeft = b - 1
	cg = Fn1063(m, S, 1)
	a = m.M
	b = m.StepsLeft
	C = cg
	goto i
ak:
	U = aT
	goto al
am:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	if W != V {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(V)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+968))
	if cw&-2 == 2 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(W)+112))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cx)+3668)) = uint8(aZ)
	D = *(*int32)(unsafe.Add(a, uint32(W)+112))
	cy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+944))
	if a0 == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+940))
	a1 = a0 << 2
	Y = a1 - 4
	a2 = 28
	if Y&a2 != a2 {
		goto av
	}
	a7 = X
aw:
	if uint32(Y) < 28 {
		goto s
	}
	h = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+2316)) = uint8(r)
	cB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(cB)+2316)) = uint8(r)
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+2316)) = uint8(r)
	cD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+2316)) = uint8(r)
	cE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(cE)+2316)) = uint8(r)
	cF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2316)) = uint8(r)
	cG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(cG)+2316)) = uint8(r)
	cH = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(cH)+2316)) = uint8(r)
	a8 = h + 32
	if a8 != X+a1 {
		h = a8
		goto ax
	}
s:
	cI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(int32(1))))
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if cJ == 99 {
		goto an
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Z = X
	a3 = 0 - (int32(uint32(Y)>>2)+1)&7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+2316)) = uint8(a4)
	a5 = Z + 4
	a6 = a3 + a4
	if a6 != 0 {
		Z = a5
		a3 = a6
		goto ay
	}
	a7 = a5
	goto aw
h:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if cR != 1 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if cS != 0 {
		goto d
	}
	if a9 != 0 {
		goto az
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967300
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = u
	cU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(cU) < uint32(cV) {
		goto d
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if cW == 0 {
		goto aB
	}
aC:
	n = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+968))
	if c0 == 3 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if c1 != 99 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ad = c3 - 1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bg) <= uint32(ad) {
		goto aD
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+ad<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = c5 - -1048576
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	ae = *(*int32)(unsafe.Add(a, uint32(c6)+68))
	c7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ae)+1260)), base.Ui32(int32(1))))
	c8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+1276)), uint32(c8))
	m.StepsLeft = b - 1
	Fn7353(m, ae)
	a = m.M
	b = m.StepsLeft
t:
	goto d
ao:
	if v != 5 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ab = cP + 5
	goto ap
aq:
	ac = bb
	goto ar
as:
	bd = bc
	goto at
az:
	m.StepsLeft = b - 1
	cT = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto aj
	}
	goto aA
aB:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(be)
	cX = *(*int32)(unsafe.Add(a, uint32(c)+252))
	cY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cX)+2284)), base.Ui32(be)))
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn10874(m, ad, bg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto Z
aE:
	*(*int32)(unsafe.Add(a, _consts[12])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 1024
	m.StepsLeft = b - 1
	dl = Fn10906(m, o+16, 8532912, d)
	a = m.M
	b = m.StepsLeft
	bk = 1023
	ah = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(bk) <= uint32(ah) {
		goto aG
	}
	bl = ah
aH:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[71]))) = uint8(dm)
	if 1024 <= uint32(ah) {
		goto aF
	}
	m.G0 = o + 32
	goto aE
aG:
	bl = bk
	goto aH
}
func Fn6979(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aa, b, ab, ac, ad, w, ae, af, p, q, x, y, z, ag, f int32
	var j, A, ah, ai, aj, B, ak, g, C, al, D, am, an, ao, ap, aq int32
	var ar, d, r, as, E, at, F, G, au, av, H, I, aw, ax, i, e int32
	var ay, J, az, K, L, aA, k, aB, aC, N, s, l, n, O, aD, P int32
	var aE, Q, R, aF, aG, S, T, aH, aI, aJ, aK, t, u, aL, U, aM int32
	var o, aN, aO, aP, aQ, aR, aS, aT, aU, V, W, X, aV, aW, v, aX int32
	var aY, Y int32
	var aZ, a0, Z, a1 int64
	h = 0
	aa = m.G0
	b = aa - 112
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25516932
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(h)
	m.StepsLeft = c - 1
	ac = Fn6980(m, l0, l1, b+88, b+71)
	a = m.M
	c = m.StepsLeft
	if ac == h {
		v = h
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	if ad == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	w = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	m.StepsLeft = c - 1
	af = Fn6961(m, l0, l1, b+56)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		goto g
	}
	X = h
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	v = X
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25516932
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y != 0 {
		goto i
	}
j:
	m.G0 = b + 112
	m.StepsLeft = c
	return v
f:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 661, 0, 1)
	a = m.M
	c = m.StepsLeft
	v = h
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	aZ = *(*int64)(unsafe.Add(a, uint32(p+16)))
	z = base.B2i32(aZ&3 != 1)
	if z == 0 {
		goto k
	}
	V = x
	W = q
l:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	X = z
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	ag = m.G0
	f = ag - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(b+32)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ah&48 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 25437567 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak == 25380976 {
		goto m
	}
	g = j
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if al&48 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if am != 25437567 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+672))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ao == aq {
		goto q
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if ar != 0 {
		i = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if d == 0 {
		i = d
		goto a
	}
	r = d & -1048576
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as != 0 {
		i = d
		goto a
	}
	E = r - -64
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(d)>>6)&16380-256)))))
	F = int32(uint32(d) >> 3)
	if int32(uint32(at)>>(uint(F)%32))&1 != 0 {
		i = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+32))
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if au != 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if av == 1 {
		i = d
		goto a
	}
	H = 1
	I = F&131071 + H
	aw = 0
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(ax)>>(uint(I)%32))&H == aw {
		i = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	i = d
a:
	e = i
b:
	if e != 0 {
		goto s
	}
t:
	if e == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if az != 25380976 {
		goto v
	}
	K = e
	L = J
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+792))
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = k
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aC
	s = K
	l = l0
	n = aA
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	P = s + 16
	a0 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = a0&4294967291 | -541165879292
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if aE != 0 {
		goto y
	}
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	t = 1
	if O != 0 {
		o = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = n
	if n != 0 {
		goto A
	}
	U = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = U
	if u == 0 {
		o = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = aM - 1
	o = t
c:
	m.G0 = f + 16
	if o != 0 {
		goto C
	}
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = aU
	W = aT
	goto l
E:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = j
	l = 0
	n = h
	O = 1
	goto x
u:
	N = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, N, 1)
	a = m.M
	c = m.StepsLeft
	o = N
	goto c
v:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = j
	L = B
	goto w
o:
	e = g
	goto b
p:
	e = g
	goto b
q:
	e = g
	goto b
r:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	e = d
	goto b
s:
	if e != g {
		g = e
		goto n
	}
	goto t
y:
	Q = 0
	m.StepsLeft = c - 1
	R = Fn6750(m, l0, Q, Q)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto F
	}
	S = 0
G:
	T = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	m.StepsLeft = c - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, S&T, f+12, T, aH)
	a = m.M
	c = m.StepsLeft
	goto z
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(aF+24)))
	if Z&-4294967296 == -523986010112 {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z))+104)))
	S = aG
	goto G
A:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = aL
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int64)(unsafe.Add(a, uint32(aO+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	m.StepsLeft = c - 1
	Fn6748(m, l0, b+16, 0)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	goto D
i:
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	goto j
}
func Fn7092(m *base.Module, l0 int32) int32 {
	var I uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, bb, bc, d, ab, k, ac, h, l, J, v, i, ad, n, bd, be int32
	var w, K, ae, x, af, y, ag, bf, ah, bg, ai, L, bh, bi, bj, o int32
	var aj, bk, z, ak, bl, al, bm, am, N, bn, bo, A, bp, B, an, bq int32
	var ao, ap, C, br, aq, ar, as, at, O, P, Q, R, S, bs, T, D int32
	var bt, U, V, bu, au, av, bv, bw, aw, bx, by, ax, bz, bA, bB, bC int32
	var W, bD, bE, ay, bF, bG, E, bH, az, bI, F, bJ, aA, bK, G, bL int32
	var bM, aB, aC, bN, bO, aD, bP, bQ, aE, bR, bS, bT, bU, X, bV, bW int32
	var aF, bX, aG, aH, aI, c, bY, p, bZ, q, aJ, aK, aL, b0, aM, b1 int32
	var b2, b3, b4, r, s, aN, aO, aP, b5, aQ, b6, b7, b8, b9, t, u int32
	var aR, aS, aT, ca, aU, cb, cc, cd, e, aV, f, aW, g, aX, aY, aZ int32
	var a0, a1, a2, Y, a3, H, a4, a5, ce, Z, a6, a7, j, a8, cf, aa int32
	var cg, a9 int32
	_, _, _, _, _, _ = bd, bt, bD, bF, bV, bX
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+984)))
	if ba != 1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bb == 0 {
		goto a
	}
	bc = 0
	d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[72]))))
	if d == bc {
		goto h
	}
	m.StepsLeft = b - 1
	ab = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto i
	}
	bu = m.G1
	au = 40
	*(*int32)(unsafe.Add(a, uint32(bu+au))) = ab
	av = 8530256
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+au)))
	m.StepsLeft = b - 1
	aw = Fn927(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, _consts[44]))
	if bx < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	by = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ax = by
k:
	bz = *(*int32)(unsafe.Add(a, _consts[45]))
	bA = *(*int32)(unsafe.Add(a, _consts[46]))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bB == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bC = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	bD = Fn985(m, av, bC, 1, W)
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
l:
	m.StepsLeft = b - 1
	bE = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	ay = 25925896
	m.StepsLeft = b - 1
	bF = Fn985(m, aw, bE, 1, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bA
	*(*int32)(unsafe.Add(a, _consts[45])) = bz
	if base.B2i32(ax == 0) == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	if base.B2i32(uint32(a9) <= uint32(aa))&base.B2i32(uint32(aa+cg) <= uint32(a9+146800640)) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8592275
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	if aG != 8 {
		goto q
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	if aH != 16 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	if aI != 0 {
		goto u
	}
v:
	c = l0 + 856
	bY = m.G0
	p = bY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bZ != 0 {
		goto d
	}
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b4 != 0 {
		goto x
	}
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b9 != 0 {
		goto z
	}
A:
	m.G0 = p + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = 0
	if e != 0 {
		goto B
	}
C:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = 0
	if f != 0 {
		goto D
	}
E:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if g != 0 {
		goto F
	}
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+840))
	if aY != 8 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn4726(m, l0+168)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aZ != 0 {
		goto J
	}
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if a0 != 4 {
		goto L
	}
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if a1 != 4 {
		goto N
	}
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a2 != 1 {
		goto P
	}
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a3 != 0 {
		goto R
	}
	Z = Y
S:
	if Z != 28 {
		goto T
	}
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a6 != 28 {
		goto V
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != l0+40 {
		goto X
	}
Y:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	a8 = 1
	cf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(a8)))
	if cf != a8 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	if aa != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return l0
Z:
	bM = m.G1
	aB = 40
	*(*int32)(unsafe.Add(a, uint32(bM+aB))) = V
	aC = 8530192
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+aB)))
	m.StepsLeft = b - 1
	aD = Fn927(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	if bP < 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bQ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aE = bQ
ab:
	bR = *(*int32)(unsafe.Add(a, _consts[45]))
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bT == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	bU = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	bV = Fn985(m, aC, bU, 1, X)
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
ac:
	m.StepsLeft = b - 1
	bW = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	aF = 25925896
	m.StepsLeft = b - 1
	bX = Fn985(m, aD, bW, 1, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bS
	*(*int32)(unsafe.Add(a, _consts[45])) = bR
	if base.B2i32(aE == 0) == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aA = 0
	bK = m.G0
	G = bK - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	m.StepsLeft = b - 1
	bL = Fn10873(m, 8584077, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bL
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	az = 0
	bI = m.G0
	F = bI - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	m.StepsLeft = b - 1
	bJ = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bJ
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bG = m.G0
	E = bG - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	m.StepsLeft = b - 1
	bH = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h != 0 {
		goto ai
	}
	x = 0
aj:
	af = x + 4
	if uint32(af) < uint32(h<<2) {
		goto ak
	}
	L = h
al:
	if L == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L - 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(d)+52)), base.Ui32(bh)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
am:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+56))))
	if bj != 0 {
		goto am
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(af) < uint32(aj<<2) {
		goto an
	}
	N = aj
ao:
	if N == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N - 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	A = 0
	bp = base.B2i32(bo == A)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+60)), uint32(bp))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	an = B & 128
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = B & 15
	if ao == A {
		P = A
		Q = A
		goto b
	}
	ap = m.G1
	C = ap + 52
	br = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br != aq&1073741823 {
		U = 63
		goto c
	}
	if B&3 != 1 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ar == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar - 1
	V = 0
ap:
	if V != 0 {
		goto Z
	}
	goto a
ai:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = h
	v = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(J-v)>>1) + v
	if uint32(h) <= uint32(i) {
		goto ah
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac+i<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bd = base.B2i32(uint32(l) < uint32(n))
	if uint32(l) < uint32(n) {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if uint32(n+be) <= uint32(l) {
		goto g
	}
	ae = i
ar:
	x = ae << 2
	goto aj
g:
	if uint32(l) < uint32(n) {
		goto as
	}
	w = J
at:
	if uint32(l) < uint32(n) {
		goto au
	}
	K = i + 1
av:
	if w != K {
		J = w
		v = K
		goto aq
	}
	ae = w
	goto ar
as:
	w = i
	goto at
au:
	K = v
	goto av
ak:
	y = x + ac + 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y-ag))) = bf
	ah = y + ag
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(ah) < uint32(bg+ai<<2) {
		y = ah
		goto aw
	}
	L = ai
	goto al
an:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	z = bk + x + 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z-ak))) = bl
	al = z + ak
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(al) < uint32(bm+am<<2) {
		z = al
		goto ax
	}
	N = am
	goto ao
c:
	V = U
	goto ap
b:
	R = d + 4
ay:
	I++
	if I&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(S), base.Ui32(P)))
	if S != bs {
		goto ay
	}
	T = 0
	if base.B2i32(ao == T)|base.B2i32(an == T) == T {
		goto az
	}
aA:
	D = 0
	if base.B2i32(bq == D)&base.B2i32(D <= S) != 0 {
		U = D
		goto c
	}
	bt = base.AtomicNotify(m, R, int32(0), int32(1))
	U = D
	goto c
f:
	if an != 0 {
		goto aB
	}
aC:
	as = aq << 1 & (B << 29) >> 31 & 2147483647
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(at))) = O
	if O == ap+124 {
		P = as
		Q = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O-4))) = at
	P = as
	Q = C
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = d + 16
	goto aC
az:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = 0
	goto aA
j:
	ax = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto n
aa:
	aE = 0
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ae
q:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aL != 0 {
		goto aD
	}
	aM = aK
aE:
	if aM == 0 {
		goto aF
	}
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b1 + (q - b2)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, q)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b3 != 0 {
		goto d
	}
	goto w
aD:
	m.StepsLeft = b - 1
	Fn2133(m, aL)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = b0
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto aG
x:
	r = l0 + 864
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aP != 0 {
		goto aI
	}
	aQ = aO
aJ:
	if aQ == 0 {
		goto aK
	}
aL:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6 + (s - b7)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, s)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b8 != 0 {
		goto aH
	}
	goto y
aI:
	m.StepsLeft = b - 1
	Fn2133(m, aP)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = b5
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aL
z:
	t = l0 + 872
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aT != 0 {
		goto aN
	}
	aU = aS
aO:
	if aU == 0 {
		goto aP
	}
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cb + (u - cc)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, u)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cd != 0 {
		goto aM
	}
	goto A
aN:
	m.StepsLeft = b - 1
	Fn2133(m, aT)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = ca
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto aQ
B:
	if e != 0 {
		goto aR
	}
aS:
	goto C
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if aV != 0 {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2133(m, aV)
	a = m.M
	b = m.StepsLeft
	goto aU
D:
	if f != 0 {
		goto aV
	}
aW:
	goto E
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if aW != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2133(m, aW)
	a = m.M
	b = m.StepsLeft
	goto aY
F:
	if g != 0 {
		goto aZ
	}
a0:
	goto G
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if aX != 0 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2133(m, aX)
	a = m.M
	b = m.StepsLeft
	goto a2
H:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	H = Y
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 != H+12 {
		goto a4
	}
a5:
	a5 = H + 28
	if uint32(a5) < uint32(Y+a3*28) {
		H = a5
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Z = ce
	goto S
a4:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto a5
T:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto Y
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, c, I, J, K, L, t, u, i, N, O, g, P, h, j int32
	var v, Q, R, k, w, l, n, S, T, U, x, o, V, W, p, X int32
	var Y, Z, aa, ab, y, ac, ad, q, e, ae, z, af, f, ag, ah, ai int32
	var aj, A, ak, al, am, an, r, ao, B, C, D, ap, aq int32
	var E, ar, as int64
	var F, at, au, G, s float64
	_, _ = J, ag
	H = m.G0
	d = H - 4080
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto g
	}
	I = 0
	base.MemoryFill(m, c, I, int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 72
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 136
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 28
	J = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	K = Fn7065(m, c, l1)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	D = 1
	ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(D)))
	if ap != D {
		goto d
	}
	m.StepsLeft = b - 1
	aq = Fn7072(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 4080
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+4076)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4072)) = l3
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4068)) = t
	if L != 0 {
		goto j
	}
	u = 12
k:
	E = *(*int64)(unsafe.Add(a, uint32(l2+u)))
	i = base.I32_wrap_i64(int64(uint64(E) >> 32))
	*(*int32)(unsafe.Add(a, uint32(d)+4064)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4056)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4060)) = i + base.I32_wrap_i64(E)
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	O = Fn7413(m, d+4056, N, c)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4044)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4040)) = 0
	g = d + 4040
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P != 1 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4044))
	m.StepsLeft = b - 1
	ab = Fn7339(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4044))
	if 3 <= uint32(y) {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[74])))
	q = 0
	m.StepsLeft = b - 1
	e = Fn7137(m, d+48, ac, d+4040, ad, q, l3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	m.StepsLeft = b - 1
	ae = Fn7140(m, e)
	a = m.M
	b = m.StepsLeft
	if ae == q {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(3 < uint32(z))|base.B2i32(z == 2) == 0 {
		goto q
	}
	af = m.G0
	f = af - 32
	m.G0 = f
	m.StepsLeft = b - 1
	ag = Fn914(m, 25349928, f+16)
	a = m.M
	b = m.StepsLeft
	ar = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	as = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ar + as*1000000000
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[76]))
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	if aj == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	if A == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if al < 3 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+40))
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = r & 16777215
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao - B
	if an != 0 {
		goto r
	}
	C = 8509898
s:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, A, 3, 8588538, f)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn7142(m, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = t
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8606228
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if (j|v)&1 == 0 {
		goto t
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if v&j == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	if R == 1 {
		goto u
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if Y == 1 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto n
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 1 {
		p = k
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+320))
	T = *(*int32)(unsafe.Add(a, uint32(n)+316))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+324)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(x) < uint32(l) {
		goto v
	}
	o = l
w:
	F = base.F64_convert_i32_u(o)
	if uint32(o) <= 3 {
		goto x
	}
	m.StepsLeft = b - 1
	au = Fn1579(m, F, float64(0.75))
	a = m.M
	b = m.StepsLeft
	G = au
y:
	if U != 0 {
		goto z
	}
	s = float64(0)
A:
	if base.F64_lt(base.F64_div(s, G), float64(15000)) != 0 {
		p = k
		goto f
	}
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[81]))))
	p = base.B2i32(base.F64_gt(base.F64_add(base.F64_mul(s, float64(7.4418750000000005)), base.F64_sub(float64(1.4680064e+08), base.F64_convert_i32_u((146800640-W<<16)&-1048576))), float64(1.32120576e+08)) == V) | k
f:
	if p&1 == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if X&1 == 0 {
		goto c
	}
	goto e
v:
	o = x
	goto w
x:
	m.StepsLeft = b - 1
	at = Fn1579(m, F, float64(0.9))
	a = m.M
	b = m.StepsLeft
	G = at
	goto y
z:
	s = base.F64_convert_i32_u(S - T)
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn7138(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	m.StepsLeft = b - 1
	Fn7142(m, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = 8492437
	goto s
}
func Fn7377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, a5, a6, a7, a8, c, g, a9, P, Q, ba, R, v, bb, d int32
	var h, bc, S, T, bd, U, w, x, be, y, bf, V, W, X, bg, bh int32
	var z, A, Y, B, i, bi, Z, bj, aa, C, j, bk, ab, bl, ac, D int32
	var ad, ae, af, ag, ah, bm, bn, E, F, G, ai, k, bo, aj, bp, ak int32
	var H, l, bq, al, br, am, I, an, ao, ap, aq, ar, bs, bt, as, n int32
	var bu, at, au, bv, av, J, o, bw, aw, ax, bx, ay, K, az, aA, by int32
	var aB, r, s, aC, bz, aD, bA, aE, bB, bC, aF, p, bD, aG, aH, bE int32
	var aI, L, q, bF, aJ, aK, bG, aL, N, t, aM, bH, e, bI, u, bJ int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 int64
	f = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if O != a5 {
		e = f
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if a6 != a7 {
		e = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l0 - a8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		v = g
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != g-a9 {
		v = g
		goto d
	}
	P = c + 16
	if uint32(g) < uint32(P) {
		goto b
	}
	Q = base.I32_div_s(g-P, int32(312))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ba) <= uint32(Q) {
		goto c
	}
	R = 1
	v = Q<<(uint(R)%32) | R
d:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 - bb
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		w = h
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if d != h-bc {
		w = h
		goto e
	}
	S = d + 16
	if uint32(h) < uint32(S) {
		goto b
	}
	T = base.I32_div_s(h-S, int32(312))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bd) <= uint32(T) {
		goto c
	}
	U = 1
	w = T<<(uint(U)%32) | U
e:
	if w != v {
		e = f
		goto a
	}
	switch O {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		e = f
	}
a:
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bI = m.G0
	u = bI - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	m.StepsLeft = b - 1
	bJ = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bJ
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aA != by {
		e = f
		goto a
	}
	if aA == 0 {
		goto s
	}
	aB = 0
	r = aB
	s = aB
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aC) <= uint32(r) {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = bz + s
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = bA + s
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if bB == bC {
		goto u
	}
	t = 0
v:
	if t == 0 {
		e = t
		goto a
	}
	aM = r + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aM) < uint32(bH) {
		r = aM
		s = s + 16
		goto t
	}
	e = t
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8600219
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ap = 16
	aq = l0 + ap
	ar = l1 + ap
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bs == bt {
		goto w
	}
	az = 0
x:
	e = az
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != be {
		e = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if y != bf {
		e = f
		goto a
	}
	if x != 0 {
		goto y
	}
z:
	if y == 0 {
		goto A
	}
	af = 16
	ag = d + af
	ah = c + af
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	E = bn
	F = y - 1
	G = bm
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 0
	aR = *(*int64)(unsafe.Add(a, uint32(E)))
	k = base.I32_wrap_i64(int64(uint64(aR) >> 9))
	if k == ai {
		H = ai
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if k-bo != c {
		H = k
		goto f
	}
	if uint32(k) < uint32(ah) {
		goto b
	}
	aj = base.I32_div_s(k-ah, int32(312))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bp) <= uint32(aj) {
		goto c
	}
	ak = 1
	H = aj<<(uint(ak)%32) | ak
f:
	aS = *(*int64)(unsafe.Add(a, uint32(G)))
	l = base.I32_wrap_i64(int64(uint64(aS) >> 9))
	if l == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if d != l-bq {
		I = l
		goto g
	}
	if uint32(l) < uint32(ag) {
		goto b
	}
	al = base.I32_div_s(l-ag, int32(312))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(br) <= uint32(al) {
		goto c
	}
	am = 1
	I = al<<(uint(am)%32) | am
g:
	aT = 511
	aU = 9
	aV = aR&aT | base.I64_extend_i32_u(H)<<(uint(aU)%64)
	aW = aS&aT | base.I64_extend_i32_u(I)<<(uint(aU)%64)
	an = base.B2i32(aV == aW)
	if aV != aW {
		e = an
		goto a
	}
	ao = 8
	if F != 0 {
		E = E + ao
		F = F - 1
		G = G + ao
		goto B
	}
	e = an
	goto a
y:
	V = 16
	W = d + V
	X = c + V
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = bg
	A = bh
	Y = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	aN = *(*int64)(unsafe.Add(a, uint32(A)))
	i = base.I32_wrap_i64(int64(uint64(aN) >> 9))
	if i == B {
		C = B
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if i-bi != c {
		C = i
		goto h
	}
	if uint32(i) < uint32(X) {
		goto b
	}
	Z = base.I32_div_s(i-X, int32(312))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bj) <= uint32(Z) {
		goto c
	}
	aa = 1
	C = Z<<(uint(aa)%32) | aa
h:
	aO = *(*int64)(unsafe.Add(a, uint32(z)))
	j = base.I32_wrap_i64(int64(uint64(aO) >> 9))
	if j == 0 {
		D = B
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if j-bk != d {
		goto E
	}
	if uint32(j) < uint32(W) {
		goto b
	}
	ab = base.I32_div_s(j-W, int32(312))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bl) <= uint32(ab) {
		goto c
	}
	ac = 1
	D = ab<<(uint(ac)%32) | ac
i:
	aP = 511
	aQ = 9
	if aN&aP|base.I64_extend_i32_u(C)<<(uint(aQ)%64) != aO&aP|base.I64_extend_i32_u(D)<<(uint(aQ)%64) {
		goto F
	}
	ad = 8
	ae = Y - 1
	if ae != 0 {
		z = z + ad
		A = A + ad
		Y = ae
		goto D
	}
	goto z
E:
	D = j
	goto i
F:
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b
	return 1
C:
	I = 0
	goto g
G:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
w:
	as = 0
	aX = *(*int64)(unsafe.Add(a, uint32(aq)))
	n = base.I32_wrap_i64(int64(uint64(aX) >> 9))
	if n == as {
		J = as
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if n-bu != c {
		J = n
		goto j
	}
	at = c + 16
	if uint32(n) < uint32(at) {
		goto J
	}
	au = base.I32_div_s(n-at, int32(312))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bv) <= uint32(au) {
		goto I
	}
	av = 1
	J = au<<(uint(av)%32) | av
j:
	aY = *(*int64)(unsafe.Add(a, uint32(ar)))
	o = base.I32_wrap_i64(int64(uint64(aY) >> 9))
	if o == 0 {
		K = 0
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if o-bw != d {
		goto K
	}
	aw = d + 16
	if uint32(o) < uint32(aw) {
		goto H
	}
	ax = base.I32_div_s(o-aw, int32(312))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bx) <= uint32(ax) {
		goto G
	}
	ay = 1
	K = ax<<(uint(ay)%32) | ay
k:
	aZ = 511
	a0 = 9
	az = base.B2i32(aX&aZ|base.I64_extend_i32_u(J)<<(uint(a0)%64) == aY&aZ|base.I64_extend_i32_u(K)<<(uint(a0)%64))
	goto x
K:
	K = o
	goto k
s:
	m.StepsLeft = b
	return 1
L:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = 0
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)))
	p = base.I32_wrap_i64(int64(uint64(a1) >> 9))
	if p == aF {
		L = aF
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if p-bD != c {
		L = p
		goto l
	}
	aG = c + 16
	if uint32(p) < uint32(aG) {
		goto O
	}
	aH = base.I32_div_s(p-aG, int32(312))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bE) <= uint32(aH) {
		goto N
	}
	aI = 1
	L = aH<<(uint(aI)%32) | aI
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	q = base.I32_wrap_i64(int64(uint64(a2) >> 9))
	if q == 0 {
		N = 0
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if q-bF != d {
		goto P
	}
	aJ = d + 16
	if uint32(q) < uint32(aJ) {
		goto M
	}
	aK = base.I32_div_s(q-aJ, int32(312))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bG) <= uint32(aK) {
		goto L
	}
	aL = 1
	N = aK<<(uint(aL)%32) | aL
m:
	a3 = 511
	a4 = 9
	t = base.B2i32(a1&a3|base.I64_extend_i32_u(L)<<(uint(a4)%64) == a2&a3|base.I64_extend_i32_u(N)<<(uint(a4)%64))
	goto v
P:
	N = q
	goto m
}
func Fn7523(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aF, b, h, e, o, N, i, O, P, aG, Q, aH, aI, aJ, v int32
	var w, R, S, x, T, U, aK, V, W, X, p, aL, Y, Z, aa, ab int32
	var ac, ad, aM, aN, ae, aO, af, aP, aQ, q, k, ag, aR, y, r, aS int32
	var z, ah, ai, A, aj, ak, aT, aU, aV, al, am, an, B, ao, ap, s int32
	var C, D, t, aW, l, aX, E, aY, aZ, aq, a0, n, ar, a1, a2, a3 int32
	var as, a4, a5, a6, F, a7, a8, at, au, av, a9, d, u, g, aw, G int32
	var j, ax, ba, bb, ay, H, I, J, az, bc, bd, be, bf, bg, aA, K int32
	var bh, bi, L, bj, bk, bl, bm, aB, aC, aD int32
	var bn, bo, aE, bp, bq int64
	f = 0
	aF = m.G0
	b = aF - 224
	m.G0 = b
	h = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	e = base.I32_wrap_i64(l1)
	if h != 0 {
		goto i
	}
	o = 2
j:
	if uint32(e) <= 15 {
		goto k
	}
	m.StepsLeft = c - 1
	aM = Fn330(m, o, e)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		goto b
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aN + ae
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aO - ae
	af = f
l:
	q = af
e:
	k = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	if q != 0 {
		goto m
	}
	aB = ag
	aC = k
	aD = f
n:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	m.G0 = b + 224
	m.StepsLeft = c
	return aD
i:
	o = h
	goto j
b:
	m.StepsLeft = c - 1
	aQ = Fn5975(m, l0, h, e, f)
	a = m.M
	c = m.StepsLeft
	q = aQ
	goto e
a:
	m.StepsLeft = c - 1
	aP = Fn5976(m, l0, h, e, f)
	a = m.M
	c = m.StepsLeft
	q = aP
	goto e
k:
	if e == 0 {
		goto b
	}
	N = e & 3
	if 4 <= uint32(e) {
		goto o
	}
	R = f
	S = f
p:
	x = o + S<<1
	T = R
	U = N
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	V = aK | T
	W = U - 1
	if W != 0 {
		x = x + 2
		T = V
		U = W
		goto q
	}
	X = V
r:
	if uint32(X&65535) <= 255 {
		goto b
	}
	if 2 < uint32(e) {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[82])))
	if e == 1 {
		goto s
	}
	if 127 < uint32(p) {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[83]))))
	if Z == 255 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if 127 < uint32(aa) {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[83]))))
	if ab == 255 {
		goto a
	}
	ac = Y + Z<<8 + ab<<2
t:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		af = ad
		goto l
	}
	goto a
o:
	i = o
	O = f
	P = f
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+6))))
	Q = 4
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i+Q))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	v = aG | (aH | (aI | (aJ | O)))
	w = P + Q
	if e&12 != w {
		i = i + 8
		O = v
		P = w
		goto u
	}
	if N == 0 {
		X = v
		goto r
	}
	R = v
	S = w
	goto p
s:
	if 255 < uint32(p) {
		goto a
	}
	ac = Y + p<<2 + 16384
	goto t
v:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590730
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590730
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = 0
	m.StepsLeft = c - 1
	r = Fn1181(m, l0, aR, y, y)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	if r == y {
		L = f
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah-12)))
	if uint32(ai) < uint32(z) {
		goto x
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if al != 0 {
		goto A
	}
B:
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bq | -498216206336
	K = 1
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	L = K
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = bm
	aC = bl
	aD = L
	goto n
x:
	A = ah + ai<<3
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = -506806140927
	aj = A + 8
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != ak+z<<3 {
		A = aj
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak-12))) = z
	goto y
z:
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bn | -498216206336
	L = 1
	goto f
A:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = 56
	B = l0 + an
	ao = b + 96
	ap = 0
	s = ap
	C = ap
	D = f
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = s + am
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	E = Fn5972(m, l0, aW, D, aX-D, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if E == t {
		K = t
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = b + an | 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	if 15 <= uint32(aq) {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	ar = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(aq<<(uint(ar)%32))+uint32(_consts[84])))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(n+a1))))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+1888))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	aE = -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(E) | aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo | aE
	if l2 != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	m.StepsLeft = c - 1
	F = Fn5438(m, l0, b+72, b+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362088
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao != at {
		goto G
	}
H:
	if F == 0 {
		K = t
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(av-16)))
	*(*int64)(unsafe.Add(a, uint32(s+av))) = base.I64_extend_i32_u(F) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if d != 0 {
		goto I
	}
J:
	aA = 8
	if l+aA != am+al<<3 {
		s = s + aA
		C = C + 1
		D = aY
		goto D
	}
	goto B
E:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	if 3 <= uint32(as) {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[85])))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(n+a4))))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+1692))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp | -489626271744
	goto F
G:
	m.StepsLeft = c - 1
	Fn1062(m, at)
	a = m.M
	c = m.StepsLeft
	goto H
I:
	u = 1
	g = C + int32(uint32(a9)>>21)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+188))
	G = au | u
	if aw != G {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(g) < uint32(j) {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ay = bb + j
	if uint32(ay) < uint32(g) {
		goto c
	}
	H = g + u
	I = ay
L:
	if uint32(g) < uint32(j) {
		goto M
	}
	J = j
N:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = J
	if uint32(H) < uint32(I) {
		goto O
	}
	az = H
P:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = az - J
Q:
	goto J
c:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bc != 1 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if bd != 0 {
		goto d
	}
	if aw != 0 {
		goto R
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bf) < uint32(bg) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
d:
	goto Q
K:
	ax = g + u
	if uint32(ax) < uint32(j) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = ax
	I = ba + j
	goto L
M:
	J = g
	goto N
O:
	az = I
	goto P
S:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = c - 1
	be = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if be == 0 {
		goto S
	}
	goto h
	goto h
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, r, c, C, h, D, af, E, ag, ah, ai, aj, ak, al, d, w int32
	var am, F, an, G, H, ao, ap, I, J, aq, ar, n, i, K, as, at int32
	var o, L, e, j, N, au, O, av, aw, ax, ay, az, aA, f, x, aB int32
	var P, aC, Q, R, aD, aE, S, T, aF, aG, p, k, aH, aI, q, U int32
	var g, V, aJ, aK, W, aL, aM, aN, aO, aP, aQ, aR, s, l int32
	var X, Y, aS, Z, t, u int64
	var aa, ab, y, z, ac, A, ad, B, ae float64
	v = 0
	r = m.G0
	c = r + -64
	m.G0 = c
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	Y = X & -4294967296
	if Y == -523986010112 {
		goto j
	}
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if aS<<32 != -523986010112 {
		goto k
	}
	C = 8523506
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn11038(m, l0, 545, c, 1)
	a = m.M
	b = m.StepsLeft
	l = v
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
k:
	if Y != -498216206336 {
		e = 0
		goto a
	}
	h = base.I32_wrap_i64(X)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if af&48 != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ag != 25437567 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+672))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai == ak {
		goto p
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if al != 0 {
		n = 0
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		n = d
		goto d
	}
	w = d & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am != 0 {
		n = d
		goto d
	}
	F = w - -64
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(d)>>6)&16380-256)))))
	G = int32(uint32(d) >> 3)
	if int32(uint32(an)>>(uint(G)%32))&1 != 0 {
		n = d
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if ao != 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ap == 1 {
		n = d
		goto d
	}
	I = 1
	J = G&131071 + I
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(J)>>3)&32764-256)))))
	if int32(uint32(ar)>>(uint(J)%32))&I == aq {
		n = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
d:
	i = n
f:
	if i != 0 {
		goto r
	}
s:
	K = 0
	if i == K {
		e = K
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	if o == 25536320 {
		e = 1
		goto a
	}
	if o == 25540488 {
		e = 3
		goto a
	}
	if o == 25540560 {
		e = 2
		goto a
	}
	if o == 25540536 {
		e = 4
		goto a
	}
	if o == 25540512 {
		e = 5
		goto a
	}
	if o == 25542440 {
		e = 6
		goto a
	}
	if o == 25536296 {
		goto t
	}
	L = 0
u:
	e = L
a:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	if Z&-4294967296 != -498216206336 {
		g = v
		goto b
	}
	j = base.I32_wrap_i64(Z)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if au&48 != 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if av != 25437567 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+672))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ax == az {
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if aA != 0 {
		p = 0
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if f == 0 {
		p = f
		goto e
	}
	x = f & -1048576
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB != 0 {
		p = f
		goto e
	}
	P = x - -64
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(f)>>6)&16380-256)))))
	Q = int32(uint32(f) >> 3)
	if int32(uint32(aC)>>(uint(Q)%32))&1 != 0 {
		p = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if aD != 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aE == 1 {
		p = f
		goto e
	}
	S = 1
	T = Q&131071 + S
	aF = 0
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(T)>>3)&32764-256)))))
	if int32(uint32(aG)>>(uint(T)%32))&S == aF {
		p = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	p = f
e:
	k = p
g:
	if k != 0 {
		goto A
	}
B:
	if k == 0 {
		g = v
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	if q == 25536320 {
		goto C
	}
	if q == 25540488 {
		goto D
	}
	if q == 25540560 {
		goto E
	}
	if q == 25540536 {
		goto F
	}
	if q == 25540512 {
		goto G
	}
	if q == 25542440 {
		goto H
	}
	if q == 25536296 {
		goto I
	}
	U = 0
J:
	g = U
b:
	if e != 0 {
		goto i
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(t) <= 18446743536838639615 {
		goto K
	}
	V = 0
	m.StepsLeft = b - 1
	aJ = Fn1672(m, l0, l3, r+-8)
	a = m.M
	b = m.StepsLeft
	if aJ == V {
		l = V
		goto c
	}
i:
	if g != 0 {
		goto h
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	if uint64(u) <= 18446743536838639615 {
		goto L
	}
	m.StepsLeft = b - 1
	aK = Fn1672(m, l0, l4, r+-16)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto h
	}
	l = 0
	goto c
j:
	C = 8409139
	goto l
n:
	i = h
	goto f
o:
	i = h
	goto f
p:
	i = h
	goto f
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto f
r:
	if h != i {
		h = i
		goto m
	}
	goto s
t:
	L = 7
	goto u
w:
	k = j
	goto g
x:
	k = j
	goto g
y:
	k = j
	goto g
z:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	k = f
	goto g
A:
	if j != k {
		j = k
		goto v
	}
	goto B
C:
	g = 1
	goto b
D:
	g = 3
	goto b
E:
	g = 2
	goto b
F:
	g = 4
	goto b
G:
	g = 5
	goto b
H:
	g = 6
	goto b
I:
	U = 7
	goto J
K:
	if uint64(t) < 18446743528248705024 {
		goto M
	}
	aa = base.F64_convert_i32_s(base.I32_wrap_i64(t))
N:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aa
	goto i
M:
	aa = base.F64_reinterpret_i64(t)
	goto N
h:
	if g != e {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = e
	if e != 0 {
		goto P
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_le(base.F64_abs(y), float64(8.64e+15)) == 0 {
		goto Q
	}
	z = float64(0)
	if base.F64_eq(y, z) != 0 {
		goto R
	}
	ac = base.F64_add(base.F64_trunc(y), z)
S:
	*(*float64)(unsafe.Add(a, uint32(l5))) = ac
	A = *(*float64)(unsafe.Add(a, uint32(c)+48))
	aR = m.G0
	s = aR - 16
	m.G0 = s
	ad = base.F64_abs(A)
	if base.F64_le(ad, float64(8.64e+15)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = 8430293
	m.StepsLeft = b - 1
	Fn11038(m, l0, 530, s, 1)
	a = m.M
	b = m.StepsLeft
U:
	m.G0 = s + 16
	l = base.F64_le(ad, float64(8.64e+15))
	goto c
L:
	if uint64(u) < 18446743528248705024 {
		goto V
	}
	ab = base.F64_convert_i32_s(base.I32_wrap_i64(u))
W:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ab
	goto h
V:
	ab = base.F64_reinterpret_i64(u)
	goto W
O:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	W = 2
	aL = *(*int32)(unsafe.Add(a, uint32(g<<(uint(W)%32))+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e<<(uint(W)%32))+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
	m.StepsLeft = b - 1
	Fn11038(m, l0, 69, r+-32, 1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
P:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	aO = Fn7464(m, l0, l2, aN, l5)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(l4)))
		m.StepsLeft = b - 1
		aQ = Fn7464(m, l0, l2, aP, l5+8)
		a = m.M
		b = m.StepsLeft
		l = aQ
		goto c
	}
	l = 0
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8430293
	m.StepsLeft = b - 1
	Fn11038(m, l0, 530, r+-48, 1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
R:
	ac = z
	goto S
T:
	B = float64(0)
	if base.F64_eq(A, B) != 0 {
		goto X
	}
	ae = base.F64_add(base.F64_trunc(A), B)
Y:
	*(*float64)(unsafe.Add(a, uint32(l5+8))) = ae
	goto U
X:
	ae = B
	goto Y
}
func Fn7692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ag, b, ah, i, D, E, F, n, G, H, o, I, J, ai, K int32
	var aj, L, p, N, q, O, j, r, s, k, ak, t, P, al, u, am int32
	var an, v, ao, ap, aq, Q, ar, e, as, at, R, au, av, w, S, aw int32
	var T, ax, ay, x, az, aA, U, V, W, aB, d, l, f, X, y, g int32
	var Y, aC, aD, Z, z, A, B, aa, aE, aF, aG, aH, aI, ab, aJ, C int32
	var aK, aL, aM, aN, ac, ad, ae int32
	var aO, af, aP, aQ int64
	h = 0
	ag = m.G0
	b = ag - 208
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	i = Fn1181(m, l0, ah, h, h)
	a = m.M
	c = m.StepsLeft
	D = 12
	E = l0 + D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if i != 0 {
		goto e
	}
	ac = F
	ad = E
	ae = h
f:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	m.G0 = b + 208
	m.StepsLeft = c
	return ae
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8585864
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8602859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G-12)))
	if uint32(H) < uint32(n) {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K != 0 {
		goto k
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = aN
	ad = aM
	ae = C
	goto f
i:
	o = G + H<<3
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = -506806140927
	I = o + 8
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != J+n<<3 {
		o = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J-12))) = n
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = 56
	p = l0 + L
	N = base.I32_wrap_i64(l5)
	q = b + 80
	O = 0
	j = O
	r = O
	s = h
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = j + aj
	P = t + 4
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = c - 1
	u = Fn5972(m, l0, ak, r, al-r, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u == k {
		C = k
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if 17 <= uint32(v) {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	ar = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[87])))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ar))))
	e = Q
	af = aO | -489626271744
p:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	as = *(*int32)(unsafe.Add(a, uint32(e)+1888))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(u) | -489626271744
	if l3 != 0 {
		goto q
	}
	w = 3
r:
	S = 0
	if base.B2i32(l4|base.B2i32(v != 11) == S)|base.B2i32(l5&1095216660480 == 0) == S {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ay = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	x = Fn5438(m, l0, b+L, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25362088
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != U {
		goto u
	}
v:
	if x == 0 {
		C = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W-16)))
	*(*int64)(unsafe.Add(a, uint32(j+W))) = base.I64_extend_i32_u(x) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if d != 0 {
		goto w
	}
x:
	ab = j + 8
	if K<<3 != ab {
		j = ab
		r = am
		s = s + 1
		goto n
	}
	goto l
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	e = ap
	af = -489626271744
	goto p
q:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	if 3 <= uint32(R) {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[88])))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(e+au))))
	av = *(*int32)(unsafe.Add(a, uint32(e)+1692))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP | -489626271744
	w = 4
	goto r
s:
	if 11 <= uint32(N) {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[89])))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(e+aw))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	T = q + w<<4
	ax = *(*int32)(unsafe.Add(a, uint32(e)+1916))
	*(*int32)(unsafe.Add(a, uint32(T-8))) = ax
	*(*int64)(unsafe.Add(a, uint32(T-16))) = aQ | -489626271744
	goto t
u:
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
	goto v
w:
	l = 1
	f = s + int32(uint32(aB)>>21)
	X = *(*int32)(unsafe.Add(a, uint32(d)+188))
	y = V | l
	if X != y {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(g) {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Z = aD + g
	if uint32(Z) < uint32(f) {
		goto a
	}
	z = f + l
	A = Z
z:
	if uint32(f) < uint32(g) {
		goto A
	}
	B = g
B:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	if uint32(z) < uint32(A) {
		goto C
	}
	aa = z
D:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aa - B
E:
	goto x
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aE != 1 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if aF != 0 {
		goto b
	}
	if X != 0 {
		goto F
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = y
	aH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aH) < uint32(aI) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
b:
	goto E
y:
	Y = f + l
	if uint32(Y) < uint32(g) {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = Y
	A = aC + g
	goto z
A:
	B = f
	goto B
C:
	aa = A
	goto D
G:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = c - 1
	aG = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aG == 0 {
		goto G
	}
	goto d
	goto d
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bg, c, j, T, d, o, ao, bh, bi, bj, U, bk, bl, bm, ap int32
	var bn, aq, bo, V, ar, W, bp, bq, as, br, at, X, E, bs, bt, au int32
	var bu, bv, B, av, bw, bx, F, by, G, H, bz, aw, bA, ax, bB, ay int32
	var az, aA, I, Y, bC, aB, Z, e, p, bD, bE, bF, aa, bG, bH, bI int32
	var aC, bJ, aD, bK, ab, bL, aE, bM, aF, aG, ac, bN, bO, aH, aI, bP int32
	var k, bQ, bR, J, bS, bT, bU, bV, bW, ad, bX, aJ, bY, l, bZ, aK int32
	var ae, f, n, b0, q, b1, b2, b3, af, b4, b5, b6, aL, b7, aM, b8 int32
	var K, b9, ca, cb, aN, aO, ag, cc, cd, aP, aQ, r, aR, aS, h, v int32
	var i, s, L, aT, w, aU, aV, ce, aW, cf, cg, ch, ah, ai, aX, aY int32
	var aj, aZ, a0, ci, a1, a2, a3, N, cj, a4, a5, a6, a7, a8, a9, ck int32
	var cl, ba, cm, bb, cn, co, ak, O int32
	var x, P, Q, bc, cp, C, y, al, bd, am, cq, t, be, D, bf, an int64
	var cr, cs, u, g int64
	var R, S, z float64
	_ = b9
	A = 0
	bg = m.G0
	c = bg - 80
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn7693(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if j == A {
		O = A
		goto i
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(x) <= 18446743536838639615 {
		goto q
	}
	if x&-4294967296 != -493921239040 {
		goto h
	}
	I = base.I32_wrap_i64(x)
	Y = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 2 < uint32(Y) {
		goto h
	}
	if Y == 0 {
		goto r
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(I)+8)))
	if Y == 2 {
		goto s
	}
	C = bc
t:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bC&8 != 0 {
		goto u
	}
	if C < 0 {
		goto h
	}
	y = C
o:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD <= aB {
		goto v
	}
e:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < bM {
		goto j
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	am = 0
	aG = 4
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac == aF {
		h = aG
		g = am
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bN != 1178881536 {
		h = aG
		g = am
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn9347(m, ac, c+12, p)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < aH {
		goto w
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	h = 0
	g = base.I64_extend_i32_u(bO) | cq<<32
a:
	switch h - 1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto j
	default:
	}
	v = base.I32_wrap_i64(g)
	i = base.I32_wrap_i64(int64(uint64(g) >> 32))
	s = 0
	if v != 0 {
		goto z
	}
	L = 2
A:
	if uint32(i) <= 15 {
		goto B
	}
	m.StepsLeft = b - 1
	ck = Fn330(m, L, i)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto k
	}
	if uint32(i) < 1073741823 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cl + ba
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cm - ba
	bb = s
C:
	ak = bb
p:
	O = ak
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return O
x:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	O = A
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint64(x) < 18446743528248705024 {
		goto D
	}
	R = base.F64_convert_i32_s(base.I32_wrap_i64(x))
E:
	if base.F64_ne(R, R) != 0 {
		goto F
	}
	S = R
G:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = c + 16
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if bh <= ao {
		goto H
	}
f:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < br {
		goto j
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	Q = 0
	X = 4
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E == at {
		h = X
		g = Q
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bs != 1178881536 {
		h = X
		g = Q
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if bt != 1430672896 {
		h = X
		g = Q
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32, int32, int32))(m, o, au, c+12)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	av = 0
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av < bw {
		G = A
		H = av
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B < 0 {
		goto I
	}
	F = B >> 5
J:
	if B&17 != 0 {
		G = F
		H = 0
		goto l
	}
	if B&2 != 0 {
		G = F
		H = c + 22
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = F
	H = by
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if B&4 == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = bB - 4
	if ay == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < az {
		goto K
	}
	h = 0
	g = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(G)<<32
	goto a
D:
	R = base.F64_reinterpret_i64(x)
	goto E
F:
	S = math.Float64frombits(uint64(0x7ff0000000000001))
	goto G
H:
	if T == 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if bi != 1313231360 {
		goto M
	}
	if d == 0 {
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj != 1178881536 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = U
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(U)
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bl = base.I32_div_s(bk, int32(2))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bm != 0 {
		goto P
	}
	ap = 20
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ap
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if bn == 1 {
		goto R
	}
S:
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(V)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+356)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = V
	if base.I64_reinterpret_f64(S) < P {
		goto T
	}
	z = S
	W = ao
U:
	if base.F64_ne(z, z) != 0 {
		goto V
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		goto W
	}
	if base.F64_eq(z, float64(0)) != 0 {
		goto n
	}
	as = d + 312
	m.StepsLeft = b - 1
	Fn9530(m, as, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, as)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	Fn9548(m, T+8, d+24, o)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	goto f
P:
	ap = bl
	goto Q
R:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if aq != 25542640 {
		goto X
	}
Y:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(bo)
	goto S
X:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto Y
T:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(ar)
	z = base.F64_neg(S)
	W = ar
	goto U
V:
	bp = W | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bp)
	goto n
W:
	bq = W | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bq)
	goto n
I:
	F = bx
	goto J
K:
	if az == 7 {
		goto Z
	}
	aA = 4
aa:
	h = aA
	g = Q
	goto a
Z:
	aA = 2
	goto aa
h:
	bP = m.G0
	k = bP - 16
	m.G0 = k
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = t & -4294967296
	if be == -541165879296 {
		goto ab
	}
	if uint64(t) <= 18446743528248705023 {
		goto ac
	}
	if be == -493921239040 {
		goto ad
	}
	ad = base.I32_wrap_i64(t)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bX&16 != 0 {
		l = ad
		goto c
	}
	aJ = ad
ae:
	m.StepsLeft = b - 1
	bY = Fn5955(m, aJ, l0)
	a = m.M
	b = m.StepsLeft
	l = bY
c:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn7570(m, c+16, c+4, l0)
	a = m.M
	b = m.StepsLeft
	D = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bZ == 0 {
		goto ag
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = c + 12
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if aK < b1 {
		goto d
	}
	if ae == 0 {
		goto ah
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != 1313231360 {
		goto ai
	}
	if f == 0 {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b3 != 1178881536 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(f)+348)) = 0
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = af
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(af)
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b5 = base.I32_div_s(b4, int32(2))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if b6 != 0 {
		goto al
	}
	aL = 20
am:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = aL
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	if b7 == 1 {
		goto an
	}
ao:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+356)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = K
	an = 0
	*(*int64)(unsafe.Add(a, uint32(f)+336)) = an
	*(*uint8)(unsafe.Add(a, uint32(f)+329)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+360)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = base.I32_wrap_i64(int64(uint64(bf) >> 32))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_wrap_i64(bf)
	cr = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = cr
	m.StepsLeft = b - 1
	b9 = Fn9532(m, f+312, q, n)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if K < ca {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9548(m, ae+8, f+24, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = q + 16
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cb {
		goto ap
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	aO = 4
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ag == aN {
		r = aO
		u = D
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if cc != 1178881536 {
		r = aO
		u = D
		goto g
	}
	m.StepsLeft = b - 1
	cd = Fn9347(m, ag, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aP {
		goto aq
	}
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	r = 0
	u = base.I64_extend_i32_u(cd) | cs<<32
g:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	if aR == aS {
		h = r
		g = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	h = r
	g = u
	goto a
r:
	y = 0
	goto o
s:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	C = cp<<32 | bc
	goto t
u:
	if 9223372036854775808 < uint64(C) {
		goto h
	}
	y = 0 - C
	goto o
v:
	if Z == 0 {
		goto ar
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bE != 1313231360 {
		goto as
	}
	if e == 0 {
		goto at
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bF != 1178881536 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(e)+348)) = 0
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = aa
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(aa)
	bG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bH = base.I32_div_s(bG, int32(2))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if bI != 0 {
		goto av
	}
	aC = 20
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = aC
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	if bJ == 1 {
		goto ax
	}
ay:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+328)) = uint16(ab)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+336)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+356)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = ab
	if 9223372036854775809 <= uint64(y) {
		goto az
	}
	if y == 0 {
		goto aA
	}
	bd = y
aB:
	aE = e + 312
	m.StepsLeft = b - 1
	Fn9518(m, aE, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, aE)
	a = m.M
	b = m.StepsLeft
aA:
	m.StepsLeft = b - 1
	Fn9548(m, Z+8, e+24, p)
	a = m.M
	b = m.StepsLeft
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	goto e
av:
	aC = bH
	goto aw
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if aD != 25542640 {
		goto aC
	}
aD:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(bK)
	goto ay
aC:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aD
az:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bL)
	bd = 0 - y
	goto aB
w:
	if aH == 7 {
		goto aE
	}
	aI = 4
aF:
	h = aI
	g = am
	goto a
aE:
	aI = 2
	goto aF
ab:
	m.StepsLeft = b - 1
	bQ = Fn1778(m, l0, base.I32_wrap_i64(t), 0)
	a = m.M
	b = m.StepsLeft
	l = bQ
	goto c
ac:
	if t == int64(-9223372036854775807-1) {
		goto aG
	}
	m.StepsLeft = b - 1
	J = Fn1790(m, l0, base.F64_reinterpret_i64(t), 10)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto aH
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bS&16 == 0 {
		aJ = J
		goto ae
	}
	l = J
	goto c
aG:
	m.StepsLeft = b - 1
	bR = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	b = m.StepsLeft
	l = bR
	goto c
aH:
	l = 0
	goto c
ad:
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(t)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 32
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bT
	m.StepsLeft = b - 1
	bU = Fn5390(m, l0, k+12, 10)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	l = bU
	goto c
af:
	h = 2
	g = 0
	goto a
ag:
	r = 2
	u = D
	goto g
ah:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	goto d
al:
	aL = b5
	goto am
an:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if aM != 25542640 {
		goto aI
	}
aJ:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+368)) = uint8(b8)
	goto ao
aI:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto aJ
ap:
	r = 4
	u = D
	goto g
aq:
	if aP == 7 {
		goto aK
	}
	aQ = 4
aL:
	r = aQ
	u = D
	goto g
aK:
	aQ = 2
	goto aL
y:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	O = A
	goto i
z:
	L = v
	goto A
k:
	m.StepsLeft = b - 1
	co = Fn5975(m, l0, v, i, s)
	a = m.M
	b = m.StepsLeft
	ak = co
	goto p
b:
	m.StepsLeft = b - 1
	cn = Fn5976(m, l0, v, i, s)
	a = m.M
	b = m.StepsLeft
	ak = cn
	goto p
B:
	if i == 0 {
		goto k
	}
	aT = i & 3
	if 4 <= uint32(i) {
		goto aM
	}
	aX = s
	aY = s
aN:
	aj = L + aY<<1
	aZ = aX
	a0 = aT
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	a1 = ci | aZ
	a2 = a0 - 1
	if a2 != 0 {
		aj = aj + 2
		aZ = a1
		a0 = a2
		goto aO
	}
	a3 = a1
aP:
	if uint32(a3&65535) <= 255 {
		goto k
	}
	if 2 < uint32(i) {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[82])))
	if i == 1 {
		goto aQ
	}
	if 127 < uint32(N) {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[83]))))
	if a5 == 255 {
		goto b
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if 127 < uint32(a6) {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[83]))))
	if a7 == 255 {
		goto b
	}
	a8 = a4 + a5<<8 + a7<<2
aR:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 0 {
		bb = a9
		goto C
	}
	goto b
aM:
	w = L
	aU = s
	aV = s
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(w+6))))
	aW = 4
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(w+aW))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ah = ce | (cf | (cg | (ch | aU)))
	ai = aV + aW
	if i&12 != ai {
		w = w + 8
		aU = ah
		aV = ai
		goto aS
	}
	if aT == 0 {
		a3 = ah
		goto aP
	}
	aX = ah
	aY = ai
	goto aN
aQ:
	if 255 < uint32(N) {
		goto b
	}
	a8 = a4 + N<<2 + 16384
	goto aR
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, az, b, aA, u, g, K, L, N, aB, aC, aD, aE, aF, O, v int32
	var aG, P, aH, Q, R, i, aI, w, aJ, h, aK, S, T, o, aL, x int32
	var U, aM, k, p, aN, y, aO, aP, aQ, aR, aS, aT, aU, aV, aW, V int32
	var aX, W, aY, z, A, B, C, X, aZ, a0, Y, Z, aa, ab, a1, D int32
	var a2, a3, ac, q, l, ad, n, r, a4, E, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, d, ae, j, af, bf, bg, ag, F, G, H, ah, bh int32
	var bi, bj, bk, bl, bm, ai, bn, e, bo, aj, bp, ak, al, bq, br, am int32
	var bs, bt, bu, bv, f, an, ao, bw, ap, bx, by, aq, bz, bA, bB, ar int32
	var s, bC, bD, as, bE, bF, at int32
	var bG, au, av, I, aw, ax, ay, bH, bI, bJ, J, bK int64
	t = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG != -506806140923 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	K = b + 48
	L = l2 + 16
	N = *(*int32)(unsafe.Add(a, uint32(L+l1<<3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N != aB {
		goto k
	}
	O = u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	aG = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	m.StepsLeft = c - 1
	P = Fn6851(m, l0, 25532960, K, b - -64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if P == v {
		s = t
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 68
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 | 1
	Q = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if l1 != 0 {
		goto m
	}
	R = 8637704
n:
	i = b + 76
	m.StepsLeft = c - 1
	aI = Fn7583(m, l0, R, i)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		goto o
	}
	D = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380808
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != ac {
		goto q
	}
r:
	if D == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(D) | -498216206336
	l = 0
	ad = q + 16
	av = *(*int64)(unsafe.Add(a, uint32(ad)))
	if uint64(av) < 18446743571198377984 {
		goto b
	}
	n = base.I32_wrap_i64(av)
	r = n & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a4 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a5 == 0 {
		goto b
	}
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a7 == 1 {
		goto s
	}
t:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[55])))
	m.StepsLeft = c - 1
	Fn3508(m, bc, n, be)
	a = m.M
	c = m.StepsLeft
b:
	I = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = I
	if uint64(I) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if d == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ae != q {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(l) < uint32(j) {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ag = bg + j
	if uint32(ag) < uint32(l) {
		goto f
	}
	F = 1
	G = ag
v:
	if uint32(l) < uint32(j) {
		goto w
	}
	H = j
x:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = H
	if uint32(F) < uint32(G) {
		goto y
	}
	ah = F
z:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ah - H
A:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bm)
	aw = -541165879296
	if uint32(l1) < 2 {
		J = aw
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ay = ax & -4294967296
	if ay == -523986010112 {
		J = aw
		goto g
	}
	if ay != -498216206336 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ak = base.I32_wrap_i64(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if ak == 0 {
		ar = al
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	bH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	am = b + 72
	m.StepsLeft = c - 1
	bs = Fn7685(m, l0, am, br+1032, b+8, 540, b+60)
	a = m.M
	c = m.StepsLeft
	if bs == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[15])))
	bv = m.G0
	f = bv - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25532792
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 3
	bI = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bI
	m.StepsLeft = c - 1
	an = Fn7685(m, l0, am, bu+740, f+8, 540, f+28)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		goto D
	}
E:
	m.G0 = f + 32
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	by = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	aq = 0
	if an == aq {
		s = aq
		goto d
	}
	bJ = int64(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	J = bJ&4294967295 | -541165879296
g:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(bz+24))) = J
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bK | -498216206336
	s = 1
d:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	as = s
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	at = as
G:
	m.G0 = b + 128
	m.StepsLeft = c
	return at
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8458896
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	at = t
	goto G
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	m.StepsLeft = c - 1
	aC = Fn6852(m, l0, b+72, 58, K)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aC == 0 {
		as = t
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aF
	goto l
m:
	R = L
	goto n
o:
	w = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = c - 1
	h = Fn1181(m, l0, aJ, w, w)
	a = m.M
	c = m.StepsLeft
	if h == w {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = aK - 16
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(o) < uint32(T) {
		goto H
	}
	W = S
I:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = o
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aY == 0 {
		goto i
	}
	z = 0
	A = z
	B = z
	C = z
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(X-16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+A)))
	*(*int64)(unsafe.Add(a, uint32(X+B))) = base.I64_extend_i32_u(Y) | -489626271744
	Z = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if Z != 0 {
		goto K
	}
L:
	ab = C + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ab) < uint32(a1) {
		A = A + 4
		B = B + 8
		C = ab
		goto J
	}
i:
	D = h
	goto p
H:
	aL = m.G1
	x = o << 3
	U = T - o
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int64)(unsafe.Add(a, uint32(aM+x)))
	if uint64(au) < 18446743571198377984 {
		goto c
	}
	k = base.I32_wrap_i64(au)
	p = k & -1048576
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if aN != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if aO == 0 {
		goto c
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aP)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aQ == 1 {
		goto N
	}
O:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[55])))
	m.StepsLeft = c - 1
	Fn3508(m, aU, k, aW)
	a = m.M
	c = m.StepsLeft
c:
	V = U - 1
	if V != 0 {
		x = x + 8
		U = V
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = aX - 16
	goto I
N:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	if aS != aT {
		goto c
	}
	goto O
K:
	aa = 1
	m.StepsLeft = c - 1
	Fn1174(m, Z, h, aa, C+int32(uint32(aZ)>>21), aa)
	a = m.M
	c = m.StepsLeft
	goto L
q:
	m.StepsLeft = c - 1
	Fn1062(m, ac)
	a = m.M
	c = m.StepsLeft
	goto r
e:
	s = 0
	goto d
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba+172)))
	if a9 != bb {
		goto b
	}
	goto t
P:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto A
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bh != 1 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if bi != 0 {
		goto a
	}
	if ae != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = q
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bk) < uint32(bl) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
u:
	af = 1
	if uint32(af) < uint32(j) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+196))
	F = af
	G = bf + j
	goto v
w:
	H = l
	goto x
y:
	ah = G
	goto z
Q:
	m.StepsLeft = c - 1
	bj = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bj == 0 {
		goto P
	}
	goto R
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	goto e
C:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	goto e
B:
	ai = 0
	bn = m.G0
	e = bn - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	m.StepsLeft = c - 1
	bo = Fn6542(m, l0, l2+24, e+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8458896
	*(*int32)(unsafe.Add(a, uint32(e))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, e)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	if aj != 0 {
		goto S
	}
T:
	m.G0 = e + 16
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = bp
	goto h
S:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto T
D:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(ao) <= 2 {
		goto U
	}
	ap = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(ap)
	goto E
U:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[90]))))
	ap = bw
	goto V
}
func Fn7825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, ab, b, aW, aX, I, aY, aZ, a0, a1, a2, J, a3, a4, a5, ac int64
	var ad, r, s, t, K, L, ae, u, N, af, ag, v, ah, O, l, P int64
	var ai, aj, w, x, Q, ak, y, R, n, S, al, am, z, k, h, A int64
	var an, ao, ap, o, T, aq, ar, as, at, f, B, C, au, av, aw, ax int64
	var i, D, ay, az, aA, p, U, aB, aC, aD, aE, g, E, F, aF, aG int64
	var aH, aI, j int64
	var V, G, aJ, aK, aL, aM, aN, aO float64
	var a6, d, W, aP, c, X, a7, a8, a9, ba, bb, aQ, aR, bc, aS, bd int32
	var aT, Y, be, bf, bg, aU, Z, bh, aV, aa, bi, H int32
	_, _ = bc, bd
	q = 0
	V = float64(0)
	a6 = m.G0
	d = a6 - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	aP = base.B2i32(0 < W) & base.B2i32(ab < q)
	if aP != 0 {
		goto h
	}
	c = W
i:
	b = ab + base.I64_extend_i32_u(aP)
	switch l2 - 2 {
	case 0, 1, 2, 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		r = b
		s = q
		t = q
		G = V
		goto a
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = W - 1000000000
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = e
	return H
c:
	H = 1
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	aV = base.I32_wrap_i64(int64(uint64(l) >> 63))
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	D = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if D == 0 {
		goto p
	}
	p = base.I64_clz(D)
	aa = base.I32_wrap_i64(p) ^ 63
	if p != 63 {
		goto q
	}
	U = 0
r:
	aB = p ^ 127
	if 53 <= uint32(aa) {
		goto s
	}
	g = U | int64(uint64(i)>>(uint(base.I64_extend_i32_u(aa))%64))
	E = aB
	F = i << (uint(p+4294967286) % 64)
e:
	if g&2048 == 0 {
		goto t
	}
	bi = base.B2i32(g&4096|F != 0)
	if g&4096|F != 0 {
		goto u
	}
	aF = g
v:
	aG = aF
	aH = E + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(g))&bi)
w:
	if aV != 0 {
		goto x
	}
	aI = 0
y:
	aO = base.F64_reinterpret_i64(aH<<52 | aI | int64(uint64(aG)>>12) + 4607182418800017408)
z:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l3))) = j
	*(*float64)(unsafe.Add(a, uint32(l3)+72)) = base.F64_convert_i32_s(c - aR*1000)
	*(*float64)(unsafe.Add(a, uint32(l3)+64)) = aO
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	aU = base.I32_wrap_i64(int64(uint64(n) >> 63))
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto A
	}
	o = base.I64_clz(A)
	Z = base.I32_wrap_i64(o) ^ 63
	if o != 63 {
		goto B
	}
	T = 0
C:
	aq = o ^ 127
	if 53 <= uint32(Z) {
		goto D
	}
	f = T | int64(uint64(h)>>(uint(base.I64_extend_i32_u(Z))%64))
	B = aq
	C = h << (uint(o+4294967286) % 64)
g:
	if f&2048 == 0 {
		goto E
	}
	bh = base.B2i32(f&4096|C != 0)
	if f&4096|C != 0 {
		goto F
	}
	au = f
G:
	av = au
	aw = B + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(f))&bh)
H:
	if aU != 0 {
		goto I
	}
	ax = 0
J:
	aL = base.F64_reinterpret_i64(aw<<52 | ax | int64(uint64(av)>>12) + 4607182418800017408)
K:
	base.MemoryFill(m, l3, int32(0), int32(72))
	*(*float64)(unsafe.Add(a, uint32(l3)+72)) = aL
	goto c
L:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
	*(*float64)(unsafe.Add(a, uint32(l3)+56)) = base.F64_convert_i64_s(L)
	Y = 1000
	be = base.I32_rem_s(c, Y)
	*(*float64)(unsafe.Add(a, uint32(l3)+72)) = base.F64_convert_i32_s(be)
	bf = base.I32_div_s(c, Y)
	bg = base.I32_rem_s(bf, Y)
	*(*float64)(unsafe.Add(a, uint32(l3)+64)) = base.F64_convert_i32_s(bg)
	goto c
o:
	x = 0
	Q = 1000000000
	ak = b * Q
	y = ak + base.I64_extend_i32_s(c)
	R = 32
	n = base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(ak))) + (base.I64_extend_i32_s(c>>31) + b>>63&-1000000000) + int64(uint64(int64(uint64(b)>>(uint(R)%64))*Q+int64(uint64(b&4294967295*Q)>>(uint(R)%64)))>>(uint(R)%64))
	bd = base.B2i32(n < x)
	if n < x {
		goto M
	}
	S = y
N:
	al = 0
	if y != al {
		goto O
	}
	am = al
P:
	if n < x {
		goto Q
	}
	z = n
R:
	if z != 488281 {
		goto S
	}
	if uint64(S) < 4611686017890516992 {
		goto f
	}
T:
	aT = 0
	m.StepsLeft = e - 1
	Fn11038(m, l0, 739, aT, 1)
	a = m.M
	e = m.StepsLeft
	H = aT
	goto b
n:
	u = 0
	N = 1000000
	af = b * N
	aR = base.I32_div_s(c, int32(1000))
	ag = base.I64_extend_i32_s(aR)
	v = af + ag
	ah = 63
	O = 32
	l = base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(af))) + (b>>(uint(ah)%64)&-1000000 + ag>>(uint(ah)%64)) + int64(uint64(int64(uint64(b)>>(uint(O)%64))*N+int64(uint64(b&4294967295*N)>>(uint(O)%64)))>>(uint(O)%64))
	bc = base.B2i32(l < u)
	if l < u {
		goto U
	}
	P = v
V:
	ai = 0
	if v != ai {
		goto W
	}
	aj = ai
X:
	if l < u {
		goto Y
	}
	w = l
Z:
	if w != 488 {
		goto aa
	}
	if uint64(P) < 5188146770730287104 {
		goto d
	}
ab:
	aS = 0
	m.StepsLeft = e - 1
	Fn11038(m, l0, 739, aS, 1)
	a = m.M
	e = m.StepsLeft
	H = aS
	goto b
m:
	bb = base.I32_div_s(c, int32(1000000))
	L = base.I64_extend_i32_s(bb) + b*1000
	ae = L >> 63
	if uint64(L^ae-ae) < 9007199254740991488 {
		goto L
	}
	aQ = 0
	m.StepsLeft = e - 1
	Fn11038(m, l0, 739, aQ, 1)
	a = m.M
	e = m.StepsLeft
	H = aQ
	goto b
a:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
	*(*float64)(unsafe.Add(a, uint32(l3)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(l3)+48)) = base.F64_convert_i64_s(r)
	*(*float64)(unsafe.Add(a, uint32(l3)+40)) = base.F64_convert_i64_s(s)
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_convert_i64_s(t)
	X = 1000
	a7 = base.I32_rem_s(c, X)
	*(*float64)(unsafe.Add(a, uint32(l3)+72)) = base.F64_convert_i32_s(a7)
	a8 = base.I32_div_s(c, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(l3)+56)) = base.F64_convert_i32_s(a8)
	a9 = base.I32_div_s(c, X)
	ba = base.I32_rem_s(a9, X)
	*(*float64)(unsafe.Add(a, uint32(l3)+64)) = base.F64_convert_i32_s(ba)
	goto c
l:
	ac = 60
	ad = base.I64_div_s(b, ac)
	r = b - ad*ac
	s = ad
	t = q
	G = V
	goto a
k:
	a2 = base.I64_div_s(b, int64(3600))
	J = 60
	a3 = base.I64_div_s(b, J)
	a4 = base.I64_rem_s(a3, J)
	a5 = base.I64_rem_s(b, J)
	r = a5
	s = a4
	t = a2
	G = V
	goto a
j:
	aW = base.I64_div_s(b, int64(3600))
	aX = base.I64_rem_s(aW, int64(24))
	I = 60
	aY = base.I64_div_s(b, I)
	aZ = base.I64_rem_s(aY, I)
	a0 = base.I64_div_s(b, int64(86400))
	a1 = base.I64_rem_s(b, I)
	r = a1
	s = aZ
	t = aX
	G = base.F64_convert_i64_s(a0)
	goto a
U:
	P = u - v
	goto V
W:
	aj = -1
	goto X
Y:
	w = aj - l
	goto Z
aa:
	if 488 <= uint64(w) {
		goto ab
	}
	goto d
M:
	S = x - y
	goto N
O:
	am = -1
	goto P
Q:
	z = am - n
	goto R
S:
	if 488281 <= uint64(z) {
		goto T
	}
	goto f
A:
	if 9007199254740993 <= uint64(h) {
		goto ac
	}
	aJ = base.F64_convert_i64_u(h)
	if aU != 0 {
		goto ad
	}
	aK = aJ
ae:
	aL = aK
	goto K
ac:
	an = base.I64_clz(h)
	ao = an ^ 63
	ap = -1
	f = h << (uint(64-ao) % 64)
	B = ao
	C = h & (ap<<(uint(10-an)%64) ^ ap)
	goto g
ad:
	aK = base.F64_neg(aJ)
	goto ae
B:
	T = A << (uint(base.I64_extend_i32_u(64-Z)) % 64)
	goto C
D:
	ar = -1
	as = A & (ar<<(uint(10-o)%64) ^ ar)
	if as == 0 {
		goto af
	}
	at = as
ag:
	f = T
	B = aq
	C = at
	goto g
af:
	at = h
	goto ag
E:
	av = f
	aw = B
	goto H
F:
	au = f + 2048
	goto G
I:
	ax = int64(-9223372036854775807 - 1)
	goto J
p:
	if 9007199254740993 <= uint64(i) {
		goto ah
	}
	aM = base.F64_convert_i64_u(i)
	if aV != 0 {
		goto ai
	}
	aN = aM
aj:
	aO = aN
	goto z
ah:
	ay = base.I64_clz(i)
	az = ay ^ 63
	aA = -1
	g = i << (uint(64-az) % 64)
	E = az
	F = i & (aA<<(uint(10-ay)%64) ^ aA)
	goto e
ai:
	aN = base.F64_neg(aM)
	goto aj
q:
	U = D << (uint(base.I64_extend_i32_u(64-aa)) % 64)
	goto r
s:
	aC = -1
	aD = D & (aC<<(uint(10-p)%64) ^ aC)
	if aD == 0 {
		goto ak
	}
	aE = aD
al:
	g = U
	E = aB
	F = aE
	goto e
ak:
	aE = i
	goto al
t:
	aG = g
	aH = E
	goto w
u:
	aF = g + 2048
	goto v
x:
	aI = int64(-9223372036854775807 - 1)
	goto y
}
func Fn8264(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var aU, d, n, o, b, h, Z, aV, B, aW, C, i, aa, aX, ab, ac int32
	var ad, aY, ae, af, v, ag, D, aZ, g, w, j, ah, a0, ai, aj, ak int32
	var a1, al, E, p, am, an, F, a2, k, x, ao, ap, a3, aq, ar, as int32
	var a4, at, au, y, av, l, e, q, a5, f, r, G, aw, H, a6, I int32
	var s, ax, ay, z, az, aA, J, t, K, a7, aB, aC, aD, A, L, u int32
	var N, aE, aF, aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, aP, aQ, P int32
	var aR, a8, a9, ba, aS, Q, R, S, T, aT int32
	var U, V, W, X, Y int64
	aU = m.G0
	d = aU - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = n + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) <= uint32(b) {
		goto p
	}
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 772
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	C = 769
	i = n + 3
	if uint32(b) < uint32(i) {
		v = C
		goto c
	}
	if uint32(b) <= uint32(o) {
		goto a
	}
	aa = o + h
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aX - 48
	if 9 < uint32(ab&255) {
		v = C
		goto c
	}
	ac = b - o
	if uint32(ac) <= uint32(b) {
		goto s
	}
	ad = 0
t:
	if ad == 1 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	ae = aY - 48
	if 9 < uint32(ae&255) {
		v = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	af = ae + ab*10
	if uint32(af&255) < 24 {
		goto u
	}
	v = 775
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	goto b
p:
	if uint32(b) <= uint32(n) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = h + n
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aV - 43 {
	case 0:
		B = d + 14
		goto h
	default:
	case 2:
		goto v
	}
	B = d + 16
h:
	if B-(d+14) != 2 {
		goto r
	}
	goto q
v:
	B = d + 15
	goto h
u:
	ag = 0
	D = n + 4
	if uint32(b) < uint32(D) {
		g = i
		w = ag
		goto i
	}
	if uint32(b) <= uint32(i) {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	if aZ != 58 {
		g = i
		w = ag
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	g = D
	w = 1
i:
	j = g + 2
	if uint32(b) < uint32(j) {
		goto d
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	ah = g + h
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = a0 - 48
	if 9 < uint32(ai&255) {
		goto d
	}
	aj = b - g
	if uint32(aj) <= uint32(b) {
		goto w
	}
	ak = 0
x:
	if ak == 1 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+1))))
	al = a1 - 48
	if 9 < uint32(al&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	E = al + ai*10
	if uint32(E&255) < 60 {
		goto y
	}
	am = 776
z:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	goto b
s:
	ad = ac
	goto t
A:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 805
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af & 255
	if aW == 43 {
		goto B
	}
	aT = -1
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S & 255
	goto b
y:
	an = 0
	F = g + 3
	if uint32(b) < uint32(F) {
		k = j
		x = an
		goto j
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	if a2 != 58 {
		k = j
		x = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	k = F
	x = 1
j:
	ao = k + 2
	if uint32(b) < uint32(ao) {
		goto f
	}
	if uint32(b) <= uint32(k) {
		goto a
	}
	ap = k + h
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = a3 - 48
	if 9 < uint32(aq&255) {
		goto f
	}
	ar = b - k
	if uint32(ar) <= uint32(b) {
		goto D
	}
	as = 0
E:
	if as == 1 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	at = a4 - 48
	if 9 < uint32(at&255) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	au = at + aq*10
	if uint32(au&255) < 60 {
		goto F
	}
	av = 777
G:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = av
	goto b
d:
	p = 0
	if w == p {
		Q = p
		R = p
		S = p
		T = p
		goto e
	}
	am = 770
	goto z
w:
	ak = aj
	goto x
F:
	if x != w {
		goto A
	}
	l = d + 4
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < uint32(q+2) {
		goto H
	}
	a5 = m.G0
	f = a5 - 16
	r = q + 1
	if uint32(e) < uint32(r) {
		goto k
	}
	if uint32(e) <= uint32(q) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G+q))))
	switch aw - 44 {
	case 0:
		goto I
	default:
	case 2:
		H = f + 12
		goto l
	}
	H = f + 14
l:
	if H-(f+12) == 2 {
		goto k
	}
	if uint32(e) <= uint32(r) {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+G))))
	if uint32((a6-48)&255) < 10 {
		goto J
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba != 0 {
		goto K
	}
	aS = 0
L:
	Q = au & 255
	R = aS
	S = E
	T = 1
	goto e
f:
	y = 0
	if x == y {
		Q = y
		R = y
		S = E
		T = y
		goto e
	}
	av = 771
	goto G
D:
	as = ar
	goto E
H:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto m
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch aw - 44 {
	case 0:
		goto M
	default:
	case 2:
		I = f + 14
		goto n
	}
	I = f + 16
n:
	if I-(f+14) != 2 {
		goto N
	}
	s = q
O:
	if e == s {
		goto P
	}
	ay = 0
	z = e - s
	if uint32(z) <= uint32(e) {
		goto Q
	}
	az = ay
R:
	aA = 9
	if uint32(aA) <= uint32(z) {
		goto S
	}
	J = z
T:
	t = ay
	K = 0
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t == az {
		goto g
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(s+G)))))
	aB = (a7 - 48) & 255
	if 9 < uint32(aB) {
		A = t
		L = K
		goto V
	}
	aC = K*10 + aB
	aD = t + 1
	if J != aD {
		t = aD
		K = aC
		goto U
	}
	A = J
	L = aC
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + s
	if 8 < uint32(A) {
		P = L
		goto o
	}
	u = A
	N = L
W:
	aE = (1 - u) & 7
	if aE == 0 {
		goto X
	}
	aF = u
	aG = N
	aH = aE
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 1
	aJ = aF + aI
	aK = aG * 10
	aL = aH - aI
	if aL != 0 {
		aF = aJ
		aG = aK
		aH = aL
		goto Y
	}
	aM = aJ
	O = aK
Z:
	if uint32(u-2) < 7 {
		P = O
		goto o
	}
	aN = aM - 9
	aO = O
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = aO * 100000000
	aQ = aN + 8
	if aQ != 0 {
		aN = aQ
		aO = aP
		goto aa
	}
	P = aP
o:
	aR = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(aR)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(aR)
	goto m
I:
	H = f + 13
	goto l
M:
	I = f + 15
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	s = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	ax = 0
	u = ax
	N = ax
	goto W
Q:
	az = z
	goto R
S:
	J = aA
	goto T
X:
	aM = u
	O = N
	goto Z
K:
	aS = a9
	goto L
B:
	aT = 1
	goto C
}
func Fn8265(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var ab, aZ, d, n, o, b, h, ac, a0, C, a1, D, i, ad, ae, af int32
	var ag, ah, ai, t, a2, u, E, a3, g, v, j, aj, ak, al, am, an int32
	var ao, F, w, ap, G, a4, k, x, aq, ar, as, at, au, av, aw, ax int32
	var y, ay, l, e, p, a5, f, q, H, az, I, a6, J, r, aA, aB int32
	var z, aC, aD, K, L, A, N, aE, aF, aG, O, B, P, s, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, Q, aQ, aR, aS, aT, R, aU, a7, a8 int32
	var a9, aV, S, T, U, V, aW, aX, aY int32
	var W, X, Y, Z, aa int64
	_ = a2
	ab = 0
	aZ = m.G0
	d = aZ - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = n + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) <= uint32(b) {
		goto p
	}
q:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 772
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	D = 769
	i = n + 3
	if uint32(b) < uint32(i) {
		u = D
		goto c
	}
	if uint32(b) <= uint32(o) {
		goto a
	}
	ad = h + o<<1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if 9 < uint32((ae-48)&65535) {
		u = D
		goto c
	}
	af = b - o
	if uint32(af) <= uint32(b) {
		goto s
	}
	ag = 0
t:
	if ag == 1 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	if 9 < uint32((ah-48)&65535) {
		u = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	ai = 15
	t = ae&ai*10 + ah&ai
	a2 = base.B2i32(uint32(t) < 24)
	if uint32(t) < 24 {
		goto u
	}
	u = 775
c:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	goto b
p:
	if uint32(b) <= uint32(n) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = h + n<<1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	switch a0 - 43 {
	case 0:
		C = d + 14
		goto h
	default:
	case 2:
		goto v
	}
	C = d + 16
h:
	if C-(d+14) != 2 {
		goto r
	}
	goto q
v:
	C = d + 15
	goto h
u:
	E = n + 4
	if uint32(b) < uint32(E) {
		g = i
		v = 0
		goto i
	}
	if uint32(b) <= uint32(i) {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<1))))
	if a3 != 58 {
		g = i
		v = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	g = E
	v = 1
i:
	j = g + 2
	if uint32(b) < uint32(j) {
		goto d
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	aj = h + g<<1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if 9 < uint32((ak-48)&65535) {
		goto d
	}
	al = b - g
	if uint32(al) <= uint32(b) {
		goto w
	}
	am = 0
x:
	if am == 1 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aj+2))))
	if 9 < uint32((an-48)&65535) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	ao = 15
	F = ak&ao*10 + an&ao
	if uint32(F) < 60 {
		goto y
	}
	ap = 776
z:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	goto b
s:
	ag = af
	goto t
A:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 805
	goto b
e:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	if uint32(t) < 24 {
		goto B
	}
	aX = aW
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	if a1 == 43 {
		goto D
	}
	aY = -1
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto b
y:
	G = g + 3
	if uint32(b) < uint32(G) {
		k = j
		x = ab
		goto j
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(h+j<<1))))
	if a4 != 58 {
		k = j
		x = ab
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	k = G
	x = 1
j:
	aq = k + 2
	if uint32(b) < uint32(aq) {
		goto f
	}
	if uint32(b) <= uint32(k) {
		goto a
	}
	ar = h + k<<1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if 9 < uint32((as-48)&65535) {
		goto f
	}
	at = b - k
	if uint32(at) <= uint32(b) {
		goto F
	}
	au = 0
G:
	if au == 1 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ar+2))))
	if 9 < uint32((av-48)&65535) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	aw = 15
	ax = as&aw*10 + av&aw
	if uint32(ax) < 60 {
		goto H
	}
	ay = 777
I:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay
	goto b
d:
	if v == 0 {
		goto J
	}
	ap = 770
	goto z
w:
	am = al
	goto x
J:
	w = 0
	S = w
	T = w
	U = w
	V = w
	goto e
H:
	if v != x {
		goto A
	}
	l = d + 4
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < uint32(p+2) {
		goto K
	}
	a5 = m.G0
	f = a5 - 16
	q = p + 1
	if uint32(e) < uint32(q) {
		goto k
	}
	if uint32(e) <= uint32(p) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(H+p<<1))))
	switch az - 44 {
	case 0:
		goto L
	default:
	case 2:
		I = f + 12
		goto l
	}
	I = f + 14
l:
	if I-(f+12) == 2 {
		goto k
	}
	if uint32(e) <= uint32(q) {
		goto g
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(H+q<<1))))
	if uint32((a6-48)&65535) < 10 {
		goto M
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a9 != 0 {
		goto N
	}
	aV = 0
O:
	S = 1
	T = ax
	U = F
	V = aV
	goto e
f:
	y = 0
	if x == y {
		S = y
		T = y
		U = F
		V = y
		goto e
	}
	ay = 771
	goto I
F:
	au = at
	goto G
K:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto m
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	switch az - 44 {
	case 0:
		goto P
	default:
	case 2:
		J = f + 14
		goto n
	}
	J = f + 16
n:
	if J-(f+14) != 2 {
		goto Q
	}
	r = p
R:
	if e == r {
		goto S
	}
	aB = 0
	z = e - r
	if uint32(z) <= uint32(e) {
		goto T
	}
	aC = aB
U:
	aD = 9
	if uint32(aD) <= uint32(z) {
		goto V
	}
	K = z
W:
	L = 0
	A = aB
	N = H + r<<1
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == aC {
		goto g
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 9 < uint32((aE-48)&65535) {
		O = L
		B = A
		goto Y
	}
	aF = L*10 + aE&15
	aG = A + 1
	if K != aG {
		L = aF
		A = aG
		N = N + 2
		goto X
	}
	O = aF
	B = K
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B + r
	if 8 < uint32(B) {
		R = O
		goto o
	}
	P = O
	s = B
Z:
	aH = (1 - s) & 7
	if aH == 0 {
		goto aa
	}
	aI = s
	aJ = P
	aK = aH
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = 1
	aM = aI + aL
	aN = aJ * 10
	aO = aK - aL
	if aO != 0 {
		aI = aM
		aJ = aN
		aK = aO
		goto ab
	}
	aP = aM
	Q = aN
ac:
	if uint32(s-2) < 7 {
		R = Q
		goto o
	}
	aQ = aP - 9
	aR = Q
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = aR * 100000000
	aT = aQ + 8
	if aT != 0 {
		aQ = aT
		aR = aS
		goto ad
	}
	R = aS
o:
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(aU)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(aU)
	goto m
L:
	I = f + 13
	goto l
P:
	J = f + 15
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	r = q
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	aA = 0
	P = aA
	s = aA
	goto Z
T:
	aC = z
	goto U
V:
	K = aD
	goto W
aa:
	aP = s
	Q = P
	goto ac
N:
	aV = a8
	goto O
B:
	aX = t
	goto C
D:
	aY = 1
	goto E
}
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, aX, b, K, L, p, u, aY, v, N, O, P, Q, R, aZ, d int32
	var S, T, w, U, q, x, a0, y, V, z, W, X, Y, Z, aa, ab int32
	var ac, ad, A, a1, a2, ae, af, a3, ag, a4, a5, r, B, ah, ai, aj int32
	var a6, a7, a8, a9, ba, bb, ak, bc, al, h, am, an, ao, ap, bd, aq int32
	var be, ar, as, at, s, C, bf, D, au, av, e int32
	var bg, bh, bi, bj, aw, ax, i, E, ay, az, j, t, bk, bl, aA, aB int64
	var aC, F, aD, aE, k, G, aF, aG, aH, H, f, aI, g, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, bm, aR, aS, bn, bo, bp, l, aT, aU, n, I int64
	var aV, aW, o int64
	J = 0
	aX = m.G0
	b = aX - 144
	m.G0 = b
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bg != 0 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bh != 0 {
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if bi != 0 {
		goto e
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if bj != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = K + L
	if base.B2i32(K < 0) != base.B2i32(p < L) {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = ax + aw
	u = base.B2i32(aw < 0) ^ base.B2i32(i < ax)
	if 1000000000 <= p {
		goto h
	}
	if u != 0 {
		goto c
	}
	v = p
	j = i
i:
	N = 0
	if j == 8640000000000 {
		goto j
	}
	O = base.B2i32(j < 8640000000001)
k:
	if O != 0 {
		goto l
	}
	P = N
m:
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l4))) = j
	e = 1
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	m.StepsLeft = c - 1
	aZ = Fn8290(m, l0, l1, b+16)
	a = m.M
	c = m.StepsLeft
	if aZ == R {
		e = J
		goto b
	}
	d = b - -64
	S = b + 104
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = 1000000000
	aC = base.I64_div_s(aA, aB)
	F = aA - aC*aB
	T = base.I32_wrap_i64(F)
	if F < 0 {
		goto o
	}
	w = T
p:
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	q = U + w
	if base.B2i32(w < 0) == base.B2i32(q < U) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = i + 1
	aY = base.B2i32(E < i)
	if u|aY != 0 {
		goto c
	}
	if E < i {
		goto r
	}
	ay = E
s:
	if u != 0 {
		goto t
	}
	az = ay
u:
	v = p - 1000000000
	j = az
	goto i
r:
	ay = 0
	goto s
t:
	az = 1
	goto u
j:
	O = base.B2i32(v == N)
	goto k
l:
	P = base.B2i32(-8640000000000 <= j)
	goto m
n:
	Q = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, Q, 1)
	a = m.M
	c = m.StepsLeft
	e = Q
	goto b
v:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	m.StepsLeft = c - 1
	a4 = Fn7809(m, l0, l1+24, d, l2, l3, b+52)
	a = m.M
	c = m.StepsLeft
	if a4 == ag {
		e = J
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	aS = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bp
	r = base.I32_wrap_i64(aS)
	if uint32(r+271820) < 547580 {
		goto a
	}
	if r < 0 {
		goto w
	}
	if r != 275760 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak == 9 {
		goto x
	}
	if ak < 10 {
		goto a
	}
d:
	al = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, al, 1)
	a = m.M
	c = m.StepsLeft
	e = al
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
o:
	w = T + 1000000000
	goto p
q:
	aD = F>>63 + aC
	aE = *(*int64)(unsafe.Add(a, uint32(S)))
	k = aE + aD
	x = base.B2i32(aD < 0) ^ base.B2i32(k < aE)
	if 1000000000 <= q {
		goto y
	}
	if x != 0 {
		goto g
	}
	aH = k
	y = q
z:
	V = 1000000
	z = base.I32_div_s(y, V)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	W = y - z*V
	X = 1000
	Y = base.I32_div_s(W, X)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W - Y*X
	H = 1000
	f = base.I64_extend_i32_s(z) + aH*H
	aI = base.I64_div_s(f, H)
	g = 63
	aJ = 60
	aK = base.I64_rem_s((f-aI*H)>>(uint(g)%64)+aI, aJ)
	Z = 60
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aK>>(uint(g)%64))&Z + base.I32_wrap_i64(aK)
	aL = 60000
	aM = base.I64_div_s(f, aL)
	aN = base.I64_rem_s((f-aM*aL)>>(uint(g)%64)+aM, aJ)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_wrap_i64(aN>>(uint(g)%64))&Z + base.I32_wrap_i64(aN)
	aO = 3600000
	aP = base.I64_div_s(f, aO)
	aQ = base.I64_rem_s((f-aP*aO)>>(uint(g)%64)+aP, int64(24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(aQ>>(uint(g)%64))&24 + base.I32_wrap_i64(aQ)
	bm = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	aa = 3
	ab = base.I32_wrap_i64(bm)<<2 | aa
	ac = 146097
	ad = base.I32_div_u_s(ab, ac)
	aR = base.I64_extend_i32_u(ab-ad*ac|aa) * 2939745
	A = base.I32_wrap_i64(aR)
	a1 = base.B2i32(3598247879 < uint32(A))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad*100 + base.I32_wrap_i64(int64(uint64(aR)>>32)) + a1 - 1468000
	a2 = base.I32_div_u_s(A, int32(11758980))
	ae = a2*2141 + 132377
	if 3598247879 < uint32(A) {
		goto A
	}
	af = 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(ae)>>16) + af
	a3 = base.I32_div_u_s(ae&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	goto v
y:
	G = k + 1
	a0 = base.B2i32(G < k)
	if x|a0 != 0 {
		goto g
	}
	if G < k {
		goto C
	}
	aF = G
D:
	if x != 0 {
		goto E
	}
	aG = aF
F:
	aH = aG
	y = q - 1000000000
	goto z
C:
	aF = 0
	goto D
E:
	aG = 1
	goto F
A:
	af = -11
	goto B
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	am = 16
	an = l1 + am
	ao = b + am
	ap = b + 104
	m.StepsLeft = c - 1
	bd = Fn8284(m, l0, an, ao, ap)
	a = m.M
	c = m.StepsLeft
	if bd == h {
		e = h
		goto b
	}
	aq = 0
	m.StepsLeft = c - 1
	be = Fn8292(m, l0, ap, an, ao, aq, b)
	a = m.M
	c = m.StepsLeft
	if be == aq {
		e = h
		goto b
	}
	ar = l2 + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = at + as
	if base.B2i32(as < 0) == base.B2i32(s < at) {
		goto G
	}
	goto c
w:
	if r != -271821 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(B == 4)&base.B2i32(ah == 19) == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb != 0 {
		goto a
	}
	goto d
H:
	ai = 4
	if B == ai {
		goto I
	}
	aj = base.B2i32(ai < B)
J:
	if aj != 0 {
		goto a
	}
	goto d
I:
	aj = base.B2i32(19 < ah)
	goto J
x:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 14 <= bc {
		goto d
	}
	goto a
f:
	e = av
	goto b
G:
	aT = *(*int64)(unsafe.Add(a, uint32(ar)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)))
	n = aU + aT
	C = base.B2i32(aT < 0) ^ base.B2i32(n < aU)
	if 1000000000 <= s {
		goto K
	}
	if C != 0 {
		goto c
	}
	D = s
	o = n
L:
	if o == 8640000000000 {
		goto M
	}
	au = base.B2i32(o < 8640000000001)
N:
	av = base.B2i32(-8640000000001 < o) & au
	if av == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l4))) = o
	goto f
K:
	I = n + 1
	bf = base.B2i32(I < n)
	if C|bf != 0 {
		goto c
	}
	if I < n {
		goto P
	}
	aV = I
Q:
	if C != 0 {
		goto R
	}
	aW = aV
S:
	D = s - 1000000000
	o = aW
	goto L
P:
	aV = 0
	goto Q
R:
	aW = 1
	goto S
M:
	au = base.B2i32(D == 0)
	goto N
O:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto f
	goto f
}
func Fn8574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, ax, L, ay, N, e, O, az, h, aA, D, P, Q, R, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, c, aN, u, aO, S int32
	var v, aP, T, w, aQ, U, k, V, l, aR, i, aS, E, W, X, Y int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, a5, Z, n int32
	var a6, j, a7, F, aa, ab, ac, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, o, ad, x, bk, ae, G, af, y, ag, ah, bl, bm, bn int32
	var bo, p, ai, aj, bp, bq, H, I, br, ak, s, al, t, f, am, z int32
	var bs, an, J, ao, A, ap, aq, bt, bu, q, ar, B, bv, as, K, at int32
	var C, au, av, bw, bx, r int32
	_ = br
	aw = m.G0
	g = aw - 16
	m.G0 = g
	if l0 != 0 {
		goto l
	}
m:
	L = 25796416
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ay {
		r = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	r = L
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
n:
	N = 0
	m.StepsLeft = b - 1
	e = Fn8848(m, N, 8453086, 25796128, 2, l1)
	a = m.M
	b = m.StepsLeft
	O = 25796432
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	if l1 == N {
		c = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aA {
		c = e
		goto a
	}
	if e == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(D&-268435456 != 536870912)&base.B2i32(D&-536870912 != 1073741824) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	c = e
a:
	m.G0 = h + 16
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aN {
		q = 25796416
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(u) <= 127 {
		goto q
	}
r:
	S = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(S)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(v) <= 127 {
		goto t
	}
u:
	T = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(T)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(w) <= 127 {
		goto w
	}
x:
	U = 0
y:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(U)
	V = g + 12
	l = g + 8
	aR = m.G0
	i = aR - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	if l == k {
		d = k
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < aS {
		d = k
		goto b
	}
	if c == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(E&-268435456 != 536870912)&base.B2i32(E&-536870912 != 1073741824) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	d = k
b:
	m.G0 = i + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < a5 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bo {
		s = d
		goto f
	}
	p = d
C:
	if p == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if ai&-268435456 != -536870912 {
		goto E
	}
	aj = ai & 268435455
	if aj != 0 {
		goto F
	}
	H = 25856200
G:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	br = base.B2i32(I == 4)
	if I == 4 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	t = 25796416
	f = p
h:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != 0 {
		goto I
	}
J:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = 0
	if base.B2i32(J == ao)|base.B2i32(J == 25542640) == ao {
		goto K
	}
L:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = 0
	if base.B2i32(A == 25542640)|base.B2i32(A == ap)|base.B2i32(A == f+20) == ap {
		goto M
	}
N:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	bt = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(bt != 19700503) != 0 {
		q = t
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if bu != 19641227 {
		q = t
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	q = t
e:
	if c == 0 {
		r = q
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar != 0 {
		goto O
	}
P:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = 0
	if base.B2i32(K == at)|base.B2i32(K == 25542640) == at {
		goto Q
	}
R:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = 0
	if base.B2i32(C == 25542640)|base.B2i32(C == au)|base.B2i32(C == c+20) == au {
		goto S
	}
T:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(bw != 19700503) != 0 {
		r = q
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bx != 19641227 {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	r = q
	goto d
l:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ax != 0 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = e
	goto a
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = h + 8
	m.StepsLeft = b - 1
	R = Fn8891(m, P+20, D, h+4, Q)
	a = m.M
	b = m.StepsLeft
	if R == -1 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	aM = Fn8846(m, P, R, aJ, -1, aK, aL, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	c = aM
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	c = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if aB == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aC = Fn8856(m, e, Q, h+12, l1)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aD {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	aI = Fn8846(m, aC, aE, aF, -1, aG, aH, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	c = aI
	goto a
q:
	aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(aO)>>(uint(u)%32))&1 != 0 {
		S = u
		goto s
	}
	goto r
t:
	aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(aP)>>(uint(v)%32))&1 != 0 {
		T = v
		goto v
	}
	goto u
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[91])))
	if int32(uint32(aQ)>>(uint(w)%32))&1 != 0 {
		U = w
		goto y
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	d = k
	goto b
A:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = i + 8
	m.StepsLeft = b - 1
	Y = Fn8891(m, W+20, E, i+4, X)
	a = m.M
	b = m.StepsLeft
	if Y == -1 {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	a4 = Fn8846(m, W, Y, a1, -1, a2, a3, 0, k, l)
	a = m.M
	b = m.StepsLeft
	d = a4
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	d = k
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if aT == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aU = Fn8856(m, c, X, i+12, l)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < aV {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	a0 = Fn8846(m, aU, aW, aX, -1, aY, aZ, 0, k, l)
	a = m.M
	b = m.StepsLeft
	d = a0
	goto b
f:
	al = 25796416
	if s == 0 {
		q = al
		goto e
	}
	t = al
	f = s
	goto h
B:
	Z = 25796445
	n = 0
	a6 = m.G0
	j = a6 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	if l1 == n {
		o = n
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a7 {
		o = n
		goto c
	}
	if c == 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(F&-268435456 != 536870912)&base.B2i32(F&-536870912 != 1073741824) == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	o = n
c:
	m.G0 = j + 16
	if d == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != 0 {
		goto Y
	}
Z:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = 0
	if base.B2i32(G == af)|base.B2i32(G == 25542640) == af {
		goto aa
	}
ab:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = 0
	if base.B2i32(y == 25542640)|base.B2i32(y == ag)|base.B2i32(y == d+20) == ag {
		goto ac
	}
ad:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	bl = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(bl != 19700503) != 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if bm != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn <= 0 {
		p = o
		goto C
	}
	s = o
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = n
	goto c
X:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = j + 8
	m.StepsLeft = b - 1
	ac = Fn8891(m, aa+20, F, j+4, ab)
	a = m.M
	b = m.StepsLeft
	if ac == -1 {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bj = Fn8846(m, aa, ac, bg, -1, bh, bi, 0, n, l1)
	a = m.M
	b = m.StepsLeft
	o = bj
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	o = n
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if a8 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	a9 = Fn8856(m, c, ab, j+12, l1)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ba {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bf = Fn8846(m, a9, bb, bc, -1, bd, be, 0, n, l1)
	a = m.M
	b = m.StepsLeft
	o = bf
	goto c
Y:
	x = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bk - 1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ae != 0 {
		x = ae
		goto af
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto ad
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	s = p
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	s = p
	goto f
F:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	H = bq + aj<<2
	goto G
H:
	if I == 4 {
		goto ag
	}
	ak = 25796416
ah:
	t = ak
	f = p
	goto h
ag:
	ak = H + 4
	goto ah
I:
	z = am
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bs - 1
	an = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if an != 0 {
		z = an
		goto ai
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	B = ar
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+64))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bv - 1
	as = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if as != 0 {
		B = as
		goto aj
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aO, bC, k, bD, bE, bF, f, q, w, aP, e, ak, c, bG, aQ, aR int32
	var aS, d, z, bH, aT, A, al, B, bI, aU, C, am, D, bJ, an, E int32
	var ao, F, bK, aV, aW, l, n, x, bL, G, ap, bM, aX, aY, aZ, a0 int32
	var aq, a1, ar, r, s, H, a2, bN, a3, a4, I, J, bO, a5, K, as int32
	var L, bP, a6, N, at, O, bQ, au, P, av, Q, bR, a7, a8, o, p int32
	var y, bS, R, aw, bT, a9, ba, bb, bc, ax, bd, ay, t, u, S, be int32
	var bU, bf, bg, az, T, bh, g, bi, aA, h, U, V, aB, bj, W, bk int32
	var X, Y, bl, Z, aC, aa, bm, ab, bn, ac, bV, ad, i, bW, bX, aD int32
	var bo, bp, aE, bq, ae, aF, bY, br, bs, af, bt, aG, bu, bv, aH, aI int32
	var aJ, ag, bw, aK, aL, bx, ah, j, aM, ai, by, bZ, b0, b1, bz, b2 int32
	var b3, bA, aN, v, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, bB int32
	var aj int32
	_ = bX
	aO = 0
	bC = m.G0
	k = bC - 1008
	m.G0 = k
	bD = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aO < bD {
		goto c
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l0)))
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = aO
	q = bE
	w = bF
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		j = f
		goto h
	}
	aP = 0
	e = aP
	ak = aP - q
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e + q
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bG == 32 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	aS = 5
	if f == 25 {
		aj = aS
		goto d
	}
	d = w - e
	z = 0
	if base.B2i32(c&3 == z)|base.B2i32(d == z) == z {
		goto p
	}
	l = c
	n = d
	x = base.B2i32(d != z)
e:
	if x == 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(61 == bL)|base.B2i32(uint32(n) < 4) == 0 {
		goto q
	}
	a1 = l
	ar = n
r:
	if ar == 0 {
		goto i
	}
	r = a1
	s = ar
a:
	H = r
	a2 = s
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if 61 == bN {
		goto t
	}
	a3 = 1
	a4 = a2 - a3
	if a4 != 0 {
		H = H + a3
		a2 = a4
		goto s
	}
i:
	I = 0
u:
	J = 0
	if base.B2i32(c&3 == J)|base.B2i32(d == J) == J {
		goto v
	}
	o = c
	p = d
	y = base.B2i32(d != J)
f:
	if y == 0 {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(59 == bS)|base.B2i32(uint32(p) < 4) == 0 {
		goto w
	}
	bd = o
	ay = p
x:
	if ay == 0 {
		goto j
	}
	t = bd
	u = ay
b:
	S = t
	be = u
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 59 == bU {
		goto z
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		S = S + bf
		be = bg
		goto y
	}
j:
	az = 0
A:
	if I == 0 {
		goto g
	}
	T = I - q
	if T+1 == e {
		goto g
	}
	bh = az - q - e
	if az != 0 {
		goto B
	}
	g = -1
C:
	bi = e ^ -1
	if uint32(g) <= uint32(bi+T) {
		goto g
	}
	aA = T - e
	if 24 < uint32(aA) {
		aj = aS
		goto d
	}
	h = k + f*40
	U = 0
	if e != T-1 {
		goto D
	}
	aa = U
	bm = U
E:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(bm+q+e))))
	if ab == 32 {
		ac = aa
		goto k
	}
	if uint32((ab-65)&255) < 26 {
		goto F
	}
	bn = ab
G:
	*(*uint8)(unsafe.Add(b, uint32(aa+h))) = uint8(bn)
	ac = aa + 1
k:
	bV = 0
	*(*uint8)(unsafe.Add(b, uint32(ac+h))) = uint8(bV)
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = ac
	ad = aA
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = ad + 1
	if uint32(i) < uint32(d) {
		goto I
	}
J:
	if i == d {
		goto g
	}
	if i == g {
		aj = 3
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(h)+32)) = c + i
	bX = base.B2i32(g == -1)
	if g == -1 {
		goto K
	}
	aD = c + g + 1
L:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aD
	bo = w - g
	bp = 1
	if g == -1 {
		goto M
	}
	aE = bh
N:
	bq = aE - i
	ae = aE
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae == i {
		bs = bq
		goto P
	}
	aF = ae - 1
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ae+(c-bp)))))
	if bY == 32 {
		ae = aF
		goto O
	}
	if aF == ad {
		goto Q
	}
	br = aF - ad
R:
	bs = br
P:
	*(*int32)(unsafe.Add(b, uint32(h)+36)) = bs
	if 0 < f {
		goto S
	}
T:
	ah = f + 1
U:
	if g == -1 {
		j = ah
		goto h
	}
	if e != bo-bp {
		f = ah
		q = aD
		w = bi + bo
		goto m
	}
	j = ah
h:
	aM = 0
	m.StepsLeft = a - 1
	Fn8607(m, k, j, 40, 4794, aM, aM, l3)
	b = m.M
	a = m.StepsLeft
	if j <= aM {
		goto c
	}
	if l2 == 0 {
		goto V
	}
	aN = 0
	v = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(v+28)))
	b5 = *(*int32)(unsafe.Add(b, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(b, uint32(b5)+8))
	m.StepsLeft = a - 1
	m.T0[b6].(func(*base.Module, int32, int32, int32))(m, l1, v, b4)
	b = m.M
	a = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(b, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(b, uint32(b7)+8))
	m.StepsLeft = a - 1
	m.T0[b8].(func(*base.Module, int32, int32, int32))(m, l1, 8573152, 1)
	b = m.M
	a = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(b, uint32(v+32)))
	ca = *(*int32)(unsafe.Add(b, uint32(v+36)))
	cb = *(*int32)(unsafe.Add(b, uint32(l1)))
	cc = *(*int32)(unsafe.Add(b, uint32(cb)+8))
	m.StepsLeft = a - 1
	m.T0[cc].(func(*base.Module, int32, int32, int32))(m, l1, b9, ca)
	b = m.M
	a = m.StepsLeft
	if aN < j-1 {
		goto X
	}
Y:
	bB = aN + 1
	if j != bB {
		aN = bB
		v = v + 40
		goto W
	}
c:
	m.G0 = k + 1008
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = aj
	goto c
g:
	aj = 3
	goto d
o:
	aQ = 1
	aR = e + aQ
	if w != aR {
		e = aR
		ak = ak - aQ
		goto n
	}
	j = f
	goto h
p:
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bH == 61 {
		goto Z
	}
	aT = 1
	A = d - aT
	al = 0
	B = c + aT
	if base.B2i32(B&3 == al)|base.B2i32(A == al) != 0 {
		l = B
		n = A
		x = base.B2i32(A != al)
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bI == 61 {
		r = B
		s = A
		goto a
	}
	aU = 2
	C = d - aU
	am = 0
	D = c + aU
	if base.B2i32(D&3 == am)|base.B2i32(C == am) != 0 {
		l = D
		n = C
		x = base.B2i32(C != am)
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bJ == 61 {
		r = D
		s = C
		goto a
	}
	an = 3
	E = d - an
	ao = 0
	F = c + an
	if base.B2i32(F&an == ao)|base.B2i32(E == ao) != 0 {
		l = F
		n = E
		x = base.B2i32(E != ao)
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bK == 61 {
		r = F
		s = E
		goto a
	}
	aV = 4
	aW = d - aV
	l = c + aV
	n = aW
	x = base.B2i32(aW != 0)
	goto e
Z:
	r = c
	s = d
	goto a
q:
	G = l
	ap = n
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = *(*int32)(unsafe.Add(b, uint32(G)))
	aX = bM ^ 1027423549
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		r = G
		s = ap
		goto a
	}
	aZ = 4
	a0 = G + aZ
	aq = ap - aZ
	if 3 < uint32(aq) {
		G = a0
		ap = aq
		goto aa
	}
	a1 = a0
	ar = aq
	goto r
t:
	I = H
	goto u
v:
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bO == 59 {
		goto ab
	}
	a5 = 1
	K = d - a5
	as = 0
	L = c + a5
	if base.B2i32(L&3 == as)|base.B2i32(K == as) != 0 {
		o = L
		p = K
		y = base.B2i32(K != as)
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bP == 59 {
		t = L
		u = K
		goto b
	}
	a6 = 2
	N = d - a6
	at = 0
	O = c + a6
	if base.B2i32(O&3 == at)|base.B2i32(N == at) != 0 {
		o = O
		p = N
		y = base.B2i32(N != at)
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bQ == 59 {
		t = O
		u = N
		goto b
	}
	au = 3
	P = d - au
	av = 0
	Q = c + au
	if base.B2i32(Q&au == av)|base.B2i32(P == av) != 0 {
		o = Q
		p = P
		y = base.B2i32(P != av)
		goto f
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bR == 59 {
		t = Q
		u = P
		goto b
	}
	a7 = 4
	a8 = d - a7
	o = c + a7
	p = a8
	y = base.B2i32(a8 != 0)
	goto f
ab:
	t = c
	u = d
	goto b
w:
	R = o
	aw = p
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = *(*int32)(unsafe.Add(b, uint32(R)))
	a9 = bT ^ 993737531
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		t = R
		u = aw
		goto b
	}
	bb = 4
	bc = R + bb
	ax = aw - bb
	if 3 < uint32(ax) {
		R = bc
		aw = ax
		goto ac
	}
	bd = bc
	ay = ax
	goto x
z:
	az = S
	goto A
B:
	g = bh
	goto C
D:
	V = U
	aB = U
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = aB + c
	W = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if W != 32 {
		goto ae
	}
	X = V
af:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(bj+1))))
	if Y != 32 {
		goto ag
	}
	Z = X
ah:
	aC = aB + 2
	if (ak+I)&30 != aC {
		V = Z
		aB = aC
		goto ad
	}
	if aA&1 == 0 {
		ac = Z
		goto k
	}
	aa = Z
	bm = aC
	goto E
ae:
	if uint32((W-65)&255) < 26 {
		goto ai
	}
	bk = W
aj:
	*(*uint8)(unsafe.Add(b, uint32(V+h))) = uint8(bk)
	X = V + 1
	goto af
ai:
	bk = W | 32
	goto aj
ag:
	if uint32((Y-65)&255) < 26 {
		goto ak
	}
	bl = Y
al:
	*(*uint8)(unsafe.Add(b, uint32(X+h))) = uint8(bl)
	Z = X + 1
	goto ah
ak:
	bl = Y | 32
	goto al
F:
	bn = ab | 32
	goto G
I:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(c+i))))
	if bW == 32 {
		ad = i
		goto H
	}
	goto J
K:
	aD = 0
	goto L
M:
	aE = d
	goto N
Q:
	br = bq
	goto R
S:
	af = k
	bt = f
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aG == 0)|base.B2i32(aG != bu) != 0 {
		aK = aG
		aL = bu
		goto l
	}
	bv = 1
	aH = af + bv
	aI = h + bv
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if ag == 0 {
		aK = ag
		aL = aJ
		goto l
	}
	bw = 1
	if ag == aJ {
		aH = aH + bw
		aI = aI + bw
		goto an
	}
	aK = ag
	aL = aJ
l:
	if aK-aL == 0 {
		ah = f
		goto U
	}
	bx = bt - 1
	if bx != 0 {
		af = af + 40
		bt = bx
		goto am
	}
	goto T
V:
	ai = k
	by = j
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(ai+28)))
	b0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0)+8))
	m.StepsLeft = a - 1
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, l1, ai, bZ)
	b = m.M
	a = m.StepsLeft
	bz = 1
	b2 = *(*int32)(unsafe.Add(b, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(b, uint32(b2)+8))
	m.StepsLeft = a - 1
	m.T0[b3].(func(*base.Module, int32, int32, int32))(m, l1, 25799504, bz)
	b = m.M
	a = m.StepsLeft
	bA = by - bz
	if bA != 0 {
		ai = ai + 40
		by = bA
		goto ao
	}
	goto c
X:
	cd = *(*int32)(unsafe.Add(b, uint32(l1)))
	ce = *(*int32)(unsafe.Add(b, uint32(cd)+8))
	m.StepsLeft = a - 1
	m.T0[ce].(func(*base.Module, int32, int32, int32))(m, l1, 8573190, 1)
	b = m.M
	a = m.StepsLeft
	goto Y
}
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, R, q, S, T, U, r, s, t, V, i, W, X int32
	var Y, Z, u, aa, j, ab, ac, ad, ae, v, w, x, af, k, ag, ah int32
	var ai, aj, y, ak, l, d, al, am, an, z, A, B, ao, n, ap, aq int32
	var ar, as, C, at, o, D, au, av, aw, E, F, G, ax, H, ay, az int32
	var aA, aB, aC, aD, p, aE, aF, e, aG, aH, f, I, aI, aJ, aK, aL int32
	var J, aM, aN, c, g, K, L, N, aO, aP int32
	O = m.G0
	h = O - 16
	m.G0 = h
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8978(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	if l2 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+232))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32, int32))(m, h+4, l0, l3)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < R {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if q&1 == 0 {
		goto d
	}
	i = q
e:
	if i&2 == 0 {
		goto f
	}
	j = i
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j&1 == 0 {
		goto h
	}
	k = j
i:
	if k&2 == 0 {
		goto j
	}
	l = k
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l&1 == 0 {
		goto l
	}
	n = l
m:
	if n&2 == 0 {
		goto n
	}
	o = n
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o&1 == 0 {
		goto p
	}
	H = o
q:
	if H&2 == 0 {
		goto r
	}
s:
	p = ab - D - 2440587
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aF == 1 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	aG = Fn9135(m, e, base.F64_convert_i32_s(p-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(d), float64(-0.5)), float64(29.530588853)))), 1, l3)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		goto a
	}
	f = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 13
	if f < aG {
		c = d
		g = I
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn9145(m, e, f, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn9135(m, e, base.F64_convert_i32_s(f+25), 1, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn9145(m, e, aJ, l3)
	a = m.M
	b = m.StepsLeft
	if aI == aK {
		goto w
	}
x:
	J = 0
	m.StepsLeft = b - 1
	aM = Fn9135(m, e, base.F64_convert_i32_s(f-25), J, l3)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aN <= J {
		f = aM
		goto v
	}
	goto a
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < U {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if r&20 == 4 {
		goto y
	}
	s = -12
z:
	t = s&r | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < V {
		goto a
	}
	i = t
	goto e
y:
	s = -10
	goto z
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+128))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	u = Z | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(u)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aa {
		goto a
	}
	j = u
	goto g
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+124))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if v&20 == 4 {
		goto A
	}
	w = -12
B:
	x = w&v | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(x)
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < af {
		goto a
	}
	k = x
	goto i
A:
	w = -10
	goto B
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ai {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = aj | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		goto a
	}
	l = y
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+124))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < an {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if z&20 == 4 {
		goto C
	}
	A = -12
D:
	B = A&z | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(B)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto a
	}
	n = B
	goto m
C:
	A = -10
	goto D
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ar {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	C = as | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(C)
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < at {
		goto a
	}
	o = C
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+124))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aw {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if E&20 == 4 {
		goto E
	}
	F = -12
F:
	G = F&E | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(G)
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		goto a
	}
	H = G
	goto q
E:
	F = -10
	goto F
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aA {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aC = aB | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aD {
		goto a
	}
	goto s
b:
	K = l2 + c
	if base.B2i32(c < 0) != base.B2i32(K < l2) {
		goto G
	}
	L = base.I32_rem_s(K, g)
	N = L>>31&g + L
	if N == c {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+228))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, p, D, N-c, l3)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	c = d
	g = 12
	goto b
u:
	c = d + 1
	g = 13
	goto b
H:
	c = d + 1
	g = I
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aL <= 0 {
		goto H
	}
	goto x
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
}
func Fn9546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, F, i, j, d, q, G, H, r, I, J, av, s, K, aw, t int32
	var L, ax, N, ay, az, aA, O, k, l, e, u, P, Q, v, R, S int32
	var aB, w, T, aC, x, U, aD, V, aE, aF, aG, W, aH, aI, y, aJ int32
	var aK, X, Y, aL, aM, n, aN, Z, aO, aP, aa, z, ab, aQ, aR, aS int32
	var A, B, aT, aU, aV, aW, ac, f, g, o, h, aX, p, C, ad, D int32
	var ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6, af, ag, a7, a8, c, E int32
	var a9, ba, bb, bc, bd, ah, be, ai, bf, aj, bg, bh, ak, bi, al, bj int32
	var am, bk, bl, an, bm, ao, bn, ap, bo, bp, aq, bq, ar, br, as, bs int32
	var at int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_ = bb
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bt
	F = 16
	i = l0 + F
	j = l1 + F
	if i != j {
		goto r
	}
s:
	O = 28
	k = l0 + O
	l = l1 + O
	if k != l {
		goto t
	}
u:
	W = 40
	base.MemoryCopy(m, l0+W, l1+W, int32(69))
	aH = base.B2i32(l0 == l1)
	if l0 == l1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch aI - 1 {
	case 0, 1:
		goto v
	default:
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = X
	Y = 1
	if uint32(Y) < uint32(X-Y) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
g:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bv
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aM
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if n == 0 {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aN == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
j:
	if n == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aP
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aa
	if aH == aa {
		goto w
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = bw
	ac = 184
	f = l0 + ac
	g = l1 + ac
	if f == g {
		goto a
	}
	at = 188
	o = l1 + at
	h = l0 + at
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aX != 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if p == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = 0
	if base.B2i32(C == ad)|base.B2i32(C == 25542640) == ad {
		goto y
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = 0
	if base.B2i32(D == ae)|base.B2i32(D == 25542640) == ae {
		goto A
	}
B:
	if p == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
b:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aZ {
	case 0:
		goto a
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+52))
	G = 0
	if base.B2i32(q == G)|base.B2i32(q == 25542640) == G {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < H {
		goto G
	}
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ax == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
l:
	if d == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
k:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(aA)
	goto s
E:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	r = 0
	I = H
	J = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(av+r)))
	K = 0
	if base.B2i32(s == K)|base.B2i32(s == 25542640) == K {
		goto J
	}
	t = I
K:
	L = J + 1
	if L < t {
		r = r + 4
		I = t
		J = L
		goto I
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = aw
	goto K
t:
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+52))
	P = 0
	if base.B2i32(u == P)|base.B2i32(u == 25542640) == P {
		goto L
	}
M:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < Q {
		goto N
	}
O:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
n:
	if e == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(aG)
	goto u
L:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	v = 0
	R = Q
	S = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aB+v)))
	T = 0
	if base.B2i32(w == T)|base.B2i32(w == 25542640) == T {
		goto Q
	}
	x = R
R:
	U = S + 1
	if U < x {
		v = v + 4
		R = x
		S = U
		goto P
	}
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aC
	goto R
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if y == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	goto h
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ab = 0
	if base.B2i32(z == ab)|base.B2i32(z == 25542640) == ab {
		goto S
	}
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = aS
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if base.B2i32(B == A)|base.B2i32(B == 25542640) == A {
		goto U
	}
V:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aT
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	goto x
S:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto V
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if af == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ag = Fn9543(m, af)
	a = m.M
	b = m.StepsLeft
	if ag == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if a7 != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = 0
X:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if E != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	bb = Fn9544(m, c+268)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25886168
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if bc&4 == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+216))
	ah = bd - 4
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = be - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+216))
	aj = bf - 4
	if aj == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25837860
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bg&4 == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ak = bh - 4
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	am = bj - 4
	if am == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25837860
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bk&4 == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	an = bl - 4
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bm - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ap = bn - 4
	if ap == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bo&4 == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = bp - 4
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = br - 4
	if as == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
f:
	if c == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = bs
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = 0
	m.StepsLeft = b
	return
a:
	goto o
y:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	by = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bB
	goto a
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a0
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+13))
	*(*int32)(unsafe.Add(a, uint32(f)+13)) = a3
	bx = *(*int64)(unsafe.Add(a, uint32(g)+5))
	*(*int64)(unsafe.Add(a, uint32(f)+5)) = bx
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+17))
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = a4
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+23))
	*(*int32)(unsafe.Add(a, uint32(f)+23)) = a6
	goto o
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a8
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	goto X
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, ai, b, f, n, o, i, aj, w, j, x, y, ak, p, z, al int32
	var am, A, an, B, d, k, ao, ap, g, aq, q, C, ar, h, as, at int32
	var D, au, r, E, av, F, G, s, H, l, I, aw, J, ax, e, K int32
	var ay, L, az, N, aA, O, aB, P, t, u, Q, aC, aD, R, aE, S int32
	var aF, T, aG, aH, aI, aJ, U, aK, V, aL, W, aM, aN, X, aO, Y int32
	var aP, Z, aa, aQ, aR, ab, aS, ac, aT, ad, aU, v, aV, ae, aW, af int32
	var aX, ag int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	_, _ = ak, ao
	ah = l2
	ai = m.G0
	b = ai - 256
	m.G0 = b
	f = b + 96
	n = l1
	o = -768
	i = 0
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 25837860
	w = 0
	m.StepsLeft = c - 1
	j = Fn8750(m, b+192, n, w)
	a = m.M
	c = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+196)))
	if x&1 == w {
		z = x
		goto h
	}
	y = 0
	m.StepsLeft = c - 1
	ak = Fn8750(m, j, l1+320, y)
	a = m.M
	c = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+196)))
	if p&1 == y {
		z = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	if v&4 == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ae = aV - 4
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ag = aX - 4
	if ag == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 256
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25837860
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if aQ&4 == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ab = aR - 4
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ad = aT - 4
	if ad == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, ad)
	a = m.M
	c = m.StepsLeft
c:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+196)))
	v = aU
	goto i
h:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < al {
		v = z
		goto i
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25837860
	A = 0
	m.StepsLeft = c - 1
	Fn8545(m, b+124, j, A, 1, l3)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(an <= A) {
		goto o
	}
	B = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	d = b + 28
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25886640
	m.StepsLeft = c - 1
	ao = Fn8750(m, b+32, b+128, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(ah)
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = aZ
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ap
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if g&17 != 0 {
		q = k
		goto j
	}
	if g&2 != 0 {
		q = b + 38
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aq
j:
	C = 65279
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g < 0 {
		goto p
	}
	h = g >> 5
q:
	if h == 0 {
		r = C
		goto k
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if as != 0 {
		goto r
	}
	if h == 1 {
		r = C
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g&2 != 0 {
		goto s
	}
	D = at
t:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	r = au - 256
k:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
d:
	e = l0 + o
	K = e + 784
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ay&4 == 0 {
		goto e
	}
	L = e + 796
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az - 4
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	P = aB - 4
	if P == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(t)
	u = base.I32_extend16_s(t)
	if t&2 != 0 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(e+792))) = a3
	if u < 0 {
		goto v
	}
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e+868))) = aH
	a4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e+860))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+852))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+844))) = a6
b:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25837860
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if aI&4 == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aK - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	W = aL - 4
	if W == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if aM&4 == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	X = aN - 4
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Z = aP - 4
	if Z == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
g:
	aa = o + 96
	if aa != 0 {
		n = n - -64
		o = aa
		i = i + 1
		goto n
	}
	goto a
r:
	if h == 1 {
		s = 65535
		goto l
	}
	E = 2
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g&E != 0 {
		goto x
	}
	F = av
y:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if G != 0 {
		s = G
		goto l
	}
	l = E
	I = 3
z:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l
	if h <= I {
		goto A
	}
	if uint32(h) <= uint32(l) {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g&2 != 0 {
		goto C
	}
	J = aw
D:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+J))))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ax - 256
	goto d
p:
	h = ar
	goto q
s:
	D = b + 38
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = s - 256
	H = s - 253
	l = H
	I = H
	goto z
x:
	F = b + 38
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 65279
	goto d
C:
	J = b + 38
	goto D
u:
	if e+776 == d {
		goto m
	}
	Q = u >> 5 << 1
	if Q == 0 {
		goto m
	}
	base.MemoryCopy(m, e+786, b+38, Q)
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25886640
	aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e+868))) = aC
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e+860))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+852))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+844))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if u&4 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = aD - 4
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aE - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = aF - 4
	if T == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e+788))) = aG
	goto w
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, c, t, P, d, Q, R, S, p, u, C, T, U, V, k int32
	var D, W, X, Y, Z, aa, e, v, ab, f, ac, ad, ae, q, w, E int32
	var af, ag, ah, l, F, ai, g, x, aj, h, ak, al, am, r, y, G int32
	var an, ao, ap, n, H, aq, z, I, ar, i, as, at, au, J, A, av int32
	var j, aw, ax, ay, az, s, B, K, aA, aB, aC, o, L int32
	_, _, _, _, _, _, _ = R, Y, Z, ad, al, au, ax
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch N {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	}
	I = l1 + 40
	ar = m.G0
	i = ar - 16
	m.G0 = i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I)+84)))
	if as&1 == 0 {
		goto p
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	A = l1 + 56
	av = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.StepsLeft = b - 1
	j = Fn8566(m, A, av, J, i+12, l2)
	a = m.M
	b = m.StepsLeft
	if j == A {
		goto q
	}
	ay = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if j == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 <= s {
		goto s
	}
t:
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.G0 = z + 16
	m.StepsLeft = b
	return
o:
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b
	return
n:
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	x = l1 + 56
	aj = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	m.StepsLeft = b - 1
	h = Fn8566(m, x, aj, 4, g+12, l2)
	a = m.M
	b = m.StepsLeft
	if h == x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if h == 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 <= r {
		goto w
	}
x:
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
y:
	z = g
	goto a
m:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = l1 + 56
	ab = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	m.StepsLeft = b - 1
	f = Fn8566(m, v, ab, 3, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if f == v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if f == 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 <= q {
		goto B
	}
C:
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
D:
	z = e
	goto a
l:
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+188)))
	if X&1 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Z = Fn8749(m, l0, l1+56, 0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
k:
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = l1 + 56
	P = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	m.StepsLeft = b - 1
	d = Fn8566(m, t, P, 2, c+12, l2)
	a = m.M
	b = m.StepsLeft
	if d == t {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if d == 0 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 <= p {
		goto H
	}
I:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
J:
	z = c
	goto a
F:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	R = Fn8749(m, l0, t, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto J
G:
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(S)
	goto f
g:
	if k <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	D = 65512
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 1
	goto f
H:
	if p == -1 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+p<<1))))
	if U == 0 {
		k = p
		goto g
	}
	goto I
M:
	u = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = u + 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(u+d))))
	if T != 0 {
		u = C
		goto N
	}
	k = (C - 2) >> 1
	goto g
K:
	D = k<<5 | 8
	goto L
E:
	m.StepsLeft = b - 1
	Y = Fn8750(m, l0, l1+184, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
z:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	ad = Fn8749(m, l0, v, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto D
A:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ae)
	goto e
h:
	if l <= 1023 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	F = 65512
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	goto e
B:
	if q == -1 {
		goto Q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f+q<<1))))
	if ag == 0 {
		l = q
		goto h
	}
	goto C
Q:
	w = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = w + 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(w+f))))
	if af != 0 {
		w = E
		goto R
	}
	l = (E - 2) >> 1
	goto h
O:
	F = l<<5 | 8
	goto P
u:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	al = Fn8749(m, l0, x, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto y
v:
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(am)
	goto d
i:
	if n <= 1023 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	H = 65512
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	goto d
w:
	if r == -1 {
		goto U
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(h+r<<1))))
	if ao == 0 {
		n = r
		goto i
	}
	goto x
U:
	y = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = y + 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(y+h))))
	if an != 0 {
		y = G
		goto V
	}
	n = (G - 2) >> 1
	goto i
S:
	H = n<<5 | 8
	goto T
p:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	au = Fn8750(m, l0, l1+120, 0)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	ax = Fn8749(m, l0, A, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(az)
	goto b
j:
	if o <= 1023 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	L = 65512
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	goto b
s:
	if s == -1 {
		goto Y
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j+s<<1))))
	if aB == 0 {
		o = s
		goto j
	}
	goto t
Y:
	B = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = B + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B+j))))
	if aA != 0 {
		B = K
		goto Z
	}
	o = (K - 2) >> 1
	goto j
W:
	L = o<<5 | 8
	goto X
}
func Fn9842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, cu, d, cv, cw, cx, f, cy, U, y, cz, a1, z, a2, o, cA int32
	var cB, V, cC, cD, cE, cF, a3, cG, a4, cH, t, cI, cJ, a5, W, cK int32
	var N, X, cL, a6, cM, Y, cN, j, cO, cP, Z, cQ, cR, cS, cT, a7 int32
	var cU, a8, cV, A, cW, aa, ab, ac, ad, cX, cY, a9, cZ, ae, ba, c0 int32
	var bb, c1, bc, c2, c3, bd, be, bf, bg, af, c4, c5, bh, c6, bi, c7 int32
	var bj, c, ag, bk, c8, c9, da, bl, g, db, ah, B, dc, bm, C, bn int32
	var p, dd, de, ai, df, dg, dh, di, bo, dj, bp, dk, u, dl, dm, bq int32
	var aj, dn, O, ak, do, br, dp, al, dq, k, dr, ds, am, dt, du, dv int32
	var dw, bs, dx, bt, dy, D, dz, an, ao, ap, aq, dA, dB, bu, dC, ar int32
	var bv, dD, bw, dE, bx, dF, dG, by, bz, bA, bB, as, dH, dI, bC, dJ int32
	var bD, dK, bE, dL, dM, bF, h, dN, at, E, dO, bG, F, bH, q, dP int32
	var dQ, au, dR, dS, dT, dU, bI, dV, bJ, dW, v, dX, dY, bK, av, dZ int32
	var P, aw, d0, bL, d1, ax, d2, l, d3, d4, ay, d5, d6, d7, d8, bM int32
	var d9, bN, ea, G, eb, az, aA, aB, aC, ec, ed, bO, ee, aD, bP, ef int32
	var bQ, eg, bR, eh, ei, bS, bT, bU, bV, aE, ej, ek, bW, el, bX, em int32
	var bY, H, aF, aG, bZ, en, b0, Q, aH, aI, b1, aJ, e, b2, b3, aK int32
	var aL, b4, I, b5, r, eo, ep, aM, eq, er, es, et, b6, eu, b7, ev int32
	var w, ew, ex, b8, aN, ey, R, aO, ez, b9, eA, i, eB, aP, J, eC int32
	var ca, K, cb, s, eD, eE, aQ, eF, eG, eH, eI, cc, eJ, cd, eK, x int32
	var eL, eM, ce, aR, eN, S, aS, eO, cf, eP, aT, eQ, n, eR, eS, aU int32
	var eT, eU, eV, eW, cg, eX, ch, eY, L, eZ, aV, aW, aX, aY, e0, e1 int32
	var ci, e2, aZ, cj, e3, ck, e4, cl, e5, e6, cm, cn, co, cp, T, cq int32
	var cr, cs, e7, ct int32
	a0 = 0
	cu = m.G0
	d = cu + -64
	m.G0 = d
	cv = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	m.StepsLeft = b - 1
	f = Fn8750(m, d, cx+708, a0)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if U < a0 {
		goto J
	}
	y = U >> 5
K:
	switch y {
	case 0:
		af = y
		goto j
	case 1:
		goto L
	default:
	}
	Y = 0
	cN = 35
	j = y - Y
	cO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < cO {
		A = j
		goto a
	}
	if l3 != 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	Z = cP - j
	if Z < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = Z
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = cQ + j
	A = Z
a:
	if j <= 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cW {
		goto l
	}
	aa = 0
	ab = Y
	ac = A << 1
	ad = A
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cY != 0 {
		goto N
	}
	a9 = l1 + 4
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ae < 0 {
		goto P
	}
	ba = ae >> 5
Q:
	if uint32(ab) < uint32(ba) {
		goto R
	}
	bc = 65535
S:
	*(*uint16)(unsafe.Add(a, uint32(a9+ac))) = uint16(bc)
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c3 != 0 {
		goto T
	}
	bd = l1 + 84
U:
	*(*uint8)(unsafe.Add(a, uint32(bd+ad))) = uint8(cN)
	be = 2
	bf = 1
	bg = ab + bf
	if y != bg {
		aa = aa + be
		ab = bg
		ac = ac + be
		ad = ad + bf
		goto M
	}
l:
	af = j
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c4&4 == 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = c7 - 4
	if bj == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
b:
	c = l3 + af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c8 < 0 {
		goto V
	}
	if bk != 1 {
		H = c
		goto c
	}
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bF = 0
	m.StepsLeft = b - 1
	h = Fn8750(m, d, dM+452, bF)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if at < bF {
		goto W
	}
	E = at >> 5
X:
	switch E {
	case 0:
		aE = E
		goto m
	case 1:
		goto Y
	default:
	}
	ax = 0
	d2 = 36
	l = E - ax
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax < d3 {
		G = l
		goto d
	}
	if c != 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ay = d4 - l
	if ay < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = ay
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = d5 + l
	G = ay
d:
	if l <= 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eb {
		goto o
	}
	az = 0
	aA = ax
	aB = G << 1
	aC = G
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ed != 0 {
		goto aa
	}
	bO = l1 + 4
ab:
	ee = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aD < 0 {
		goto ac
	}
	bP = aD >> 5
ad:
	if uint32(aA) < uint32(bP) {
		goto ae
	}
	bR = 65535
af:
	*(*uint16)(unsafe.Add(a, uint32(bO+aB))) = uint16(bR)
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ei != 0 {
		goto ag
	}
	bS = l1 + 84
ah:
	*(*uint8)(unsafe.Add(a, uint32(bS+aC))) = uint8(d2)
	bT = 2
	bU = 1
	bV = aA + bU
	if E != bV {
		az = az + bT
		aA = bV
		aB = aB + bT
		aC = aC + bU
		goto Z
	}
o:
	aE = l
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ej&4 == 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bW = ek - 4
	el = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = el - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = em - 4
	if bY == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
e:
	H = aE + c
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	en = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+10)))
	if base.B2i32(aF == aG)&base.B2i32(en <= aG) == aG {
		goto ai
	}
	ct = H
aj:
	m.G0 = d - -64
	m.StepsLeft = b
	return ct - l3
L:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U&2 != 0 {
		goto ak
	}
	a1 = cz
al:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	a2 = 35
	if uint32(z) < 65536 {
		goto am
	}
	o = 2
an:
	cA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cA {
		goto p
	}
	if l3 != 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	V = cB - o
	if V < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = V
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = cC + o
	t = V
r:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cI {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a5 != 0 {
		goto ao
	}
	W = l1 + 84
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 != 0 {
		goto aq
	}
	N = l1 + 4
ar:
	if uint32(z) <= 65535 {
		goto as
	}
	X = 1
	cL = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(N+t<<(uint(X)%32)))) = uint16(cL)
	a6 = t + X
	cM = z&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(N+a6<<(uint(X)%32)))) = uint16(cM)
	*(*uint8)(unsafe.Add(a, uint32(W+a6))) = uint8(a2)
at:
	*(*uint8)(unsafe.Add(a, uint32(W+t))) = uint8(a2)
p:
	af = o
	goto j
J:
	y = cy
	goto K
ak:
	a1 = f + 6
	goto al
am:
	o = 1
	goto an
q:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l3 != cD {
		goto au
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cF != 0 {
		goto av
	}
	a3 = 40
aw:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	a4 = cG + l3
	if !(a3-a4 < o) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l3 + o
		t = a4
		goto r
	}
au:
	m.StepsLeft = b - 1
	cH = Fn9499(m, l1, l3, o, l4)
	a = m.M
	b = m.StepsLeft
	t = cH
	goto r
av:
	a3 = cE
	goto aw
ao:
	W = cJ
	goto ap
aq:
	N = cK
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(N+t<<1))) = uint16(z)
	goto at
k:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l3 != cR {
		goto ax
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cT != 0 {
		goto ay
	}
	a7 = 40
az:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	a8 = cU + l3
	if !(a7-a8 < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l3 + j
		A = a8
		goto a
	}
ax:
	m.StepsLeft = b - 1
	cV = Fn9499(m, l1, l3, j, l4)
	a = m.M
	b = m.StepsLeft
	A = cV
	goto a
ay:
	a7 = cS
	goto az
N:
	a9 = cX
	goto O
P:
	ba = cZ
	goto Q
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae&2 != 0 {
		goto aA
	}
	bb = c0
aB:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bb+aa))))
	bc = c1
	goto S
aA:
	bb = f + 6
	goto aB
T:
	bd = c2
	goto U
V:
	if bk == 2 {
		H = c
		goto c
	}
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	da = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bl = 0
	m.StepsLeft = b - 1
	g = Fn8750(m, d, da+388, bl)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ah < bl {
		goto aC
	}
	B = ah >> 5
aD:
	switch B {
	case 0:
		as = B
		goto s
	case 1:
		goto aE
	default:
	}
	al = 0
	dq = 36
	k = B - al
	dr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if al < dr {
		D = k
		goto f
	}
	if c != 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	am = ds - k
	if am < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = am
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = dt + k
	D = am
f:
	if k <= 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dz {
		goto u
	}
	an = 0
	ao = al
	ap = D << 1
	aq = D
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dB != 0 {
		goto aG
	}
	bu = l1 + 4
aH:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ar < 0 {
		goto aI
	}
	bv = ar >> 5
aJ:
	if uint32(ao) < uint32(bv) {
		goto aK
	}
	bx = 65535
aL:
	*(*uint16)(unsafe.Add(a, uint32(bu+ap))) = uint16(bx)
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dG != 0 {
		goto aM
	}
	by = l1 + 84
aN:
	*(*uint8)(unsafe.Add(a, uint32(by+aq))) = uint8(dq)
	bz = 2
	bA = 1
	bB = ao + bA
	if B != bB {
		an = an + bz
		ao = bB
		ap = ap + bz
		aq = aq + bA
		goto aF
	}
u:
	as = k
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dH&4 == 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bC = dI - 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = dK - 4
	if bE == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
g:
	H = as + c
	goto c
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ah&2 != 0 {
		goto aO
	}
	bm = dc
aP:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	bn = 36
	if uint32(C) < 65536 {
		goto aQ
	}
	p = 2
aR:
	dd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dd {
		goto v
	}
	if c != 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ai = de - p
	if ai < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = ai
	df = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = df + p
	u = ai
x:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dl {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bq != 0 {
		goto aS
	}
	aj = l1 + 84
aT:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bq != 0 {
		goto aU
	}
	O = l1 + 4
aV:
	if uint32(C) <= 65535 {
		goto aW
	}
	ak = 1
	do = int32(uint32(C)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(O+u<<(uint(ak)%32)))) = uint16(do)
	br = u + ak
	dp = C&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(O+br<<(uint(ak)%32)))) = uint16(dp)
	*(*uint8)(unsafe.Add(a, uint32(aj+br))) = uint8(bn)
aX:
	*(*uint8)(unsafe.Add(a, uint32(aj+u))) = uint8(bn)
v:
	as = p
	goto s
aC:
	B = db
	goto aD
aO:
	bm = g + 6
	goto aP
aQ:
	p = 1
	goto aR
w:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != dg {
		goto aY
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if di != 0 {
		goto aZ
	}
	bo = 40
a0:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bp = dj + c
	if !(bo-bp < p) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = c + p
		u = bp
		goto x
	}
aY:
	m.StepsLeft = b - 1
	dk = Fn9499(m, l1, c, p, l4)
	a = m.M
	b = m.StepsLeft
	u = dk
	goto x
aZ:
	bo = dh
	goto a0
aS:
	aj = dm
	goto aT
aU:
	O = dn
	goto aV
aW:
	*(*uint16)(unsafe.Add(a, uint32(O+u<<1))) = uint16(C)
	goto aX
t:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != du {
		goto a1
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dw != 0 {
		goto a2
	}
	bs = 40
a3:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bt = dx + c
	if !(bs-bt < k) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = c + k
		D = bt
		goto f
	}
a1:
	m.StepsLeft = b - 1
	dy = Fn9499(m, l1, c, k, l4)
	a = m.M
	b = m.StepsLeft
	D = dy
	goto f
a2:
	bs = dv
	goto a3
aG:
	bu = dA
	goto aH
aI:
	bv = dC
	goto aJ
aK:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ar&2 != 0 {
		goto a4
	}
	bw = dD
a5:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw+an))))
	bx = dE
	goto aL
a4:
	bw = g + 6
	goto a5
aM:
	by = dF
	goto aN
Y:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if at&2 != 0 {
		goto a6
	}
	bG = dO
a7:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	bH = 36
	if uint32(F) < 65536 {
		goto a8
	}
	q = 2
a9:
	dP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dP {
		goto y
	}
	if c != 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	au = dQ - q
	if au < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = au
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = dR + q
	v = au
A:
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dX {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bK != 0 {
		goto ba
	}
	av = l1 + 84
bb:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bK != 0 {
		goto bc
	}
	P = l1 + 4
bd:
	if uint32(F) <= 65535 {
		goto be
	}
	aw = 1
	d0 = int32(uint32(F)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(P+v<<(uint(aw)%32)))) = uint16(d0)
	bL = v + aw
	d1 = F&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(P+bL<<(uint(aw)%32)))) = uint16(d1)
	*(*uint8)(unsafe.Add(a, uint32(av+bL))) = uint8(bH)
bf:
	*(*uint8)(unsafe.Add(a, uint32(av+v))) = uint8(bH)
y:
	aE = q
	goto m
W:
	E = dN
	goto X
a6:
	bG = h + 6
	goto a7
a8:
	q = 1
	goto a9
z:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != dS {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dU != 0 {
		goto bh
	}
	bI = 40
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bJ = dV + c
	if !(bI-bJ < q) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = c + q
		v = bJ
		goto A
	}
bg:
	m.StepsLeft = b - 1
	dW = Fn9499(m, l1, c, q, l4)
	a = m.M
	b = m.StepsLeft
	v = dW
	goto A
bh:
	bI = dT
	goto bi
ba:
	av = dY
	goto bb
bc:
	P = dZ
	goto bd
be:
	*(*uint16)(unsafe.Add(a, uint32(P+v<<1))) = uint16(F)
	goto bf
n:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != d6 {
		goto bj
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d8 != 0 {
		goto bk
	}
	bM = 40
bl:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bN = d9 + c
	if !(bM-bN < l) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = c + l
		G = bN
		goto d
	}
bj:
	m.StepsLeft = b - 1
	ea = Fn9499(m, l1, c, l, l4)
	a = m.M
	b = m.StepsLeft
	G = ea
	goto d
bk:
	bM = d7
	goto bl
aa:
	bO = ec
	goto ab
ac:
	bP = ee
	goto ad
ae:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aD&2 != 0 {
		goto bm
	}
	bQ = ef
bn:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+az))))
	bR = eg
	goto af
bm:
	bQ = h + 6
	goto bn
ag:
	bS = eh
	goto ah
ai:
	b0 = aF >> 31
	Q = aF ^ b0 - b0
	aH = 1
	aI = H
	b1 = bZ
	aJ = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aI + aJ
	b2 = 10
	b3 = base.I32_div_u_s(Q, b2)
	aK = Q - b3*b2
	aL = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+1924))
	if b4 != -1 {
		goto bp
	}
	if aK != 0 {
		goto bq
	}
	i = aL + 260
br:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aP < 0 {
		goto bs
	}
	J = aP >> 5
bt:
	switch J {
	case 0:
		T = J
		goto h
	case 1:
		goto bu
	default:
	}
	aT = 0
	eQ = 37
	n = J - aT
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aT < eR {
		L = n
		goto i
	}
	if e != 0 {
		goto B
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aU = eS - n
	if aU < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aU
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = eT + n
	L = aU
i:
	if n <= 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eZ {
		goto C
	}
	aV = 0
	aW = aT
	aX = L << 1
	aY = L
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e1 != 0 {
		goto bw
	}
	ci = l1 + 4
bx:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aZ < 0 {
		goto by
	}
	cj = aZ >> 5
bz:
	if uint32(aW) < uint32(cj) {
		goto bA
	}
	cl = 65535
bB:
	*(*uint16)(unsafe.Add(a, uint32(ci+aX))) = uint16(cl)
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e6 != 0 {
		goto bC
	}
	cm = l1 + 84
bD:
	*(*uint8)(unsafe.Add(a, uint32(cm+aY))) = uint8(eQ)
	cn = 2
	co = 1
	cp = aW + co
	if J != cp {
		aV = aV + cn
		aW = cp
		aX = aX + cn
		aY = aY + co
		goto bv
	}
C:
	T = n
h:
	cq = 1
	cr = aI + T
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e7 = int32(*(*int16)(unsafe.Add(a, uint32(cs)+10)))
	if base.B2i32(aH < e7)|base.B2i32(9 < uint32(Q)) != 0 {
		Q = b3
		aH = aH + cq
		aI = cr
		b1 = cs
		aJ = aJ - cq
		goto bo
	}
	ct = cr
	goto aj
bp:
	I = aK + b4
	b5 = 37
	if uint32(I) < 65536 {
		goto bE
	}
	r = 2
bF:
	eo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eo {
		goto D
	}
	if e != 0 {
		goto E
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aM = ep - r
	if aM < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aM
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = eq + r
	w = aM
F:
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ew {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b8 != 0 {
		goto bG
	}
	aN = l1 + 84
bH:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b8 != 0 {
		goto bI
	}
	R = l1 + 4
bJ:
	if uint32(I) <= 65535 {
		goto bK
	}
	aO = 1
	ez = int32(uint32(I)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(R+w<<(uint(aO)%32)))) = uint16(ez)
	b9 = w + aO
	eA = I&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(R+b9<<(uint(aO)%32)))) = uint16(eA)
	*(*uint8)(unsafe.Add(a, uint32(aN+b9))) = uint8(b5)
bL:
	*(*uint8)(unsafe.Add(a, uint32(aN+w))) = uint8(b5)
D:
	T = r
	goto h
bE:
	r = 1
	goto bF
E:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if e != er {
		goto bM
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if et != 0 {
		goto bN
	}
	b6 = 40
bO:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b7 = eu + e
	if !(b6-b7 < r) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = e + r
		w = b7
		goto F
	}
bM:
	m.StepsLeft = b - 1
	ev = Fn9499(m, l1, e, r, l4)
	a = m.M
	b = m.StepsLeft
	w = ev
	goto F
bN:
	b6 = es
	goto bO
bG:
	aN = ex
	goto bH
bI:
	R = ey
	goto bJ
bK:
	*(*uint16)(unsafe.Add(a, uint32(R+w<<1))) = uint16(I)
	goto bL
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aP&2 != 0 {
		goto bP
	}
	ca = eC
bQ:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	cb = 37
	if uint32(K) < 65536 {
		goto bR
	}
	s = 2
bS:
	eD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eD {
		goto G
	}
	if e != 0 {
		goto H
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aQ = eE - s
	if aQ < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aQ
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = eF + s
	x = aQ
I:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eL {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ce != 0 {
		goto bT
	}
	aR = l1 + 84
bU:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ce != 0 {
		goto bV
	}
	S = l1 + 4
bW:
	if uint32(K) <= 65535 {
		goto bX
	}
	aS = 1
	eO = int32(uint32(K)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(S+x<<(uint(aS)%32)))) = uint16(eO)
	cf = x + aS
	eP = K&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(S+cf<<(uint(aS)%32)))) = uint16(eP)
	*(*uint8)(unsafe.Add(a, uint32(aR+cf))) = uint8(cb)
bY:
	*(*uint8)(unsafe.Add(a, uint32(aR+x))) = uint8(cb)
G:
	T = s
	goto h
bq:
	i = aL + aK<<6 + 1092
	goto br
bs:
	J = eB
	goto bt
bP:
	ca = i + 6
	goto bQ
bR:
	s = 1
	goto bS
H:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if e != eG {
		goto bZ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eI != 0 {
		goto b0
	}
	cc = 40
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cd = eJ + e
	if !(cc-cd < s) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = e + s
		x = cd
		goto I
	}
bZ:
	m.StepsLeft = b - 1
	eK = Fn9499(m, l1, e, s, l4)
	a = m.M
	b = m.StepsLeft
	x = eK
	goto I
b0:
	cc = eH
	goto b1
bT:
	aR = eM
	goto bU
bV:
	S = eN
	goto bW
bX:
	*(*uint16)(unsafe.Add(a, uint32(S+x<<1))) = uint16(K)
	goto bY
B:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if e != eU {
		goto b2
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eW != 0 {
		goto b3
	}
	cg = 40
b4:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ch = eX + e
	if !(cg-ch < n) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = e + n
		L = ch
		goto i
	}
b2:
	m.StepsLeft = b - 1
	eY = Fn9499(m, l1, e, n, l4)
	a = m.M
	b = m.StepsLeft
	L = eY
	goto i
b3:
	cg = eV
	goto b4
bw:
	ci = e0
	goto bx
by:
	cj = e2
	goto bz
bA:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ&2 != 0 {
		goto b5
	}
	ck = e3
b6:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(ck+aV))))
	cl = e4
	goto bB
b5:
	ck = i + 6
	goto b6
bC:
	cm = e5
	goto bD
}
func Fn9861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var az, b, r, aA, h, i, aB, P, aC, w, Q, R, s, S, T, x int32
	var y, j, U, V, W, z, X, A, f, B, t, aD, k, l, aE, Y int32
	var aF, C, Z, aa, u, ab, ac, D, E, n, ad, ae, af, F, G, ag int32
	var o, v, ah, d, ai, aj, ak, al, g, H, am, p, an, q, aG, I int32
	var J, ao, ap, aq, K, L, ar, as, at, au, av, aw, e, N, aH, ax int32
	var aI, O, aJ, ay int32
	az = m.G0
	b = az - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(r) < uint32(i) {
		goto j
	}
	w = 65535
k:
	Q = r + 1
	if Q < i {
		goto l
	}
	R = i
m:
	if -1 <= r {
		goto n
	}
	s = 0
o:
	if h&17 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	U = l0 + s<<1 + 6
r:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(V)
	W = 0
	X = U
	A = W
	f = V
	B = W
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto t
	}
	l = k >> 5
u:
	if uint32(t) < uint32(l) {
		goto v
	}
	C = 65535
w:
	Z = t + 1
	if Z < l {
		goto x
	}
	aa = l
y:
	if -1 <= t {
		goto z
	}
	u = 0
A:
	if k&17 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	ad = l0 + u<<1 + 6
D:
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(ae)
	af = 0
	G = af
	ag = ad
	o = ae
	v = af
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if o&1 != 0 {
		goto F
	}
	if f&1 != 0 {
		e = 255
		goto a
	}
	ah = base.I32_extend16_s(f)
	if ah < 0 {
		goto G
	}
	d = ah >> 5
H:
	ai = d & (d >> 31)
	aj = d - ai
	if d < aj {
		goto I
	}
	ak = aj
J:
	al = 0
	if al <= d {
		goto K
	}
	g = al
L:
	if o&2 != 0 {
		goto M
	}
	H = v
N:
	if H == 0 {
		goto O
	}
	am = base.I32_extend16_s(o)
	if am < 0 {
		goto P
	}
	p = am >> 5
Q:
	an = 0
	if an < p {
		goto R
	}
	q = an
S:
	aG = base.B2i32(g < q)
	I = base.B2i32(q < g) - aG
	if g < q {
		goto T
	}
	J = q
U:
	if J <= 0 {
		e = I
		goto a
	}
	if f&2 != 0 {
		goto V
	}
	ao = B
W:
	ap = ai<<1 + ao
	aq = H + p>>31&p<<1
	if ap == aq {
		e = I
		goto a
	}
	K = ap
	L = aq
	ar = J + 1
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if as == at {
		goto Y
	}
	e = int32(uint32(as-at)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if o&4 == 0 {
		goto b
	}
	N = v - 4
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	ax = aH - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	if ax != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
b:
	if f&4 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	O = aI - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	ay = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ay
	if ay != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = b + 144
	m.StepsLeft = c
	return base.I32_extend8_s(e)
h:
	i = aA
	goto i
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto Z
	}
	P = aB
aa:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+P))))
	w = aC
	goto k
Z:
	P = l0 + 6
	goto aa
l:
	R = Q
	goto m
n:
	s = R
	goto o
d:
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(z)
	X = x
	A = j
	f = z
	B = x
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = 65512
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	x = T + s<<1
	y = i - s
	if y < 0 {
		U = x
		goto r
	}
	if w < y {
		goto ac
	}
	j = y
ad:
	if 1023 < uint32(j) {
		goto ab
	}
	z = j<<5 | 8
	goto d
p:
	if h&2 != 0 {
		goto ae
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		T = S
		goto e
	}
	goto q
ae:
	T = l0 + 6
	goto e
ac:
	j = w
	goto ad
t:
	l = aD
	goto u
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto af
	}
	Y = aE
ag:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+Y))))
	C = aF
	goto w
af:
	Y = l0 + 6
	goto ag
x:
	aa = Z
	goto y
z:
	u = aa
	goto A
f:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(F)
	G = n
	ag = D
	o = F
	v = D
	goto E
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	F = 65512
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	D = ac + u<<1
	E = l - u
	if E < 0 {
		ad = D
		goto D
	}
	if C < E {
		goto ai
	}
	n = E
aj:
	if 1023 < uint32(n) {
		goto ah
	}
	F = n<<5 | 8
	goto f
B:
	if k&2 != 0 {
		goto ak
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		ac = ab
		goto g
	}
	goto C
ak:
	ac = l0 + 6
	goto g
ai:
	n = C
	goto aj
F:
	e = (f ^ -1) & 1
	goto a
G:
	d = A
	goto H
I:
	ak = d
	goto J
K:
	g = ak
	goto L
M:
	H = b + 22
	goto N
O:
	e = base.B2i32(g != 0)
	goto a
P:
	p = G
	goto Q
R:
	q = p
	goto S
T:
	J = g
	goto U
V:
	ao = b + 86
	goto W
Y:
	au = 2
	av = 1
	aw = ar - av
	if av < aw {
		K = K + au
		L = L + au
		ar = aw
		goto X
	}
	e = I
	goto a
}
func Fn9928(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var am, e, f, J, K, v, an, ao, L, ap, aq, ar, k, g, N, O int32
	var P, Q, l, n, w, x, R, y, o, p, S, z, h, q, A, B int32
	var T, as, at, U, V, au, av, W, c, X, Y, r, aw, Z, C, s int32
	var t, ax, d, ay, az, D, aa, E, ab, ac, aA, aB, ad, F, ae, af int32
	var ag, i, ah, ai, aC, aD, aE, aF, aj, aG, aH, aI, aJ, ak, aK, G int32
	var aL int32
	var u float64
	var aM, aN, aO, aP, aQ, H, aR, aS, aT, aU, aV, I, aW, aX, aY, aZ int64
	var a0, j, al int64
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	J = base.I32_extend16_s(am + (e + f))
	if 0 < J {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aH * 1000
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = aI + 4
b:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aL * 1000
	m.StepsLeft = b
	return
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = aK + ak<<2
	goto b
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aJ * 1000
	ak = 1
	goto c
h:
	u = base.F64_floor(base.F64_div(l1, float64(1000)))
	if l2 != 0 {
		goto i
	}
	if 0 < f {
		goto j
	}
	v = base.I32_extend16_s(0 - f)
	if v < e {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = ao + base.I32_extend16_s(v-e)<<3
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(L+4))))
	H = aP<<32 | aQ
e:
	if base.F64_lt(u, base.F64_convert_i64_s(H)) != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		*(*int32)(unsafe.Add(a, uint32(l5))) = aq * 1000
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		G = ar + 4
		goto b
	}
i:
	k = J & 65535
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l2 == 0 {
		goto l
	}
	y = 3
	o = l4 & y
	p = l3 & y
	S = N - 2
	z = 12
	h = k
	q = k<<(uint(y)%32) + Q - 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h <= 0 {
		goto d
	}
	A = h - 1
	if h <= f {
		goto n
	}
	B = base.I32_extend16_s(A - f)
	if B < e {
		goto o
	}
	T = P + base.I32_extend16_s(B-e)<<3
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(T+4))))
	j = aZ<<32 | a0
f:
	if base.F64_le(base.F64_convert_i64_s(j-86400), u) != 0 {
		goto p
	}
	al = j
q:
	if base.F64_ge(u, base.F64_convert_i64_s(al)) == 0 {
		h = A
		q = q - 8
		goto m
	}
	ah = A
r:
	ai = ah & 65535
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N+ai))))
	aD = *(*int32)(unsafe.Add(a, uint32(g+aC<<3)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aD * 1000
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ai))))
	aj = 1
	ak = aF<<(uint(aj)%32) | aj
	goto c
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(K+4))))
	H = aM<<32 | aN
	goto e
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aO = int64(*(*int32)(unsafe.Add(a, uint32(an+v<<2))))
	H = aO
	goto e
l:
	l = k<<3 + Q - 8
	n = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= 0 {
		goto d
	}
	w = n - 1
	if n <= f {
		goto t
	}
	x = base.I32_extend16_s(w - f)
	if e <= x {
		goto u
	}
	aV = int64(*(*int32)(unsafe.Add(a, uint32(O+x<<2))))
	I = aV
g:
	if base.F64_ge(u, base.F64_convert_i64_s(I)) == 0 {
		l = l - 8
		n = w
		goto s
	}
	ah = w
	goto r
t:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l+4))))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	I = aR | aS<<32
	goto g
u:
	R = P + base.I32_extend16_s(x-e)<<3
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(R+4))))
	I = aT<<32 | aU
	goto g
n:
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(q+4))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	j = aW | aX<<32
	goto f
o:
	aY = int64(*(*int32)(unsafe.Add(a, uint32(O+B<<2))))
	j = aY
	goto f
p:
	if h == 1 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h+S))))
	V = g + U<<3
	au = *(*int32)(unsafe.Add(a, uint32(V)+4))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	W = 1
	c = au + av
	X = U<<(uint(W)%32) | W
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g+X<<2)))
	r = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+S+1))))
	Z = g + aw<<3
	C = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = base.B2i32(Y == r) & base.B2i32(C != r)
	t = base.B2i32(C == r) & base.B2i32(Y != r)
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = C + ax
	if c <= d {
		goto x
	}
	aA = base.B2i32(o == 1)
	if t&aA != 0 {
		goto y
	}
	aB = base.B2i32(o == 3)
	if s&aB != 0 {
		goto z
	}
	if t != 0 {
		goto A
	}
	ad = d
B:
	if o == 3 {
		goto C
	}
	F = d
D:
	if s != 0 {
		goto E
	}
	ae = F
F:
	if o == 1 {
		goto G
	}
	af = F
H:
	if l4&z == 4 {
		goto I
	}
	ag = af
J:
	i = ag
a:
	al = j + base.I64_extend_i32_s(i)
	goto q
v:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	c = as + at
	X = 1
	goto w
x:
	ay = base.B2i32(p == 1)
	if ay&t != 0 {
		i = c
		goto a
	}
	az = base.B2i32(p == 3)
	if az&s != 0 {
		i = c
		goto a
	}
	if l3&z == z {
		goto K
	}
	D = d
L:
	if t != 0 {
		goto M
	}
	aa = D
N:
	if p == 3 {
		goto O
	}
	E = D
P:
	if s != 0 {
		goto Q
	}
	ab = E
R:
	if p == 1 {
		goto S
	}
	ac = E
T:
	i = ac
	goto a
K:
	D = c
	goto L
M:
	aa = d
	goto N
O:
	E = aa
	goto P
Q:
	ab = d
	goto R
S:
	ac = ab
	goto T
y:
	i = d
	goto a
z:
	i = d
	goto a
A:
	ad = c
	goto B
C:
	F = ad
	goto D
E:
	ae = c
	goto F
G:
	af = ae
	goto H
I:
	ag = c
	goto J
}
func Fn9932(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var Q, az, e, t, aA, h, aB, aC, u, aD, aE, aF, R, S, aG, i int32
	var T, aH, U, aI, v, l, aJ, V, aK, n, o, aL, W, aM, w, p int32
	var aN, X, aO, q, Y, Z, aa, ab, b, aP, x, aQ, aR, y, aS, ac int32
	var aT, aU, aV, ad, z, aW, aX, A, B, aY, aZ, f, a0, j, k, C int32
	var D, ae, af, E, a1, a2, ag, F, G, ah, H, I, a3, a4, a5, ai int32
	var g, r, J, aj, a6, a7, a8, a9, ak, c int32
	var al, am, an, ba, ao, bb, bc, ap, aq, ar, as, bd, at, au, av, aw int64
	var be, bf, bg, bh, bi, bj, K, bk, bl, bm, bn, bo, L int64
	var ax, bp, N, ay, O, s, P float64
	_ = aB
	Q = 0
	az = m.G0
	e = az - 32
	m.G0 = e
	t = e + 8
	aA = m.G0
	h = aA - 16
	m.G0 = h
	if t != 0 {
		goto j
	}
k:
	m.G0 = h + 16
	ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ao = 1000
	bb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bc = base.I64_div_s(bb, ao)
	ax = base.F64_convert_i64_s(ba*ao + bc)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u == 0 {
		goto b
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_le(bp, ax) == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = d - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	d = m.StepsLeft
	c = aF
a:
	m.G0 = e + 32
	m.StepsLeft = d
	return c
j:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = d - 1
	aB = Fn918(m, 0, 1000, h+8)
	a = m.M
	d = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(h)+8))
	am = 1000000000
	an = base.I64_div_u_s(al, am)
	*(*int64)(unsafe.Add(a, uint32(t))) = an
	aC = base.I32_div_u_s(base.I32_wrap_i64(al-an*am), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(aC)
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	N = base.F64_floor(base.F64_div(ax, float64(8.64e+07)))
	if base.F64_gt(N, float64(2.147483647e+09))|base.F64_lt(N, float64(-2.147483648e+09)) != 0 {
		c = Q
		goto a
	}
	R = base.I32_trunc_sat_f64_s(N)
	S = e + 8
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG <= 0 {
		goto l
	}
	ab = 0
m:
	b = ab
n:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aP {
		c = Q
		goto a
	}
	x = b - 1
	ap = base.I64_extend_i32_s(x)
	aq = ap * 365
	if 0 < b {
		goto o
	}
	y = 0 - b
	aS = base.I32_div_u_s(y, int32(400))
	ac = -1
	aT = base.I32_div_u_s(y, int32(100))
	ar = aq + base.I64_extend_i32_s(aS^ac-int32(uint32(y)>>2)+1721422)
	as = base.I64_extend_i32_s(aT ^ ac)
p:
	if b&3 != 0 {
		z = 0
		goto c
	}
	aU = base.I32_rem_s(b, int32(100))
	if aU != 0 {
		z = 12
		goto c
	}
	aV = base.I32_rem_s(b, int32(400))
	if aV != 0 {
		goto q
	}
	ad = 12
r:
	z = ad
c:
	bd = int64(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[92]))))
	at = base.I64_extend_i32_s(b)
	au = at * 365
	if 0 <= b {
		goto s
	}
	A = -1
	B = b ^ A
	aY = base.I32_div_u_s(B, int32(400))
	aZ = base.I32_div_u_s(B, int32(100))
	av = au + base.I64_extend_i32_s(aY^A-int32(uint32(B)>>2)+1721422)
	aw = base.I64_extend_i32_s(aZ ^ A)
t:
	f = 0
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	C = base.I32_extend16_s(a0 + (j + k))
	if C <= f {
		c = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	E = b + 1
	if E&3 != 0 {
		F = 0
		goto d
	}
	a1 = base.I32_rem_s(E, int32(100))
	if a1 != 0 {
		F = 12
		goto d
	}
	a2 = base.I32_rem_s(E, int32(400))
	if a2 != 0 {
		goto u
	}
	ag = 12
v:
	F = ag
d:
	be = int64(*(*int16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[92]))))
	ay = base.F64_convert_i64_s((be+(av-aw))*86400 - 210866544000)
	if k <= 0 {
		goto w
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(D+4))))
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	K = bi | bj<<32
e:
	O = base.F64_convert_i64_s(K)
	if base.F64_le(ay, O) != 0 {
		c = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = base.F64_convert_i64_s((ar-as+bd)*86400 - 210866544000)
	if base.F64_ge(O, s) == 0 {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a4 = *(*int32)(unsafe.Add(a, uint32(H+a3<<3)+4))
	if a4 == 0 {
		goto f
	}
	c = 1
	goto a
l:
	i = R + 719162
	if i < R {
		goto x
	}
	T = 146097
	aH = base.I32_div_u_s(i, T)
	U = -1
	aI = base.I32_div_u_s(i^U, T)
	if 0 <= i {
		goto y
	}
	v = aI ^ U
z:
	l = v*-146097 + i
	if 0 <= l {
		goto A
	}
	V = -1
	aK = base.I32_div_u_s(l^V, int32(36524))
	n = aK ^ V
B:
	o = n*-36524 + l
	if 0 <= o {
		goto C
	}
	W = -1
	aM = base.I32_div_u_s(o^W, int32(1461))
	w = aM ^ W
D:
	p = w*-1461 + o
	if 0 <= p {
		goto E
	}
	X = -1
	aO = base.I32_div_u_s(p^X, int32(365))
	q = aO ^ X
F:
	Y = 4
	Z = base.B2i32(n != Y) & base.B2i32(q != Y)
	if Z != 0 {
		goto G
	}
	aa = 366
H:
	*(*uint16)(unsafe.Add(a, uint32(e+30))) = uint16(aa)
	ab = n*100 + v*400 + w<<2 + q + Z
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	b = 0
	goto n
y:
	v = aH
	goto z
A:
	aJ = base.I32_div_u_s(l, int32(36524))
	n = aJ
	goto B
C:
	aL = base.I32_div_u_s(o, int32(1461))
	w = aL
	goto D
E:
	aN = base.I32_div_u_s(p, int32(365))
	q = aN
	goto F
G:
	aa = q*65171 + p + 1
	goto H
o:
	aQ = base.I32_div_u_s(x, int32(400))
	aR = base.I32_div_u_s(x, int32(100))
	ar = aq + base.I64_extend_i32_u(aQ) + int64(uint64(ap)>>2) + 1721423
	as = base.I64_extend_i32_u(aR)
	goto p
q:
	ad = 0
	goto r
s:
	aW = base.I32_div_u_s(b, int32(400))
	aX = base.I32_div_u_s(b, int32(100))
	av = base.I64_extend_i32_u(aW) + (au + int64(uint64(at)>>2)) + 1721423
	aw = base.I64_extend_i32_u(aX)
	goto t
u:
	ag = 0
	goto v
w:
	G = base.I32_extend16_s(0 - k)
	if !(j <= G) {
		bh = int64(*(*int32)(unsafe.Add(a, uint32(ae+G<<2))))
		K = bh
		goto e
	}
	ah = af + base.I32_extend16_s(G-j)<<3
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(ah+4))))
	K = bf<<32 | bg
	goto e
f:
	if base.F64_lt(s, O) == 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if a5 != 0 {
		c = 1
		goto a
	}
I:
	if C == 1 {
		c = f
		goto a
	}
	ai = H + 4
	g = 1
	r = D + 12
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if g < k {
		goto K
	}
	J = base.I32_extend16_s(g - k)
	if J < j {
		goto L
	}
	aj = af + base.I32_extend16_s(J-j)<<3
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(aj+4))))
	L = bn<<32 | bo
g:
	P = base.F64_convert_i64_s(L)
	if base.F64_ge(P, ay) != 0 {
		c = f
		goto a
	}
	if base.F64_le(s, P) == 0 {
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+I))))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai+a6<<3)))
	if a7 == 0 {
		goto h
	}
	c = 1
	goto a
i:
	c = f
	goto a
K:
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(r-4))))
	L = bk | bl<<32
	goto g
L:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(ae+J<<2))))
	L = bm
	goto g
h:
	if base.F64_lt(s, P) == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+I-1))))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai+a8<<3)))
	if a9 != 0 {
		c = 1
		goto a
	}
M:
	ak = g + 1
	if C != ak {
		g = ak
		r = r + 8
		goto J
	}
	goto i
	goto i
}
func Fn10310(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, d, S, e, T, f, U, V, g, W, h, X, i int32
	var Y, Z, j, aa, k, ab, l, ac, ad, n, ae, o, af, p, ag, ah int32
	var q, ai, r, aj, s, ak, al, t, am, u, an, v, ao, ap, w, aq int32
	var x, ar, y, as, at, z, au, A, av, B, aw, ax, C, ay, D, az int32
	var E, aA, aB, F, aC, G, aD, H, aE, aF, I, aG, J, aH, K, aI int32
	var aJ, L, aK, N, aL, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25899956
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+792)))
	if P == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+784))
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 25837860
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+724)))
	if Q&4 == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+736))
		d = R - 4
		S = *(*int32)(unsafe.Add(a, uint32(d)))
		e = S - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			T = *(*int32)(unsafe.Add(a, uint32(l0)+736))
			f = T - 4
			if f == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = 25837860
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+660)))
	if U&4 == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+672))
		g = V - 4
		W = *(*int32)(unsafe.Add(a, uint32(g)))
		h = W - 1
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if h != 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+672))
			i = X - 4
			if i == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = 25837860
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+596)))
	if Y&4 == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+608))
		j = Z - 4
		aa = *(*int32)(unsafe.Add(a, uint32(j)))
		k = aa - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = k
		if k != 0 {
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+608))
			l = ab - 4
			if l == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 25837860
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if ac&4 == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(l0)+544))
		n = ad - 4
		ae = *(*int32)(unsafe.Add(a, uint32(n)))
		o = ae - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		if o != 0 {
		} else {
			af = *(*int32)(unsafe.Add(a, uint32(l0)+544))
			p = af - 4
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 25837860
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if ag&4 == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+480))
		q = ah - 4
		ai = *(*int32)(unsafe.Add(a, uint32(q)))
		r = ai - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+480))
			s = aj - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 25837860
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if ak&4 == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+416))
		t = al - 4
		am = *(*int32)(unsafe.Add(a, uint32(t)))
		u = am - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			v = an - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 25837860
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if ao&4 == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		w = ap - 4
		aq = *(*int32)(unsafe.Add(a, uint32(w)))
		x = aq - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			y = ar - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 25837860
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if as&4 == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+288))
		z = at - 4
		au = *(*int32)(unsafe.Add(a, uint32(z)))
		A = au - 1
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		if A != 0 {
		} else {
			av = *(*int32)(unsafe.Add(a, uint32(l0)+288))
			B = av - 4
			if B == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 25837860
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if aw&4 == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		C = ax - 4
		ay = *(*int32)(unsafe.Add(a, uint32(C)))
		D = ay - 1
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		if D != 0 {
		} else {
			az = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			E = az - 4
			if E == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 25837860
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if aA&4 == 0 {
	} else {
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		F = aB - 4
		aC = *(*int32)(unsafe.Add(a, uint32(F)))
		G = aC - 1
		*(*int32)(unsafe.Add(a, uint32(F))) = G
		if G != 0 {
		} else {
			aD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
			H = aD - 4
			if H == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aE&4 == 0 {
	} else {
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		I = aF - 4
		aG = *(*int32)(unsafe.Add(a, uint32(I)))
		J = aG - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			aH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			K = aH - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25837860
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aI&4 == 0 {
	} else {
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		L = aJ - 4
		aK = *(*int32)(unsafe.Add(a, uint32(L)))
		N = aK - 1
		*(*int32)(unsafe.Add(a, uint32(L))) = N
		if N != 0 {
		} else {
			aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			O = aL - 4
			if O == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10587(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b4, d, aA, f, G, H, w, aB, aC, aD, I, J, aE, aF, b5 int32
	var K, L, aG, N, O, P, x, aH, Q, R, S, aI, T, U, V, y int32
	var aJ, W, X, Y, aK, Z, aa, ab, z, aL, ac, ad, ae, aM, af, ag int32
	var ah, A, aN, ai, aj, p, aO, aP, ak, B, al, am, aQ, aR, an, aS int32
	var aT, aU, aV, aW, aX, b6, aY, aZ, ao, C, ap, aq, a0, a1, ar, a2 int32
	var a3, a4, a5, a6, a7, b7, l, D, b8, t, b9, a8, a9, ca, cb, n int32
	var c, q, g, ba, bb, bc, bd, cc, be, bf, cd, ce, cf, bg, cg, ch int32
	var o, r, h, bh, bi, bj, bk, ci, bl, bm, cj, ck, cl, bn, bo, cm int32
	var i, as, cn, at, co, au, bp, av, aw, bq, cp, br, bs, bt, bu, bv int32
	var bw, bx, j, k, by, cq, bz, cr, bA, cs, bB, ct, E, cu, cv, cw int32
	var cx, bC, bD, bE, cy, cz, cA, bF, cB, bG, cC, bH, cD, cE, ax, ay int32
	var cF, bI, cG, bJ, cH, bK, bL, cI, bM, s, bN, cJ, cK, cL, cM, bO int32
	var cN, cO, e, cP, u, cQ, bP, cR, cS, cT, az, cU, cV, bQ, cW, bR int32
	var cX, bS int32
	var bT, cY, cZ, bU, c0, c1, c2, c3, c4, c5, bV, c6, bW, bX, bY, c7 int64
	var c8, c9, da, db, dc, dd, bZ, de, df, dg, dh, di, dj, dk, dl, b0 int64
	var b1, b2, dm, dn, do, dp, dq, dr, ds, b3, v int64
	_, _ = b9, cQ
	F = 0
	b4 = m.G0
	d = b4 - 80
	m.G0 = d
	aA = 8637602
	m.StepsLeft = b - 1
	f = Fn926(m, 8539875)
	a = m.M
	b = m.StepsLeft
	if f == F {
		l = aA
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		I = F
		goto g
	}
	H = G
	w = F
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 255
	if base.B2i32(H&aB == 44)|base.B2i32(uint32((H-48)&aB) < 10) != 0 {
		I = w
		goto g
	}
	aC = w + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+1+w))))
	if aD != 0 {
		H = aD
		w = aC
		goto o
	}
	I = aC
g:
	J = f + I
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 9 < uint32((aE-48)&255) {
		K = aE
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if 9 < uint32((aF-48)&255) {
		K = aF
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	K = b5
h:
	if K&255 == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if base.B2i32(L == 0)|base.B2i32(L != aG) != 0 {
		Q = L
		R = aG
		goto i
	}
	N = f + 1
	O = 8545405
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if x == 0 {
		Q = x
		R = P
		goto i
	}
	aH = 1
	if x == P {
		N = N + aH
		O = O + aH
		goto p
	}
	Q = x
	R = P
i:
	if Q-R == 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if base.B2i32(S == 0)|base.B2i32(S != aI) != 0 {
		W = S
		X = aI
		goto j
	}
	T = f + 1
	U = 8545421
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if y == 0 {
		W = y
		X = V
		goto j
	}
	aJ = 1
	if y == V {
		T = T + aJ
		U = U + aJ
		goto q
	}
	W = y
	X = V
j:
	if W-X == 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if base.B2i32(Y == 0)|base.B2i32(Y != aK) != 0 {
		ac = Y
		ad = aK
		goto k
	}
	Z = f + 1
	aa = 8545453
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if z == 0 {
		ac = z
		ad = ab
		goto k
	}
	aL = 1
	if z == ab {
		Z = Z + aL
		aa = aa + aL
		goto r
	}
	ac = z
	ad = ab
k:
	if ac-ad == 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(ae == 0)|base.B2i32(ae != aM) != 0 {
		ai = ae
		aj = aM
		goto l
	}
	af = f + 1
	ag = 8545437
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if A == 0 {
		ai = A
		aj = ah
		goto l
	}
	aN = 1
	if A == ah {
		af = af + aN
		ag = ag + aN
		goto s
	}
	ai = A
	aj = ah
l:
	if ai-aj != 0 {
		l = aA
		goto b
	}
a:
	p = f + base.B2i32(G == 58)
	aO = 8579000
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aP == 0 {
		goto t
	}
	ak = p + 1
	B = aO
	al = 5
	am = aP
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(al == aQ)|(base.B2i32(am != aR)|base.B2i32(aR == aQ)) != 0 {
		aU = B
		aV = am
		goto v
	}
	an = 1
	aS = B + an
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aT != 0 {
		ak = ak + an
		B = aS
		al = al - an
		am = aT
		goto u
	}
	aU = aS
	aV = 0
v:
	aW = aU
	aX = aV
w:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX-b6 != 0 {
		goto x
	}
y:
	l = p + 6
b:
	D = d + 72
	b8 = m.G0
	t = b8 - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	bT = 1000000000
	m.StepsLeft = b - 1
	b9 = Fn918(m, 0, bT, t+8)
	a = m.M
	b = m.StepsLeft
	cY = *(*int64)(unsafe.Add(a, uint32(t)+8))
	cZ = base.I64_div_u_s(cY, bT)
	if D != 0 {
		goto z
	}
A:
	m.G0 = t + 16
	a8 = 25950000
	bU = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18310926899920143615 <= uint64(bU-67908586878892801) {
		goto B
	}
C:
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb+40))) = 61
	n = 0
D:
	c1 = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c5
	bV = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bV
	c = d + 8
	q = m.G0
	g = q + -64
	m.G0 = g
	m.StepsLeft = b - 1
	c6 = Fn939(m, c)
	a = m.M
	b = m.StepsLeft
	ba = q + -16
	bb = q + -12
	bc = q + -52
	bd = q + -8
	m.StepsLeft = b - 1
	Fn935(m, ba, bb, bc, bd)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if bf != cd {
		goto E
	}
	bW = 0
F:
	if 0 <= bf {
		goto G
	}
	bX = 0
H:
	bY = c6 - (bX + base.I64_extend_i32_s(be))
	m.StepsLeft = b - 1
	Fn935(m, ba, bb, bc, bd)
	a = m.M
	b = m.StepsLeft
	c7 = int64(*(*int32)(unsafe.Add(a, uint32(g)+52)))
	m.StepsLeft = b - 1
	ce = Fn934(m, bY+c7, q+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= ce {
		goto I
	}
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(cf+40))) = 61
	bZ = -1
J:
	m.G0 = g - -64
	bg = 25949952
	de = *(*int64)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	cg = Fn934(m, de, bg)
	a = m.M
	b = m.StepsLeft
	if cg < 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 25351654
	*(*int64)(unsafe.Add(a, _consts[98])) = 0
	o = bg
L:
	df = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dk
	r = m.G0
	h = r + -64
	m.G0 = h
	m.StepsLeft = b - 1
	dl = Fn939(m, c)
	a = m.M
	b = m.StepsLeft
	bh = r + -16
	bi = r + -12
	bj = r + -52
	bk = r + -8
	m.StepsLeft = b - 1
	Fn935(m, bh, bi, bj, bk)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if bm != cj {
		goto M
	}
	b0 = 0
N:
	if 0 <= bm {
		goto O
	}
	b1 = 0
P:
	b2 = dl - (b1 + base.I64_extend_i32_s(bl))
	m.StepsLeft = b - 1
	Fn935(m, bh, bi, bj, bk)
	a = m.M
	b = m.StepsLeft
	dm = int64(*(*int32)(unsafe.Add(a, uint32(h)+52)))
	m.StepsLeft = b - 1
	ck = Fn934(m, b2+dm, r+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= ck {
		goto Q
	}
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl+40))) = 61
	b3 = -1
R:
	m.G0 = h - -64
	bn = base.I32_wrap_i64(b3 - bZ)
	if base.I32_wrap_i64(bV) != 0 {
		goto S
	}
	bo = bn
T:
	cm = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l != 0 {
		goto U
	}
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ax < 0 {
		goto V
	}
	ay = ax >> 5
W:
	if ay == 0 {
		goto X
	}
Y:
	bM = bo * -1000
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	m.StepsLeft = b - 1
	s = Fn10583(m, c, d+72)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto Z
	}
aa:
	if ay == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto m
	}
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25906288
	u = 0
	m.StepsLeft = b - 1
	cQ = Fn8750(m, e+4, c, u)
	a = m.M
	b = m.StepsLeft
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+70)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+79)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+116)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bM
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = v
	az = e
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cU&4 == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = cV - 4
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = cW - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = cX - 4
	if bS == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 80
	m.StepsLeft = b
	return az
t:
	aW = aO
	aX = 0
	goto w
x:
	aY = 8579019
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aZ == 0 {
		goto ab
	}
	ao = p + 1
	C = aY
	ap = 5
	aq = aZ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(ap == a0)|(base.B2i32(aq != a1)|base.B2i32(a1 == a0)) != 0 {
		a4 = C
		a5 = aq
		goto ad
	}
	ar = 1
	a2 = C + ar
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if a3 != 0 {
		ao = ao + ar
		C = a2
		ap = ap - ar
		aq = a3
		goto ac
	}
	a4 = a2
	a5 = 0
ad:
	a6 = a4
	a7 = a5
ae:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7-b7 != 0 {
		l = p
		goto b
	}
	goto y
ab:
	a6 = aY
	a7 = 0
	goto ae
z:
	*(*int64)(unsafe.Add(a, uint32(D))) = cZ
	goto A
B:
	a9 = 0
	m.StepsLeft = b - 1
	Fn935(m, 25950032, 25950036, a9, 25950040)
	a = m.M
	b = m.StepsLeft
	c0 = int64(*(*int32)(unsafe.Add(a, _consts[99])))
	m.StepsLeft = b - 1
	ca = Fn934(m, bU+c0, a8)
	a = m.M
	b = m.StepsLeft
	if a9 <= ca {
		n = a8
		goto D
	}
	goto C
E:
	bW = base.I64_extend_i32_s(cc - be)
	goto F
G:
	bX = bW
	goto H
I:
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dd
	bZ = bY
	goto J
K:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = 61
	o = 0
	goto L
M:
	b0 = base.I64_extend_i32_s(ci - bl)
	goto N
O:
	b1 = b0
	goto P
Q:
	dn = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ds
	b3 = b2
	goto R
S:
	bo = bn + 3600
	goto T
U:
	m.StepsLeft = b - 1
	i = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	as = 0
	m.StepsLeft = b - 1
	cn = Fn8754(m, c, i, i, as, as, as)
	a = m.M
	b = m.StepsLeft
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cn != 0 {
		goto af
	}
	if at&4 == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = cA - 4
	cB = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = cB - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = cC - 4
	if bH == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
e:
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
af:
	if 0 < i {
		goto ag
	}
	bE = at
ah:
	cy = bE&31 | i<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cy)
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	cz = bD | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cz)
	goto c
ag:
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at&2 != 0 {
		goto aj
	}
	au = co
ak:
	bp = i & 7
	if bp == 0 {
		goto al
	}
	av = l
	aw = au
	bq = bp
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(cp)
	br = aw + 2
	bs = 1
	bt = av + bs
	bu = bq - bs
	if bu != 0 {
		av = bt
		aw = br
		bq = bu
		goto am
	}
	bv = bt
	bw = br
	bx = i & -8
an:
	if 8 <= uint32(i) {
		goto ao
	}
ap:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(i) {
		goto ai
	}
	bE = bD
	goto ah
aj:
	au = d + 14
	goto ak
al:
	bv = l
	bw = au
	bx = i
	goto an
ao:
	j = bv
	k = bw
	by = bx + 8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cq)
	bz = 2
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+bz))) = uint16(cr)
	bA = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j+bz))))
	*(*uint16)(unsafe.Add(a, uint32(k+bA))) = uint16(cs)
	bB = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+bB))) = uint16(ct)
	E = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j+bA))))
	*(*uint16)(unsafe.Add(a, uint32(k+E))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(j+bB))))
	*(*uint16)(unsafe.Add(a, uint32(k+12))) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(cx)
	bC = by - E
	if E < bC {
		j = j + E
		k = k + 16
		by = bC
		goto aq
	}
	goto ap
V:
	ay = cE
	goto W
X:
	if ax&4 == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = cF - 4
	cG = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = cG - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = cH - 4
	if bK == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
f:
	bL = 25906352
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL
	cI = 360
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	goto Y
Z:
	bN = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+32))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	if bN < 0 {
		goto ar
	}
	bO = bN >> 5
as:
	if base.B2i32(cM == bM)|base.B2i32(1 < uint32(bO-3)) != 0 {
		az = s
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto aa
ar:
	bO = cJ
	goto as
m:
	m.StepsLeft = b - 1
	bP = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(bP)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+48))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	b = m.StepsLeft
	az = cT
	goto n
}
func Fn10661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, e, a0, X, a1, a2, d, D, E, Y, F, G, w, Z, H, a3 int32
	var a4, n, a5, a6, a7, a8, a9, aa, ab, f, ba, o, c, I, ac, bb int32
	var bc, ad, ae, g, bd, af, ag, ah, J, ai, aj, ak, K, al, L, am int32
	var N, an, ao, i, j, x, ap, aq, ar, O, as, at, P, y, au, Q int32
	var z, A, R, av, aw, ax, ay, az, be, h, bf, aA, p, bg, bh, bi int32
	var aB, S, bj, q, bk, bl, aC, k, r, bm, bn, aD, s, bo, aE, aF int32
	var T, bp, t, bq, br, u, l, bs, aG, U, v, aH, aI, aJ, bt, B int32
	var V, aK, bu, bv, aL, aM, aN, aO, W, aP int32
	var C, bw, bx, aQ, by, aR, aS, aT, bz, aU, bA, bB, aV, aW, aX, bC int64
	var aY, bD, bE int64
	var bF float64
	_, _, _ = bk, bo, bq
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907420
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if a0 == 0 {
		goto n
	}
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a7 {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch a8 {
	case 0:
		f = 8637602
		goto f
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = e + 32
	m.StepsLeft = b
	return l0
n:
	X = 0
	a1 = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 <= X {
		goto r
	}
s:
	n = 0
h:
	*(*int32)(unsafe.Add(a, _consts[101])) = n
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a5 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 6430
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 6414
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(a6)
	*(*int32)(unsafe.Add(a, _consts[102])) = 1363
	*(*int32)(unsafe.Add(a, _consts[103])) = 6431
	goto o
r:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	E = D * 12
	if E == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	F = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F == 0 {
		goto v
	}
	G = F
w:
	w = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 0
	Z = w + 12
	if uint32(Z) < uint32(E+G) {
		w = Z
		goto x
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(D), float32(0.5)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < a4 {
		goto i
	}
	n = d
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	n = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto i
u:
	Y = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	G = Y
	goto w
f:
	ba = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	o = Fn8593(m, ba, f)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bi + 1
	aB = 16
	S = e + aB
	bj = m.G0
	q = bj - aB
	m.G0 = q
	if S != 0 {
		goto z
	}
A:
	m.G0 = q + 16
	bz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aU = 1000
	bA = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bB = base.I64_div_s(bA, aU)
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = base.F64_convert_i64_s(bz*aU + bB)
	s = o
b:
	bo = 25958264
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aE + 1
	if 99 <= aE {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto e
p:
	f = l1 + 19
	goto f
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if aa != 0 {
		goto D
	}
	ab = 8637602
E:
	f = ab
	goto f
D:
	ab = aa
	goto E
c:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aD = 0
	if base.B2i32(k == aD)|base.B2i32(k == 25542640) == aD {
		goto F
	}
G:
	if r == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	k = aC
	r = 0
	goto c
y:
	m.StepsLeft = b - 1
	c = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		s = 0
		goto b
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = 25907752
	m.StepsLeft = b - 1
	Fn8478(m, c+8, l1+4)
	a = m.M
	b = m.StepsLeft
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+46)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = C
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25907660
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 6432
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ac)
	m.StepsLeft = b - 1
	Fn10700(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I < bb {
		goto I
	}
	m.StepsLeft = b - 1
	bc = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	ad = bc + 1
	if ad == 0 {
		g = 25542640
		goto k
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		g = ae
		goto k
	}
	aC = 0
	goto j
I:
	k = 0
	r = I
	goto c
k:
	if (f^g)&3 != 0 {
		goto J
	}
	if f&3 == 0 {
		i = f
		j = g
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
	if af == 0 {
		goto a
	}
	ag = 1
	ah = g + ag
	J = f + ag
	if J&3 == 0 {
		goto K
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto a
	}
	aj = 2
	ak = g + aj
	K = f + aj
	if K&3 == 0 {
		goto L
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al == 0 {
		goto a
	}
	L = 3
	am = g + L
	N = f + L
	if N&L == 0 {
		goto M
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto a
	}
	ao = 4
	i = f + ao
	j = g + ao
d:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = -2139062144
	if (16843008-x|x)&ap != ap {
		Q = i
		z = x
		A = j
		goto l
	}
	aq = i
	ar = x
	O = j
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	as = 4
	at = O + as
	P = aq + as
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	au = -2139062144
	if (16843008-y|y)&au == au {
		aq = P
		ar = y
		O = at
		goto N
	}
	Q = P
	z = y
	A = at
l:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto a
	}
	R = Q + 1
	av = A
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay != 0 {
		R = R + aw
		av = ax
		goto O
	}
a:
	az = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az < be {
		k = g
		r = az
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		aC = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	bf = m.G0
	aA = 16
	p = bf - aA
	m.G0 = p
	m.StepsLeft = b - 1
	Fn913(m, p)
	a = m.M
	b = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, uint32(p)))
	bx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aA
	aQ = 1000
	by = base.I64_div_s(bx, aQ)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_convert_i64_s(bw*aQ + by)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bg = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = b - 1
	Fn8594(m, e+16, bg, e+4, e, 3, l2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bh <= 0 {
		s = h
		goto b
	}
	k = g
	r = h
	goto c
J:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = f
	z = bd
	A = g
	goto l
K:
	i = J
	j = ah
	goto d
L:
	i = K
	j = ak
	goto d
M:
	i = N
	j = am
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	m.StepsLeft = b - 1
	bk = Fn918(m, 0, 1000, q+8)
	a = m.M
	b = m.StepsLeft
	aR = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(a, uint32(S))) = aT
	bl = base.I32_div_u_s(base.I32_wrap_i64(aR-aT*aS), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_u(bl)
	goto A
F:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	s = 0
	goto b
B:
	aF = 16
	T = e + aF
	bp = m.G0
	t = bp - aF
	m.G0 = t
	if T != 0 {
		goto P
	}
Q:
	m.G0 = t + 16
	bC = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aY = 1000
	bD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bE = base.I64_div_s(bD, aY)
	u = -1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aG = u
	U = u * 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aG + 1
	if bs <= v {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = 12
	aJ = U + aI
	bt = *(*int32)(unsafe.Add(a, uint32(aH+U+aI)))
	if bt < 0 {
		aG = v
		U = aJ
		goto R
	}
	B = aJ + aH
	V = B + 4
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if 0 < bu {
		u = v
		goto g
	}
	bF = *(*float64)(unsafe.Add(a, uint32(aK)+8))
	if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(bC*aY+bE), bF), float64(180000)) == 0 {
		u = v
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bv - 1
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aM == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if aN == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+20))
	W = 0
	if base.B2i32(aO == W)|base.B2i32(aL == W) == W {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = -2147483648
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aP
	*(*int32)(unsafe.Add(a, uint32(B+8))) = aP
	u = v
	goto g
P:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b - 1
	bq = Fn918(m, 0, 1000, t+8)
	a = m.M
	b = m.StepsLeft
	aV = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aW = 1000000000
	aX = base.I64_div_u_s(aV, aW)
	*(*int64)(unsafe.Add(a, uint32(T))) = aX
	br = base.I32_div_u_s(base.I32_wrap_i64(aV-aX*aW), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(br)
	goto Q
S:
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	goto C
T:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, aL)
	a = m.M
	b = m.StepsLeft
	goto U
}
